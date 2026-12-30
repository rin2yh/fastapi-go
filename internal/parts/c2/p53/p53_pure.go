//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p52"
	"unsafe"
)

func Fn1464(m *base.Module, l0 int32) int32 {
	a := m.M
	var gP, b, gQ, cE, gR, gS, gT, cF, cG, bx, bV, cH, cI, cJ, cK, cL int32
	var cM, bW, gU, gV, gW, gX, bX, cN, bY, cO, gY, cP, bZ, gZ, cQ, g0 int32
	var cR, cS, cT, cU, cV, cW, cX, b0, au, by, cY, cZ, b1, g1, g2, a2 int32
	var bz, aO, g3, g4, c0, c1, g5, c2, c3, b2, bl, g6, g7, b3, bA, b4 int32
	var b5, bB, bC, b6, bD, b7, b8, g8, g9, c4, c5, bE, ha, bF, c6, c7 int32
	var hb, c8, c9, da, b9, hc, hd, he, db, hf, hg, ca, hh, hi, hj, hk int32
	var cb, hl, hm, dc, hn, ho, bm, hp, a3, hq, a4, bG, hr, cc, dd, a5 int32
	var hs, ht, hu, de, df, dg, dh, di, ar, hv, hw, hx, hy, hz, hA, a6 int32
	var av, hB, hC, hD, hE, hF, cd, dj, a7, hG, hH, hI, dk, dl, dm, dn int32
	var do, dp, hJ, hK, aP, dq, hL, hM, a8, dr, ds, hN, hO, hP, dt, du int32
	var dv, dw, dx, hQ, hR, aQ, dy, hS, hT, a9, dz, dA, hU, hV, hW, dB int32
	var dC, dD, dE, dF, hX, hY, aR, dG, hZ, dH, ba, dI, h0, h1, h2, dJ int32
	var dK, dL, dM, h3, h4, d, L, h5, h6, e, h7, h8, f, h9, ia, E int32
	var T, ib, ic, G, V, id, ie, K, X, ig, ih, N, aa, ii, ij, P int32
	var ac, ik, il, R, ae, im, in, U, ag, io, ip, W, aj, iq, ir, Y int32
	var al, is, it, ab, ao, iu, iv, ad, as, iw, ix, af, aw, iy, iz, ah int32
	var az, iA, iB, ak, aB, iC, iD, am, aF, iE, iF, ap, aS, iG, iH, at int32
	var bb, iI, iJ, ax, bn, iK, iL, aA, bH, iM, iN, aC, ce, iO, iP, aG int32
	var dN, iQ, iR, aT, iS, iT, bc, aq, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bo, cf, aU, eE int32
	var eF, iU, iV, iW, eG, eH, eI, iX, iY, aH, iZ, i0, aI, i1, eJ, i2 int32
	var eK, i3, i4, eL, eM, eN, eO, eP, eQ, eR, eS, ai, i5, i6, i7, i8 int32
	var i9, bd, eT, eU, ja, jb, jc, eV, eW, be, eX, eY, jd, je, jf, eZ int32
	var e0, bf, bg, bh, bi, S, cg, ch, e1, e2, e3, Q, g, H, h, I int32
	var i, F, J, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, ci, bI, bJ, bK, bL, fQ, fR, bp, bq int32
	var br, aJ, aK, aL, fS, fT, aV, aW, fU, fV, fW, jg, jh, ji, cj, ck int32
	var fX, fY, c, O, jj, jk, jl, jm, jn, bs, bt, jo, bM, fZ, jp, bN int32
	var cl, bu, cm, cn, co, jq, jr, js, jt, ju, f0, f1, cp, f2, jv, bO int32
	var f3, aD, cq, aX, f4, ay, f5, f6, cr, f7, f8, f9, ga, gb, gc, jw int32
	var jx, gd, ge, gf, bj, bk, Z, bP, gg, gh, gi, gj, gk, gl, jy, aY int32
	var bQ, gm, gn, jz, aM, gp, jA, bR, cs, bv, ct, cu, cv, jB, gq, gr int32
	var bw, cw, jC, cx, gs, gt, gu, aZ, jD, jE, gv, cy, cz, jF, aN, bS int32
	var cA, bT, gw, gx, cB, a0, gy, gz, gA, gB, gC, jG, jH, gD, jI, gE int32
	var gF, an, jJ, jK, gG, a1, jL, gH, gI, gJ, gK, gL, jM, bU, jN, gM int32
	var gN, aE, jO, jP, gO, cC, cD int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, kn int64
	_, _, _ = gY, jx, jL
	gP = m.G0
	b = gP - 240
	m.G0 = b
	gQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	if cE == 0 {
		goto aU
	}
	if cE != l0 {
		goto aV
	}
	cC = 0
	cD = b
Q:
	m.G0 = cD + 240
	return cC
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cF + 1
aW:
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[0]))) = l0
	bx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1]))) = bx
	bV = 0
	if bx != 0 {
		goto aX
	}
	c = 1
	O = bV
b:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[0])))
	if jk == 0 {
		goto aY
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	if O^1|base.B2i32(jm == 0) != 0 {
		goto d
	}
	jn = m.G1
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[2])))
	if bt == 0 {
		goto h
	}
	jo = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[3])))
	if bM < 1 {
		goto R
	}
	fZ = bM + -1
	jp = *(*int32)(unsafe.Add(a, uint32(bt+fZ<<3)+4))
	if jp < c {
		goto h
	}
	if bM == 1 {
		goto R
	}
	bN = 0
	cl = fZ
aZ:
	bu = int32(uint32(cl-bN)>>1) + bN
	cm = *(*int32)(unsafe.Add(a, uint32(bt+bu<<3)+4))
	if c < cm {
		cn = bN
		co = bu
		goto a0
	}
	if c <= cm {
		cp = bu
		goto a1
	}
	cn = bu + 1
	co = cl
a0:
	if cn < co {
		bN = cn
		cl = co
		goto aZ
	}
	f0 = bu
	f1 = cm
a2:
	cp = f0 + base.B2i32(f1 < c)
a1:
	if bM <= cp {
		goto h
	}
	f2 = bt + cp<<3
	jv = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if jv != c {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < f3 {
		an = bO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = f3 + 1
	an = bO
c:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	gG = 0
	a1 = m.Env.PyFrame_New(m, bs, an, jK, gG)
	a = m.M
	if a1 == gG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = c
	jL = m.Env.PyTraceBack_Here(m, a1)
	a = m.M
a3:
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gH {
		goto S
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gI
	if gI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if a1 == 0 {
		goto d
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gJ {
		goto d
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gK
	if gK != 0 {
		goto d
	}
	gL = a1
a4:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
d:
	jM = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[0])))
	if bU == 0 {
		aE = b
		goto e
	}
	jN = m.G1
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[0]))) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gM {
		aE = b
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gN
	if gN != 0 {
		aE = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	aE = b
e:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[0])))
	if jP != 0 {
		goto a5
	}
	gO = -1
a6:
	cC = gO
	cD = aE
	goto Q
aV:
	gR = m.G1
	gS = m.G6
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+121240)
	a = m.M
	cC = -1
	cD = b
	goto Q
aX:
	cH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cH + 1
a7:
	cI = m.G1
	cJ = m.Env.PyImport_AddModuleRef(m, cI+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[4]))) = cJ
	if cJ == 0 {
		c = 1
		O = bV
		goto b
	}
	cK = m.G1
	cL = m.Env.PyImport_AddModuleRef(m, cK+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[5]))) = cL
	if cL == 0 {
		c = 1
		O = bV
		goto b
	}
	cM = 0
	bW = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	gV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4])))
	gW = m.Env.PyObject_SetAttrString(m, gU, bW+95811, gV)
	a = m.M
	if !(cM <= gW) {
		c = 1
		O = cM
		goto b
	}
	gX = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(gX)))
	if bX&-65536 == 51314688 {
		goto a8
	}
	cN = 16
	*(*int32)(unsafe.Add(a, uint32(b+cN))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(bX)>>(uint(cN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY + 27177
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY + 54375
	cO = b + 32
	gY = m.Env.PyOS_snprintf(m, cO, int32(200), bY+72655, b)
	a = m.M
	cP = 1
	bZ = 0
	gZ = m.Env.PyErr_WarnEx(m, bZ, cO, cP)
	a = m.M
	if gZ < bZ {
		c = cP
		O = bZ
		goto b
	}
a8:
	cQ = 0
	g0 = m.G1
	cR = m.Env.PyTuple_New(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[6]))) = cR
	if cR == 0 {
		c = 1
		O = cQ
		goto b
	}
	cS = 0
	cT = m.G1
	cU = m.Env.PyBytes_FromStringAndSize(m, cT+125320, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[7]))) = cU
	if cU == 0 {
		c = 1
		O = cS
		goto b
	}
	cV = 0
	cW = m.G1
	cX = m.Env.PyUnicode_FromStringAndSize(m, cW+125320, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[8]))) = cX
	if cX == 0 {
		c = 1
		O = cV
		goto b
	}
	b0 = 0
	au = m.Env.PyBytes_FromStringAndSize(m, b0, int32(581))
	a = m.M
	if au == b0 {
		c = 1
		O = b0
		goto b
	}
	by = au + 16
	cY = 0
	cZ = cY
	b1 = cY
a9:
	g1 = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+195376+b1))))
	a2 = cZ
	bz = g2 | 65280
	aO = b1 + 1
ba:
	if bz&1 == 0 {
		goto bb
	}
	g3 = m.G1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+195376+aO))))
	*(*uint8)(unsafe.Add(a, uint32(by+a2))) = uint8(g4)
	c0 = 1
	bB = a2 + c0
	bC = aO + c0
bc:
	if 581 <= uint32(bB) {
		goto bd
	}
	if bz&512 == 0 {
		cZ = bB
		b1 = bC
		goto a9
	}
	a2 = bB
	bz = int32(uint32(bz) >> 1)
	aO = bC
	goto ba
bd:
	if bC != 296 {
		goto be
	}
	b6 = 0
	bD = b6
	b7 = b6
	b8 = b6
bf:
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+195200+bD))))
	c4 = g9 & 63
	c5 = 0
	bE = m.Env.PyUnicode_DecodeUTF8(m, by+b7, c4, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	if bE == c5 {
		bF = bE
		goto T
	}
	if uint32(b8) < 2 {
		bF = bE
		goto T
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = ha
T:
	if bF != 0 {
		goto bg
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	c = 1
	O = 0
	goto b
bb:
	c1 = aO + 2
	g5 = m.G1
	c2 = g5 + 195376 + aO
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	b2 = c3 & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c2+1))))
	if c3 <= -1 {
		goto bh
	}
	b3 = c1
	bA = bl
	b4 = b2
U:
	b5 = bA + 3
	if b5 == 0 {
		goto bi
	}
	base.MemoryCopy(m, by+a2, by+(a2-(b4+bA))+-3, b5)
bi:
	bB = b5 + a2
	bC = b3
	goto bc
bh:
	if !(base.I32_extend8_s(bl) < 0) {
		b3 = c1
		bA = bl & 31
		b4 = bl<<2&384 + b2
		goto U
	}
	g6 = m.G1
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+195376+aO+2))))
	b3 = aO + 3
	bA = g7
	b4 = bl<<7&16256 + b2
	goto U
be:
	jg = m.G1
	jh = m.G6
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	m.Env.PyErr_SetString(m, ji, jg+71636)
	a = m.M
	cj = 1
	ck = 0
	fX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fX {
		c = cj
		O = ck
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fY
	if fY != 0 {
		c = cj
		O = ck
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	c = cj
	O = ck
	goto b
bj:
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	b9 = 24
bk:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc+963252+b9)))
	he = m.Env.PyObject_Hash(m, hd)
	a = m.M
	if he == -1 {
		goto l
	}
	db = b9 + 4
	if db != 196 {
		b9 = db
		goto bk
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[9])))
	if hg == 0 {
		goto bl
	}
	ca = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[0])))
	hi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[10])))
	hj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[11])))
	hk = m.Env.PyObject_SetAttr(m, hh, hi, hj)
	a = m.M
	if hk < 0 {
		goto i
	}
bl:
	cb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cb == 0 {
		goto i
	}
	hl = m.G1
	hm = m.Env.PyDict_GetItemString(m, cb, hl+27177)
	a = m.M
	if hm != 0 {
		goto bm
	}
	dc = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[0])))
	ho = m.Env.PyDict_SetItemString(m, cb, dc+27177, hn)
	a = m.M
	if ho < 0 {
		goto i
	}
bm:
	bm = m.G1
	jQ = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jS
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp
	a3 = 1
	hq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[16])))
	a4 = Fn1465(m, hq, b+32, 7)
	a = m.M
	if a4 != 0 {
		goto bn
	}
	c = 31
	O = a3
	goto b
bg:
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(hb+963252+bD+24))) = bF
	c8 = b8 + 1
	if c8 != 43 {
		bD = bD + 4
		b7 = b7 + c4
		b8 = c8
		goto bf
	}
	goto bj
i:
	fW = 1
	c = fW
	O = fW
	goto b
bn:
	bG = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jV
	hr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	cc = 0
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(b+32+cc)))
	a5 = Fn1466(m, a4, dd)
	a = m.M
	if a5 == 0 {
		goto W
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[1])))
	hu = m.Env.PyDict_SetItem(m, ht, dd, a5)
	a = m.M
	if hu < 0 {
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
X:
	dg = cc + 4
	if dg != 28 {
		cc = dg
		goto bo
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Y:
	ar = m.G1
	jW = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jY
	hv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hw
	jZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j0
	hx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hz
	j1 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = j1
	hA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[28])))
	a6 = Fn1465(m, hA, b+32, 17)
	a = m.M
	if a6 != 0 {
		goto bp
	}
	c = 40
	O = a3
	goto b
j:
	if aV == 0 {
		c = aW
		O = a3
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fU {
		c = aW
		O = a3
		goto b
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fV
	if fV != 0 {
		c = aW
		O = a3
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	c = aW
	O = a3
	goto b
f:
	fS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fS {
		aV = aJ
		aW = aK
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fT
	if fT != 0 {
		aV = aJ
		aW = aK
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aV = aJ
	aW = aK
	goto j
k:
	if br == 0 {
		aV = bp
		aW = bq
		goto j
	}
	aJ = bp
	aK = bq
	aL = br
	goto f
Z:
	fQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fQ {
		bp = bI
		bq = bJ
		br = bL
		goto k
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fR
	if fR != 0 {
		bp = bI
		bq = bJ
		br = bL
		goto k
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bp = bI
	bq = bJ
	br = bL
	goto k
a:
	e4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if g == 0 {
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e6 {
		goto m
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e7
	if e7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if C == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fs {
		goto x
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ft
	if ft != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fw {
		goto z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fx
	if fx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if s == 0 {
		goto A
	}
	fy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fy {
		goto A
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fz
	if fz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if r == 0 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if q == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if o == 0 {
		goto E
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fG {
		goto E
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	if fH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fI {
		goto F
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fJ
	if fJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto G
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fO {
		goto I
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fP
	if fP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ci = 0
	if I == ci {
		bp = ci
		bq = H
		br = J
		goto k
	}
	bI = ci
	bJ = H
	bK = I
	bL = J
	goto Z
ab:
	Q = 0
	g = Q
	H = e1
	h = Q
	I = Q
	i = Q
	F = e2
	J = e3
	j = Q
	k = Q
	l = Q
	n = Q
	o = Q
	p = Q
	q = Q
	r = Q
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = Q
	z = Q
	A = Q
	B = Q
	C = Q
	D = Q
	goto a
J:
	e1 = cg
	e2 = ch
	e3 = 0
	goto ab
g:
	S = 0
	g = bf
	H = bg
	h = S
	I = S
	i = S
	F = bh
	J = bi
	j = S
	k = S
	l = S
	n = S
	o = S
	p = S
	q = S
	r = S
	s = S
	t = S
	u = S
	v = S
	w = S
	x = S
	y = S
	z = S
	A = S
	B = S
	C = S
	D = S
	goto a
ac:
	bf = a7
	bg = 40
	bh = a6
	bi = 0
	goto g
W:
	bf = a5
	bg = 31
	bh = a4
	bi = 0
	goto g
bp:
	av = m.G1
	j2 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j4
	hB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hC
	j5 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j6
	hD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hF
	j7 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = j7
	cd = 0
bq:
	dj = *(*int32)(unsafe.Add(a, uint32(b+32+cd)))
	a7 = Fn1466(m, a6, dj)
	a = m.M
	if a7 == 0 {
		goto ac
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	hI = m.Env.PyDict_SetItem(m, hH, dj, a7)
	a = m.M
	if hI < 0 {
		goto ac
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dk {
		goto ad
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dl
	if dl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ad:
	dm = cd + 4
	if dm != 68 {
		cd = dm
		goto bq
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dn {
		goto ae
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = do
	if do != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ae:
	dp = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28])))
	aP = Fn1465(m, hK, b+32, 1)
	a = m.M
	if aP == 0 {
		c = 59
		O = 1
		goto b
	}
	dq = 59
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[29])))
	a8 = Fn1466(m, aP, hM)
	a = m.M
	if a8 == 0 {
		cg = dq
		ch = aP
		goto J
	}
	dr = 0
	ds = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, a8)
	a = m.M
	if hP < dr {
		bf = a8
		bg = dq
		bh = aP
		bi = dr
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	dv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	dx = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[28])))
	aQ = Fn1465(m, hR, b+32, 1)
	a = m.M
	if aQ == 0 {
		c = 60
		O = 1
		goto b
	}
	dy = 60
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[31])))
	a9 = Fn1466(m, aQ, hT)
	a = m.M
	if a9 == 0 {
		cg = dy
		ch = aQ
		goto J
	}
	dz = 0
	dA = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[32])))
	hW = m.Env.PyDict_SetItem(m, hU, hV, a9)
	a = m.M
	if hW < dz {
		bf = a9
		bg = dy
		bh = aQ
		bi = dz
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dB {
		goto ah
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dC
	if dC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	dD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dD {
		goto ai
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE
	if dE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	dF = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[34])))
	aR = Fn1465(m, hY, b+32, 1)
	a = m.M
	if aR == 0 {
		c = 61
		O = 1
		goto b
	}
	dG = 61
	hZ = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[33])))
	ba = Fn1466(m, aR, dH)
	a = m.M
	if ba == 0 {
		cg = dG
		ch = aR
		goto J
	}
	dI = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	h2 = m.Env.PyDict_SetItem(m, h1, dH, ba)
	a = m.M
	if h2 < dI {
		bf = ba
		bg = dG
		bh = aR
		bi = dI
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ak:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[35])))
	d = Fn1467(m, h4)
	a = m.M
	if d == 0 {
		c = 64
		O = 1
		goto b
	}
	L = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[27])))
	e = Fn1467(m, h6)
	a = m.M
	if e == 0 {
		e1 = 65
		e2 = d
		e3 = L
		goto ab
	}
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[17])))
	f = Fn1467(m, h8)
	a = m.M
	if f == 0 {
		bf = e
		bg = 66
		bh = d
		bi = L
		goto g
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[36])))
	E = Fn1467(m, ia)
	a = m.M
	if E == 0 {
		T = 0
		g = e
		H = 67
		h = T
		I = T
		i = T
		F = d
		J = L
		j = T
		k = f
		l = T
		n = T
		o = T
		p = T
		q = T
		r = T
		s = T
		t = T
		u = T
		v = T
		w = T
		x = T
		y = T
		z = T
		A = T
		B = T
		C = T
		D = T
		goto a
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[30])))
	G = Fn1467(m, ic)
	a = m.M
	if G == 0 {
		V = 0
		g = e
		H = 68
		h = V
		I = V
		i = V
		F = d
		J = L
		j = V
		k = f
		l = E
		n = V
		o = V
		p = V
		q = V
		r = V
		s = V
		t = V
		u = V
		v = V
		w = V
		x = V
		y = V
		z = V
		A = V
		B = V
		C = V
		D = V
		goto a
	}
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[32])))
	K = Fn1467(m, ie)
	a = m.M
	if K == 0 {
		X = 0
		g = e
		H = 69
		h = X
		I = X
		i = X
		F = d
		J = L
		j = X
		k = f
		l = E
		n = X
		o = X
		p = X
		q = X
		r = X
		s = X
		t = X
		u = X
		v = X
		w = X
		x = X
		y = X
		z = X
		A = X
		B = X
		C = X
		D = G
		goto a
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[37])))
	N = Fn1467(m, ih)
	a = m.M
	if N == 0 {
		aa = 0
		g = e
		H = 70
		h = aa
		I = aa
		i = aa
		F = d
		J = L
		j = aa
		k = f
		l = E
		n = aa
		o = aa
		p = aa
		q = aa
		r = aa
		s = aa
		t = aa
		u = aa
		v = aa
		w = aa
		x = aa
		y = aa
		z = aa
		A = aa
		B = aa
		C = K
		D = G
		goto a
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[14])))
	P = Fn1467(m, ij)
	a = m.M
	if P == 0 {
		ac = 0
		g = e
		H = 71
		h = ac
		I = ac
		i = ac
		F = d
		J = L
		j = ac
		k = f
		l = E
		n = ac
		o = ac
		p = ac
		q = ac
		r = ac
		s = ac
		t = ac
		u = ac
		v = ac
		w = ac
		x = ac
		y = ac
		z = ac
		A = ac
		B = N
		C = K
		D = G
		goto a
	}
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[19])))
	R = Fn1467(m, il)
	a = m.M
	if R == 0 {
		ae = 0
		g = e
		H = 72
		h = ae
		I = ae
		i = ae
		F = d
		J = L
		j = ae
		k = f
		l = E
		n = ae
		o = ae
		p = ae
		q = ae
		r = ae
		s = ae
		t = ae
		u = ae
		v = ae
		w = ae
		x = ae
		y = ae
		z = ae
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[12])))
	U = Fn1467(m, in)
	a = m.M
	if U == 0 {
		ag = 0
		g = e
		H = 73
		h = ag
		I = ag
		i = ag
		F = d
		J = L
		j = ag
		k = f
		l = E
		n = ag
		o = ag
		p = ag
		q = ag
		r = ag
		s = ag
		t = ag
		u = ag
		v = ag
		w = ag
		x = ag
		y = ag
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[38])))
	W = Fn1467(m, ip)
	a = m.M
	if W == 0 {
		aj = 0
		g = e
		H = 74
		h = aj
		I = aj
		i = aj
		F = d
		J = L
		j = aj
		k = f
		l = E
		n = aj
		o = aj
		p = aj
		q = aj
		r = aj
		s = aj
		t = aj
		u = aj
		v = aj
		w = aj
		x = aj
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[39])))
	Y = Fn1467(m, ir)
	a = m.M
	if Y == 0 {
		al = 0
		g = e
		H = 75
		h = al
		I = al
		i = al
		F = d
		J = L
		j = al
		k = f
		l = E
		n = al
		o = al
		p = al
		q = al
		r = al
		s = al
		t = al
		u = al
		v = al
		w = al
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[20])))
	ab = Fn1467(m, it)
	a = m.M
	if ab == 0 {
		ao = 0
		g = e
		H = 76
		h = ao
		I = ao
		i = ao
		F = d
		J = L
		j = ao
		k = f
		l = E
		n = ao
		o = ao
		p = ao
		q = ao
		r = ao
		s = ao
		t = ao
		u = ao
		v = ao
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[21])))
	ad = Fn1467(m, iv)
	a = m.M
	if ad == 0 {
		as = 0
		g = e
		H = 77
		h = as
		I = as
		i = as
		F = d
		J = L
		j = as
		k = f
		l = E
		n = as
		o = as
		p = as
		q = as
		r = as
		s = as
		t = as
		u = as
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[13])))
	af = Fn1467(m, ix)
	a = m.M
	if af == 0 {
		aw = 0
		g = e
		H = 78
		h = aw
		I = aw
		i = aw
		F = d
		J = L
		j = aw
		k = f
		l = E
		n = aw
		o = aw
		p = aw
		q = aw
		r = aw
		s = aw
		t = aw
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[40])))
	ah = Fn1467(m, iz)
	a = m.M
	if ah == 0 {
		az = 0
		g = e
		H = 79
		h = az
		I = az
		i = az
		F = d
		J = L
		j = az
		k = f
		l = E
		n = az
		o = az
		p = az
		q = az
		r = az
		s = az
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[22])))
	ak = Fn1467(m, iB)
	a = m.M
	if ak == 0 {
		aB = 0
		g = e
		H = 80
		h = aB
		I = aB
		i = aB
		F = d
		J = L
		j = aB
		k = f
		l = E
		n = aB
		o = aB
		p = aB
		q = aB
		r = aB
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[41])))
	am = Fn1467(m, iD)
	a = m.M
	if am == 0 {
		aF = 0
		g = e
		H = 81
		h = aF
		I = aF
		i = aF
		F = d
		J = L
		j = aF
		k = f
		l = E
		n = aF
		o = aF
		p = aF
		q = aF
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[23])))
	ap = Fn1467(m, iF)
	a = m.M
	if ap == 0 {
		aS = 0
		g = e
		H = 82
		h = aS
		I = aS
		i = aS
		F = d
		J = L
		j = aS
		k = f
		l = E
		n = aS
		o = aS
		p = aS
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[42])))
	at = Fn1467(m, iH)
	a = m.M
	if at == 0 {
		bb = 0
		g = e
		H = 83
		h = bb
		I = bb
		i = bb
		F = d
		J = L
		j = bb
		k = f
		l = E
		n = bb
		o = bb
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[24])))
	ax = Fn1467(m, iJ)
	a = m.M
	if ax == 0 {
		bn = 0
		g = e
		H = 84
		h = bn
		I = bn
		i = bn
		F = d
		J = L
		j = bn
		k = f
		l = E
		n = bn
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[25])))
	aA = Fn1467(m, iL)
	a = m.M
	if aA == 0 {
		bH = 0
		g = e
		H = 85
		h = bH
		I = bH
		i = bH
		F = d
		J = L
		j = bH
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[26])))
	aC = Fn1467(m, iN)
	a = m.M
	if aC == 0 {
		ce = 0
		g = e
		H = 86
		h = aA
		I = ce
		i = ce
		F = d
		J = L
		j = ce
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[33])))
	aG = Fn1467(m, iP)
	a = m.M
	if aG == 0 {
		dN = 0
		g = e
		H = 87
		h = aA
		I = dN
		i = aC
		F = d
		J = L
		j = dN
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[15])))
	aT = Fn1467(m, iR)
	a = m.M
	if aT == 0 {
		g = e
		H = 88
		h = aA
		I = 0
		i = aC
		F = d
		J = L
		j = aG
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[43])))
	bc = Fn1467(m, iT)
	a = m.M
	if bc == 0 {
		g = e
		H = 89
		h = aA
		I = aT
		i = aC
		F = d
		J = L
		j = aG
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	aq = m.Env.PyTuple_FromArray(m, b+32, int32(26))
	a = m.M
	if aq == 0 {
		g = e
		H = 63
		h = aA
		I = aT
		i = aC
		F = d
		J = bc
		j = aG
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dO {
		goto al
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dP
	if dP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		goto ar
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto at
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto ax
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	ei = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		goto aC
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aC:
	eo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eo {
		goto aD
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	eq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eq {
		goto aE
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	if er != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aF
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ew {
		goto aH
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex
	if ex != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto aI
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto aJ
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	eC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eC {
		goto aK
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eD
	if eD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bo {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo + 1
	if bo == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	cf = 16
br:
	aU = *(*int32)(unsafe.Add(a, uint32(aq+cf)))
	eE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eE {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eE + 1
bs:
	eF = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	iV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[44])))
	iW = m.Env.PyDict_SetItem(m, iU, iV, aU)
	a = m.M
	if 0 <= iW {
		goto bt
	}
	aJ = aU
	aK = 63
	aL = aq
	goto f
bu:
	eR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aL:
	ai = m.G1
	j8 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j9
	i5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	ka = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = kd
	i6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i8
	ke = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ki
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i9
	bd = Fn1468(m, b+32, 27)
	a = m.M
	if bd != 0 {
		goto bv
	}
	c = 93
	O = 1
	goto b
bt:
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aM:
	eI = 91
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[10])))
	aH = Fn1467(m, iY)
	a = m.M
	if aH == 0 {
		aJ = 0
		aK = eI
		aL = aq
		goto f
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[44])))
	aI = Fn1467(m, i0)
	a = m.M
	if aI == 0 {
		aJ = aH
		aK = eI
		aL = aq
		goto f
	}
	i1 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[45])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(i2)+76))
	if eK == 0 {
		goto bw
	}
	i3 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, aI, eJ, aH)
	a = m.M
	eL = i3
bx:
	if 0 <= eL {
		goto by
	}
	bI = aH
	bJ = 91
	bK = aI
	bL = aq
	goto Z
bw:
	i4 = m.Env.PyObject_SetAttr(m, aI, eJ, aH)
	a = m.M
	eL = i4
	goto bx
by:
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	eO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	eQ = cf + 4
	if eQ != 120 {
		cf = eQ
		goto br
	}
	goto bu
bv:
	eT = 0
	eU = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	jb = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[46])))
	jc = m.Env.PyDict_SetItem(m, ja, jb, bd)
	a = m.M
	if !(eT <= jc) {
		aJ = eT
		aK = 93
		aL = bd
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto aP
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aP:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto i
	}
	eX = 0
	eY = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	je = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[47])))
	jf = m.Env.PyDict_SetItem(m, jd, je, be)
	a = m.M
	if !(eX <= jf) {
		aJ = eX
		aK = 1
		aL = be
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		aE = b
		goto e
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e0
	if e0 != 0 {
		aE = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aE = b
	goto e
h:
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = cq
	if aD == cq {
		goto bz
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = f4 + 1
bA:
	ay = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if ay == 0 {
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f5 + 1
aQ:
	f6 = m.G1
	cr = m.Env.PyCode_NewEmpty(m, f6+4042, f6+27172, c)
	a = m.M
	if cr != 0 {
		goto bB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aR:
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f9 {
		goto aS
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ga
	if ga != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	if ay == 0 {
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gb {
		goto d
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gc
	if gc == 0 {
		gL = ay
		goto a4
	}
	goto d
R:
	ju = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	f0 = 0
	f1 = ju
	goto a2
aY:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq != 0 {
		aE = b
		goto e
	}
	jr = m.G1
	js = m.G3
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	m.Env.PyErr_SetString(m, jt, jr+27172)
	a = m.M
	aE = b
	goto e
L:
	bP = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = aD
	if bP == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bk == 0 {
		goto N
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto N
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	if bj == 0 {
		goto O
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gk {
		goto O
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gl
	if gl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
O:
	jy = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[2])))
	if aY != 0 {
		goto bC
	}
	bQ = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if bQ == 0 {
		an = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z
	gm = m.G1
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[2]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(gm)+uint32(_consts[3]))) = 274877906945
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gn {
		an = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn + 1
	an = Z
	goto c
bz:
	gd = 0
	ge = m.G1
	gf = m.Env.PyCode_NewEmpty(m, ge+4042, ge+27172, c)
	a = m.M
	if gf == gd {
		goto d
	}
	bj = gd
	bk = cq
	Z = gf
	goto L
bB:
	jw = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if jw == ay {
		bj = ay
		bk = aX
		Z = cr
		goto L
	}
	jx = m.Env.PyException_SetTraceback(m, aD, ay)
	a = m.M
	bj = ay
	bk = aX
	Z = cr
	goto L
bC:
	jz = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[3])))
	if aM < 1 {
		goto aT
	}
	gp = aM + -1
	jA = *(*int32)(unsafe.Add(a, uint32(aY+gp<<3)+4))
	if jA < c {
		aZ = aM
		goto P
	}
	if aM == 1 {
		goto aT
	}
	bR = 0
	cs = gp
bD:
	bv = int32(uint32(cs-bR)>>1) + bR
	ct = *(*int32)(unsafe.Add(a, uint32(aY+bv<<3)+4))
	if c < ct {
		cu = bR
		cv = bv
		goto bE
	}
	if c <= ct {
		bw = bv
		goto bF
	}
	cu = bv + 1
	cv = cs
bE:
	if cu < cv {
		bR = cu
		cs = cv
		goto bD
	}
	gq = bv
	gr = ct
bG:
	bw = gq + base.B2i32(gr < c)
bF:
	if aM <= bw {
		aZ = bw
		goto P
	}
	cw = aY + bw<<3
	jC = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if jC != c {
		aZ = bw
		goto P
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = Z
	gs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gs + 1
bH:
	gt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gt {
		an = Z
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gu
	if gu != 0 {
		an = Z
		goto c
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	an = Z
	goto c
P:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[48])))
	if aM != jE {
		aN = aM
		bS = aY
		goto bI
	}
	gv = aM + 64
	cy = m.Env.PyMem_Realloc(m, aY, gv<<3)
	a = m.M
	if cy == 0 {
		an = Z
		goto c
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[48]))) = gv
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[2]))) = cy
	jF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	aN = jF
	bS = cy
bI:
	if aN <= aZ {
		gD = aN
		goto bJ
	}
	cA = (aN - aZ) & 3
	if cA == 0 {
		cB = aN
		goto bK
	}
	bT = aN<<3 + bS + -8
	gw = cA
bL:
	kj = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(bT+8))) = kj
	gx = gw + -1
	if gx != 0 {
		bT = bT + -8
		gw = gx
		goto bL
	}
	cB = aN - cA
bK:
	if 4294967292 < uint32(aZ-aN) {
		goto bM
	}
	a0 = cB<<3 + bS + -32
	gy = cB
bN:
	gz = a0 + 24
	kk = *(*int64)(unsafe.Add(a, uint32(gz)))
	*(*int64)(unsafe.Add(a, uint32(a0+32))) = kk
	gA = a0 + 16
	kl = *(*int64)(unsafe.Add(a, uint32(gA)))
	gB = a0 + 8
	km = *(*int64)(unsafe.Add(a, uint32(gB)))
	*(*int64)(unsafe.Add(a, uint32(gA))) = km
	*(*int64)(unsafe.Add(a, uint32(gz))) = kl
	kn = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(gB))) = kn
	gC = gy + -4
	if aZ < gC {
		a0 = a0 + -32
		gy = gC
		goto bN
	}
bM:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[3])))
	gD = jH
bJ:
	jI = m.G1
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[3]))) = gD + 1
	gE = bS + aZ<<3
	*(*int32)(unsafe.Add(a, uint32(gE))) = Z
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = c
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		an = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gF + 1
	an = Z
	goto c
aT:
	jB = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	gq = 0
	gr = jB
	goto bG
a5:
	gO = 0
	goto a6
}
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hX, b, aP, hY, bD, bE, cD, bF, cE, bG, cF, bH, cG, bI, cH, bJ int32
	var cI, hZ, h0, cJ, h1, aQ, cK, bK, cL, h2, aR, cM, bL, cN, h3, cO int32
	var h4, cP, bM, cQ, h5, cR, h6, cS, bN, cT, h7, cU, h8, cV, bO, h9 int32
	var aS, ia, ib, ic, aT, cW, cX, l, aU, cY, cZ, aV, c0, c1, c2, aW int32
	var c3, c4, c5, c6, aX, c7, c8, c9, da, db, aY, dc, bP, bQ, bR, bS int32
	var bT, bU, dd, id, aZ, de, bV, ie, a0, df, bW, ig, dg, ih, dh, bX int32
	var ii, di, ij, dj, bY, ik, dk, il, dl, d, q, s, T, U, a1, dm int32
	var dn, im, do, V, in, dp, dq, dr, io, ip, iq, a2, ds, dt, a3, du int32
	var dv, a4, dw, dx, a5, dy, dz, a6, dA, dB, dC, dD, ir, is, it, iu int32
	var iv, dE, bZ, dF, iw, ix, a7, iy, iz, ad, b0, dG, dH, iA, iB, ae int32
	var W, dI, iC, iD, X, dJ, dK, iE, b1, iF, af, dL, dM, iG, iH, iI int32
	var iJ, iK, dN, t, iL, iM, b2, b3, dO, dP, dQ, dR, ag, dS, Y, dT int32
	var dU, dV, dW, dX, dY, iN, dZ, d0, e, b4, F, iO, b5, K, iP, d1 int32
	var b6, d2, b7, d3, iQ, n, a8, o, d4, d5, a9, b8, iR, iS, iT, d6 int32
	var d7, iU, iV, G, iW, d8, ba, d9, ea, eb, ec, ah, ed, ee, ai, iX int32
	var L, H, iY, ef, iZ, i0, i1, i2, i3, b9, eg, ca, eh, i4, ei, cb int32
	var ej, i5, i6, cc, i7, bb, ek, bc, el, em, en, bd, eo, ep, eq, er int32
	var es, et, eu, be, ev, ew, ex, ey, aj, ak, bf, ez, eA, i8, eB, eC int32
	var i9, eD, ja, jb, al, am, jc, eE, jd, eF, eG, je, jf, jg, an, jh int32
	var eH, ao, ji, eI, jj, eJ, jk, eK, eL, eM, jl, eN, eO, jm, jn, jo int32
	var ap, jp, eP, aq, jq, eQ, jr, eR, js, eS, eT, eU, eV, jt, eW, eX int32
	var eY, bg, eZ, ju, e0, e1, ar, jv, jw, e2, e3, e4, e5, u, e6, as int32
	var bh, bi, bj, bk, jx, k, jy, e7, bl, e8, e9, fa, fb, fc, fd, jz int32
	var jA, fe, jB, jC, jD, at, ff, fg, fh, fi, fj, fk, jE, fl, fm, jF int32
	var jG, jH, v, fn, fo, cd, jI, jJ, jK, c, fp, fq, fr, fs, jL, ft int32
	var jM, jN, jO, jP, au, ce, fu, fv, jQ, fw, jR, jS, jT, jU, jV, fx int32
	var jW, fy, jX, av, fz, jY, fA, jZ, fB, j0, cf, j1, aw, fC, fD, j2 int32
	var j3, j4, j5, j6, fE, j7, fF, fG, j8, fH, fI, w, j9, ka, cg, ch int32
	var fJ, fK, fL, fM, fN, ax, Z, fO, fP, fQ, fR, fS, fT, kb, ci, fU int32
	var kc, fV, kd, ke, kf, kg, ay, cj, fW, fX, kh, fY, ki, kj, kk, kl int32
	var km, fZ, kn, f0, ko, az, kp, f1, kq, f2, kr, ks, kt, aA, ck, f3 int32
	var f4, ku, f5, kv, kw, kx, ky, kz, f6, kA, f7, kB, aB, f8, kC, f9 int32
	var ga, kD, gb, kE, kF, kG, aC, cl, gc, gd, kH, ge, kI, kJ, kK, kL int32
	var kM, gf, kN, gg, kO, aD, gh, kP, gi, kQ, kR, kS, gj, gk, kT, kU int32
	var kV, bm, gl, gm, gn, gp, kW, kX, gq, gr, kY, cm, kZ, aE, gs, gt int32
	var k0, k1, k2, k3, k4, gu, k5, k6, gv, gw, gx, cn, k7, gy, gz, gA int32
	var co, cp, gB, k8, r, aF, k9, la, cq, cr, gC, gD, gE, gF, gG, aG int32
	var cs, gH, gI, gJ, gK, gL, gM, lb, lc, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, lm, bn, ln, lo, gN, gO, lp, gP, gQ, I, lq, lr, aH, bo int32
	var gR, gS, ls, lt, aI, gT, gU, lu, gV, aJ, lv, gW, gX, lw, gY, gZ int32
	var g0, g1, x, lx, ly, ct, cu, g2, g3, g4, g5, g6, aK, aa, g7, g8 int32
	var g9, ha, hb, hc, lz, J, hd, lA, cv, lB, aL, he, hf, lC, lD, lE int32
	var lF, lG, hg, y, lH, lI, cw, cx, hh, hi, hj, hk, ab, aM, hl, hm int32
	var bp, hn, ho, hp, hq, lJ, hr, hs, N, ht, cy, cz, cA, bq, br, bs int32
	var lK, hu, hv, hw, lL, hx, z, A, B, C, D, cB, f, g, h, i int32
	var j, lM, hy, hz, hA, E, O, P, Q, R, hB, hC, hD, hE, bt, bu int32
	var bv, bw, hF, hG, p, ac, S, hH, hI, bx, hJ, hK, by, hL, hM, bz int32
	var hN, hO, bA, hP, hQ, bB, hR, hS, bC, hT, hU, aN, aO int32
	var cC, lN, lO, lP, hV, hW int64
	var lQ float64
	_, _, _, _, _ = ic, in, iq, jv, jG
	hX = m.G0
	b = hX - 128
	m.G0 = b
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	aP = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hY
	lN = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lP
	if l3 == 0 {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto r
	}
	if bD == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 49933
	in = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ba
	}
	dp = V + 6745
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	if l2 < 1 {
		goto bc
	}
	dq = 6
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	if l2 < 1 {
		goto be
	}
	dr = V + 27635
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dr
	io = m.G15
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, V+124861, b)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a2 == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a5 == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	dC = m.G1
	Fn3790(m, dC+49921, 201, dC+1905)
	a = m.M
	aN = b
	aO = 0
g:
	m.G0 = aN + 128
	return aO
h:
	hH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hH {
		goto ai
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hI
	if hI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if bx == 0 {
		goto x
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hJ {
		goto x
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hK
	if hK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if by == 0 {
		goto y
	}
	hL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hL {
		goto y
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hM
	if hM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
y:
	bz = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if bz == 0 {
		goto z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hN {
		goto z
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hO
	if hO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if bA == 0 {
		goto A
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hP {
		goto A
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hQ
	if hQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if bB == 0 {
		goto B
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hR {
		goto B
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hS
	if hS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
B:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bC == 0 {
		aN = p
		aO = S
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hT {
		aN = p
		aO = S
		goto g
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hU
	if hU != 0 {
		aN = p
		aO = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aN = p
	aO = S
	goto g
aj:
	hF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hF {
		p = bu
		ac = bv
		S = bw
		goto h
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hG
	if hG != 0 {
		p = bu
		ac = bv
		S = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	p = bu
	ac = bv
	S = bw
	goto h
bg:
	iC = m.G18
	iD = m.G17
	if ae != 0 {
		goto bh
	}
	X = iC
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ + 1
bj:
	if ae != 0 {
		e = q
		goto ak
	}
	dK = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[53])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[54])))
	iF = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b1, iF)
	a = m.M
	if af == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dL {
		t = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dL + 1
	t = af
al:
	iL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iM = m.G12
	if iL == iM {
		goto bl
	}
	ag = t
	dS = b + 100
	Y = 0
	dT = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	dU = Fn3820(m, ag, dS, dT)
	a = m.M
	if Y == 0 {
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dV {
		goto C
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dW
	if dW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	dX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dY
	if dY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	iN = m.G1
	if dU != 0 {
		goto bn
	}
	cB = iN + 1905
an:
	f = 0
	g = d
	h = q
	i = cB
	j = 224
a:
	lM = m.G1
	Fn3790(m, lM+49921, j, i)
	a = m.M
	hy = f
	hz = g
	hA = h
bo:
	E = hy
	O = hz
	P = b
	Q = hA
	R = 0
d:
	hB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hB {
		goto ao
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hC
	if hC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	if E == 0 {
		goto D
	}
	hD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hD {
		goto D
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hE
	if hE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if O == 0 {
		p = P
		ac = Q
		S = R
		goto h
	}
	bt = O
	bu = P
	bv = Q
	bw = R
	goto aj
c:
	dI = m.G1
	Fn3790(m, dI+49921, W, dI+1905)
	a = m.M
	bt = d
	bu = b
	bv = q
	bw = 0
	goto aj
ap:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[55])))
	ae = m.Env.PySequence_Contains(m, d, iB)
	a = m.M
	if 0 <= ae {
		goto bg
	}
	W = 220
	goto c
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ir = m.G26
	if dD != ir {
		goto bq
	}
	is = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if is&-6 != 10 {
		goto br
	}
	it = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = base.B2i32(it != 1)
aq:
	if bZ == 0 {
		goto ap
	}
br:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ix
	a7 = 219
	iy = m.G9
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	ad = Fn3820(m, iz, b+100, -2147483647)
	a = m.M
	if ad == dF {
		W = a7
		goto c
	}
	b0 = 0
	Fn3828(m, ad, b0, b0, b0)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		W = a7
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dH
	if dH != 0 {
		W = a7
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	W = a7
	goto c
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dn + 1
bt:
	im = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[57])))
	if s != do {
		goto bp
	}
	goto ap
ab:
	l = 0
	switch l2 + -1 {
	case 0:
		bP = l
		bQ = l
		bR = l
		bS = l
		bT = l
		goto ar
	case 1:
		c8 = l
		c9 = l
		da = l
		db = l
		goto as
	case 2:
		c4 = l
		c5 = l
		c6 = l
		goto at
	case 3:
		c1 = l
		c2 = l
		goto au
	case 4:
		cZ = l
		goto av
	case 5:
		goto bu
	default:
		goto a9
	}
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cW {
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cX
	if cX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
ac:
	hZ = m.G1
	h0 = Fn3872(m, l3, l1+l2<<2, b+96, b+64, l2, bD, hZ+49933)
	a = m.M
	if h0 < 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cJ != 0 {
		bK = cJ
		goto bv
	}
	h1 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[58])))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	bK = aQ
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cL != 0 {
		bL = cL
		goto bx
	}
	h2 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[57])))
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bL = aR
bx:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cN != 0 {
		bM = cN
		goto bz
	}
	h3 = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < cO {
		goto bA
	}
	h4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h4))) = cO + 1
bA:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	bM = cP
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cQ != 0 {
		bN = cQ
		goto bB
	}
	h5 = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cR {
		goto bC
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = cR + 1
bC:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	bN = cS
bB:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cT != 0 {
		bO = cT
		goto bD
	}
	h7 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < cU {
		goto bE
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = cU + 1
bE:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	bO = cV
bD:
	if l2 != 0 {
		d = bK
		q = bM
		s = bL
		T = bN
		U = bO
		goto i
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h9 != 0 {
		d = bK
		q = bM
		s = bL
		T = bN
		U = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 49933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 125320
	ia = m.G15
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aS+124861, b+32)
	a = m.M
	goto r
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	goto ac
ae:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cH {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cH + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	goto ad
af:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	goto ae
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto af
ah:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cE + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	goto ag
a8:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cD + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	goto ah
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dd + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	if bP != 0 {
		bV = bP
		goto bM
	}
	id = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[58])))
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = de + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	bV = aZ
bM:
	if bR != 0 {
		bW = bR
		goto bO
	}
	ie = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[57])))
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bW = a0
bO:
	if bQ != 0 {
		bX = bQ
		goto bQ
	}
	ig = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < dg {
		goto bR
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = dg + 1
bR:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	bX = dh
bQ:
	if bS != 0 {
		bY = bS
		goto bS
	}
	ii = m.G5
	di = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < di {
		goto bT
	}
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = di + 1
bT:
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dj
	bY = dj
bS:
	if bT != 0 {
		d = bV
		q = bX
		s = bW
		T = bY
		U = bT
		goto i
	}
	ik = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < dk {
		goto bU
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = dk + 1
bU:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	d = bV
	q = bX
	s = bW
	T = bY
	U = dl
	goto i
as:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dc {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dc + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	bP = aY
	bQ = db
	bR = c8
	bS = da
	bT = c9
	goto ar
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c7 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	c8 = aX
	c9 = c4
	da = c5
	db = c6
	goto as
au:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c3 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	c4 = c1
	c5 = c2
	c6 = aW
	goto at
av:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c0 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	c1 = cZ
	c2 = aV
	goto au
bu:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cY + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	cZ = aU
	goto av
ba:
	dp = V + 7219
	goto bb
bc:
	dq = 1
	goto bd
be:
	dr = V + 125320
	goto bf
bq:
	iu = m.G10
	if dD == iu {
		lQ = *(*float64)(unsafe.Add(a, uint32(s)+8))
		bZ = base.F64_ne(lQ, float64(-1))
		goto aq
	}
	iv = m.Env.PyObject_RichCompare(m, s, do, int32(3))
	a = m.M
	dE = Fn3874(m, iv)
	a = m.M
	if 0 <= dE {
		bZ = dE
		goto aq
	}
	W = 218
	goto c
bh:
	X = iD
	goto bi
ak:
	b4 = b + 100
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b5 = iO
b0:
	K = *(*int32)(unsafe.Add(a, uint32(b5)))
	if K == 0 {
		goto b1
	}
	iP = m.G5
	if K != iP {
		goto b2
	}
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if d1 != 0 {
		b5 = d1
		goto b0
	}
	b6 = 0
	n = b6
	a8 = b6
	o = b6
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d4 = b + 96 | 4
	d5 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[59])))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[60])))
	if b8 != iR {
		goto b4
	}
	d6 = 24
b5:
	d7 = *(*int32)(unsafe.Add(a, uint32(a9+d6)))
	if d7 == 0 {
		goto aw
	}
	iU = m.T0[d7].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, d4, -2147483642, 0)
	a = m.M
	G = iU
b6:
	iW = m.G1
	if G == 0 {
		goto b7
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = a8
	if ba == 0 {
		goto E
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	ah = 0
	if n == ah {
		E = ah
		O = d
		P = b
		Q = e
		R = G
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		E = ah
		O = d
		P = b
		Q = e
		R = G
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		E = ah
		O = d
		P = b
		Q = e
		R = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = ah
	O = d
	P = b
	Q = e
	R = G
	goto d
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto ax
	}
	iG = m.G1
	iH = m.G22
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, dM, iI)
	a = m.M
	if iJ != 0 {
		goto b8
	}
	cB = iG + 1905
	goto an
ax:
	iK = m.G1
	dN = Fn3802(m, b1)
	a = m.M
	if dN != 0 {
		t = dN
		goto al
	}
	cB = iK + 1905
	goto an
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bl:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dO + 1
b9:
	dP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dP + 1
ca:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto ay
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	ag = b2
	dS = b + 96
	Y = b3
	dT = 2
	goto bm
bn:
	dZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	e = dU
	goto ak
b2:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d2 + 1
cb:
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = d3 + 1
cc:
	iQ = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	n = iQ
	a8 = K
	o = b7
	goto b3
aw:
	iV = m.Env.PyObject_VectorcallDict(m, a9, d4, int32(-2147483642), int32(0))
	a = m.M
	G = iV
	goto b6
b4:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+85)))
	if iS&8 == 0 {
		goto aw
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	d6 = iT
	goto b5
b7:
	ai = *(*int32)(unsafe.Add(a, uint32(F)+88))
	iX = m.G15
	if ai == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	H = *(*int32)(unsafe.Add(a, uint32(iX)))
	if L != H {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	bc = ai
ce:
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	en = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = a8
	if bd == 0 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
H:
	if o == 0 {
		goto I
	}
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto I
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = er
	if er != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if ae != 0 {
		goto cf
	}
cg:
	eY = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[61])))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[62])))
	if eZ < 1 {
		goto aA
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if ju != 16 {
		goto aA
	}
	e0 = m.G1
	e1 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62]))) = e1
	ar = *(*int32)(unsafe.Add(a, uint32(e0+981220+e1<<2)+788))
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hV
	*(*int64)(unsafe.Add(a, uint32(ar))) = hV
	jv = m.Env.PyObject_Init(m, ar, bg)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	u = ar
ch:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e6 + 1
ci:
	as = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	bi = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	bk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	jx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[67])))
	k = m.Env.X_PyObject_GC_New(m, jx)
	a = m.M
	if k == 0 {
		at = u
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	jy = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jy + 2018
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e7 + 1
cj:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bl
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(bl)
	hW = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = hW
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = hW
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bl
	if bi == bl {
		goto aB
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = e8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bi
	if bj == 0 {
		goto aC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e9 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bj
	if bh == 0 {
		goto aD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fa {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fa + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = bh
	if bk == 0 {
		goto aE
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bk
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto aF
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	jA = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(jA)
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fe
	if jz == fe {
		goto ck
	}
	jB = m.G1
	jC = m.G9
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.Env.PyErr_SetString(m, jD, jB+54900)
	a = m.M
cl:
	bq = k
	br = d
	bs = 236
cm:
	lK = m.G1
	hu = 0
	hv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hv <= 1073741823 {
		goto cn
	}
	f = hu
	g = br
	h = e
	i = lK + 1905
	j = bs
	goto a
b:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = 0
	g = A
	h = B
	i = C
	j = D
	goto a
cf:
	i8 = m.G5
	if e == i8 {
		goto co
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	eC = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	eD = 231
	ja = m.G9
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	al = Fn3820(m, jb, b+100, -2147483647)
	a = m.M
	if al != 0 {
		goto cp
	}
	f = eB
	g = d
	h = e
	i = eC + 1905
	j = eD
	goto a
j:
	eu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	be = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = a8
	if be == 0 {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if G != 0 {
		goto cq
	}
	aj = 226
cr:
	if G != 0 {
		goto cs
	}
	ak = iW + 1905
ct:
	bf = 0
	if n == bf {
		f = bf
		g = d
		h = e
		i = ak
		j = aj
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ez {
		f = bf
		g = d
		h = e
		i = ak
		j = aj
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eA
	if eA == 0 {
		z = n
		A = d
		B = e
		C = ak
		D = aj
		goto b
	}
	f = bf
	g = d
	h = e
	i = ak
	j = aj
	goto a
cd:
	iY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if ef&67108864 == 0 {
		goto cu
	}
	iZ = Fn3796(m, L, H)
	a = m.M
	cc = iZ
aG:
	if cc == 0 {
		goto j
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	bb = i7
aH:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ek
	if bb == ek {
		goto G
	}
	bc = bb
	goto ce
cu:
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < i1 {
		goto k
	}
	if -1 < ef {
		goto k
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if i2&1073741824 == 0 {
		goto k
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if i3&64 == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if b9 == 0 {
		goto cv
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if eg < 1 {
		goto j
	}
	ca = b9 + 16
	eh = eg
cw:
	i4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if i4 == H {
		bb = ai
		goto aH
	}
	ei = eh + -1
	if ei == 0 {
		goto j
	}
	ca = ca + 4
	eh = ei
	goto cw
k:
	i6 = m.Env.PyErr_GivenExceptionMatches(m, L, H)
	a = m.M
	cc = i6
	goto aG
cv:
	cb = L
cx:
	if cb == 0 {
		goto cy
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if ej != H {
		cb = ej
		goto cx
	}
	bb = ai
	goto aH
cy:
	i5 = m.G24
	cc = base.B2i32(H == i5)
	goto aG
cq:
	aj = 0
	goto cr
cs:
	ak = 0
	goto ct
cz:
	eV = eE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eV
	jt = m.G1
	eW = jt + 1905
	eX = 231
	if eV != 0 {
		f = am
		g = d
		h = e
		i = eW
		j = eX
		goto a
	}
	z = al
	A = d
	B = e
	C = eW
	D = eX
	goto b
co:
	jd = m.G5
	if T == jd {
		goto cA
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eF
	eG = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = je
	jf = m.G9
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	an = Fn3820(m, jg, b+100, -2147483647)
	a = m.M
	jh = m.G5
	eH = 233
	if an != 0 {
		goto cB
	}
	f = eF
	g = d
	h = jh
	i = eG + 1905
	j = eH
	goto a
cp:
	am = 0
	Fn3828(m, al, am, am, am)
	a = m.M
	jc = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(al)))
	if eE <= 1073741823 {
		goto cz
	}
	f = am
	g = d
	h = e
	i = jc + 1905
	j = eD
	goto a
cA:
	jl = m.G5
	if U == jl {
		goto cg
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eN
	eO = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm
	jn = m.G9
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	ap = Fn3820(m, jo, b+100, -2147483647)
	a = m.M
	jp = m.G5
	eP = 235
	if ap != 0 {
		goto cC
	}
	f = eN
	g = d
	h = jp
	i = eO + 1905
	j = eP
	goto a
cB:
	ao = 0
	Fn3828(m, an, ao, ao, ao)
	a = m.M
	ji = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(an)))
	jj = m.G5
	if !(eI <= 1073741823) {
		f = ao
		g = d
		h = jj
		i = ji + 1905
		j = eH
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eJ
	jk = m.G1
	eK = jk + 1905
	eL = m.G5
	eM = 233
	if eJ == 0 {
		z = an
		A = d
		B = eL
		C = eK
		D = eM
		goto b
	}
	f = ao
	g = d
	h = eL
	i = eK
	j = eM
	goto a
cC:
	aq = 0
	Fn3828(m, ap, aq, aq, aq)
	a = m.M
	jq = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	jr = m.G5
	if !(eQ <= 1073741823) {
		f = aq
		g = d
		h = jr
		i = jq + 1905
		j = eP
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eR
	js = m.G1
	eS = js + 1905
	eT = m.G5
	eU = 235
	if eR == 0 {
		z = ap
		A = d
		B = eT
		C = eS
		D = eU
		goto b
	}
	f = aq
	g = d
	h = eT
	i = eS
	j = eU
	goto a
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	cd = 0
	jI = m.Env.PyList_Sort(m, v)
	a = m.M
	if jI < cd {
		goto aJ
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[71])))
	c = m.Env.PyUnicode_Join(m, jK, v)
	a = m.M
	if c == 0 {
		goto aJ
	}
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto aK
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto aL
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	jL = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[58])))
	if c == ft {
		goto N
	}
	jM = m.G5
	if c == jM {
		goto O
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = m.G27
	if jN != jO {
		goto cE
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jP != 1 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = au & 32
	fu = int32(uint32(au)>>2) & 7
	if fu == 1 {
		goto cF
	}
	if fu != 2 {
		goto cG
	}
	if ce == 0 {
		goto cH
	}
	if au&64 != 0 {
		goto cI
	}
	fv = 28
cJ:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+fv))))
	av = jQ
l:
	if av == 114 {
		goto N
	}
O:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
cK:
	kc = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[72])))
	if c == fV {
		goto e
	}
	kd = m.G5
	if c == kd {
		goto cL
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kf = m.G27
	if ke != kf {
		goto cM
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kg != 1 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = ay & 32
	fW = int32(uint32(ay)>>2) & 7
	if fW == 1 {
		goto cN
	}
	if fW != 2 {
		goto cO
	}
	if cj == 0 {
		goto cP
	}
	if ay&64 != 0 {
		goto cQ
	}
	fX = 28
cR:
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(c+fX))))
	az = kh
m:
	if az != 97 {
		goto P
	}
e:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto Q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	gr = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[53])))
	cm = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[73])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kY, cm, kZ)
	a = m.M
	if aE == 0 {
		goto cS
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gs {
		x = aE
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gs + 1
	x = aE
aM:
	lx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ly = m.G12
	if lx == ly {
		goto cT
	}
	g6 = -2147483646
	aK = x
	aa = 0
	g7 = b4
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	g8 = Fn3820(m, aK, g7, g6)
	a = m.M
	if aa == 0 {
		goto R
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g9 {
		goto R
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ha
	if ha != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	hb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hb {
		goto aN
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hc
	if hc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	lz = m.G1
	if g8 != 0 {
		J = g8
		goto S
	}
	cz = lz + 1905
aO:
	f = 0
	g = c
	h = e
	i = cz
	j = 240
	goto a
ck:
	jF = m.G5
	jG = Fn3811(m, k, jF, b+96)
	a = m.M
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(jH)
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v != 0 {
		goto cD
	}
	goto cl
K:
	ff = 236
	fg = m.G1
	fh = fg + 1905
	Fn3790(m, fg+34202, ff, fh)
	a = m.M
	fi = 0
	fj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fj {
		f = fi
		g = d
		h = e
		i = fh
		j = ff
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fk
	jE = m.G1
	fl = jE + 1905
	fm = 236
	if fk == 0 {
		z = at
		A = d
		B = e
		C = fl
		D = fm
		goto b
	}
	f = fi
	g = d
	h = e
	i = fl
	j = fm
	goto a
aA:
	jw = *(*int32)(unsafe.Add(a, uint32(bg)+152))
	e2 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, bg, 0)
	a = m.M
	if e2 != 0 {
		u = e2
		goto ch
	}
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		at = e3
		goto K
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	at = e5
	goto K
T:
	bq = c
	br = c
	bs = cA
	goto cm
U:
	cA = 239
	goto T
S:
	if ae == 0 {
		goto cV
	}
	N = J
V:
	ht = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ht {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ht + 1
cW:
	E = N
	O = c
	P = b
	Q = e
	R = N
	goto d
W:
	f = 0
	g = c
	h = e
	i = ci
	j = 238
	goto a
X:
	j9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ka = m.G12
	if j9 == ka {
		goto cX
	}
	fN = -2147483647
	ax = w
	Z = 0
	fO = b4
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	fP = Fn3820(m, ax, fO, fN)
	a = m.M
	if Z == 0 {
		goto Y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fQ {
		goto Y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fR
	if fR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fS {
		goto aP
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fT
	if fT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aP:
	kb = m.G1
	if fP != 0 {
		J = fP
		goto S
	}
	ci = kb + 1905
	goto W
aJ:
	j7 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if fF <= 1073741823 {
		goto cZ
	}
	f = cd
	g = d
	h = e
	i = j7 + 1905
	j = 236
	goto a
N:
	fB = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[53])))
	cf = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[74])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cf, j1)
	a = m.M
	if aw == 0 {
		goto c0
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		w = aw
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fC + 1
	w = aw
	goto X
cE:
	fz = 0
	jY = m.Env.PyObject_RichCompare(m, c, ft, int32(2))
	a = m.M
	fA = Fn3874(m, jY)
	a = m.M
	jZ = m.G1
	if fz <= fA {
		goto c1
	}
	f = fz
	g = c
	h = e
	i = jZ + 1905
	j = 237
	goto a
cG:
	if ce == 0 {
		goto c2
	}
	if au&64 != 0 {
		goto c3
	}
	fx = 28
c4:
	fy = c + fx
c5:
	jX = *(*int32)(unsafe.Add(a, uint32(fy)))
	av = jX
	goto l
cH:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	av = jV
	goto l
cF:
	if ce == 0 {
		goto c6
	}
	if au&64 != 0 {
		goto c7
	}
	fw = 28
c8:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c+fw))))
	av = jR
	goto l
cI:
	fv = 20
	goto cJ
c6:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	av = jT
	goto l
c7:
	fw = 20
	goto c8
c2:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fy = jW
	goto c5
c3:
	fx = 20
	goto c4
c1:
	if fA == 0 {
		goto O
	}
	goto N
c0:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto aQ
	}
	j2 = m.G1
	j3 = m.G22
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, fD, j4)
	a = m.M
	if j5 != 0 {
		goto c9
	}
	ci = j2 + 1905
	goto W
aQ:
	j6 = m.G1
	fE = Fn3802(m, cf)
	a = m.M
	if fE != 0 {
		w = fE
		goto X
	}
	ci = j6 + 1905
	goto W
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cZ:
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	j8 = m.G1
	fH = j8 + 1905
	fI = 236
	if fG == 0 {
		z = v
		A = d
		B = e
		C = fH
		D = fI
		goto b
	}
	f = cd
	g = d
	h = e
	i = fH
	j = fI
	goto a
cX:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fJ + 1
da:
	fK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fK + 1
db:
	fL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fL {
		goto aR
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM
	if fM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	fN = 2
	ax = cg
	Z = ch
	fO = b + 96
	goto cY
dc:
	if gq != 0 {
		goto dd
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[75])))
	gv = Fn3905(m, c, k6)
	a = m.M
	if gv < 0 {
		cA = gp
		goto T
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto aS
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	if gx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if gv != 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k7 = m.G27
	if cn != k7 {
		goto de
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		I = c
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
	I = c
aT:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[76])))
	aH = m.Env.PyUnicode_Concat(m, lr, I)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		goto df
	}
	if 1073741823 < bo {
		goto aU
	}
	gR = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gR
	if gR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	ls = m.G9
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	aI = Fn3820(m, lt, b+100, -2147483647)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gT {
		goto aV
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gU
	if gU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aV:
	lu = m.G1
	gV = 244
	if aI != 0 {
		goto dg
	}
	f = gS
	g = c
	h = e
	i = lu + 1905
	j = gV
	goto a
o:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto aW
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	if bm != 0 {
		goto Q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gn {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gn + 1
dh:
	gp = 241
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[77])))
	gq = Fn3905(m, c, kX)
	a = m.M
	if 0 <= gq {
		goto dc
	}
	cA = gp
	goto T
di:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[78])))
	kV = m.G5
	bm = base.B2i32(kU == kV)
	goto o
cL:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[79])))
	kS = m.G5
	if kR != kS {
		goto di
	}
	goto e
P:
	kq = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[79])))
	if c == f2 {
		goto e
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ks = m.G27
	if kr != ks {
		goto dj
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kt != 1 {
		goto dk
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = aA & 32
	f3 = int32(uint32(aA)>>2) & 7
	if f3 == 1 {
		goto dl
	}
	if f3 != 2 {
		goto dm
	}
	if ck == 0 {
		goto dn
	}
	if aA&64 != 0 {
		goto do
	}
	f4 = 28
dp:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(c+f4))))
	aB = ku
p:
	if aB == 119 {
		f8 = 1
		goto dq
	}
dk:
	f8 = 0
dq:
	ga = f8
dr:
	if ga != 0 {
		goto e
	}
	kD = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[78])))
	if c != gb {
		goto ds
	}
	bm = 1
	goto o
cM:
	kp = m.Env.PyObject_RichCompare(m, c, fV, int32(2))
	a = m.M
	f1 = Fn3874(m, kp)
	a = m.M
	if f1 < 0 {
		goto U
	}
	if f1 != 0 {
		goto e
	}
	goto P
cO:
	if cj == 0 {
		goto dt
	}
	if ay&64 != 0 {
		goto du
	}
	fZ = 28
dv:
	f0 = c + fZ
dw:
	ko = *(*int32)(unsafe.Add(a, uint32(f0)))
	az = ko
	goto m
cP:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl))))
	az = km
	goto m
cN:
	if cj == 0 {
		goto dx
	}
	if ay&64 != 0 {
		goto dy
	}
	fY = 28
dz:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c+fY))))
	az = ki
	goto m
cQ:
	fX = 20
	goto cR
dx:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	az = kk
	goto m
dy:
	fY = 20
	goto dz
dt:
	kn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f0 = kn
	goto dw
du:
	fZ = 20
	goto dv
dj:
	kC = m.Env.PyObject_RichCompare(m, c, f2, int32(2))
	a = m.M
	f9 = Fn3874(m, kC)
	a = m.M
	if f9 < 0 {
		goto U
	}
	ga = f9
	goto dr
dm:
	if ck == 0 {
		goto dA
	}
	if aA&64 != 0 {
		goto dB
	}
	f6 = 28
dC:
	f7 = c + f6
dD:
	kB = *(*int32)(unsafe.Add(a, uint32(f7)))
	aB = kB
	goto p
dn:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(ky))))
	aB = kz
	goto p
dl:
	if ck == 0 {
		goto dE
	}
	if aA&64 != 0 {
		goto dF
	}
	f5 = 28
dG:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c+f5))))
	aB = kv
	goto p
do:
	f4 = 20
	goto dp
dE:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	aB = kx
	goto p
dF:
	f5 = 20
	goto dG
dA:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f7 = kA
	goto dD
dB:
	f6 = 20
	goto dC
ds:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kF = m.G27
	if kE != kF {
		goto dH
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kG != 1 {
		goto dI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cl = aC & 32
	gc = int32(uint32(aC)>>2) & 7
	if gc == 1 {
		goto dJ
	}
	if gc != 2 {
		goto dK
	}
	if cl == 0 {
		goto dL
	}
	if aC&64 != 0 {
		goto dM
	}
	gd = 28
dN:
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(c+gd))))
	aD = kH
q:
	if aD == 120 {
		gh = 1
		goto dO
	}
dI:
	gh = 0
dO:
	bm = gh
	goto o
dH:
	kP = m.Env.PyObject_RichCompare(m, c, gb, int32(2))
	a = m.M
	gi = Fn3874(m, kP)
	a = m.M
	if gi < 0 {
		goto U
	}
	bm = gi
	goto o
dK:
	if cl == 0 {
		goto dP
	}
	if aC&64 != 0 {
		goto dQ
	}
	gf = 28
dR:
	gg = c + gf
dS:
	kO = *(*int32)(unsafe.Add(a, uint32(gg)))
	aD = kO
	goto q
dL:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(kL))))
	aD = kM
	goto q
dJ:
	if cl == 0 {
		goto dT
	}
	if aC&64 != 0 {
		goto dU
	}
	ge = 28
dV:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c+ge))))
	aD = kI
	goto q
dM:
	gd = 20
	goto dN
dT:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	aD = kK
	goto q
dU:
	ge = 20
	goto dV
dP:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gg = kN
	goto dS
dQ:
	gf = 20
	goto dR
cS:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto aX
	}
	k0 = m.G1
	k1 = m.G22
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gt, k2)
	a = m.M
	if k3 != 0 {
		goto dW
	}
	cz = k0 + 1905
	goto aO
aX:
	k4 = m.G1
	gu = Fn3802(m, cm)
	a = m.M
	if gu != 0 {
		x = gu
		goto aM
	}
	cz = k4 + 1905
	goto aO
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
dX:
	lo = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if gN <= 1073741823 {
		goto dY
	}
	f = co
	g = c
	h = e
	i = lo + 1905
	j = cp
	goto a
de:
	lc = m.G26
	if cn != lc {
		goto dZ
	}
	ld = m.G26
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bn = lf
aY:
	ln = m.G1
	if bn != 0 {
		I = bn
		goto aT
	}
	f = 0
	g = c
	h = e
	i = ln + 1905
	j = 244
	goto a
n:
	co = 0
	cp = 242
	gB = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[80])))
	r = Fn3794(m, k8)
	a = m.M
	if r != 0 {
		goto d0
	}
	f = co
	g = c
	h = e
	i = gB + 1905
	j = cp
	goto a
dd:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto n
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto n
d0:
	aF = Fn3906(m, c)
	a = m.M
	if aF == 0 {
		goto dX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	la = m.G12
	if k9 == la {
		goto d1
	}
	gG = -2147483646
	aG = r
	cs = 0
	gH = b4
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	gI = Fn3820(m, aG, gH, gG)
	a = m.M
	Fn3777(m, cs)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gJ {
		goto aZ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gK
	if gK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aZ:
	gL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a0:
	lb = m.G1
	if gI != 0 {
		J = gI
		goto S
	}
	f = 0
	g = c
	h = e
	i = lb + 1905
	j = cp
	goto a
d1:
	cq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gC {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gC + 1
d3:
	gD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gD + 1
d4:
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a1:
	gG = 3
	aG = cq
	cs = cr
	gH = b + 96
	goto d2
dZ:
	lg = m.G10
	if cn == lg {
		lh = m.G10
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bn = lj
		goto aY
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[81])))
	lm = m.Env.PyObject_Format(m, c, ll)
	a = m.M
	bn = lm
	goto aY
dY:
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	lp = m.G1
	gP = lp + 1905
	gQ = 242
	if gO == 0 {
		z = r
		A = c
		B = e
		C = gP
		D = gQ
		goto b
	}
	f = co
	g = c
	h = e
	i = gP
	j = gQ
	goto a
df:
	if 1073741823 < bo {
		goto a2
	}
	g0 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g0
	if g0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a2:
	g1 = m.G1
	Fn3790(m, g1+49921, 244, g1+1905)
	a = m.M
	hy = 0
	hz = c
	hA = e
	goto bo
dg:
	aJ = 0
	Fn3828(m, aI, aJ, aJ, aJ)
	a = m.M
	lv = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if !(gW <= 1073741823) {
		f = aJ
		g = c
		h = e
		i = lv + 1905
		j = gV
		goto a
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gX
	lw = m.G1
	gY = lw + 1905
	gZ = 244
	if gX == 0 {
		z = aI
		A = c
		B = e
		C = gY
		D = gZ
		goto b
	}
	f = aJ
	g = c
	h = e
	i = gY
	j = gZ
	goto a
cT:
	ct = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < g2 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = g2 + 1
d5:
	g3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3 + 1
d6:
	g4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g4 {
		goto a3
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g5
	if g5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	g6 = 3
	aK = ct
	aa = cu
	g7 = b + 96
	goto cU
Z:
	f = J
	g = c
	h = e
	i = cy
	j = 246
	goto a
cV:
	hd = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[53])))
	cv = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[82])))
	lB = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cv, lB)
	a = m.M
	if aL == 0 {
		goto d7
	}
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		y = aL
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = he + 1
	y = aL
a4:
	lH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lI = m.G12
	if lH == lI {
		goto d8
	}
	ab = 0
	aM = y
	hl = -2147483644
	hm = b + 96 | 4
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bp = Fn3820(m, aM, hm, hl)
	a = m.M
	if ab == 0 {
		goto aa
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hn {
		goto aa
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ho
	if ho != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	hp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hp {
		goto a5
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hq
	if hq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	lJ = m.G1
	if bp != 0 {
		goto ea
	}
	cy = lJ + 1905
	goto Z
d7:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto a6
	}
	lC = m.G1
	lD = m.G22
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_GivenExceptionMatches(m, hf, lE)
	a = m.M
	if lF != 0 {
		goto eb
	}
	cy = lC + 1905
	goto Z
a6:
	lG = m.G1
	hg = Fn3802(m, cv)
	a = m.M
	if hg != 0 {
		y = hg
		goto a4
	}
	cy = lG + 1905
	goto Z
eb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
d8:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hh {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hh + 1
ec:
	hi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hi {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hi + 1
ed:
	hj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	ab = cx
	aM = cw
	hl = 5
	hm = b + 96
	goto d9
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		N = bp
		goto V
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		N = bp
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	N = bp
	goto V
cn:
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hw
	lL = m.G1
	hx = lL + 1905
	if hw != 0 {
		f = hu
		g = br
		h = e
		i = hx
		j = bs
		goto a
	}
	z = bq
	A = br
	B = e
	C = hx
	D = bs
	goto b
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jf, b, dk, jg, a5, dl, bM, dm, bN, dn, jh, ji, bO, do, bP, dp int32
	var a6, jj, jk, jl, jm, jn, dq, bQ, bR, dr, jo, ds, dt, bS, Z, aa int32
	var jp, jq, jr, js, du, ab, c, dv, jt, dw, ju, dx, jv, jw, r, t int32
	var jx, jy, jz, jA, dy, dz, dA, dB, dC, jB, a7, jC, dD, jD, jE, u int32
	var jF, dE, jG, dF, jH, jI, dG, jJ, jK, jL, jM, dH, dI, bT, e, dJ int32
	var dK, bU, bV, dL, a8, jN, jO, dM, jP, jQ, d, dN, jR, jS, ac, jT int32
	var av, bW, dO, bX, dP, dQ, dR, dS, aw, dT, bY, bZ, b0, jU, jV, b1 int32
	var dU, jW, dV, jX, dW, jY, jZ, s, a9, b2, b3, j0, dX, j1, dY, j2 int32
	var j3, dZ, d0, d1, j4, j5, j6, j7, d2, d3, b4, l, d4, d5, j8, d6 int32
	var j9, d7, ka, kb, n, ax, kc, d8, kd, d9, ke, kf, b5, ea, kg, kh int32
	var ki, kj, b6, eb, v, ec, ed, ee, ef, kk, eg, kl, eh, km, kn, w int32
	var b7, ei, ko, ej, kp, ek, kq, kr, b8, el, ks, kt, ku, kv, b9, em int32
	var o, en, eo, ep, eq, kw, er, kx, es, ky, kz, p, ay, kA, et, kB int32
	var eu, kC, kD, ca, ev, kE, kF, kG, kH, cb, ew, x, ex, ey, ez, eA int32
	var kI, eB, kJ, eC, kK, kL, y, cc, eD, kM, eE, kN, eF, kO, kP, cd int32
	var eG, kQ, kR, kS, kT, ce, eH, q, eI, eJ, eK, eL, eM, eN, kU, cf int32
	var kV, az, eO, eP, kW, kX, kY, eQ, H, eR, eS, kZ, k0, eT, ad, eU int32
	var eV, eW, ae, eX, eY, eZ, e0, e1, e2, k1, k2, aA, e3, e4, e5, k3 int32
	var k4, ba, e6, e7, e8, e9, cg, fa, fb, k5, k6, fc, fd, fe, ff, fg int32
	var fh, fi, fj, ch, ci, bb, bc, bd, be, fk, fl, fm, bf, bg, bh, bi int32
	var bj, fn, fo, aB, fp, bk, fq, k7, fr, k8, fs, k9, la, R, ft, fu int32
	var lb, lc, fv, fw, fx, fy, fz, fA, ld, cj, le, aC, fB, fC, lf, lg int32
	var lh, fD, I, fE, li, ck, lj, aD, fF, fG, lk, ll, lm, fH, C, ln int32
	var lo, cl, cm, fI, fJ, fK, fL, af, aE, fM, fN, lp, lq, ag, fO, fP int32
	var fQ, fR, cn, fS, ah, fT, fU, fV, fW, fX, aF, co, fY, fZ, lr, ls int32
	var aG, f0, f1, f2, f3, f4, f5, f6, f7, lt, lu, ai, lv, aH, cp, f8 int32
	var cq, f9, ga, gb, gc, aI, gd, cr, cs, ct, lw, lx, cu, ge, gf, ly int32
	var gg, lz, lA, aJ, gh, bl, gi, lB, gj, lC, gk, lD, lE, S, gl, gm int32
	var lF, lG, gn, gp, gq, gr, gs, gt, lH, cv, lI, aK, gu, gv, lJ, lK int32
	var lL, gw, J, gx, lM, cw, lN, aL, gy, gz, lO, lP, lQ, gA, D, lR int32
	var lS, cx, cy, gB, gC, gD, gE, aM, gF, aj, gG, lT, lU, ak, gH, gI int32
	var gJ, gK, gL, gM, aN, gN, gO, gP, gQ, gR, lV, lW, aO, gS, gT, gU int32
	var gV, gW, gX, gY, lX, gZ, lY, g0, lZ, l4, E, cz, cA, l5, g1, l6 int32
	var g2, l7, l8, T, g3, g4, cB, g5, U, V, W, X, Y, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, l9, cC, ma, aP, hh, hi, mb, mc int32
	var md, hj, K, hk, me, cD, mf, aQ, hl, hm, mg, mh, mi, hn, F, mj int32
	var mk, cE, cF, ho, hp, hq, hr, al, aR, hs, ht, ml, mm, am, hu, hv int32
	var hw, hx, cG, hy, aS, hz, hA, hB, hC, aT, mn, mo, hD, bm, hE, hF int32
	var hG, hH, cH, hI, hJ, hK, hL, mp, cI, mq, bn, hM, hN, mr, ms, mt int32
	var hO, hP, hQ, mu, cJ, mv, aU, hR, hS, mw, mx, my, hT, G, mz, mA int32
	var cK, cL, hU, hV, hW, hX, an, aV, hY, hZ, mB, mC, ao, h0, h1, h2 int32
	var h3, h4, h5, bo, ap, h6, h7, h8, h9, ia, aW, ib, ic, mD, mE, bp int32
	var id, ie, ig, ih, ii, cM, ij, ik, il, im, in, cN, cO, cP, cQ, cR int32
	var cS, cT, io, ip, iq, ir, cU, is, it, z, A, B, iu, mF, mG, iv int32
	var bq, iw, ix, iy, iz, iA, iB, iC, br, bs, bt, bu, iD, bv, bw, bx int32
	var iE, f, g, h, i, j, k, cV, cW, cX, cY, cZ, c0, c1, iF, c2 int32
	var c3, c4, iG, iH, iI, iJ, iK, iL, c5, c6, c7, c8, c9, da, iM, by int32
	var bz, bA, bB, bC, bD, bE, bF, db, dc, aX, dd, de, df, dg, dh, di int32
	var dj, iN, iO, aY, aZ, L, aq, N, a0, a1, O, P, bG, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, ar, as, at, Q, au, i0, i1, i2 int32
	var i3, i4, i5, bH, i6, i7, bI, i8, i9, a2, bJ, mH, mI, mJ, bK, ja int32
	var jb, bL, jc, jd, je, a3, a4 int32
	var mK int64
	_, _ = jl, mJ
	jf = m.G0
	b = jf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dk = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jg
	mK = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mK
	if l3 == 0 {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto g
	}
	if a5 == 0 {
		goto R
	}
	dl = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto S
	case 2:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 27932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 27635
	jj = m.G15
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, a6+124861, b)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL == 0 {
		goto t
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jc {
		goto t
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jd
	if jd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
t:
	je = m.G1
	Fn4121(m, je+27916, 936, je+3506)
	a = m.M
	a3 = 0
	a4 = b
i:
	m.G0 = a4 + 80
	return a3
g:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK == 0 {
		goto h
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ja {
		goto h
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jb
	if jb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 27932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 27635
	mH = m.G15
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, bJ+124861, b+32)
	a = m.M
	goto g
bC:
	a2 = Z + 2
	goto e
bD:
	a2 = Z + 3
	goto e
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	jt = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[85])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if dx == dv {
		goto bE
	}
	jv = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	r = jv
bF:
	t = 0
	if r != 0 {
		goto bG
	}
	b2 = 937
T:
	b3 = 0
	f = b3
	g = b3
	h = b
	i = t
	j = b2
	k = b3
a:
	cV = f
	cW = g
	cX = h
	cY = i
	cZ = j
	c0 = k
	c1 = 0
U:
	iF = 0
	aY = cV
	aZ = cW
	L = iF
	aq = cX
	N = iF
	a0 = cY
	a1 = cZ
	O = c0
	P = c1
k:
	bG = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	if bG == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iR {
		goto v
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iS
	if iS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iT {
		goto w
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	if iU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iV {
		goto x
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iW
	if iW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iX {
		goto y
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iY
	if iY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	iZ = m.G1
	Fn4121(m, iZ+27916, a1, iZ+3506)
	a = m.M
	ar = aY
	as = aZ
	at = 0
	Q = aq
	au = a0
V:
	if au == 0 {
		goto z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i0 {
		goto z
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i1
	if i1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	if as == 0 {
		goto A
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i2 {
		goto A
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i3
	if i3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if ar == 0 {
		goto B
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i4 {
		goto B
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i5
	if i5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if bH == 0 {
		goto C
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i6 {
		goto C
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i7
	if i7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
C:
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	if bI == 0 {
		a3 = at
		a4 = Q
		goto i
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i8 {
		a3 = at
		a4 = Q
		goto i
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i9
	if i9 != 0 {
		a3 = at
		a4 = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a3 = at
	a4 = Q
	goto i
W:
	dq = (2 - l2) & 3
	if dq == 0 {
		bS = l2
		goto bH
	}
	bQ = l2
	bR = b + 56 + l2<<2
	dr = dq
bI:
	jo = *(*int32)(unsafe.Add(a, uint32(bR)))
	if jo == 0 {
		a2 = bQ
		goto e
	}
	ds = bQ + 1
	dt = dr + -1
	if dt != 0 {
		bQ = ds
		bR = bR + 4
		dr = dt
		goto bI
	}
	bS = ds
bH:
	if uint32(l2+1) < 3 {
		goto j
	}
	Z = bS
	aa = b + 56 + bS<<2
bJ:
	jp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if jp == 0 {
		a2 = Z
		goto e
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if jq != 0 {
		goto bK
	}
	a2 = Z + 1
	goto e
bz:
	jm = m.G1
	jn = Fn4214(m, l3, dl, b+64, b+56, l2, a5, jm+27932)
	a = m.M
	if jn < 0 {
		goto g
	}
	goto W
R:
	if l2 != 2 {
		goto bB
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = do + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	goto j
S:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dn {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	jh = m.G1
	ji = Fn4214(m, l3, dl, b+64, b+56, l2, a5, jh+27932)
	a = m.M
	if ji < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
bA:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dm {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dm + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	goto S
bK:
	jr = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if jr == 0 {
		goto bC
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if js == 0 {
		goto bD
	}
	du = Z + 4
	if du != 2 {
		Z = du
		aa = aa + 16
		goto bJ
	}
	goto j
bE:
	jw = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	r = jw
	goto bF
D:
	iN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iN {
		goto X
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iO
	if iO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	aY = db
	aZ = dc
	L = de
	aq = dd
	N = df
	a0 = dh
	a1 = dg
	O = di
	P = dj
	goto k
l:
	db = by
	dc = bz
	aX = bA
	dd = b
	de = bB
	df = 0
	dg = bC
	dh = bD
	di = bE
	dj = bF
	goto D
E:
	iM = 0
	by = c5
	bz = c6
	bA = c7
	bB = iM
	bC = c8
	bD = c9
	bE = da
	bF = iM
	goto l
Y:
	c5 = iH
	c6 = iI
	c7 = iJ
	c8 = iK
	c9 = iL
	da = 0
	goto E
F:
	iG = 0
	iH = iG
	iI = iG
	iJ = c2
	iK = c3
	iL = c4
	goto Y
m:
	iE = 0
	f = bv
	g = iE
	h = b
	i = bw
	j = bx
	k = iE
	goto a
n:
	iD = 0
	f = iD
	g = bt
	h = b
	i = e
	j = bu
	k = iD
	goto a
o:
	f = br
	g = d
	h = b
	i = e
	j = bs
	k = 0
	goto a
b:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	iv = 0
	bq = m.Env.PyObject_VectorcallMethod(m, mG, b+64, int32(-2147483646), iv)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		goto Z
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ix
	if ix != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if bq != 0 {
		goto bQ
	}
	f = z
	g = A
	h = b
	i = B
	j = 956
	k = iv
	goto a
d:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = it
	z = it
	A = d
	B = e
	goto b
aa:
	is = 0
	cV = is
	cW = d
	cX = b
	cY = e
	cZ = 943
	c0 = is
	c1 = c
	goto U
ab:
	cU = 0
	by = cU
	bz = d
	bA = J
	bB = cU
	bC = ir
	bD = e
	bE = cU
	bF = c
	goto l
ac:
	ir = 943
	goto ab
ad:
	iq = 0
	f = iq
	g = d
	h = b
	i = e
	j = 945
	k = iq
	goto a
ae:
	ip = 0
	cV = ip
	cW = d
	cX = b
	cY = e
	cZ = io
	c0 = ip
	c1 = K
	goto U
af:
	io = 945
	goto ae
G:
	aY = cN
	aZ = cO
	L = 0
	aq = b
	N = cP
	a0 = cQ
	a1 = cR
	O = cS
	P = cT
	goto k
bR:
	hd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hd {
		goto ag
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = he
	if he != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if g5 == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
bT:
	hg = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[87])))
	cC = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[88])))
	ma = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cC, ma)
	a = m.M
	if aP == 0 {
		goto bU
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hh {
		K = aP
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hh + 1
	K = aP
ah:
	hk = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[87])))
	cD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[89])))
	mf = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, me, cD, mf)
	a = m.M
	if aQ == 0 {
		goto bV
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hl {
		F = aQ
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hl + 1
	F = aQ
ai:
	mj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mk = m.G12
	if mj == mk {
		goto bW
	}
	al = 0
	aR = F
	hs = b + 68
	ht = -2147483646
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	am = Fn4130(m, aR, hs, ht)
	a = m.M
	if al == 0 {
		goto H
	}
	hu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hu {
		goto H
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hv
	if hv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	hw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hw {
		goto aj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hx
	if hx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	cG = 945
	if am == 0 {
		io = cG
		goto ae
	}
	hy = 0
	aS = Fn4233(m, K, am, hy)
	a = m.M
	if aS != 0 {
		goto bY
	}
	cN = hy
	cO = d
	cP = am
	cQ = e
	cR = cG
	cS = 0
	cT = K
	goto G
ak:
	hc = 0
	aY = g6
	aZ = g7
	L = g8
	aq = b
	N = hc
	a0 = g9
	a1 = ha
	O = hb
	P = hc
	goto k
c:
	g6 = U
	g7 = V
	g8 = W
	g9 = X
	ha = Y
	hb = 0
	goto ak
al:
	lt = m.G5
	lu = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[91])))
	if d == lt {
		goto am
	}
	lv = m.G5
	if ai == lv {
		goto am
	}
	if d == ai {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aH != cp {
		goto bZ
	}
	aI = int32(uint32(aH) >> 3)
b0:
	if aI == 0 {
		goto f
	}
	if aI == 1 {
		goto b1
	}
	gd = aI<<2 + 8
	cr = d + gd
	cs = aI
	ct = ai + gd
b2:
	lw = *(*int32)(unsafe.Add(a, uint32(cr)))
	lx = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = lw - lx
	if uint32(cs) < 2 {
		aJ = cu
		goto an
	}
	ge = -4
	if cu == 0 {
		cr = cr + ge
		cs = cs + -1
		ct = ct + ge
		goto b2
	}
	aJ = cu
an:
	if aJ == 0 {
		goto f
	}
	if aH&2 != 0 {
		goto b3
	}
	gh = aJ
b4:
	bl = gh
I:
	gi = base.B2i32(0 < bl)
b5:
	if gi == 0 {
		goto f
	}
	lB = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[92])))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gk == 0 {
		goto b6
	}
	lD = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, c, gj)
	a = m.M
	S = lD
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	gl = 942
	if S == 0 {
		bt = d
		bu = gl
		goto n
	}
	gm = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[93])))
	gn = Fn4293(m, S, lG)
	a = m.M
	if gn < gm {
		br = gm
		bs = gl
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gp {
		goto ao
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gq
	if gq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gr
	if gn == gr {
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
b8:
	gt = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[87])))
	cv = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[94])))
	lI = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, lH, cv, lI)
	a = m.M
	if aK == 0 {
		goto b9
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gu {
		J = aK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gu + 1
	J = aK
ap:
	gx = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[87])))
	cw = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[89])))
	lN = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lM, cw, lN)
	a = m.M
	if aL == 0 {
		goto ca
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gy {
		D = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy + 1
	D = aL
aq:
	lR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lS = m.G12
	if lR == lS {
		goto cb
	}
	aM = D
	gF = b + 68
	aj = 0
	gG = -2147483646
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lU
	ak = Fn4130(m, aM, gF, gG)
	a = m.M
	if aj == 0 {
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gH {
		goto J
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gI
	if gI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	gJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ar:
	gL = 943
	if ak == 0 {
		ir = gL
		goto ab
	}
	gM = 0
	aN = Fn4233(m, J, ak, gM)
	a = m.M
	if aN != 0 {
		goto cd
	}
	gN = 0
	db = gM
	dc = d
	aX = J
	dd = b
	de = gN
	df = ak
	dg = gL
	dh = e
	di = gN
	dj = c
	goto D
p:
	k7 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[92])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fs == 0 {
		goto ce
	}
	k9 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, c, fr)
	a = m.M
	R = k9
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ft = 940
	if R == 0 {
		bt = d
		bu = ft
		goto n
	}
	fu = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[93])))
	fv = Fn4293(m, R, lc)
	a = m.M
	if fv < fu {
		br = fu
		bs = ft
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fy
	if fv == fy {
		goto al
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
cg:
	fA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[87])))
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[96])))
	le = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cj, le)
	a = m.M
	if aC == 0 {
		goto ch
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		I = aC
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
	I = aC
at:
	fE = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[87])))
	ck = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[89])))
	lj = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, li, ck, lj)
	a = m.M
	if aD == 0 {
		goto ci
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fF {
		C = aD
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fF + 1
	C = aD
au:
	ln = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lo = m.G12
	if ln == lo {
		goto cj
	}
	af = 0
	aE = C
	fM = b + 68
	fN = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	ag = Fn4130(m, aE, fM, fN)
	a = m.M
	if af == 0 {
		goto K
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto K
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto av
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	cn = 941
	if ag == 0 {
		f7 = cn
		goto aw
	}
	fS = 0
	ah = Fn4233(m, I, ag, fS)
	a = m.M
	if ah != 0 {
		goto cl
	}
	by = fS
	bz = d
	bA = c
	bB = 0
	bC = cn
	bD = e
	bE = I
	bF = ag
	goto l
ax:
	if fq == 0 {
		goto al
	}
	goto p
q:
	fq = base.B2i32(bk < 1)
	goto ax
L:
	if aB == 0 {
		goto p
	}
	if av&2 != 0 {
		goto cm
	}
	fp = aB
cn:
	bk = fp
	goto q
ay:
	fo = 0
	U = fo
	V = d0
	W = s
	X = fo
	Y = a9
	goto c
r:
	fn = 0
	cN = bf
	cO = bg
	cP = bh
	cQ = bi
	cR = bj
	cS = fn
	cT = fn
	goto G
az:
	bf = fk
	bg = 0
	bh = fl
	bi = t
	bj = fm
	goto r
s:
	bf = bb
	bg = bc
	bh = bd
	bi = 0
	bj = be
	goto r
M:
	U = v
	V = ci
	W = w
	X = 0
	Y = b7
	goto c
N:
	U = x
	V = ch
	W = y
	X = 0
	Y = cc
	goto c
aA:
	fj = 0
	aY = q
	aZ = ff
	L = c
	aq = b
	N = fj
	a0 = fg
	a1 = fh
	O = fi
	P = fj
	goto k
aB:
	fe = 0
	ff = fe
	fg = fc
	fh = fd
	fi = fe
	goto aA
aC:
	fc = t
	fd = 955
	goto aB
co:
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aB = k5 - k6
	goto L
cp:
	j0 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[98])))
	j1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(j1)+64))
	if dY == 0 {
		goto cq
	}
	j2 = m.G1
	j3 = m.Env.Py_EnterRecursiveCall(m, j2+12782)
	a = m.M
	if j3 == 0 {
		goto cr
	}
	dZ = 0
	U = dZ
	V = dZ
	W = s
	X = t
	Y = a9
	goto c
bG:
	jx = m.G18
	if r == jx {
		goto aD
	}
	jy = m.G17
	if r == jy {
		goto aD
	}
	jz = m.G5
	if r != jz {
		goto cs
	}
aD:
	jA = m.G18
	dA = base.B2i32(r == jA)
ct:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto aE
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	jB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if dA == 0 {
		goto cu
	}
	jC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[99])))
	if a7 == 0 {
		goto cv
	}
	jD = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, ab, dD)
	a = m.M
	u = jD
cw:
	if u != 0 {
		goto cx
	}
	b2 = 938
	goto T
cs:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dy <= dz {
		dA = dz
		goto ct
	}
	c2 = r
	c3 = 937
	c4 = dy
	goto F
cu:
	jX = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[100])))
	if a7 == 0 {
		goto cy
	}
	jY = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, ab, dW)
	a = m.M
	s = jY
cz:
	a9 = 950
	if s != 0 {
		goto cp
	}
	b2 = a9
	goto T
cv:
	jE = m.Env.PyObject_GetAttr(m, ab, dD)
	a = m.M
	u = jE
	goto cw
cx:
	jF = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[101])))
	jG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(jG)+64))
	if dF == 0 {
		goto cA
	}
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+12782)
	a = m.M
	if jI != 0 {
		goto aF
	}
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, u, dE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dG != 0 {
		e = dG
		goto aG
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto aF
	}
	jK = m.G1
	jL = m.G20
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+51519)
	a = m.M
aF:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	c2 = u
	c3 = 938
	c4 = dH
	goto F
aG:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aH
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	bV = 939
	dL = m.Env.PyObject_Size(m, e)
	a = m.M
	if dL == -1 {
		bv = bU
		bw = e
		bx = bV
		goto m
	}
	a8 = m.Env.PyLong_FromSsize_t(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	if a8 == 0 {
		bv = bU
		bw = e
		bx = bV
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	jO = m.G26
	if jN == jO {
		d = a8
		goto cB
	}
	dM = 0
	jP = Fn4306(m, b+76)
	a = m.M
	if jP < dM {
		bt = dM
		bu = bV
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = jQ
cB:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	jR = m.G5
	jS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[102])))
	if d == jR {
		goto aI
	}
	jT = m.G5
	if ac == jT {
		goto aI
	}
	if d == ac {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if av != bW {
		goto cC
	}
	aw = int32(uint32(av) >> 3)
cD:
	if aw == 0 {
		goto p
	}
	if aw == 1 {
		goto co
	}
	dT = aw<<2 + 8
	bY = d + dT
	bZ = aw
	b0 = ac + dT
cE:
	jU = *(*int32)(unsafe.Add(a, uint32(bY)))
	jV = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = jU - jV
	if uint32(bZ) < 2 {
		aB = b1
		goto L
	}
	dU = -4
	if b1 == 0 {
		bY = bY + dU
		bZ = bZ + -1
		b0 = b0 + dU
		goto cE
	}
	aB = b1
	goto L
cA:
	dI = 0
	bT = m.Env.PyObject_Call(m, u, dE, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	if bT != 0 {
		e = bT
		goto aG
	}
	c2 = u
	c3 = 938
	c4 = dI
	goto F
aI:
	jW = m.Env.PyObject_RichCompare(m, d, ac, int32(1))
	a = m.M
	dV = Fn4224(m, jW)
	a = m.M
	if 0 <= dV {
		fq = dV
		goto ax
	}
	f = dN
	g = d
	h = b
	i = e
	j = 940
	k = 0
	goto a
cC:
	dO = 3
	bX = av & dO
	dP = bW & dO
	if !(uint32(bX) <= uint32(dP)) {
		bk = -1
		goto q
	}
	if !(uint32(dP) <= uint32(bX)) {
		bk = 1
		goto q
	}
	dQ = 3
	dR = int32(uint32(av) >> (uint(dQ) % 32))
	dS = (dR - int32(uint32(bW)>>(uint(dQ)%32))) * (1 - bX)
	if dS != 0 {
		bk = dS
		goto q
	}
	aw = dR
	goto cD
cy:
	jZ = m.Env.PyObject_GetAttr(m, ab, dW)
	a = m.M
	s = jZ
	goto cz
aJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto aK
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	if d5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	j8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[100])))
	j9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if d7 == 0 {
		goto cF
	}
	ka = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, l, d6)
	a = m.M
	n = ka
cG:
	ax = 951
	if n == 0 {
		bv = l
		bw = t
		bx = ax
		goto m
	}
	kc = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[103])))
	kd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kd)+64))
	if d9 == 0 {
		goto cH
	}
	ke = m.G1
	kf = m.Env.Py_EnterRecursiveCall(m, ke+12782)
	a = m.M
	if kf != 0 {
		fk = l
		fl = n
		fm = ax
		goto az
	}
	b5 = 0
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, n, d8, b5)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ea != 0 {
		v = ea
		goto aL
	}
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg != 0 {
		bb = l
		bc = b5
		bd = n
		be = ax
		goto s
	}
	kh = m.G1
	ki = m.G20
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	m.Env.PyErr_SetString(m, kj, kh+51519)
	a = m.M
	bf = l
	bg = b5
	bh = n
	bi = 0
	bj = ax
	goto r
cq:
	d2 = 0
	d3 = m.Env.PyObject_Call(m, s, dX, d2)
	a = m.M
	if d3 != 0 {
		l = d3
		goto aJ
	}
	b4 = 0
	g6 = b4
	g7 = b4
	g8 = s
	g9 = b4
	ha = a9
	hb = d2
	goto ak
cr:
	d0 = 0
	d1 = m.T0[dY].(func(*base.Module, int32, int32, int32) int32)(m, s, dX, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d1 != 0 {
		l = d1
		goto aJ
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto ay
	}
	j5 = m.G1
	j6 = m.G20
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+51519)
	a = m.M
	goto ay
cF:
	kb = m.Env.PyObject_GetAttr(m, l, d6)
	a = m.M
	n = kb
	goto cG
aL:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto aN
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	kk = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[100])))
	kl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if eh == 0 {
		goto cI
	}
	km = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, v, eg)
	a = m.M
	w = km
cJ:
	b7 = 952
	if w != 0 {
		goto cK
	}
	ei = 0
	f = v
	g = ei
	h = b
	i = t
	j = b7
	k = ei
	goto a
cH:
	b6 = 0
	eb = m.Env.PyObject_Call(m, n, d8, b6)
	a = m.M
	if eb == b6 {
		bb = l
		bc = b6
		bd = n
		be = ax
		goto s
	}
	v = eb
	goto aL
cI:
	kn = m.Env.PyObject_GetAttr(m, v, eg)
	a = m.M
	w = kn
	goto cJ
cK:
	ko = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[104])))
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	if ek == 0 {
		goto cL
	}
	kq = m.G1
	kr = m.Env.Py_EnterRecursiveCall(m, kq+12782)
	a = m.M
	if kr == 0 {
		goto cM
	}
	U = v
	V = 0
	W = w
	X = t
	Y = b7
	goto c
aO:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto aP
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	ep = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ep {
		goto aQ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eq
	if eq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	kw = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[100])))
	kx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if es == 0 {
		goto cN
	}
	ky = m.T0[es].(func(*base.Module, int32, int32) int32)(m, o, er)
	a = m.M
	p = ky
cO:
	ay = 953
	if p == 0 {
		bv = o
		bw = t
		bx = ay
		goto m
	}
	kA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[105])))
	kB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kB)+64))
	if eu == 0 {
		goto cP
	}
	kC = m.G1
	kD = m.Env.Py_EnterRecursiveCall(m, kC+12782)
	a = m.M
	if kD != 0 {
		fk = o
		fl = p
		fm = ay
		goto az
	}
	ca = 0
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, p, et, ca)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		x = ev
		goto aR
	}
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE != 0 {
		bb = o
		bc = ca
		bd = p
		be = ay
		goto s
	}
	kF = m.G1
	kG = m.G20
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	m.Env.PyErr_SetString(m, kH, kF+51519)
	a = m.M
	bf = o
	bg = ca
	bh = p
	bi = 0
	bj = ay
	goto r
cL:
	b9 = 0
	em = m.Env.PyObject_Call(m, w, ej, b9)
	a = m.M
	if em == b9 {
		ci = b9
		goto M
	}
	o = em
	goto aO
cM:
	b8 = 0
	el = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, w, ej, b8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if el != 0 {
		o = el
		goto aO
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks != 0 {
		ci = b8
		goto M
	}
	kt = m.G1
	ku = m.G20
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+51519)
	a = m.M
	ci = b8
	goto M
cN:
	kz = m.Env.PyObject_GetAttr(m, o, er)
	a = m.M
	p = kz
	goto cO
aR:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	ez = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ez {
		goto aT
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eA
	if eA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	kI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[100])))
	kJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eC == 0 {
		goto cQ
	}
	kK = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, x, eB)
	a = m.M
	y = kK
cR:
	cc = 954
	if y != 0 {
		goto cS
	}
	eD = 0
	f = x
	g = eD
	h = b
	i = t
	j = cc
	k = eD
	goto a
cP:
	cb = 0
	ew = m.Env.PyObject_Call(m, p, et, cb)
	a = m.M
	if ew == cb {
		bb = o
		bc = cb
		bd = p
		be = ay
		goto s
	}
	x = ew
	goto aR
cQ:
	kL = m.Env.PyObject_GetAttr(m, x, eB)
	a = m.M
	y = kL
	goto cR
cS:
	kM = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[106])))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kN)+64))
	if eF == 0 {
		goto cT
	}
	kO = m.G1
	kP = m.Env.Py_EnterRecursiveCall(m, kO+12782)
	a = m.M
	if kP == 0 {
		goto cU
	}
	U = x
	V = 0
	W = y
	X = t
	Y = cc
	goto c
aU:
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto aV
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eJ
	if eJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto aW
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
cV:
	eN = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[87])))
	cf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[107])))
	kV = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, kU, cf, kV)
	a = m.M
	if az == 0 {
		goto cW
	}
	eO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eO {
		H = az
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eO + 1
	H = az
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eR {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eR + 1
cX:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	eT = 0
	ad = m.Env.PyObject_VectorcallMethod(m, k0, b+64, int32(-2147483646), eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eU {
		goto aY
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eV
	if eV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ad != 0 {
		goto cY
	}
	ff = 0
	fg = eT
	fh = 955
	fi = H
	goto aA
cT:
	ce = 0
	eH = m.Env.PyObject_Call(m, y, eE, ce)
	a = m.M
	if eH == ce {
		ch = ce
		goto N
	}
	q = eH
	goto aU
cU:
	cd = 0
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, y, eE, cd)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eG != 0 {
		q = eG
		goto aU
	}
	kQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kQ != 0 {
		ch = cd
		goto N
	}
	kR = m.G1
	kS = m.G20
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetString(m, kT, kR+51519)
	a = m.M
	ch = cd
	goto N
cW:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cZ
	}
	kW = m.G22
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, eP, kX)
	a = m.M
	if kY == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	eQ = Fn4134(m, cf)
	a = m.M
	if eQ == 0 {
		goto aC
	}
	H = eQ
	goto aX
cY:
	eW = 0
	ae = Fn4233(m, H, ad, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	if ae == 0 {
		eX = 0
		by = q
		bz = eX
		bA = ad
		bB = c
		bC = 955
		bD = eW
		bE = H
		bF = eX
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e0 {
		goto a0
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e1
	if e1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	e2 = 955
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[109])))
	aA = m.Env.PyNumber_Add(m, ae, k2)
	a = m.M
	if aA == 0 {
		fc = 0
		fd = e2
		goto aB
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e3 {
		goto a1
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ba = m.Env.PyObject_VectorcallMethod(m, k4, b+64, int32(-2147483646), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto a2
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e8 {
		goto a3
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e9
	if e9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a3:
	if ba == 0 {
		cg = 0
		f = q
		g = cg
		h = b
		i = cg
		j = e2
		k = cg
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fa {
		goto a4
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fb
	if fb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a4:
	z = q
	A = 0
	B = 0
	goto b
cm:
	fp = 0 - aB
	goto cn
ce:
	la = m.Env.PyObject_GetAttr(m, c, fr)
	a = m.M
	R = la
	goto cf
a5:
	iH = 0
	iI = d
	iJ = c
	iK = 941
	iL = e
	goto Y
ch:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c0
	}
	lf = m.G22
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, fC, lg)
	a = m.M
	if lh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fD = Fn4134(m, cj)
	a = m.M
	if fD == 0 {
		goto a5
	}
	I = fD
	goto at
aw:
	c5 = 0
	c6 = d
	c7 = c
	c8 = f7
	c9 = e
	da = I
	goto E
a6:
	f7 = 941
	goto aw
ci:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c1
	}
	lk = m.G22
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, fG, ll)
	a = m.M
	if lm == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fH = Fn4134(m, ck)
	a = m.M
	if fH == 0 {
		goto a6
	}
	C = fH
	goto au
cj:
	cl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fI {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fI + 1
c2:
	fJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fJ + 1
c3:
	fK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fK {
		goto a7
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fL
	if fL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a7:
	af = cm
	aE = cl
	fM = b + 64
	fN = 3
	goto ck
cl:
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fT {
		goto a8
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fU
	if fU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a8:
	fV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fV {
		goto a9
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fW
	if fW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	fX = 0
	aF = Fn4233(m, ah, e, fX)
	a = m.M
	if aF == 0 {
		co = 0
		db = fX
		dc = d
		aX = c
		dd = b
		de = co
		df = ah
		dg = cn
		dh = e
		di = co
		dj = co
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fY {
		goto ba
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fZ
	if fZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, ls, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto bb
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	if f1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	f2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f2 {
		goto bc
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	if f3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bc:
	if aG == 0 {
		f4 = 0
		f = f4
		g = d
		h = b
		i = e
		j = 941
		k = f4
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f5 {
		goto d
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f6
	if f6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto d
f:
	lX = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[111])))
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if g0 == 0 {
		goto c4
	}
	lZ = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, gZ)
	a = m.M
	E = lZ
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cz = 944
	cA = 0
	if E == cA {
		br = cA
		bs = cz
		goto o
	}
	l5 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[112])))
	l6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if g2 == 0 {
		goto c6
	}
	l7 = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, E, g1)
	a = m.M
	T = l7
c7:
	if T == 0 {
		br = cA
		bs = cz
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto bd
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	g5 = Fn4232(m, d, T)
	a = m.M
	if cB <= g5 {
		goto bR
	}
	U = cB
	V = d
	W = T
	X = e
	Y = cz
	goto c
b1:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aJ = lz - lA
	goto an
am:
	gf = 0
	ly = m.Env.PyObject_RichCompare(m, d, ai, int32(4))
	a = m.M
	gg = Fn4224(m, ly)
	a = m.M
	if gf <= gg {
		gi = gg
		goto b5
	}
	f = gf
	g = d
	h = b
	i = e
	j = 942
	k = 0
	goto a
bZ:
	f8 = 3
	cq = aH & f8
	f9 = cp & f8
	if !(uint32(cq) <= uint32(f9)) {
		bl = -1
		goto I
	}
	if !(uint32(f9) <= uint32(cq)) {
		bl = 1
		goto I
	}
	ga = 3
	gb = int32(uint32(aH) >> (uint(ga) % 32))
	gc = (gb - int32(uint32(cp)>>(uint(ga)%32))) * (1 - cq)
	if gc != 0 {
		bl = gc
		goto I
	}
	aI = gb
	goto b0
b3:
	gh = 0 - aJ
	goto b4
b6:
	lE = m.Env.PyObject_GetAttr(m, c, gj)
	a = m.M
	S = lE
	goto b7
b9:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto c8
	}
	lJ = m.G22
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, gv, lK)
	a = m.M
	if lL == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gw = Fn4134(m, cv)
	a = m.M
	if gw == 0 {
		goto aa
	}
	J = gw
	goto ap
ca:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto c9
	}
	lO = m.G22
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_GivenExceptionMatches(m, gz, lP)
	a = m.M
	if lQ == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gA = Fn4134(m, cw)
	a = m.M
	if gA == 0 {
		goto ac
	}
	D = gA
	goto aq
cb:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gB {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = gB + 1
da:
	gC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gC {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gC + 1
db:
	gD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gD {
		goto be
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gE
	if gE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	aM = cx
	gF = b + 64
	aj = cy
	gG = 3
	goto cc
cd:
	gO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gO {
		goto bf
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gP
	if gP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, lW, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bh
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	gU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gU {
		goto bi
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gV
	if gV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bi:
	if aO == 0 {
		gW = 0
		f = gW
		g = d
		h = b
		i = e
		j = 943
		k = gW
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gX {
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gY
	if gY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
c4:
	l4 = m.Env.PyObject_GetAttr(m, c, gZ)
	a = m.M
	E = l4
	goto c5
c6:
	l8 = m.Env.PyObject_GetAttr(m, E, g1)
	a = m.M
	T = l8
	goto c7
bS:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
dc:
	hL = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[87])))
	cI = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[88])))
	mq = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mp, cI, mq)
	a = m.M
	if bn == 0 {
		goto dd
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hM + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
df:
	hQ = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[87])))
	cJ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[89])))
	mv = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cJ, mv)
	a = m.M
	if aU == 0 {
		goto dg
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hR {
		G = aU
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hR + 1
	G = aU
bj:
	mz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mA = m.G12
	if mz == mA {
		goto dh
	}
	an = 0
	aV = G
	hY = b + 68
	hZ = -2147483646
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mC
	ao = Fn4130(m, aV, hY, hZ)
	a = m.M
	if an == 0 {
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h0 {
		goto O
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h1
	if h1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	h2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h2 {
		goto bk
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h3
	if h3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	h4 = 947
	if ao == 0 {
		il = h4
		goto bl
	}
	h5 = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = Fn4233(m, bo, ao, h5)
	a = m.M
	if ap != 0 {
		goto dj
	}
	cN = h5
	cO = d
	cP = ao
	cQ = e
	cR = h4
	cS = c
	cT = 0
	goto G
bU:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto dk
	}
	mb = m.G22
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, hi, mc)
	a = m.M
	if md == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	hj = Fn4134(m, cC)
	a = m.M
	if hj == 0 {
		goto ad
	}
	K = hj
	goto ah
bV:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto dl
	}
	mg = m.G22
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, hm, mh)
	a = m.M
	if mi == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	hn = Fn4134(m, cD)
	a = m.M
	if hn == 0 {
		goto af
	}
	F = hn
	goto ai
bW:
	cE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ho {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ho + 1
dm:
	hp = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hp {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hp + 1
dn:
	hq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hq {
		goto bm
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hr
	if hr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	al = cF
	aR = cE
	hs = b + 64
	ht = 3
	goto bX
bY:
	hz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hz {
		goto bn
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hA
	if hA != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	hB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hB {
		goto bo
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hC
	if hC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[113])))
	hD = 0
	bm = m.Env.PyObject_VectorcallMethod(m, mo, b+64, int32(-2147483645), hD)
	a = m.M
	if aT == hD {
		goto P
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hE {
		goto P
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hF
	if hF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hG {
		goto bp
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hH
	if hH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bp:
	if bm == 0 {
		bt = d
		bu = cG
		goto n
	}
	cH = 0
	hI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hI {
		z = cH
		A = d
		B = e
		goto b
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hJ
	if hJ != 0 {
		z = cH
		A = d
		B = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	z = cH
	A = d
	B = e
	goto b
bq:
	f = im
	g = d
	h = b
	i = e
	j = in
	k = c
	goto a
bl:
	im = 0
	in = il
	goto bq
Q:
	il = 947
	goto bl
dd:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto br
	}
	mr = m.G22
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, hN, ms)
	a = m.M
	if mt != 0 {
		goto do
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	im = hO
	in = 947
	goto bq
br:
	hP = Fn4134(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hP
	if hP == 0 {
		goto Q
	}
	goto df
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
dg:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dp
	}
	mw = m.G22
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, hS, mx)
	a = m.M
	if my == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hT = Fn4134(m, cJ)
	a = m.M
	if hT == 0 {
		goto Q
	}
	G = hT
	goto bj
dh:
	cK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hU {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hU + 1
dq:
	hV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hV {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = hV + 1
dr:
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hW {
		goto bs
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bs:
	an = cL
	aV = cK
	hY = b + 64
	hZ = 3
	goto di
dj:
	h6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bt:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h9 {
		goto bu
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ia
	if ia != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bu:
	aW = Fn4233(m, ap, e, 0)
	a = m.M
	if aW == 0 {
		c5 = h8
		c6 = d
		c7 = ap
		c8 = 947
		c9 = e
		da = c
		goto E
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ib {
		goto bv
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ic
	if ic != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, mE, b+64, int32(-2147483646), int32(0))
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < id {
		goto bw
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ie
	if ie != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	ig = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ig {
		goto bx
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ih
	if ih != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bx:
	if bp == 0 {
		ii = 0
		f = ii
		g = d
		h = b
		i = e
		j = 947
		k = ii
		goto a
	}
	cM = 0
	ij = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ij {
		z = cM
		A = d
		B = e
		goto b
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ik
	if ik != 0 {
		z = cM
		A = d
		B = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	z = cM
	A = d
	B = e
	goto b
bQ:
	iy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iy {
		goto by
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iz
	if iz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		ar = z
		as = A
		at = iA
		Q = b
		au = B
		goto V
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	ar = z
	as = A
	at = iC
	Q = b
	au = B
	goto V
}
func Fn4438(m *base.Module) int32 {
	a := m.M
	var o, b, f, p, g, h, q, i, c, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, j, d, b5, b6, k, e, b7, b8, l, n int32
	o = m.G0
	b = o - 624
	m.G0 = b
	f = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117]))) = i
	if i == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b4
	j = m.Env.PyTuple_FromArray(m, b, int32(153))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274]))) = k
	if k == 0 {
		goto a
	}
	e = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 624
	return n
}
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h4, b, bM, h5, aO, cS, bN, cT, bO, cU, bP, cV, bQ, cW, h6, h7 int32
	var bR, cX, bS, cY, bT, cZ, bU, c0, aP, h8, h9, ia, ib, ic, c1, c2 int32
	var bV, c3, bW, id, c4, c5, bX, V, W, ie, ig, ih, ii, c6, c7, aQ int32
	var v, o, p, q, c8, ij, ik, c9, il, da, im, in, k, bY, io, ip int32
	var db, dc, dd, de, aR, bZ, df, iq, dg, ir, b0, X, dh, b1, di, is int32
	var Y, dj, am, it, dk, iu, b2, dl, b3, dm, dn, b4, aS, b5, do, iv int32
	var iw, ix, Z, dp, dq, dr, ds, dt, iy, du, iz, iA, aT, aU, dv, dw int32
	var dx, dy, an, dz, aa, dA, dB, b6, dC, dD, dE, dF, dG, iB, iC, dH int32
	var iD, dI, iE, c, B, iF, b7, J, iG, dJ, ao, dK, aV, dL, iH, R int32
	var i, l, iI, dM, iJ, dN, iK, iL, u, dO, iM, iN, aW, dP, b8, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, b9, iO, iP int32
	var iQ, iR, ap, d4, d5, ab, d6, C, aq, iS, aX, aY, iT, aZ, K, L int32
	var iU, d7, iV, iW, iX, iY, iZ, ca, d8, cb, d9, i0, ea, cc, eb, i1 int32
	var i2, cd, i3, a0, i4, D, ec, i5, N, i6, ed, i7, i8, i9, ja, jb int32
	var ce, ee, cf, ef, jc, eg, cg, eh, jd, je, ch, jf, ci, jg, E, jh int32
	var F, ji, ei, jj, jk, jl, jm, jn, ej, cj, ek, el, ck, em, jo, en int32
	var cl, eo, jp, ar, ep, jq, cm, eq, j, er, jr, js, jt, cn, ju, jv int32
	var es, jw, et, eu, co, ev, ew, cp, ex, ey, ez, jx, eA, eB, eC, eD int32
	var eE, cq, eF, as, eG, cr, eH, a1, eI, eJ, jy, jz, jA, jB, jC, jD int32
	var eK, d, eL, jE, jF, eM, jG, eN, eO, cs, eP, eQ, ct, eR, eS, jH int32
	var cu, a2, cv, eT, cw, eU, jI, eV, cx, eW, jJ, at, eX, eY, jK, eZ int32
	var jL, e0, jM, jN, e1, jO, e2, jP, e3, e4, cy, e5, e6, cz, e7, e8 int32
	var e9, fa, a3, jQ, ac, jR, a4, fb, fc, fd, fe, ff, fg, cA, S, au int32
	var fh, G, cB, jS, fi, fj, cC, fk, av, fl, cD, fm, ad, ae, cE, fn int32
	var fo, fp, a5, fq, fr, fs, ft, fu, fv, af, a6, a7, jT, jU, a8, fw int32
	var fx, fy, fz, a9, ba, bb, bc, bd, be, fA, fB, aw, ax, ay, az, aA int32
	var aB, aC, ag, O, fC, bf, fD, fE, fF, fG, aD, fH, fI, fJ, jV, fK int32
	var fL, fM, fN, H, cF, fO, fP, jW, jX, ah, fQ, jY, cG, fR, cH, fS int32
	var fT, cI, fU, fV, fW, fX, fY, cJ, cK, cL, w, T, fZ, f0, bg, f1 int32
	var f2, f3, f4, f5, f6, f7, x, y, bh, jZ, f8, j0, f9, j1, j2, r int32
	var ga, gb, j3, j4, aE, gc, cM, gd, ge, gf, gg, gh, gi, gj, bi, gk int32
	var gl, gm, gn, gp, gq, gr, ai, bj, bk, j5, j6, bl, gs, gt, gu, gv int32
	var gw, gx, U, gy, bm, gz, gA, gB, gC, gD, gE, bn, gF, gG, gH, bo int32
	var gI, gJ, gK, bp, gL, gM, aF, cN, gN, j7, j8, j9, ka, aG, gO, gP int32
	var aj, gQ, I, cO, kb, gR, gS, gT, cP, gU, aH, gV, cQ, gW, z, A int32
	var bq, kc, gX, kd, gY, ke, kf, s, gZ, g0, kg, kh, aI, g1, cR, g2 int32
	var g3, g4, g5, g6, g7, g8, br, g9, ha, hb, hc, hd, he, hf, ak, bs int32
	var bt, ki, kj, bu, hg, hh, hi, hj, hk, hl, al, hm, bv, hn, ho, hp int32
	var hq, hr, hs, bw, ht, hu, hv, bx, hw, hx, hy, by, hz, hA, bz, f int32
	var g, h, bA, hB, hC, P, Q, aJ, bB, hD, hE, bC, hF, hG, hH, aK int32
	var hI, hJ, n, t, e, hK, hL, bD, hM, hN, bE, hO, hP, bF, hQ, hR int32
	var bG, hS, hT, aL, bH, kk, kl, km, bI, hU, hV, bJ, hW, hX, bK, hY int32
	var hZ, bL, h0, h1, h2, aM, aN int32
	var h3, kn, ko int64
	_, _, _, _, _, _ = ia, jR, jU, j6, kj, km
	h4 = m.G0
	b = h4 - 160
	m.G0 = b
	h3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h3
	bM = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h5
	kn = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ko
	if l3 == 0 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto i
	}
	if aO == 0 {
		goto aC
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bm
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 87656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + 27635
	h8 = m.G15
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, aP+124861, b)
	a = m.M
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bJ == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
u:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK == 0 {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hY {
		goto v
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hZ
	if hZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bL == 0 {
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h0 {
		goto w
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h1
	if h1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
w:
	h2 = m.G1
	Fn4666(m, h2+87561, 32, h2+3647)
	a = m.M
	aM = 0
	aN = b
k:
	m.G0 = aN + 160
	return aM
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bI == 0 {
		goto j
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hU {
		goto j
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hV
	if hV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH + 87656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH + 27635
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bH+124861, b+32)
	a = m.M
	goto i
bp:
	aL = W + 2
	goto d
bq:
	aL = W + 3
	goto d
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c8 + 1
br:
	ij = m.G5
	if v != ij {
		goto bs
	}
	ik = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[280])))
	il = *(*int32)(unsafe.Add(a, uint32(o)+4))
	da = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if da == 0 {
		goto bt
	}
	im = m.T0[da].(func(*base.Module, int32, int32) int32)(m, o, c9)
	a = m.M
	k = im
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	if k != 0 {
		goto bv
	}
	P = p
	Q = 0
	aJ = 37
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bB == 0 {
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hD {
		goto x
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hE
	if hE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bC == 0 {
		goto y
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hF {
		goto y
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hG
	if hG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	hH = m.G1
	Fn4666(m, hH+87561, aJ, hH+3647)
	a = m.M
	aK = 0
	if Q == aK {
		n = aK
		t = P
		e = b
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hI {
		n = aK
		t = P
		e = b
		goto b
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hJ
	if hJ != 0 {
		n = aK
		t = P
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = aK
	t = P
	e = b
b:
	hK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hK {
		goto aG
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hL
	if hL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if bD == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if bE == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if bF == 0 {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hQ {
		goto B
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hR
	if hR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if bG == 0 {
		aM = n
		aN = e
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hS {
		aM = n
		aN = e
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hT
	if hT != 0 {
		aM = n
		aN = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aM = n
	aN = e
	goto k
aH:
	c1 = 0
	c2 = (c1 - l2) & 3
	if c2 == c1 {
		bX = l2
		goto bw
	}
	bV = b + 96 + l2<<2
	c3 = c2
	bW = l2
bx:
	id = *(*int32)(unsafe.Add(a, uint32(bV)))
	if id == 0 {
		aL = bW
		goto d
	}
	c4 = bW + 1
	c5 = c3 + -1
	if c5 != 0 {
		bV = bV + 4
		c3 = c5
		bW = c4
		goto bx
	}
	bX = c4
bw:
	if uint32(l2+-1) < 3 {
		goto l
	}
	V = b + 96 + bX<<2
	W = bX
by:
	ie = *(*int32)(unsafe.Add(a, uint32(V)))
	if ie == 0 {
		aL = W
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ig != 0 {
		goto bz
	}
	aL = W + 1
	goto d
bm:
	ib = m.G1
	ic = Fn4717(m, l3, cS, b+64, b+96, l2, aO, ib+87656)
	a = m.M
	if ic < 0 {
		goto i
	}
	goto aH
aC:
	if l2 != 4 {
		goto bo
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cY + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cZ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c0 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	goto l
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cW + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	h6 = m.G1
	h7 = Fn4717(m, l3, cS, b+64, b+96, l2, aO, h6+87656)
	a = m.M
	if h7 < 0 {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto aH
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cV + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	goto aD
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cU + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	goto aE
bn:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cT {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cT + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	goto aF
bz:
	ih = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if ih == 0 {
		goto bp
	}
	ii = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if ii == 0 {
		goto bq
	}
	c6 = 4
	c7 = W + c6
	if c7 != c6 {
		V = V + 16
		W = c7
		goto by
	}
	goto l
a:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA == 0 {
		P = f
		Q = g
		aJ = h
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hB {
		P = f
		Q = g
		aJ = h
		goto m
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hC
	if hC != 0 {
		P = f
		Q = g
		aJ = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	P = f
	Q = g
	aJ = h
	goto m
aI:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gN
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j8
	j9 = m.G6
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	aG = Fn4659(m, ka, b+68, -2147483647)
	a = m.M
	if aG == gN {
		goto C
	}
	Fn4724(m, aG)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gO {
		goto C
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gP
	if gP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	if I == cO {
		goto bI
	}
	kb = m.G5
	if I != kb {
		goto bJ
	}
bI:
	gR = 0
	if I == gR {
		goto D
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gS {
		goto D
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT
	if gT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	gW = 0
	z = gW
	A = gW
	bq = gR
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	Fn4729(m, aj, b+148, b+144, b+140)
	a = m.M
	kc = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[280])))
	kd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if gY == 0 {
		goto bL
	}
	ke = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, o, gX)
	a = m.M
	s = ke
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if s == 0 {
		goto aJ
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gZ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = gZ + 1
bN:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aI = m.Env.PyObject_VectorcallMethod(m, kh, b+64, int32(-2147483647), g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto E
	}
	cR = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		g3 = cR
		goto bO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g2 {
		goto E
	}
	g3 = g2
bO:
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g4
	if g4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	if aI == g5 {
		goto aJ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g6 {
		goto aK
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g7
	if g7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aK:
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	br = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bq
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g9
	if br == g9 {
		goto F
	}
	ha = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ha {
		goto F
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hb
	if hb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hc {
		goto G
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hd
	if hd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if z == 0 {
		goto H
	}
	he = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < he {
		goto H
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hf
	if hf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bt == 0 {
		goto aL
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if ki == ak {
		goto aL
	}
	kj = m.Env.PyException_SetTraceback(m, bt, ak)
	a = m.M
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bt
	if bu == 0 {
		goto I
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hg {
		goto I
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hh
	if hh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
I:
	if bs == 0 {
		goto J
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hi {
		goto J
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hj
	if hj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hk {
		goto K
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hl
	if hl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
	f = p
	g = cN
	h = 39
	goto a
bs:
	iy = m.G5
	if p != iy {
		c = p
		goto aM
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bP:
	iz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iA = m.G12
	if iz == iA {
		goto bQ
	}
	an = v
	dz = b + 68
	aa = 0
	dA = -2147483648
bR:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	b6 = Fn4659(m, an, dz, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	if aa == dB {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto aN
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	iB = m.G5
	if b6 != 0 {
		goto bS
	}
	f = iB
	g = dE
	h = 47
	goto a
bt:
	in = m.Env.PyObject_GetAttr(m, o, c9)
	a = m.M
	k = in
	goto bu
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	io = m.G14
	if bY == io {
		goto bT
	}
	ip = m.G13
	if bY != ip {
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if db < 1073741824 {
		goto bV
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dc
	Y = k
	dj = bY
	am = dc
bW:
	it = m.G14
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dj != it {
		goto bX
	}
	if am < dk {
		goto bY
	}
	Z = Y
M:
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dp {
		goto aO
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dq
	if dq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dr = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ds {
		n = dr
		t = p
		e = b
		goto b
	}
	dt = m.G17
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds + 1
	n = dt
	t = p
	e = b
	goto b
bZ:
	b5 = m.T0[b1].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b5
	if b5 != 0 {
		cN = b5
		goto aI
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		Z = X
		goto M
	}
	iv = m.G25
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = Fn4723(m, do, iw)
	a = m.M
	if ix != 0 {
		goto b0
	}
	f = p
	g = 0
	h = 37
	goto a
aP:
	if 1073741823 < b0 {
		goto aQ
	}
	di = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if b1 != 0 {
		goto bZ
	}
	is = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	dj = is
	am = dh
	goto bW
bU:
	aR = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	bZ = 0
	df = 37
	if aR == bZ {
		f = p
		g = bZ
		h = df
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	if dg == 0 {
		f = p
		g = bZ
		h = df
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = ir
	X = aR
	dh = -1
	b1 = dg
	goto aP
bV:
	dd = db + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dd
	de = 0
	b0 = dd
	X = k
	dh = de
	b1 = de
	goto aP
N:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	cN = aS
	goto aI
aR:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dn + 1
	aS = b4
	goto N
bX:
	if am < dk {
		goto b1
	}
	Z = Y
	goto M
bY:
	iu = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(iu+am<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dl < 1073741824 {
		dn = dl
		b4 = b2
		goto aR
	}
	aS = b2
	goto N
b1:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y+am<<2+16)))
	dm = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dm {
		aS = b3
		goto N
	}
	dn = dm
	b4 = b3
	goto aR
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	Z = X
	goto M
aM:
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(B)+92))
	b7 = iF
b2:
	J = *(*int32)(unsafe.Add(a, uint32(b7)))
	if J == 0 {
		goto b3
	}
	iG = m.G5
	if J != iG {
		goto b4
	}
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dJ != 0 {
		b7 = dJ
		goto b2
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	R = ao
	i = ao
	l = ao
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	iI = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[280])))
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dN == 0 {
		goto b6
	}
	iK = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, o, dM)
	a = m.M
	u = iK
b7:
	if u == 0 {
		goto aS
	}
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dO + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aW = m.Env.PyObject_VectorcallMethod(m, iN, b+64, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if dP < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
O:
	if aW == 0 {
		goto aS
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dT {
		goto aT
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dU
	if dU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aT:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dV
	if l == dV {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		goto P
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dY
	if R == dY {
		goto Q
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto Q
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1
	if i == d1 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iP
	iQ = m.G6
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ap = Fn4659(m, iR, b+68, -2147483647)
	a = m.M
	if ap == b9 {
		goto S
	}
	Fn4724(m, ap)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	C = *(*int32)(unsafe.Add(a, uint32(d6)))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	if C == aq {
		goto ca
	}
	iS = m.G5
	if C != iS {
		goto cb
	}
ca:
	if C != 0 {
		goto cc
	}
T:
	f7 = 0
	x = f7
	y = f7
	bh = aq
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	Fn4729(m, ab, b+136, b+132, b+128)
	a = m.M
	jZ = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[280])))
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if f9 == 0 {
		goto ce
	}
	j1 = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, o, f8)
	a = m.M
	r = j1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	if r == 0 {
		goto aU
	}
	ga = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ga {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ga + 1
cg:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aE = m.Env.PyObject_VectorcallMethod(m, j4, b+64, int32(-2147483647), gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if gc < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
U:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gg
	if aE == gg {
		goto aU
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bh
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gk
	if bi == gk {
		goto V
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gl {
		goto V
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gm
	if gm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
V:
	if y == 0 {
		goto W
	}
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		goto W
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if x == 0 {
		goto X
	}
	gq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gq {
		goto X
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gr
	if gr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk == 0 {
		goto aW
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if j5 == ai {
		goto aW
	}
	j6 = m.Env.PyException_SetTraceback(m, bk, ai)
	a = m.M
aW:
	bl = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = bk
	if bl == 0 {
		goto Y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gs {
		goto Y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gt
	if gt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	if bj == 0 {
		goto Z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gu {
		goto Z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv
	if gv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Z:
	if ai == 0 {
		goto aa
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gw {
		goto aa
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gx
	if gx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aa:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	f = c
	g = U
	h = 72
	goto a
bQ:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dv {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dv + 1
ci:
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dw + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto aX
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aX:
	an = aU
	dz = b + 64
	aa = aT
	dA = 1
	goto bR
bS:
	iC = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < dH {
		goto aY
	}
	iD = m.G5
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = dI
	if dI != 0 {
		goto aY
	}
	iE = m.G5
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c = b6
	goto aM
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dK + 1
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	dL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dL + 1
cl:
	iH = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	R = J
	i = iH
	l = aV
	goto b5
b6:
	iL = m.Env.PyObject_GetAttr(m, o, dM)
	a = m.M
	u = iL
	goto b7
c:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = R
	if bg == fZ {
		goto ab
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f1 {
		goto ab
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f2
	if f2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ab:
	if l == 0 {
		goto ac
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f3 {
		goto ac
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f4
	if f4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	if i == 0 {
		n = w
		t = c
		e = b
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f5 {
		n = w
		t = c
		e = b
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	if f6 != 0 {
		n = w
		t = c
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = w
	t = c
	e = b
	goto b
ad:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	w = cJ
	T = cL
	goto c
n:
	fN = m.G1
	Fn4666(m, fN+87561, 49, fN+3647)
	a = m.M
	Fn4729(m, B, b+152, b+156, b+124)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		fP = cF
		goto cm
	}
	fO = cF + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = fO
	fP = fO
cm:
	jW = m.G18
	jX = m.G17
	if H == c {
		goto cn
	}
	ah = jW
co:
	fQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fQ {
		cG = fP
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fQ + 1
	jY = *(*int32)(unsafe.Add(a, uint32(H)))
	cG = jY
cp:
	if 1073741823 < cG {
		goto aZ
	}
	fR = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fS = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fS {
		goto a0
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fT
	if fT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fU = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fU {
		goto a1
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fV
	if fV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if fW <= 1073741823 {
		goto cq
	}
	w = ah
	T = b + 112
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	jV = m.G17
	if fJ <= 1073741823 {
		goto cr
	}
	w = jV
	T = b + 140
	goto c
f:
	fC = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = R
	if bf == 0 {
		goto ae
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fD {
		goto ae
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fE
	if fE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	if l == 0 {
		goto af
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto af
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	if fG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	aD = 0
	if i == aD {
		f = c
		g = aD
		h = O
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fH {
		f = c
		g = aD
		h = O
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fI
	if fI != 0 {
		f = c
		g = aD
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = c
	g = aD
	h = O
	goto a
g:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = ag
	*(*int32)(unsafe.Add(a, uint32(aC))) = ag
	*(*int32)(unsafe.Add(a, uint32(aA))) = ag
	*(*int32)(unsafe.Add(a, uint32(ay))) = ag
	*(*int32)(unsafe.Add(a, uint32(ax))) = ag
	*(*int32)(unsafe.Add(a, uint32(aw))) = ag
	O = az
	goto f
o:
	eK = m.G1
	Fn4666(m, eK+87561, 49, eK+3647)
	a = m.M
	Fn4729(m, B, b+124, b+156, b+152)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
cs:
	if d != c {
		goto ct
	}
	jE = Fn4731(m, d, aQ)
	a = m.M
	if jE != -1 {
		goto cu
	}
	S = 56
ag:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(au)+92))
	G = *(*int32)(unsafe.Add(a, uint32(fh)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(fh))) = cB
	if G == cB {
		goto cv
	}
	jS = m.G5
	if G != jS {
		goto cw
	}
cv:
	if G == 0 {
		goto ah
	}
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	fm = 0
	ad = fm
	ae = fm
	cE = cB
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	Fn4729(m, au, b+112, b+116, b+120)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto a2
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	fp = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = cE
	if a5 == 0 {
		goto ai
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto ai
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	if ae == 0 {
		goto aj
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fs {
		goto aj
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ft
	if ft != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	if ad == 0 {
		goto ak
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fu {
		goto ak
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fv
	if fv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto a3
	}
	jT = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if jT == af {
		goto a3
	}
	jU = m.Env.PyException_SetTraceback(m, a7, af)
	a = m.M
a3:
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	*(*int32)(unsafe.Add(a, uint32(au)+88)) = a7
	if a8 == 0 {
		goto al
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fw {
		goto al
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fx
	if fx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
al:
	if a6 == 0 {
		goto am
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
am:
	a9 = b + 140
	ba = b + 144
	bb = b + 148
	bc = b + 120
	bd = b + 116
	be = b + 112
	if af == 0 {
		aw = a9
		ax = ba
		ay = bb
		az = S
		aA = bc
		aB = bd
		aC = be
		goto g
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		aw = a9
		ax = ba
		ay = bb
		az = S
		aA = bc
		aB = bd
		aC = be
		goto g
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		aw = a9
		ax = ba
		ay = bb
		az = S
		aA = bc
		aB = bd
		aC = be
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aw = a9
	ax = ba
	ay = bb
	az = S
	aA = bc
	aB = bd
	aC = be
	goto g
a4:
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn4732(m, a1, b+120, b+116, b+112)
	a = m.M
	Fn4729(m, a1, b+140, b+144, b+148)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eI {
		goto a5
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eJ
	if eJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4733(m, a1, jy, jz, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4730(m, a1, jB, jC, jD)
	a = m.M
	aw = b + 112
	ax = b + 116
	ay = b + 120
	az = eH
	aA = b + 148
	aB = b + 144
	aC = b + 140
	goto g
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + 1
cy:
	as = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if as != 0 {
		goto cz
	}
	cr = 0
a6:
	x = cr
	y = cq
	bh = C
	goto cd
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto T
aS:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(B)+88))
	iT = m.G25
	aZ = 49
	if aY == aX {
		O = aZ
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	L = *(*int32)(unsafe.Add(a, uint32(iT)))
	if K == L {
		goto n
	}
	iU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if d7&67108864 == 0 {
		goto cA
	}
	iV = Fn4728(m, K, L)
	a = m.M
	cd = iV
a7:
	if cd != 0 {
		goto n
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	a0 = i3
cB:
	if a0 == 0 {
		O = aZ
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	D = i4
	ec = a0
cC:
	i5 = m.G6
	N = *(*int32)(unsafe.Add(a, uint32(i5)))
	if D == N {
		goto o
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if ed&67108864 == 0 {
		goto cD
	}
	i7 = Fn4728(m, D, N)
	a = m.M
	ch = i7
a8:
	if ch != 0 {
		goto o
	}
	jf = *(*int32)(unsafe.Add(a, uint32(B)+88))
	ci = jf
cE:
	if ci == 0 {
		O = aZ
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	E = jg
cF:
	jh = m.G58
	F = *(*int32)(unsafe.Add(a, uint32(jh)))
	if E == F {
		goto cG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	if ei&67108864 == 0 {
		goto cH
	}
	jj = Fn4728(m, E, F)
	a = m.M
	cm = jj
a9:
	if cm == 0 {
		O = aZ
		goto f
	}
cG:
	eq = m.G1
	Fn4666(m, eq+87561, 49, eq+3647)
	a = m.M
	Fn4729(m, B, b+152, b+156, b+124)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+156))
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
cI:
	if j == c {
		goto cJ
	}
	jr = m.Env.PyThreadState_Get(m)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4730(m, jr, js, j, jt)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	eH = 68
	goto a4
b9:
	b8 = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dR = b8
cL:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto O
cK:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto O
	}
	dR = dQ
	goto cL
cA:
	iW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+84))
	if -1 < iX {
		goto p
	}
	if -1 < d7 {
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if iY&1073741824 == 0 {
		goto p
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if iZ&64 == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if ca == 0 {
		goto cM
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if d8 < 1 {
		D = K
		ec = aY
		goto cC
	}
	cb = ca + 16
	d9 = d8
cN:
	i0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if i0 == L {
		goto n
	}
	ea = d9 + -1
	if ea == 0 {
		a0 = aY
		goto cB
	}
	cb = cb + 4
	d9 = ea
	goto cN
p:
	i2 = m.Env.PyErr_GivenExceptionMatches(m, K, L)
	a = m.M
	cd = i2
	goto a7
cM:
	cc = K
cO:
	if cc == 0 {
		goto cP
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if eb == L {
		goto n
	}
	cc = eb
	goto cO
cP:
	i1 = m.G24
	cd = base.B2i32(L == i1)
	goto a7
cD:
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+84))
	if -1 < i9 {
		goto q
	}
	if -1 < ed {
		goto q
	}
	ja = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if ja&1073741824 == 0 {
		goto q
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if jb&64 == 0 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if ce == 0 {
		goto cQ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if ee < 1 {
		E = D
		goto cF
	}
	cf = ce + 16
	ef = ee
cR:
	jc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if jc == N {
		goto o
	}
	eg = ef + -1
	if eg == 0 {
		ci = ec
		goto cE
	}
	cf = cf + 4
	ef = eg
	goto cR
q:
	je = m.Env.PyErr_GivenExceptionMatches(m, D, N)
	a = m.M
	ch = je
	goto a8
cQ:
	cg = D
cS:
	if cg == 0 {
		goto cT
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cg)+128))
	if eh == N {
		goto o
	}
	cg = eh
	goto cS
cT:
	jd = m.G24
	ch = base.B2i32(N == jd)
	goto a8
cH:
	jk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if -1 < jl {
		goto r
	}
	if -1 < ei {
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if jm&1073741824 == 0 {
		goto r
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if jn&64 == 0 {
		goto r
	}
	ej = 1
	if E == F {
		ar = ej
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if cj == 0 {
		goto cU
	}
	ek = 0
	el = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if el < 1 {
		ar = ek
		goto h
	}
	ck = cj + 16
	em = el
cV:
	jo = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jo == F {
		goto cW
	}
	en = em + -1
	if en == 0 {
		ar = ek
		goto h
	}
	ck = ck + 4
	em = en
	goto cV
r:
	jq = m.Env.PyErr_GivenExceptionMatches(m, E, F)
	a = m.M
	cm = jq
	goto a9
ba:
	cm = ep
	goto a9
h:
	ep = ar
	goto ba
cU:
	cl = E
cX:
	if cl == 0 {
		goto cY
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eo != F {
		cl = eo
		goto cX
	}
	ar = ej
	goto h
cW:
	ep = 1
	goto ba
cY:
	jp = m.G24
	ar = base.B2i32(F == jp)
	goto h
cJ:
	ju = Fn4731(m, j, aQ)
	a = m.M
	if ju == -1 {
		eH = 69
		goto a4
	}
	jv = m.G17
	es = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < es {
		goto cZ
	}
	jw = m.G17
	*(*int32)(unsafe.Add(a, uint32(jw))) = es + 1
cZ:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto bb
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ev = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ev {
		goto bc
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ew
	if ew != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ex = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ex {
		goto bd
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ey
	if ey != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	jx = m.G17
	if !(ez <= 1073741823) {
		w = jx
		T = b + 112
		goto c
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	eB = b + 112
	eC = m.G17
	if eA == 0 {
		cJ = eC
		cK = j
		cL = eB
		goto ad
	}
	w = eC
	T = eB
	goto c
cz:
	eG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eG {
		cr = as
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eG + 1
	cr = as
	goto a6
s:
	fa = m.Env.PyThreadState_Get(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jQ == ac {
		goto c0
	}
	jR = m.Env.PyException_SetTraceback(m, d, ac)
	a = m.M
c0:
	a4 = *(*int32)(unsafe.Add(a, uint32(fa)+88))
	*(*int32)(unsafe.Add(a, uint32(fa)+88)) = d
	if a4 == 0 {
		goto an
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fb {
		goto an
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	if a3 == 0 {
		goto ao
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ao:
	if ac == 0 {
		goto ap
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	S = 63
	goto ag
be:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	goto e
ct:
	jH = m.G25
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(jH)))
	if cu == a2 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+172))
	if cv == 0 {
		goto c1
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if eT < 1 {
		goto s
	}
	cw = cv + 16
	eU = eT
c2:
	jI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jI == a2 {
		goto t
	}
	eV = eU + -1
	if eV == 0 {
		goto s
	}
	cw = cw + 4
	eU = eV
	goto c2
cu:
	jF = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < eM {
		goto c3
	}
	jG = m.G17
	*(*int32)(unsafe.Add(a, uint32(jG))) = eM + 1
c3:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto bf
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eP {
		goto bg
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = eQ
	if eQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eR {
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = eS
	if eS == 0 {
		e9 = ct
		goto be
	}
	goto e
t:
	at = Fn4734(m, d)
	a = m.M
	if at != 0 {
		goto c4
	}
	S = 60
	goto ag
c1:
	cx = cu
c5:
	if cx == 0 {
		goto c6
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if eW != a2 {
		cx = eW
		goto c5
	}
	goto t
c6:
	jJ = m.G24
	if a2 != jJ {
		goto s
	}
	goto t
c4:
	eX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eX {
		goto bh
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eY
	if eY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bh:
	if at != c {
		goto s
	}
	jK = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[285])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if e0 == 0 {
		goto c7
	}
	jM = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, aQ)
	a = m.M
	e1 = jM
c8:
	if 0 <= e1 {
		goto c9
	}
	S = 61
	goto ag
c7:
	jN = m.Env.PyObject_SetAttr(m, c, eZ, aQ)
	a = m.M
	e1 = jN
	goto c8
c9:
	jO = m.G17
	e2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < e2 {
		goto da
	}
	jP = m.G17
	*(*int32)(unsafe.Add(a, uint32(jP))) = e2 + 1
da:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto bi
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e5 {
		goto bj
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = e6
	if e6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < e7 {
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = e8
	if e8 != 0 {
		goto e
	}
	e9 = cz
	goto be
cw:
	cC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fk {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fk + 1
db:
	av = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if av != 0 {
		goto dc
	}
	cD = 0
bk:
	ad = cD
	ae = cC
	cE = G
	goto cx
dc:
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fl {
		cD = av
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fl + 1
	cD = av
	goto bk
cr:
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	fL = b + 140
	fM = m.G17
	if fK == 0 {
		cJ = fM
		cK = d
		cL = fL
		goto ad
	}
	w = fM
	T = fL
	goto c
cn:
	ah = jX
	goto co
cq:
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	fY = b + 112
	if fX != 0 {
		w = ah
		T = fY
		goto c
	}
	cJ = ah
	cK = H
	cL = fY
	goto ad
ce:
	j2 = m.Env.PyObject_GetAttr(m, o, f8)
	a = m.M
	r = j2
	goto cf
aU:
	gy = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = bh
	if bm == 0 {
		goto aq
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gz {
		goto aq
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gA
	if gA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto ar
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	if x == 0 {
		goto as
	}
	gD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gD {
		goto as
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gE
	if gE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn == 0 {
		goto at
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gF {
		goto at
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gG
	if gG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bo == gH {
		goto au
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gI {
		goto au
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ
	if gJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gK
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp == gK {
		goto av
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto av
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
av:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	f = c
	g = aF
	h = 74
	goto a
ch:
	cM = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ge = cM
de:
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gf
	if gf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto U
dd:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gd {
		goto U
	}
	ge = gd
	goto de
bJ:
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gU {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gU + 1
df:
	aH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aH != 0 {
		goto dg
	}
	cQ = 0
bl:
	z = cQ
	A = cP
	bq = I
	goto bK
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gV {
		cQ = aH
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gV + 1
	cQ = aH
	goto bl
bL:
	kf = m.Env.PyObject_GetAttr(m, o, gX)
	a = m.M
	s = kf
	goto bM
aJ:
	hm = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bq
	if bv == 0 {
		goto aw
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hn {
		goto aw
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ho
	if ho != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aw:
	if A == 0 {
		goto ax
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		goto ax
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if z == 0 {
		goto ay
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hr {
		goto ay
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	if hs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bw == 0 {
		goto az
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ht {
		goto az
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hu
	if hu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
az:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hv
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx == hv {
		goto aA
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hw {
		goto aA
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hx
	if hx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aA:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hy
	by = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if by == hy {
		goto aB
	}
	hz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hz {
		goto aB
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hA
	if hA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aB:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	f = p
	g = cN
	h = 41
	goto a
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, ip, b, iq, bU, bV, dl, ir, is, al, bc, it, iu, iv, bd, dm int32
	var aa, dn, iw, ix, do, be, iy, iz, iA, dp, dq, bW, l, dr, e, bX int32
	var ds, bf, iB, iC, dt, iD, iE, d, bY, du, dv, iF, dw, iG, iH, bZ int32
	var iI, iJ, dx, iK, dy, iL, iM, iN, iO, am, bg, an, iP, dz, dA, dB int32
	var dC, ao, aN, dD, iQ, iR, iS, dE, dF, iT, k, b0, dG, iU, iV, dH int32
	var b1, dI, dJ, dK, b2, dL, dM, iW, iX, iY, iZ, f, dN, dO, dP, dQ int32
	var i0, b3, i1, aO, dR, dS, i2, i3, i4, dT, y, dU, i5, i6, dV, b4 int32
	var i7, dW, dX, i8, i9, ja, jb, jc, jd, je, jf, jg, bh, aP, aF, aG int32
	var aH, z, ab, ap, aQ, jh, ji, jj, b5, dY, E, p, bi, dZ, d0, c int32
	var d1, d2, d3, d4, jk, jl, aI, b6, d5, d6, d7, jm, jn, jo, jp, jq int32
	var jr, js, jt, d8, d9, ju, aJ, b7, ea, eb, jv, jw, ec, ed, ee, bj int32
	var A, ef, eg, jx, eh, ei, jy, jz, jA, ej, jB, ek, b8, aR, el, jC int32
	var jD, em, b9, jE, en, eo, jF, jG, jH, jI, jJ, jK, jL, jM, ep, eq int32
	var jN, j, ca, er, jO, jP, es, jQ, jR, jS, bk, cb, et, eu, ev, ew int32
	var ex, aS, ey, ez, cc, cd, ce, jT, jU, cf, eA, jV, jW, cg, eB, jX int32
	var jY, ch, aq, eC, eD, eE, eF, ci, jZ, j0, cj, g, eG, eH, eI, B int32
	var j1, j2, ck, aT, cl, eJ, cm, eK, eL, eM, eN, aU, eO, eP, cn, co int32
	var cp, j3, j4, cq, eQ, eR, j5, eS, cr, j6, j7, aV, eT, bl, aW, eU int32
	var eV, F, aX, j8, j9, ka, bm, cs, eW, eX, eY, eZ, e0, aY, e1, e2 int32
	var e3, ct, cu, cv, kb, kc, e4, e5, kd, ke, ar, e6, e7, C, kf, kg int32
	var e8, e9, fa, kh, cw, bn, fb, ki, kj, as, cx, kk, fc, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, aZ, at, cy, kw, kx, ky, fd, kz int32
	var kA, bo, fe, ff, fg, fh, fi, fj, T, fk, fl, fm, fn, kB, fo, kC int32
	var cz, aK, fp, fq, bp, fr, bq, kD, cA, fs, ft, fu, cB, cC, fv, kE int32
	var fw, fx, G, kF, kG, kH, H, fy, fz, kI, cD, kJ, a0, fA, fB, kK int32
	var kL, kM, br, cE, fC, au, kN, kO, kP, fD, fE, kQ, fF, fG, kR, kS int32
	var kT, fH, kU, fI, fJ, kV, kW, kX, kY, h, av, fK, fL, kZ, k0, fM int32
	var cF, k1, fN, fO, k2, k3, k4, k5, k6, k7, k8, k9, fP, fQ, la, U int32
	var fR, fS, lb, lc, ld, fT, fU, le, fV, fW, lf, lg, lh, fX, li, fY int32
	var fZ, lj, lk, ll, lm, i, f0, ln, lo, f1, cG, lp, f2, f3, lq, lr int32
	var ls, lt, lu, lv, lw, lx, f4, f5, ly, ac, f6, f7, n, f8, lz, cH int32
	var f9, lA, lB, ga, lC, gb, lD, lE, gc, lF, lG, lH, lI, gd, ge, o int32
	var gf, gg, gh, gi, cI, lJ, gj, gk, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, bs, lV, bt, cJ, gl, I, gm, gn, lW, lX, lY, cK, cL int32
	var cM, cN, gp, V, gq, gr, gs, gt, gu, gv, gw, bu, gx, lZ, l4, gy int32
	var gz, cO, gA, gB, cP, gC, l5, bv, cQ, bw, bx, by, bz, gD, cR, gE int32
	var gF, ad, gG, l6, l7, bA, gH, l8, l9, ae, gI, ma, mb, mc, gJ, bB int32
	var gK, bC, gL, gM, a1, gN, gO, md, a2, af, ag, ah, ai, cS, cT, cU int32
	var cV, cW, cX, a3, gP, gQ, gR, gS, gT, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, gU, gV, gW, gX, gY, gZ, D, g0, me, mf, g1, c7, mg, g2 int32
	var g3, mh, mi, mj, mk, ml, mm, mn, mo, g4, g5, mp, J, mq, mr, c8 int32
	var c9, g6, g7, g8, g9, a4, aL, ha, hb, ms, mt, mu, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, q, da, mv, hl, hm, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, bD, mH, db, bE, hn, aj, dc, mI, mJ, aw, ho int32
	var hp, a5, mK, dd, mL, de, hq, hr, bF, hs, bG, df, ht, W, X, Y int32
	var dg, hu, hv, a6, a7, a8, hw, dh, a9, hx, hy, hz, hA, hB, hC, aM int32
	var di, r, s, K, t, u, L, v, N, Z, w, x, O, P, Q, R int32
	var S, bH, hD, hE, bI, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, dj, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, hU int32
	var hV, ax, ay, ak, az, aA, aB, aC, aD, aE, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, bT, ia, ib, ba, bb int32
	var mM, mN, mO, ic, id, mP, mQ, ie, ig, mR, mS, ih, ii, mT, mU, ij int64
	var ik, mV, mW, il, im, mX, mY, in, io int64
	var mZ, m0, m1, m2, m3, m4, m5 float64
	_, _ = iv, iA
	dk = 0
	ip = m.G0
	b = ip - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	iq = m.G1
	mM = *(*int64)(unsafe.Add(a, uint32(iq)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mM
	if l3 == dk {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU < 0 {
		goto f
	}
	if bU == 0 {
		goto ak
	}
	switch l2 {
	case 0:
		goto al
	case 1:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 47299
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 125320
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, be+124861, b)
	a = m.M
f:
	dr = m.G1
	Fn8765(m, dr+47278, 2857, dr+3787)
	a = m.M
	ba = 0
	bb = b
s:
	m.G0 = bb + 112
	return ba
t:
	if aE == 0 {
		goto w
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hW {
		goto w
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hX
	if hX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aD == 0 {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hY {
		goto x
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hZ
	if hZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	if ay == 0 {
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h0 {
		goto y
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h1
	if h1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	if az == 0 {
		goto z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h2 {
		goto z
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h3
	if h3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h4 {
		goto A
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h5
	if h5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aB == 0 {
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto B
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	if aA == 0 {
		goto C
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h8 {
		goto C
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h9
	if h9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	bT = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	if bT == 0 {
		ba = ax
		bb = ak
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ia {
		ba = ax
		bb = ak
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib
	if ib != 0 {
		ba = ax
		bb = ak
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	ba = ax
	bb = ak
	goto s
am:
	hU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hU {
		ax = bJ
		ay = bK
		ak = bL
		az = bM
		aA = bO
		aB = bP
		aC = bQ
		aD = bR
		aE = bS
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hV
	if hV != 0 {
		ax = bJ
		ay = bK
		ak = bL
		az = bM
		aA = bO
		aB = bP
		aC = bQ
		aD = bR
		aE = bS
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	ax = bJ
	ay = bK
	ak = bL
	az = bM
	aA = bO
	aB = bP
	aC = bQ
	aD = bR
	aE = bS
	goto t
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bH == 0 {
		goto D
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		goto D
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hE
	if hE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto E
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hF {
		goto E
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hG
	if hG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	if x == 0 {
		goto F
	}
	hH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hH {
		goto F
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hI
	if hI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if u == 0 {
		goto G
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hJ {
		goto G
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hK
	if hK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if t == 0 {
		goto H
	}
	hL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hL {
		goto H
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hM
	if hM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	hN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hN {
		goto I
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hO
	if hO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if v == 0 {
		goto J
	}
	hP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hP {
		goto J
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hQ
	if hQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if w == 0 {
		goto K
	}
	hR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hR {
		goto K
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hS
	if hS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	hT = m.G1
	Fn8765(m, hT+47278, Z, hT+3787)
	a = m.M
	dj = 0
	if N == dj {
		ax = dj
		ay = K
		ak = b
		az = L
		aA = O
		aB = P
		aC = Q
		aD = R
		aE = S
		goto t
	}
	bJ = dj
	bK = K
	bL = b
	bM = L
	bN = N
	bO = O
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto am
L:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ds == -1 {
		di = bX
		goto M
	}
	bf = m.Env.PyLong_FromSsize_t(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	if bf == 0 {
		di = bX
		goto M
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	iC = m.G26
	if iB == iC {
		d = bf
		goto bj
	}
	dt = 0
	iD = Fn9097(m, b+108)
	a = m.M
	if iD < dt {
		di = dt
		goto M
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = iE
bj:
	bY = 0
	du = m.Env.PyList_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	if du == bY {
		dh = bY
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	dv = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iF
	dw = b + 84
	iG = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[288])))
	iH = m.G46
	bZ = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if iG != bZ {
		goto bk
	}
	dx = 24
bl:
	iK = m.G46
	dy = *(*int32)(unsafe.Add(a, uint32(iK+dx)))
	if dy == 0 {
		goto an
	}
	iL = m.G46
	iM = m.T0[dy].(func(*base.Module, int32, int32, int32, int32) int32)(m, iL, dw, -2147483646, 0)
	a = m.M
	am = iM
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	bg = 0
	if am == bg {
		dh = bg
		goto N
	}
	an = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if an == 0 {
		dh = bg
		goto N
	}
	iP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	if dz != 0 {
		goto bn
	}
	dA = 0
	a6 = dA
	a7 = dA
	a8 = bg
u:
	hw = 0
	hx = a6
	hy = a7
	hz = a8
	hA = hw
	hB = hw
	hC = an
bo:
	aM = 0
	s = hx
	K = aM
	t = hy
	u = hz
	L = aM
	v = hA
	N = e
	Z = 2861
	w = hB
	x = hC
	O = aM
	P = aM
	Q = aM
	R = aM
	S = d
	goto a
bp:
	bW = m.Env.PyObject_Str(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	if bW != 0 {
		e = bW
		goto L
	}
	l = 0
	s = l
	K = l
	t = l
	u = dn
	L = l
	v = l
	N = l
	Z = 2859
	w = l
	x = l
	O = l
	P = l
	Q = l
	R = l
	S = l
	goto a
bq:
	if al == 0 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
O:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dn
	iw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ix = m.G27
	if iw != ix {
		goto bp
	}
	do = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < do {
		e = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = do + 1
	e = aa
	goto L
ak:
	if l2 != 1 {
		goto bi
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	aa = bd
	goto O
al:
	ir = m.G1
	is = Fn8903(m, l3, l1+l2<<2, b+80, b+64, l2, bU, ir+47299)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if is < 0 {
		goto bq
	}
	if l2 != 0 {
		aa = al
		goto O
	}
	if al != 0 {
		aa = al
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc + 47299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + 125320
	it = m.G15
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, bc+124861, b+32)
	a = m.M
	goto f
bh:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	goto al
M:
	r = 0
	s = r
	K = r
	t = r
	u = di
	L = r
	v = r
	N = e
	Z = 2860
	w = r
	x = r
	O = r
	P = r
	Q = r
	R = r
	S = r
	goto a
N:
	a9 = 0
	hx = a9
	hy = a9
	hz = dh
	hA = a9
	hB = a9
	hC = a9
	goto bo
an:
	iN = m.G46
	iO = m.Env.PyObject_VectorcallDict(m, iN, dw, int32(-2147483646), int32(0))
	a = m.M
	am = iO
	goto bm
bk:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if iI&8 == 0 {
		goto an
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	dx = iJ
	goto bl
bn:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	ao = 0
bt:
	aN = m.T0[dz].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if aN != 0 {
		goto bu
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto bv
	}
	iQ = m.G25
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = Fn8789(m, dD, iR)
	a = m.M
	if iS == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	Fn8733(m, ao)
	a = m.M
	iT = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[289])))
	dG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dG {
		dH = b0
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dG + 1
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[289])))
	dH = iV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		dJ = b1
		goto bx
	}
	dI = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dI
	dJ = dI
bx:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if b2&32 == 0 {
		goto by
	}
	if b2&64 != 0 {
		goto bz
	}
	dL = 28
bA:
	bh = e + dL
bB:
	if 1 <= dK {
		goto bC
	}
	aP = 0
	bv = aP
	cQ = dJ
	bw = aP
	bx = aP
	by = aP
	bz = aP
bD:
	if 1073741823 < cQ {
		goto ar
	}
	gD = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gE {
		goto as
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gF
	if gF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
as:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	gG = 2869
	l6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch l6 + 1 {
	case 0:
		s = ad
		K = bv
		t = ad
		u = ad
		L = bw
		v = ad
		N = e
		Z = gG
		w = ad
		x = ad
		O = bx
		P = by
		Q = bz
		R = k
		S = d
		goto a
	default:
	case 2:
		goto bE
	}
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[290])))
	ae = m.Env.PyUnicode_Join(m, l9, k)
	a = m.M
	if ae != 0 {
		goto bF
	}
	gK = 0
bG:
	bC = 0
	s = bC
	K = bv
	t = ad
	u = gK
	L = bw
	v = bC
	N = e
	Z = gG
	w = bC
	x = bC
	O = bx
	P = by
	Q = bz
	R = k
	S = d
	goto a
c:
	dg = 0
	hu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hu {
		a6 = W
		a7 = Y
		a8 = dg
		goto u
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hv
	if hv != 0 {
		a6 = W
		a7 = Y
		a8 = dg
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	a6 = W
	a7 = Y
	a8 = dg
	goto u
P:
	df = 0
	if bG != 0 {
		W = df
		X = bG
		Y = df
		goto c
	}
	ht = 0
	a6 = df
	a7 = ht
	a8 = ht
	goto u
bH:
	hs = 0
	W = hs
	X = f
	Y = hs
	goto c
g:
	if D != 0 {
		goto bI
	}
	W = 0
	X = f
	Y = y
	goto c
at:
	gZ = 0
	s = gV
	K = c
	t = gW
	u = gX
	L = p
	v = gZ
	N = e
	Z = gY
	w = e
	x = gZ
	O = z
	P = ab
	Q = A
	R = k
	S = d
	goto a
Q:
	gU = 0
	gV = gU
	gW = gU
	gX = c5
	gY = c6
	goto at
R:
	s = cY
	K = c
	t = cZ
	u = c0
	L = p
	v = c1
	N = e
	Z = c2
	w = e
	x = c3
	O = c4
	P = g
	Q = A
	R = k
	S = d
	goto a
au:
	gT = 0
	cY = E
	cZ = gQ
	c0 = gR
	c1 = gT
	c2 = gS
	c3 = gT
	c4 = z
	goto R
j:
	gP = 0
	gQ = gP
	gR = gP
	gS = a3
	goto au
S:
	cY = cS
	cZ = cT
	c0 = cU
	c1 = cV
	c2 = cW
	c3 = cX
	c4 = T
	goto R
b:
	cS = af
	cT = ag
	cU = ah
	cV = H
	cW = ai
	cX = G
	goto S
k:
	af = E
	ag = a2
	ah = 0
	ai = av
	goto b
bJ:
	gN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dW != 0 {
		goto bK
	}
	gO = gN
bL:
	md = m.Env.PyLong_FromLong(m, gO+-1)
	a = m.M
	D = md
	goto g
by:
	jg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bh = jg
	goto bB
T:
	if ao == 0 {
		goto U
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto U
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	dQ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[291])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[292])))
	i1 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, i0, b3, i1)
	a = m.M
	if aO == dP {
		goto bM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dR {
		y = aO
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dR + 1
	y = aO
av:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i5 = m.G26
	i6 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[287])))
	if dU != i5 {
		goto bN
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b4&1 == 0 {
		goto bO
	}
	i7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	D = i7
	goto g
bP:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = iZ
	goto T
ap:
	bG = ao
	goto P
bu:
	dM = m.G5
	if aN == dM {
		f = dM
		goto T
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iX = m.G26
	if iW == iX {
		f = aN
		goto T
	}
	iY = Fn9097(m, b+104)
	a = m.M
	if 0 <= iY {
		goto bP
	}
	goto ap
bz:
	dL = 20
	goto bA
bM:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bQ
	}
	i2 = m.G22
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_GivenExceptionMatches(m, dS, i3)
	a = m.M
	if i4 == 0 {
		bG = f
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dT = Fn8768(m, b3)
	a = m.M
	if dT == 0 {
		bG = f
		goto P
	}
	y = dT
	goto av
bN:
	jd = m.G10
	if dU != jd {
		goto bR
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	je = m.Env.PyFloat_FromDouble(m, base.F64_add(mZ, float64(-1)))
	a = m.M
	D = je
	goto g
bO:
	dW = b4 & 2
	dX = int32(uint32(b4) >> 3)
	if dX == 1 {
		goto bJ
	}
	if dX != 2 {
		goto bS
	}
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mO = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	ic = mN<<30 | mO
	if dW != 0 {
		goto bT
	}
	id = ic
bU:
	i8 = m.Env.PyLong_FromLongLong(m, id+-1)
	a = m.M
	D = i8
	goto g
bS:
	i9 = m.G26
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	jc = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, f, dV)
	a = m.M
	D = jc
	goto g
bT:
	id = 0 - ic
	goto bU
bR:
	jf = m.Env.PyNumber_Subtract(m, f, dV)
	a = m.M
	D = jf
	goto g
bC:
	aF = 0
	aG = aF
	aH = aF
	z = aF
	ab = aF
	ap = aF
	aQ = aF
bV:
	switch int32(uint32(b2)>>2)&7 + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bh+aQ<<2)))
	b5 = jj
aw:
	dY = 2862
	E = 0
	p = m.Env.PyUnicode_FromOrdinal(m, b5)
	a = m.M
	if p != 0 {
		goto bY
	}
	bi = 0
	s = E
	K = aG
	t = bi
	u = bi
	L = aH
	v = bi
	N = e
	Z = dY
	w = e
	x = bi
	O = z
	P = ab
	Q = ap
	R = k
	S = d
	goto a
bZ:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = c
	cQ = l5
	bw = p
	bx = cP
	by = g
	bz = A
	goto bD
bX:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(bh+aQ<<1))))
	b5 = ji
	goto aw
bW:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bh+aQ))))
	b5 = jh
	goto aw
bY:
	if aH == 0 {
		goto V
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
V:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
b0:
	if aG == 0 {
		goto W
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d2 {
		goto W
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3
	if d3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
W:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = m.G26
	jl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[287])))
	if d4 != jk {
		goto b1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b6&1 == 0 {
		goto b2
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d5 {
		b7 = aI
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d5 + 1
	b7 = aI
ax:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto ay
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	jv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jw = m.G26
	if jv != jw {
		goto b3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		A = p
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ec + 1
	A = p
az:
	if ap == 0 {
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ef {
		goto X
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eg
	if eg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
X:
	jx = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[289])))
	if c != eh {
		goto b4
	}
	aR = 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jC = m.G26
	jD = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[287])))
	if el != jC {
		goto b6
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b9&1 == 0 {
		goto b7
	}
	jE = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	j = jE
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	ca = 2865
	if j != 0 {
		goto b8
	}
	er = 0
	gV = E
	gW = er
	gX = er
	gY = ca
	goto at
aA:
	bj = 0
	s = E
	K = c
	t = bj
	u = bj
	L = p
	v = bj
	N = e
	Z = ee
	w = e
	x = bj
	O = z
	P = ab
	Q = ap
	R = k
	S = d
	goto a
m:
	if aJ == 0 {
		ee = dY
		goto aA
	}
	b7 = aJ
	goto ax
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d6 != 0 {
		goto ca
	}
	d9 = d8
cb:
	ju = m.Env.PyLong_FromLong(m, d9+1)
	a = m.M
	aJ = ju
	goto m
b1:
	jr = m.G10
	if d4 != jr {
		goto cc
	}
	m0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	js = m.Env.PyFloat_FromDouble(m, base.F64_add(m0, float64(1)))
	a = m.M
	aJ = js
	goto m
b2:
	d6 = b6 & 2
	d7 = int32(uint32(b6) >> 3)
	if d7 == 1 {
		goto b9
	}
	if d7 != 2 {
		goto cd
	}
	mP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ie = mP<<30 | mQ
	if d6 != 0 {
		goto ce
	}
	ig = ie
cf:
	jm = m.Env.PyLong_FromLongLong(m, ig+1)
	a = m.M
	aJ = jm
	goto m
cd:
	jn = m.G26
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+48))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	aJ = jq
	goto m
ce:
	ig = 0 - ie
	goto cf
cc:
	jt = m.Env.PyNumber_Add(m, c, aI)
	a = m.M
	aJ = jt
	goto m
ca:
	d9 = 0 - d8
	goto cb
b3:
	ed = m.Env.PyNumber_Long(m, p)
	a = m.M
	if ed != 0 {
		A = ed
		goto az
	}
	ee = 2863
	goto aA
b4:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = m.G26
	if ei != jy {
		goto cg
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = jz & 1
aB:
	aR = base.B2i32(b8 != 0)
	goto b5
cg:
	jA = m.G10
	if ei == jA {
		m1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		b8 = base.F64_eq(m1, float64(0))
		goto aB
	}
	ej = 0
	jB = m.Env.PyObject_RichCompare(m, c, eh, int32(2))
	a = m.M
	ek = Fn8919(m, jB)
	a = m.M
	if ej <= ek {
		b8 = ek
		goto aB
	}
	c5 = ej
	c6 = 2864
	goto Q
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if en != 0 {
		goto ci
	}
	eq = ep
cj:
	jN = m.Env.PyLong_FromLong(m, eq+-1)
	a = m.M
	j = jN
	goto l
b6:
	jK = m.G10
	if el != jK {
		goto ck
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jL = m.Env.PyFloat_FromDouble(m, base.F64_add(m2, float64(-1)))
	a = m.M
	j = jL
	goto l
b7:
	en = b9 & 2
	eo = int32(uint32(b9) >> 3)
	if eo == 1 {
		goto ch
	}
	if eo != 2 {
		goto cl
	}
	mR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	mS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ih = mR<<30 | mS
	if en != 0 {
		goto cm
	}
	ii = ih
cn:
	jF = m.Env.PyLong_FromLongLong(m, ii+-1)
	a = m.M
	j = jF
	goto l
cl:
	jG = m.G26
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+48))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	jJ = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, d, em)
	a = m.M
	j = jJ
	goto l
cm:
	ii = 0 - ih
	goto cn
ck:
	jM = m.Env.PyNumber_Subtract(m, d, em)
	a = m.M
	j = jM
	goto l
ci:
	eq = 0 - ep
	goto cj
b8:
	jO = m.G5
	if j != jO {
		goto co
	}
	jP = m.G5
	if c != jP {
		goto aC
	}
	aq = 1
h:
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aD
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eE
	if aq == eE {
		goto cp
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		g = A
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eF + 1
	g = A
aE:
	if ab == 0 {
		goto Y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	eI = 2866
	B = m.Env.PyLong_FromLong(m, aR)
	a = m.M
	if B == 0 {
		a3 = eI
		goto j
	}
	j1 = m.G5
	if g == j1 {
		goto aF
	}
	j2 = m.G5
	if B == j2 {
		goto aF
	}
	ck = 1
	if g == B {
		aW = ck
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aT != cl {
		goto cq
	}
	aU = int32(uint32(aT) >> 3)
cr:
	if aU == 0 {
		aW = ck
		goto v
	}
	if aU == 1 {
		goto cs
	}
	eO = aU << 2
	eP = 8
	cn = aU
	co = g + eO + eP
	cp = B + eO + eP
ct:
	j3 = *(*int32)(unsafe.Add(a, uint32(co)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = j3 - j4
	if uint32(cn) < 2 {
		aV = cq
		goto aG
	}
	eQ = -4
	if cq == 0 {
		cn = cn + -1
		co = co + eQ
		cp = cp + eQ
		goto ct
	}
	aV = cq
aG:
	if aV == 0 {
		aW = ck
		goto v
	}
	if aT&2 != 0 {
		goto cu
	}
	eT = aV
cv:
	bl = eT
Z:
	aW = int32(uint32(bl^-1) >> 31)
v:
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	if aW == 0 {
		cP = z
		goto aI
	}
	F = m.Env.PyLong_FromLong(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aX = 2867
	if F == 0 {
		a3 = aX
		goto j
	}
	j8 = m.G5
	if F != j8 {
		goto cw
	}
	j9 = m.G5
	if g != j9 {
		goto aa
	}
	ar = 0
i:
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ar != 0 {
		goto cx
	}
	C = m.Env.PyLong_FromLong(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		a3 = aX
		goto j
	}
	kf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kg = m.G27
	if kf != kg {
		goto cy
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if e8 <= 1073741823 {
		goto cz
	}
	T = C
n:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	if z == fk {
		goto ab
	}
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto ab
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fn + 1
cA:
	kB = m.G5
	if c != kB {
		goto cB
	}
	aK = 2147483647
aK:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto aL
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK < bp {
		goto cC
	}
	fr = bp
cD:
	if aK < 0 {
		goto cE
	}
	bq = fr
cF:
	if 0 < bq {
		goto cG
	}
	kD = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[293])))
	fs = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fs < 1073741824 {
		fu = fs
		cB = cA
		goto aM
	}
	G = cA
ac:
	kF = m.G5
	if T != kF {
		H = T
		goto cH
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[294])))
	H = kH
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fy + 1
cI:
	fz = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[291])))
	cD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[292])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cD, kJ)
	a = m.M
	if a0 == 0 {
		goto cJ
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fA {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	au = a0
cL:
	kN = m.G5
	if d == kN {
		goto cM
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kP = m.G26
	if kO != kP {
		goto ad
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(fD) {
		goto cN
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fE) {
		goto aN
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = kQ * (1 - fE&3)
	if fF != 0 {
		goto cO
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fG {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fG + 1
	h = d
d:
	av = 2868
	if h != 0 {
		goto cP
	}
	fK = 0
	af = E
	ag = fK
	ah = fK
	ai = av
	goto b
ae:
	aq = base.B2i32(ch == 0)
	goto h
cQ:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = jX - jY
	goto ae
aO:
	eB = 0
	if eB <= cg {
		aq = cg
		goto h
	}
	c5 = eB
	c6 = ca
	goto Q
aC:
	jV = m.Env.PyObject_RichCompare(m, c, j, int32(2))
	a = m.M
	jW = Fn8919(m, jV)
	a = m.M
	cg = jW
	goto aO
co:
	if c == j {
		aq = 1
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = m.G10
	if es == jQ {
		jR = Fn8912(m, c, j)
		a = m.M
		cg = jR
		goto aO
	}
	jS = m.G26
	if es != jS {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bk != cb {
		goto cR
	}
	aS = int32(uint32(bk) >> 3)
cS:
	if aS == 0 {
		aq = 1
		goto h
	}
	if aS == 1 {
		goto cQ
	}
	ey = aS << 2
	ez = 8
	cc = aS
	cd = c + ey + ez
	ce = j + ey + ez
cT:
	jT = *(*int32)(unsafe.Add(a, uint32(cd)))
	jU = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = jT - jU
	if uint32(cc) < 2 {
		ch = cf
		goto ae
	}
	eA = -4
	if cf == 0 {
		cc = cc + -1
		cd = cd + eA
		ce = ce + eA
		goto cT
	}
	ch = cf
	goto ae
cR:
	et = 3
	eu = bk & et
	if eu != cb&et {
		aq = 0
		goto h
	}
	ev = 0
	ew = 3
	ex = int32(uint32(bk) >> (uint(ew) % 32))
	if base.B2i32(ex-int32(uint32(cb)>>(uint(ew)%32)) != ev)&base.B2i32(eu != 1) != 0 {
		aq = ev
		goto h
	}
	aS = ex
	goto cS
cp:
	ci = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[287])))
	cj = Fn8945(m, A, j0, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	if cj == ci {
		c5 = ci
		c6 = ca
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g = cj
	goto aE
cs:
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aV = j6 - j7
	goto aG
aF:
	eR = 0
	j5 = m.Env.PyObject_RichCompare(m, g, B, int32(5))
	a = m.M
	eS = Fn8919(m, j5)
	a = m.M
	if eR <= eS {
		aW = eS
		goto v
	}
	cr = 0
	cY = cr
	cZ = cr
	c0 = eR
	c1 = cr
	c2 = eI
	c3 = B
	c4 = z
	goto R
cq:
	eJ = 3
	cm = aT & eJ
	eK = cl & eJ
	if !(uint32(cm) <= uint32(eK)) {
		bl = -1
		goto Z
	}
	if !(uint32(eK) <= uint32(cm)) {
		bl = 1
		goto Z
	}
	eL = 3
	eM = int32(uint32(aT) >> (uint(eL) % 32))
	eN = (eM - int32(uint32(cl)>>(uint(eL)%32))) * (1 - cm)
	if eN != 0 {
		bl = eN
		goto Z
	}
	aU = eM
	goto cr
cu:
	eT = 0 - aV
	goto cv
aI:
	gC = aQ + 1
	if gC != dK {
		aG = c
		aH = p
		z = cP
		ab = g
		ap = A
		aQ = gC
		goto bV
	}
	goto bZ
cU:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = base.B2i32(kd-ke != 0)
	goto i
aa:
	ar = 1
	goto i
cw:
	ka = m.G5
	if g == ka {
		goto aa
	}
	if F == g {
		ar = 0
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bm != cs {
		goto cV
	}
	aY = int32(uint32(bm) >> 3)
cW:
	e1 = 0
	if aY == e1 {
		ar = e1
		goto i
	}
	if aY == 1 {
		goto cU
	}
	e2 = aY << 2
	e3 = 8
	ct = aY
	cu = F + e2 + e3
	cv = g + e2 + e3
cX:
	kb = *(*int32)(unsafe.Add(a, uint32(cu)))
	kc = *(*int32)(unsafe.Add(a, uint32(cv)))
	e4 = kb - kc
	if uint32(ct) < 2 {
		goto cY
	}
	e5 = -4
	if e4 == 0 {
		ct = ct + -1
		cu = cu + e5
		cv = cv + e5
		goto cX
	}
cY:
	ar = base.B2i32(e4 != 0)
	goto i
cV:
	eW = 3
	eX = bm & eW
	if eX != cs&eW {
		goto aa
	}
	eY = 1
	eZ = 3
	e0 = int32(uint32(bm) >> (uint(eZ) % 32))
	if base.B2i32(e0-int32(uint32(cs)>>(uint(eZ)%32)) != 0)&base.B2i32(eX != eY) != 0 {
		ar = eY
		goto i
	}
	aY = e0
	goto cW
aP:
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	T = fj
	goto n
cx:
	ki = m.G1
	kj = int32(*(*int8)(unsafe.Add(a, uint32(ki+633600+aR<<1)+1)))
	as = m.Env.PyUnicode_FromOrdinal(m, kj)
	a = m.M
	if as == 0 {
		a3 = aX
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kk = m.G27
	if cx != kk {
		goto cZ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fc + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	at = g
c1:
	cy = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fd = *(*int32)(unsafe.Add(a, uint32(at)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	kA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bo = Fn8938(m, b+80, 5, kz+kA+3, fd<<25>>31+int32(uint32(fd)>>2)&7)
	a = m.M
	if bo == 0 {
		goto aQ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fe {
		goto aR
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ff
	if ff != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		T = bo
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fh
	if fh == 0 {
		fi = at
		fj = bo
		goto aP
	}
	T = bo
	goto n
aS:
	if 1073741823 < cw {
		T = bn
		goto n
	}
	fb = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fb
	if fb != 0 {
		T = bn
		goto n
	}
	fi = C
	fj = bn
	goto aP
cy:
	fa = m.Env.PyObject_Str(m, C)
	a = m.M
	if fa == 0 {
		a3 = aX
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = kh
	bn = fa
	goto aS
cz:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	cw = e9
	bn = C
	goto aS
aQ:
	gQ = as
	gR = 0
	gS = aX
	goto au
cZ:
	kl = m.G26
	if cx != kl {
		goto c2
	}
	km = m.G26
	kn = *(*int32)(unsafe.Add(a, uint32(km)+44))
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aZ = ko
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ == 0 {
		goto aQ
	}
	at = aZ
	goto c1
c2:
	kp = m.G10
	if cx == kp {
		kq = m.G10
		kr = *(*int32)(unsafe.Add(a, uint32(kq)+44))
		ks = m.T0[kr].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aZ = ks
		goto aT
	}
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[293])))
	kv = m.Env.PyObject_Format(m, g, ku)
	a = m.M
	aZ = kv
	goto aT
cB:
	fo = Fn8898(m, c)
	a = m.M
	if fo != -1 {
		aK = fo
		goto aK
	}
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC != 0 {
		cz = 0
		cS = E
		cT = cz
		cU = cz
		cV = cz
		cW = 2868
		cX = c
		goto S
	}
	aK = -1
	goto aK
aU:
	gA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gA {
		goto aV
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gB
	if gB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aV:
	cP = T
	goto aI
aW:
	cO = 0
	cS = E
	cT = cO
	cU = gy
	cV = cO
	cW = gz
	cX = cO
	goto S
c3:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cC&32 == 0 {
		goto c4
	}
	if cC&64 != 0 {
		goto c5
	}
	fv = 28
c6:
	fw = e + fv
c7:
	fx = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(cC)>>2)&7, fw, bq)
	a = m.M
	if fx != 0 {
		G = fx
		goto ac
	}
	gy = 0
	gz = 2868
	goto aW
aM:
	*(*int32)(unsafe.Add(a, uint32(cB))) = fu + 1
	G = cB
	goto ac
cG:
	if bq != bp {
		goto c3
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ft {
		G = e
		goto ac
	}
	fu = ft
	cB = e
	goto aM
cC:
	fr = aK
	goto cD
cE:
	bq = bp + aK
	goto cF
c4:
	kE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fw = kE
	goto c7
c5:
	fv = 20
	goto c6
cJ:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto aX
	}
	kK = m.G22
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, fB, kL)
	a = m.M
	if kM != 0 {
		goto c8
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	af = br
	ag = br
	ah = br
	ai = 2868
	goto b
aX:
	cE = Fn8768(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	if cE != 0 {
		au = cE
		goto cL
	}
	fC = 0
	af = E
	ag = fC
	ah = fC
	ai = 2868
	goto b
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cM:
	kX = m.G5
	kY = m.Env.PyNumber_Subtract(m, kX, c)
	a = m.M
	h = kY
	goto d
ad:
	kW = Fn9098(m, d, c)
	a = m.M
	h = kW
	goto d
aN:
	kU = m.G26
	fI = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if fI == 0 {
		goto ad
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if fJ == 0 {
		goto ad
	}
	kV = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	h = kV
	goto d
cN:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if kT&1 == 0 {
		goto aN
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fH {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fH + 1
	h = d
	goto d
cO:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kS = m.Env.PyLong_FromSsize_t(m, kR*(1-fD&3)-fF)
	a = m.M
	h = kS
	goto d
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kZ = m.G26
	k0 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[287])))
	if fL != kZ {
		goto c9
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF&1 == 0 {
		goto da
	}
	k1 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	U = k1
o:
	if U == 0 {
		a2 = h
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fR {
		goto aY
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fS
	if fS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	lb = m.G5
	if d == lb {
		goto db
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ld = m.G26
	if lc != ld {
		goto af
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(fT) {
		goto dc
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fU) {
		goto aZ
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fV = le * (1 - fU&3)
	if fV != 0 {
		goto dd
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		i = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
	i = d
e:
	if i != 0 {
		goto de
	}
	f8 = 0
df:
	af = U
	ag = 0
	ah = f8
	ai = av
	goto b
dg:
	fP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fN != 0 {
		goto dh
	}
	fQ = fP
di:
	la = m.Env.PyLong_FromLong(m, fQ+-1)
	a = m.M
	U = la
	goto o
c9:
	k7 = m.G10
	if fL != k7 {
		goto dj
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	k8 = m.Env.PyFloat_FromDouble(m, base.F64_add(m3, float64(-1)))
	a = m.M
	U = k8
	goto o
da:
	fN = cF & 2
	fO = int32(uint32(cF) >> 3)
	if fO == 1 {
		goto dg
	}
	if fO != 2 {
		goto dk
	}
	mT = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	mU = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ij = mT<<30 | mU
	if fN != 0 {
		goto dl
	}
	ik = ij
dm:
	k2 = m.Env.PyLong_FromLongLong(m, ik+-1)
	a = m.M
	U = k2
	goto o
dk:
	k3 = m.G26
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+48))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	k6 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, h, fM)
	a = m.M
	U = k6
	goto o
dl:
	ik = 0 - ij
	goto dm
dj:
	k9 = m.Env.PyNumber_Subtract(m, h, fM)
	a = m.M
	U = k9
	goto o
dh:
	fQ = 0 - fP
	goto di
db:
	ll = m.G5
	lm = m.Env.PyNumber_Subtract(m, ll, c)
	a = m.M
	i = lm
	goto e
af:
	lk = Fn9098(m, d, c)
	a = m.M
	i = lk
	goto e
aZ:
	li = m.G26
	fY = *(*int32)(unsafe.Add(a, uint32(li)+48))
	if fY == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if fZ == 0 {
		goto af
	}
	lj = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = lj
	goto e
dc:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if lh&1 == 0 {
		goto aZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		i = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
	i = d
	goto e
dd:
	lf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lg = m.Env.PyLong_FromSsize_t(m, lf*(1-fT&3)-fV)
	a = m.M
	i = lg
	goto e
dn:
	lz = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[298])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f9 {
		ga = cH
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f9 + 1
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[298])))
	ga = lB
do:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ga
	lC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lC)+64))
	if gb == 0 {
		goto dp
	}
	lD = m.G1
	lE = m.Env.Py_EnterRecursiveCall(m, lD+12782)
	a = m.M
	if lE != 0 {
		a2 = n
		goto k
	}
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, au, n, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gc != 0 {
		o = gc
		goto a0
	}
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF != 0 {
		a2 = n
		goto k
	}
	lG = m.G1
	lH = m.G20
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	m.Env.PyErr_SetString(m, lI, lG+51519)
	a = m.M
	a2 = n
	goto k
de:
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ln = m.G26
	lo = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[287])))
	if f0 != ln {
		goto dq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cG&1 == 0 {
		goto dr
	}
	lp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ac = lp
p:
	if ac != 0 {
		goto ds
	}
	af = U
	ag = i
	ah = 0
	ai = av
	goto b
dt:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f2 != 0 {
		goto du
	}
	f5 = f4
dv:
	ly = m.Env.PyLong_FromLong(m, f5+-1)
	a = m.M
	ac = ly
	goto p
dq:
	lv = m.G10
	if f0 != lv {
		goto dw
	}
	m4 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	lw = m.Env.PyFloat_FromDouble(m, base.F64_add(m4, float64(-1)))
	a = m.M
	ac = lw
	goto p
dr:
	f2 = cG & 2
	f3 = int32(uint32(cG) >> 3)
	if f3 == 1 {
		goto dt
	}
	if f3 != 2 {
		goto dx
	}
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	mW = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	il = mV<<30 | mW
	if f2 != 0 {
		goto dy
	}
	im = il
dz:
	lq = m.Env.PyLong_FromLongLong(m, im+-1)
	a = m.M
	ac = lq
	goto p
dx:
	lr = m.G26
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+48))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	lu = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, i, f1)
	a = m.M
	ac = lu
	goto p
dy:
	im = 0 - il
	goto dz
dw:
	lx = m.Env.PyNumber_Subtract(m, i, f1)
	a = m.M
	ac = lx
	goto p
du:
	f5 = 0 - f4
	goto dv
ds:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	n = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if n != 0 {
		goto dn
	}
	f8 = ac
	goto df
a0:
	gf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lJ = m.G27
	if cI != lJ {
		goto dA
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if gj <= 1073741823 {
		goto dB
	}
	I = o
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	gm = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	gn = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	lW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cK = 25
	cL = 31
	cM = 2
	cN = 7
	gp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	V = Fn8938(m, b+68, 3, lW+lX+lY, gn<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(gn)>>(uint(cM)%32))&cN|(gm<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(gm)>>(uint(cM)%32))&cN)|(gp<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(gp)>>(uint(cM)%32))&cN))
	a = m.M
	if V == 0 {
		a2 = I
		goto k
	}
	gq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gq {
		goto a4
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gr
	if gr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	gs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gs {
		goto a5
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gt
	if gt != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	gu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gu {
		goto a6
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gv
	if gv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gw <= bu {
		goto a7
	}
	if bu <= gw>>1 {
		goto a7
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gx + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bu + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bu<<2))) = V
	goto aU
dp:
	gd = m.Env.PyObject_Call(m, au, n, int32(0))
	a = m.M
	if gd != 0 {
		o = gd
		goto a0
	}
	ge = 0
	af = ge
	ag = n
	ah = ge
	ai = av
	goto b
a8:
	if 1073741823 < cJ {
		I = bt
		goto ag
	}
	gl = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gl
	if gl != 0 {
		I = bt
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	I = bt
	goto ag
dA:
	lK = m.G26
	if cI != lK {
		goto dD
	}
	lL = m.G26
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+44))
	lN = m.T0[lM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bs = lN
a9:
	if bs != 0 {
		goto dE
	}
	af = E
	ag = 0
	ah = o
	ai = av
	goto b
dB:
	gk = gj + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gk
	bt = o
	cJ = gk
	goto a8
dD:
	lO = m.G10
	if cI == lO {
		lP = m.G10
		lQ = *(*int32)(unsafe.Add(a, uint32(lP)+44))
		lR = m.T0[lQ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bs = lR
		goto a9
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[293])))
	lU = m.Env.PyObject_Format(m, o, lT)
	a = m.M
	bs = lU
	goto a9
dE:
	lV = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = bs
	cJ = lV
	goto a8
a7:
	l4 = m.Env.PyList_Append(m, k, V)
	a = m.M
	if l4 != -1 {
		goto aU
	}
	gy = V
	gz = av
	goto aW
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = a1
	bK = bv
	bL = b
	bM = bw
	bN = e
	bO = bx
	bP = by
	bQ = bz
	bR = k
	bS = d
	goto am
bE:
	l7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l7)))
	gH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gH {
		a1 = bA
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gH + 1
	a1 = bA
	goto q
dF:
	gL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gL {
		a1 = bB
		goto q
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gM
	if gM != 0 {
		a1 = bB
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	a1 = bB
	goto q
bF:
	gI = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	mc = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bB = Fn8938(m, b+68, 3, mc+4, gJ<<25>>31+int32(uint32(gJ)>>2)&7)
	a = m.M
	if bB != 0 {
		goto dF
	}
	gK = ae
	goto bG
bK:
	gO = 0 - gN
	goto bL
bI:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	me = m.G26
	mf = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[287])))
	if g0 != me {
		goto dG
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c7&1 == 0 {
		goto dH
	}
	mg = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = mg
r:
	if J == 0 {
		W = D
		X = f
		Y = y
		goto c
	}
	mq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mr = m.G12
	if mq == mr {
		goto dI
	}
	a4 = y
	aL = 0
	ha = -2147483645
	hb = b + 80 | 4
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mt
	mu = Fn8758(m, a4, hb, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mu
	if aL == 0 {
		goto ah
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hc {
		goto ah
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hd
	if hd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	he = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < he {
		goto ba
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hf
	if hf != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ba:
	hg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hg {
		goto bb
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hh
	if hh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bb:
	hi = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hi {
		goto bc
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hj
	if hj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	hk = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q != 0 {
		goto dK
	}
	W = hk
	X = f
	Y = 0
	goto c
dL:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g2 != 0 {
		goto dM
	}
	g5 = g4
dN:
	mp = m.Env.PyLong_FromLong(m, g5+-1)
	a = m.M
	J = mp
	goto r
dG:
	mm = m.G10
	if g0 != mm {
		goto dO
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	mn = m.Env.PyFloat_FromDouble(m, base.F64_add(m5, float64(-1)))
	a = m.M
	J = mn
	goto r
dH:
	g2 = c7 & 2
	g3 = int32(uint32(c7) >> 3)
	if g3 == 1 {
		goto dL
	}
	if g3 != 2 {
		goto dP
	}
	mX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mY = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	in = mX<<30 | mY
	if g2 != 0 {
		goto dQ
	}
	io = in
dR:
	mh = m.Env.PyLong_FromLongLong(m, io+-1)
	a = m.M
	J = mh
	goto r
dP:
	mi = m.G26
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+48))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	ml = m.T0[mk].(func(*base.Module, int32, int32) int32)(m, f, g1)
	a = m.M
	J = ml
	goto r
dQ:
	io = 0 - in
	goto dR
dO:
	mo = m.Env.PyNumber_Subtract(m, f, g1)
	a = m.M
	J = mo
	goto r
dM:
	g5 = 0 - g4
	goto dN
dI:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < g6 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = g6 + 1
dS:
	g7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < g7 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = g7 + 1
dT:
	g8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g8 {
		goto bd
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g9
	if g9 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	a4 = c8
	aL = c9
	ha = 4
	hb = b + 80
	goto dJ
dK:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mv = m.G27
	if da != mv {
		goto dU
	}
	hl = *(*int32)(unsafe.Add(a, uint32(q)))
	if hl <= 1073741823 {
		goto dV
	}
	aj = q
ai:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[301])))
	aw = m.Env.PyUnicode_Concat(m, mJ, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	if aw == dc {
		W = dc
		X = f
		Y = aj
		goto c
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ho {
		goto be
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hp
	if hp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
be:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mK = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if mK <= dd {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dd + 1
	mL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(mL+dd<<2))) = aw
	bF = 0
aj:
	if bF == 0 {
		ao = f
		goto bt
	}
	goto bH
bf:
	if 1073741823 < db {
		aj = bE
		goto ai
	}
	hn = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hn
	if hn != 0 {
		aj = bE
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aj = bE
	goto ai
dU:
	mw = m.G26
	if da != mw {
		goto dX
	}
	mx = m.G26
	my = *(*int32)(unsafe.Add(a, uint32(mx)+44))
	mz = m.T0[my].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bD = mz
bg:
	if bD != 0 {
		goto dY
	}
	W = hk
	X = f
	Y = 0
	goto c
dV:
	hm = hl + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hm
	db = hm
	bE = q
	goto bf
dX:
	mA = m.G10
	if da == mA {
		mB = m.G10
		mC = *(*int32)(unsafe.Add(a, uint32(mB)+44))
		mD = m.T0[mC].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		bD = mD
		goto bg
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[293])))
	mG = m.Env.PyObject_Format(m, q, mF)
	a = m.M
	bD = mG
	goto bg
dY:
	mH = *(*int32)(unsafe.Add(a, uint32(q)))
	db = mH
	bE = bD
	goto bf
dW:
	de = m.Env.PyList_Append(m, a5, aw)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hq {
		bF = de
		goto aj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hr
	if hr != 0 {
		bF = de
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bF = de
	goto aj
}
func Fn11755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fa, kz, b, ed, cX, fb, ee, fc, ef, fd, eg, fe, eh, ff, ei, fg int32
	var ej, kA, kB, ek, fh, el, fi, em, fj, en, fk, eo, fl, cY, kC, kD int32
	var kE, ep, kF, kG, fm, eq, fn, er, kH, fo, fp, es, bd, be, kI, kJ int32
	var kK, kL, fq, e, fr, kM, kN, L, bf, kO, fs, kP, ft, kQ, et, kR int32
	var cC, fu, fv, kS, kT, kU, kV, kW, fw, N, kX, kY, eu, ev, fx, fy int32
	var fz, fA, fB, bg, cD, fC, fD, J, fE, fF, fG, fH, kZ, bh, k0, k1 int32
	var k2, k3, fI, fJ, k4, fK, fL, fM, fN, k5, ew, k6, cE, fO, fP, k7 int32
	var k8, k9, la, lb, fQ, O, lc, fR, ld, fS, le, lf, P, lg, fT, fU int32
	var lh, li, ex, ey, fV, fW, fX, fY, cF, bi, fZ, f0, ez, cZ, f1, f2 int32
	var f3, f4, lj, lk, f5, ll, f6, eA, lm, f7, ln, f8, lo, f9, lp, lq int32
	var ax, lr, eB, ls, ga, gb, lt, gc, lu, eC, lv, cG, gd, ge, lw, lx int32
	var ly, lz, lA, gf, Q, lB, gg, lC, gh, lD, lE, B, lF, C, gi, gj int32
	var lG, gk, gl, ay, gm, gn, gp, gq, eD, lH, bj, gr, gs, gt, gu, gv int32
	var gw, gx, gy, av, lI, lJ, eE, eF, gz, gA, gB, gC, az, gD, gE, bk int32
	var lK, aA, gF, c0, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, c1, gQ int32
	var gR, gS, gT, R, lL, lM, gU, lN, gV, gW, lO, D, gX, eG, lP, lQ int32
	var gY, gZ, c2, g0, f, g1, lR, eH, lS, cH, g2, g3, lT, lU, lV, g4 int32
	var S, lW, lX, eI, eJ, g5, g6, g7, g8, g9, ha, bl, cI, hb, eK, hc int32
	var hd, he, hf, c3, hg, aw, lY, lZ, hh, hi, eL, hj, l4, hk, eM, hl int32
	var h, hm, g, hn, d, bm, l5, eN, ho, l6, l7, cJ, l8, hp, l9, hq int32
	var ma, mb, bn, hr, hs, c4, eO, mc, md, me, ht, hu, mf, mg, v, hv int32
	var hw, hx, mh, mi, hy, hz, hA, hB, hC, c5, bo, mj, hD, cK, mk, eP int32
	var c6, c7, c8, hE, i, c9, cL, bp, j, aB, o, aC, p, aD, c, aE int32
	var q, aF, k, aG, n, aH, T, aI, ml, mm, hF, mn, eQ, hG, eR, hH int32
	var eS, hI, eT, hJ, hK, mo, mp, mq, hL, hM, hN, hO, mr, da, hP, hQ int32
	var eU, db, ms, hR, mt, mu, r, dc, hS, mv, mw, hT, hU, dd, hV, mx int32
	var hW, eV, hX, hY, cM, my, mz, mA, mB, hZ, h0, mC, mD, mE, de, h1 int32
	var eW, h2, eX, h3, h4, cN, cO, h5, h6, w, h7, h8, mF, eY, aJ, cP int32
	var mG, mH, h9, ia, ib, ic, id, l, t, ie, ig, ih, ii, ij, ik, il int32
	var im, mI, mJ, bq, eZ, in, io, ip, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var iq, ir, mS, br, x, is, it, E, mT, e0, iu, mU, mV, K, iv, iw int32
	var ix, iy, iz, mW, aK, iA, mX, mY, u, iB, iC, iD, iE, iF, iG, mZ int32
	var m0, iH, iI, df, iJ, m1, iK, e1, iL, iM, cQ, m2, m3, m4, m5, iN int32
	var iO, iP, m6, m7, m8, dg, iQ, e2, iR, e3, iS, iT, cR, cS, iU, iV int32
	var y, iW, iX, m9, e4, aL, cT, na, nb, iY, iZ, i0, i1, i2, s, z int32
	var i3, i4, i5, i6, nc, nd, ne, nf, i7, i8, i9, dh, ja, ng, nh, jb int32
	var di, jc, ni, nj, e5, aM, jd, je, jf, nk, jg, jh, nl, nm, nn, dj int32
	var ji, jj, jk, no, jl, jm, np, nq, nr, bs, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, jn, jo, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, jp, jq, aN, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, jr, js, jt, ju, e6, e7 int32
	var e8, e9, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, jL, jM, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, jN, jO, jP, F, G, H, I, a2 int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, jQ, A, a3, a4 int32
	var a5, a6, cB, a7, a8, a9, ba, bb, bc, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, d2, kb, kc int32
	var d3, kd, ke, d4, kf, kg, d5, kh, ki, d6, kj, kk, cU, d7, ns, nt int32
	var nu, d8, kl, km, d9, kn, ko, ea, kp, kq, eb, kr, ks, ec, kt, ku int32
	var kv, cV, cW int32
	var kw, nv, nw, nx, ny, nz, kx, ky int64
	var nA float64
	_, _, _, _, _, _, _, _ = kE, mB, mE, m5, m8, nn, nr, nu
	fa = 0
	kw = 0
	kz = m.G0
	b = kz - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kw
	ed = m.G1
	nv = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nx
	if l3 == fa {
		goto ac
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX < 0 {
		goto g
	}
	if cX == 0 {
		goto ac
	}
	fb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bh
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 5
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY + 65069
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY + 27635
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, cY+124861, b+96)
	a = m.M
h:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if d9 == 0 {
		goto s
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kn {
		goto s
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ko
	if ko != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ea == 0 {
		goto t
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kp {
		goto t
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kq
	if kq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
t:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if eb == 0 {
		goto u
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kr {
		goto u
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ks
	if ks != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
u:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ec == 0 {
		goto v
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < kt {
		goto v
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ku
	if ku != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
v:
	kv = m.G1
	Fn11546(m, kv+65039, 970, kv+2541)
	a = m.M
	cV = b
	cW = 0
i:
	m.G0 = cV + 224
	return cW
g:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d8 == 0 {
		goto h
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < kl {
		goto h
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = km
	if km != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 5
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7 + 65069
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7 + 27635
	ns = m.G15
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, d7+124861, b+128)
	a = m.M
	goto g
bk:
	cU = be + 2
	goto d
bl:
	cU = be + 3
	goto d
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
bm:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	kO = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < fs {
		goto bn
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = fs + 1
bn:
	ft = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[305])))
	et = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[306])))
	kR = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, et, kR)
	a = m.M
	if cC == 0 {
		goto bo
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fu {
		N = cC
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fu + 1
	N = cC
ah:
	kX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kY = m.G12
	if kX == kY {
		goto bp
	}
	fB = b + 164
	bg = 0
	cD = N
	fC = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	fD = 0
	J = Fn11533(m, cD, fB, fC, fD)
	a = m.M
	if bg == fD {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	fG = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ai:
	kZ = m.G5
	bh = 0
	if J != 0 {
		goto br
	}
	F = bh
	G = e
	H = kZ
	I = 974
a:
	a2 = 0
	aj = b
	ak = F
	al = a2
	am = a2
	an = G
	ao = H
	ap = I
	aq = a2
	ar = a2
	as = a2
	at = a2
	au = a2
b:
	jQ = m.G1
	Fn11546(m, jQ+65039, ap, jQ+2541)
	a = m.M
	A = aj
	a3 = 0
	a4 = ak
	a5 = al
	a6 = am
	cB = an
	a7 = ao
	a8 = aq
	a9 = ar
	ba = as
	bb = at
	bc = au
x:
	if a7 == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if a5 == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	if a9 == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	if a6 == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	if bc == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	if bb == 0 {
		goto F
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j5 {
		goto F
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j6
	if j6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j7 {
		goto G
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = j8
	if j8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	j9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j9 {
		goto aj
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ka
	if ka != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aj:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if d2 == 0 {
		goto H
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < kb {
		goto H
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kc
	if kc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if d3 == 0 {
		goto I
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < kd {
		goto I
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ke
	if ke != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if d4 == 0 {
		goto J
	}
	kf = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kf {
		goto J
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = kg
	if kg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+204))
	if d5 == 0 {
		goto K
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kh {
		goto K
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ki
	if ki != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
K:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+208))
	if d6 == 0 {
		cV = A
		cW = a3
		goto i
	}
	kj = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kj {
		cV = A
		cW = a3
		goto i
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = kk
	if kk != 0 {
		cV = A
		cW = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	cV = A
	cW = a3
	goto i
ak:
	fm = (1 - l2) & 3
	if fm == 0 {
		es = l2
		goto bs
	}
	eq = b + 192 + l2<<2
	fn = fm
	er = l2
bt:
	kH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if kH == 0 {
		cU = er
		goto d
	}
	fo = er + 1
	fp = fn + -1
	if fp != 0 {
		eq = eq + 4
		fn = fp
		er = fo
		goto bt
	}
	es = fo
bs:
	if uint32(l2+-2) < 3 {
		goto j
	}
	bd = b + 192 + es<<2
	be = es
bu:
	kI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if kI == 0 {
		cU = be
		goto d
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if kJ != 0 {
		goto bv
	}
	cU = be + 1
	goto d
bh:
	ep = 0
	kF = m.G1
	kG = Fn11665(m, l3, fb, b+160, ep, b+192, l2, cX, kF+65069, ep)
	a = m.M
	if kG < ep {
		goto g
	}
	goto ak
ac:
	if l2 != 5 {
		goto bj
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < fh {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = fh + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < fi {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = fi + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < fj {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = fj + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < fk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = fk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < fl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = fl + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo
	goto j
ad:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	fg = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < fg {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = fg + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ei
	ej = 0
	kA = m.G1
	kB = Fn11665(m, l3, fb, b+160, ej, b+192, l2, cX, kA+65069, ej)
	a = m.M
	if kB < ej {
		goto g
	}
	if 4 < uint32(l2) {
		goto j
	}
	goto ak
ae:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ff {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = ff + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eh
	goto ad
af:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < fe {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = fe + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eg
	goto ae
ag:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < fd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = fd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ef
	goto af
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < fc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = fc + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ee
	goto ag
bv:
	kK = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if kK == 0 {
		goto bk
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if kL == 0 {
		goto bl
	}
	fq = be + 4
	if fq != 5 {
		bd = bd + 16
		be = fq
		goto bu
	}
	goto j
al:
	F = 0
	G = e
	H = jP
	I = 974
	goto a
bo:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto bG
	}
	kS = m.G22
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.G5
	kV = m.Env.PyErr_GivenExceptionMatches(m, fv, kT)
	a = m.M
	if kV == 0 {
		jP = kU
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	kW = m.G5
	fw = Fn11549(m, et)
	a = m.M
	if fw == 0 {
		jP = kW
		goto al
	}
	N = fw
	goto ah
bp:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < fx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = fx + 1
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < fy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = fy + 1
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	fB = b + 160
	bg = ev
	cD = eu
	fC = 2
	goto bq
br:
	k0 = m.G18
	if J == k0 {
		goto an
	}
	k1 = m.G17
	if J == k1 {
		goto an
	}
	k2 = m.G5
	if J != k2 {
		goto bJ
	}
an:
	k3 = m.G18
	fK = base.B2i32(J == k3)
bK:
	fL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fL {
		goto ao
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fM
	if fM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	if fK != 0 {
		goto bL
	}
	fN = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[305])))
	ew = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[307])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, k5, ew, k6)
	a = m.M
	if cE == 0 {
		goto bM
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fO {
		O = cE
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fO + 1
	O = cE
ap:
	lc = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[308])))
	ld = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if fS == 0 {
		goto bN
	}
	le = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, O, fR)
	a = m.M
	P = le
bO:
	lg = m.G5
	if P != 0 {
		goto bP
	}
	gm = lg
	gn = 975
	gp = O
	gq = 0
bQ:
	eD = 0
	gs = eD
	gt = eD
	gu = gm
	gv = gn
	gw = gp
	gx = gq
	gy = eD
bR:
	av = 0
	bt = gs
	bu = av
	bv = gt
	bw = av
	bx = av
	by = e
	bz = gu
	bA = gv
	bB = av
	bC = gw
	bD = gx
	bE = av
	bF = av
	bG = av
	bH = av
	bI = gy
L:
	jn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jn {
		bJ = bt
		bK = bu
		bL = bv
		bM = bw
		bN = bx
		bO = by
		bP = bz
		bQ = bA
		bR = bB
		bS = bD
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		goto k
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jo
	if jo != 0 {
		bJ = bt
		bK = bu
		bL = bv
		bM = bw
		bN = bx
		bO = by
		bP = bz
		bQ = bA
		bR = bB
		bS = bD
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		goto k
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bJ = bt
	bK = bu
	bL = bv
	bM = bw
	bN = bx
	bO = by
	bP = bz
	bQ = bA
	bR = bB
	bS = bD
	bT = bE
	bU = bF
	bV = bG
	bW = bH
	bX = bI
k:
	if bL == 0 {
		aN = bJ
		bY = bK
		bZ = bM
		b0 = bN
		b1 = bO
		b2 = bP
		b3 = bQ
		b4 = bR
		b5 = bS
		b6 = bT
		b7 = bU
		b8 = bV
		b9 = bW
		ca = bX
		goto M
	}
	dA = bJ
	dB = bK
	dC = bL
	dD = bM
	dE = bN
	dF = bO
	dG = bP
	dH = bQ
	dI = bR
	dJ = bS
	dK = bT
	dL = bU
	dM = bV
	dN = bW
	dO = bX
bS:
	jp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jp {
		aN = dA
		bY = dB
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		b5 = dJ
		b6 = dK
		b7 = dL
		b8 = dM
		b9 = dN
		ca = dO
		goto M
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = jq
	if jq != 0 {
		aN = dA
		bY = dB
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		b5 = dJ
		b6 = dK
		b7 = dL
		b8 = dM
		b9 = dN
		ca = dO
		goto M
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	aN = dA
	bY = dB
	bZ = dD
	b0 = dE
	b1 = dF
	b2 = dG
	b3 = dH
	b4 = dI
	b5 = dJ
	b6 = dK
	b7 = dL
	b8 = dM
	b9 = dN
	ca = dO
M:
	if aN == 0 {
		goto aq
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jr {
		goto aq
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = js
	if js != 0 {
		cb = bZ
		cc = b0
		cd = bY
		ce = b1
		cf = b2
		cg = b3
		ch = b4
		ci = b5
		cj = b6
		ck = b7
		cl = b9
		cm = ca
		cn = b8
		goto l
	}
	jx = aN
	jy = bZ
	jz = b0
	jA = bY
	jB = b1
	jC = b2
	jD = b3
	jE = b4
	jF = b5
	jG = b6
	jH = b7
	jI = b9
	jJ = ca
	jK = b8
bT:
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
	cb = jy
	cc = jz
	cd = jA
	ce = jB
	cf = jC
	cg = jD
	ch = jE
	ci = jF
	cj = jG
	ck = jH
	cl = jI
	cm = jJ
	cn = jK
l:
	if cm == 0 {
		co = b
		cp = cb
		cq = cc
		cr = cd
		cs = ce
		ct = cf
		cu = cg
		cv = ch
		cw = ci
		cx = cj
		cy = ck
		cz = cl
		cA = cn
		goto m
	}
	aO = b
	aP = cb
	aQ = cc
	aR = cd
	aS = ce
	aT = cf
	aU = cg
	aV = ch
	aW = ci
	aX = cj
	aY = ck
	aZ = cl
	a0 = cm
	a1 = cn
n:
	jL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jL {
		co = aO
		cp = aP
		cq = aQ
		cr = aR
		cs = aS
		ct = aT
		cu = aU
		cv = aV
		cw = aW
		cx = aX
		cy = aY
		cz = aZ
		cA = a1
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jM
	if jM != 0 {
		co = aO
		cp = aP
		cq = aQ
		cr = aR
		cs = aS
		ct = aT
		cu = aU
		cv = aV
		cw = aW
		cx = aX
		cy = aY
		cz = aZ
		cA = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	co = aO
	cp = aP
	cq = aQ
	cr = aR
	cs = aS
	ct = aT
	cu = aU
	cv = aV
	cw = aW
	cx = aX
	cy = aY
	cz = aZ
	cA = a1
m:
	if cw == 0 {
		aj = co
		ak = cp
		al = cq
		am = cr
		an = cs
		ao = ct
		ap = cu
		aq = cv
		ar = cx
		as = cy
		at = cz
		au = cA
		goto b
	}
	dP = co
	dQ = cp
	dR = cq
	dS = cr
	dT = cs
	dU = ct
	dV = cu
	dW = cv
	dX = cw
	dY = cx
	dZ = cy
	d0 = cz
	d1 = cA
bU:
	jN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jN {
		aj = dP
		ak = dQ
		al = dR
		am = dS
		an = dT
		ao = dU
		ap = dV
		aq = dW
		ar = dY
		as = dZ
		at = d0
		au = d1
		goto b
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jO
	if jO != 0 {
		aj = dP
		ak = dQ
		al = dR
		am = dS
		an = dT
		ao = dU
		ap = dV
		aq = dW
		ar = dY
		as = dZ
		at = d0
		au = d1
		goto b
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	aj = dP
	ak = dQ
	al = dR
	am = dS
	an = dT
	ao = dU
	ap = dV
	aq = dW
	ar = dY
	as = dZ
	at = d0
	au = d1
	goto b
c:
	jv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jv {
		cb = W
		cc = X
		cd = Y
		ce = Z
		cf = aa
		cg = ab
		ch = ac
		ci = ad
		cj = ae
		ck = af
		cl = ag
		cm = ah
		cn = ai
		goto l
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jw
	if jw != 0 {
		cb = W
		cc = X
		cd = Y
		ce = Z
		cf = aa
		cg = ab
		ch = ac
		ci = ad
		cj = ae
		ck = af
		cl = ag
		cm = ah
		cn = ai
		goto l
	}
	jx = V
	jy = W
	jz = X
	jA = Y
	jB = Z
	jC = aa
	jD = ab
	jE = ac
	jF = ad
	jG = ae
	jH = af
	jI = ag
	jJ = ah
	jK = ai
	goto bT
N:
	U = 0
	V = e6
	W = U
	X = U
	Y = U
	Z = e
	aa = e7
	ab = e8
	ac = e9
	ad = U
	ae = U
	af = U
	ag = U
	ah = U
	ai = U
	goto c
bJ:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	k4 = m.G5
	if fI <= fJ {
		fK = fJ
		goto bK
	}
	e6 = J
	e7 = k4
	e8 = 974
	e9 = fI
	goto N
ar:
	F = bh
	G = e
	H = ju
	I = 975
	goto a
as:
	F = 0
	G = e
	H = jt
	I = 979
	goto a
O:
	if dt == 0 {
		bJ = dk
		bK = dl
		bL = dm
		bM = dn
		bN = do
		bO = dp
		bP = dq
		bQ = dr
		bR = ds
		bS = du
		bT = dv
		bU = dw
		bV = dx
		bW = dy
		bX = dz
		goto k
	}
	bt = dk
	bu = dl
	bv = dm
	bw = dn
	bx = do
	by = dp
	bz = dq
	bA = dr
	bB = ds
	bC = dt
	bD = du
	bE = dv
	bF = dw
	bG = dx
	bH = dy
	bI = dz
	goto L
at:
	F = bh
	G = e
	H = f
	I = 982
	goto a
au:
	bs = 0
	co = b
	cp = bs
	cq = bs
	cr = bs
	cs = h
	ct = f
	cu = 987
	cv = g
	cw = cJ
	cx = bs
	cy = d
	cz = bs
	cA = bs
	goto m
av:
	jj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jj {
		goto aw
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jk
	if jk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	no = Fn11686(m)
	a = m.M
	if no != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ji
	jl = m.G1
	if aJ != 0 {
		goto bW
	}
	jm = 27635
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jl + jm
	np = m.G9
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, jl+53039, b+80)
	a = m.M
bV:
	dk = 0
	dl = p
	dm = 0
	dn = j
	do = o
	dp = h
	dq = f
	dr = 987
	ds = g
	dt = aJ
	du = c
	dv = q
	dw = d
	dx = n
	dy = k
	dz = i
	goto O
ax:
	aO = b
	aP = j
	aQ = c
	aR = l
	aS = h
	aT = f
	aU = 988
	aV = g
	aW = x
	aX = t
	aY = d
	aZ = k
	a0 = i
	a1 = n
	goto n
o:
	V = u
	W = j
	X = c
	Y = l
	Z = h
	aa = f
	ab = dj
	ac = g
	ad = x
	ae = t
	af = d
	ag = k
	ah = i
	ai = K
	goto c
ay:
	je = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	nk = Fn11686(m)
	a = m.M
	if nk != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jd
	jg = m.G1
	if aL != 0 {
		goto bZ
	}
	jh = 27635
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jg + jh
	nl = m.G9
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, jg+53039, b+32)
	a = m.M
bY:
	dk = 0
	dl = l
	dm = 0
	dn = j
	do = c
	dp = h
	dq = f
	dr = 989
	ds = g
	dt = aL
	du = x
	dv = t
	dw = d
	dx = K
	dy = k
	dz = i
	goto O
b1:
	aM = 0
	aj = b
	ak = aM
	al = aM
	am = aM
	an = e
	ao = D
	ap = 981
	aq = aM
	ar = aM
	as = aM
	at = gY
	au = aM
	goto b
aA:
	if g0 == 0 {
		goto b2
	}
	g1 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[305])))
	eH = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[309])))
	lS = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, lR, eH, lS)
	a = m.M
	if cH == 0 {
		goto b3
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < g2 {
		S = cH
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = g2 + 1
	S = cH
aB:
	lW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lX = m.G12
	if lW == lX {
		goto b4
	}
	g9 = b + 164
	ha = -2147483646
	bl = 0
	cI = S
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	hb = 0
	eK = Fn11533(m, cI, g9, ha, hb)
	a = m.M
	if bl == hb {
		goto P
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hc {
		goto P
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hd
	if hd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
P:
	he = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < he {
		goto aC
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hf
	if hf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aC:
	if eK != 0 {
		goto b6
	}
	F = 0
	G = e
	H = f
	I = 982
	goto a
e:
	gX = m.G18
	eG = base.B2i32(D == gX)
	if D == gX {
		c2 = eG
		goto Q
	}
	lP = m.G17
	if D == lP {
		c2 = eG
		goto Q
	}
	lQ = m.G5
	if D == lQ {
		c2 = eG
		goto Q
	}
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if gZ < gY {
		goto b1
	}
	c2 = gZ
Q:
	g0 = c2
	f = D
	goto aA
aD:
	lO = m.G5
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	D = gW
	goto e
b7:
	lI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lJ = m.G12
	if lI == lJ {
		goto b8
	}
	az = 0
	gD = b + 164
	gE = -2147483648
	bk = B
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	lK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[310])))
	if aA == 0 {
		gQ = az
		gR = ay
		gS = bk
		gT = bj
		goto ca
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gF + 1
cb:
	c0 = m.Env.PyObject_Vectorcall(m, bk, gD, gE, aA)
	a = m.M
	if az == 0 {
		goto R
	}
	gG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gG {
		goto R
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gH
	if gH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	gI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gI {
		goto aE
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gJ
	if gJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	gK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gK {
		goto aF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gL
	if gL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	gM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	gO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gO {
		goto aH
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gP
	if gP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aH:
	if c0 != 0 {
		goto cc
	}
	c1 = 0
	gQ = c1
	gR = c1
	gS = c1
	gT = c1
ca:
	R = 0
	lL = m.G5
	dk = gQ
	dl = R
	dm = gR
	dn = R
	do = R
	dp = e
	dq = lL
	dr = 979
	ds = R
	dt = gS
	du = R
	dv = R
	dw = R
	dx = R
	dy = R
	dz = gT
	goto O
cd:
	lH = m.G5
	bj = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bj != 0 {
		goto b7
	}
	gr = 0
	gs = gr
	gt = ay
	gu = lH
	gv = gl
	gw = B
	gx = gk
	gy = gr
	goto bR
bL:
	eA = m.Env.PyObject_Size(m, L)
	a = m.M
	lm = m.G5
	f7 = 977
	if eA == -1 {
		F = bh
		G = e
		H = lm
		I = f7
		goto a
	}
	ln = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[311])))
	lo = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if f9 == 0 {
		goto ce
	}
	lp = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, bf, f8)
	a = m.M
	ax = lp
cf:
	lr = m.G5
	if ax == 0 {
		F = bh
		G = e
		H = lr
		I = f7
		goto a
	}
	eB = m.Env.PyObject_Size(m, ax)
	a = m.M
	ls = m.G5
	if eB != -1 {
		goto cg
	}
	e6 = ax
	e7 = ls
	e8 = 977
	e9 = 0
	goto N
bM:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto ch
	}
	k7 = m.G22
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.G5
	la = m.Env.PyErr_GivenExceptionMatches(m, fP, k8)
	a = m.M
	if la == 0 {
		ju = k9
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	lb = m.G5
	fQ = Fn11549(m, ew)
	a = m.M
	if fQ == 0 {
		ju = lb
		goto ar
	}
	O = fQ
	goto ap
bN:
	lf = m.Env.PyObject_GetAttr(m, O, fR)
	a = m.M
	P = lf
	goto bO
bP:
	fT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	lh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	li = m.G12
	if lh == li {
		goto ci
	}
	cF = P
	bi = 0
	fZ = b + 164
	f0 = -2147483648
cj:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	cZ = Fn11533(m, cF, fZ, f0, ez)
	a = m.M
	if bi == ez {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f3 {
		goto aJ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = f4
	if f4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aJ:
	lj = m.G5
	if cZ != 0 {
		goto ck
	}
	F = 0
	G = e
	H = lj
	I = 975
	goto a
ci:
	ex = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < fV {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = fV + 1
cl:
	fW = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < fW {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = fW + 1
cm:
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fX {
		goto aK
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fY
	if fY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aK:
	cF = ex
	bi = ey
	fZ = b + 160
	f0 = 1
	goto cj
ck:
	lk = m.G5
	f5 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < f5 {
		D = cZ
		goto e
	}
	ll = m.G5
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = f6
	if f6 == 0 {
		gW = cZ
		goto aD
	}
	D = cZ
	goto e
ce:
	lq = m.Env.PyObject_GetAttr(m, bf, f8)
	a = m.M
	ax = lq
	goto cf
cg:
	ga = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	lt = m.G5
	if eA == eB {
		g0 = 0
		f = lt
		goto aA
	}
	gc = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[305])))
	eC = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[307])))
	lv = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, lu, eC, lv)
	a = m.M
	if cG == 0 {
		goto cn
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gd {
		Q = cG
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gd + 1
	Q = cG
aM:
	lB = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[312])))
	lC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gh == 0 {
		goto co
	}
	lD = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, Q, gg)
	a = m.M
	B = lD
cp:
	lF = m.G5
	if B != 0 {
		goto cq
	}
	C = 0
	dA = C
	dB = C
	dC = Q
	dD = C
	dE = C
	dF = e
	dG = lF
	dH = 979
	dI = C
	dJ = C
	dK = C
	dL = C
	dM = C
	dN = C
	dO = C
	goto bS
cn:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto cr
	}
	lw = m.G22
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.G5
	lz = m.Env.PyErr_GivenExceptionMatches(m, ge, lx)
	a = m.M
	if lz == 0 {
		jt = ly
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	lA = m.G5
	gf = Fn11549(m, eC)
	a = m.M
	if gf == 0 {
		jt = lA
		goto as
	}
	Q = gf
	goto aM
co:
	lE = m.Env.PyObject_GetAttr(m, Q, gg)
	a = m.M
	B = lE
	goto cp
cq:
	gi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gi {
		goto aN
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gj
	if gj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aN:
	lG = m.G5
	gk = 0
	gl = 979
	ay = m.Env.PyLong_FromSsize_t(m, eA)
	a = m.M
	if ay != 0 {
		goto cd
	}
	gm = lG
	gn = gl
	gp = B
	gq = gk
	goto bQ
b8:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < gz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = gz + 1
cs:
	gA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gA {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gA + 1
ct:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		goto aO
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	az = eF
	gD = b + 160
	gE = 1
	bk = eE
	goto b9
cc:
	lM = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < gU {
		D = c0
		goto e
	}
	lN = m.G5
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = gV
	if gV != 0 {
		D = c0
		goto e
	}
	gW = c0
	goto aD
b2:
	lY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+87)))
	if lZ&4 == 0 {
		goto cu
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		h = e
		goto cv
	}
	hi = hh + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hi
	hk = e
	eM = hi
cw:
	if 1073741823 < eM {
		goto aP
	}
	hl = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hl
	if hl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aP:
	h = hk
cv:
	hm = 0
	g = m.Env.PyList_New(m, hm)
	a = m.M
	if g != 0 {
		goto cx
	}
	F = hm
	G = h
	H = f
	I = 985
	goto a
b3:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cy
	}
	lT = m.G22
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, g3, lU)
	a = m.M
	if lV == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	g4 = Fn11549(m, eH)
	a = m.M
	if g4 == 0 {
		goto at
	}
	S = g4
	goto aB
b4:
	eI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < g5 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = g5 + 1
cz:
	g6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < g6 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = g6 + 1
cA:
	g7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g7 {
		goto aQ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g8
	if g8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	g9 = b + 160
	ha = 3
	bl = eJ
	cI = eI
	goto b5
b6:
	c3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c3 == 0 {
		e6 = eK
		e7 = f
		e8 = 982
		e9 = 0
		goto N
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hg + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(c3)+20)) = eK
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = L
	aw = 0
	A = b
	a3 = c3
	a4 = aw
	a5 = aw
	a6 = aw
	cB = e
	a7 = f
	a8 = aw
	a9 = aw
	ba = aw
	bb = aw
	bc = aw
	goto x
cu:
	eL = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if eL == 0 {
		F = bh
		G = e
		H = f
		I = 984
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hj {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hj + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(eL)+16)) = e
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	hk = eL
	eM = l4
	goto cw
cx:
	hn = 0
	d = m.Env.PyList_New(m, hn)
	a = m.M
	if d == 0 {
		bm = 0
		aj = b
		ak = hn
		al = bm
		am = bm
		an = h
		ao = f
		ap = 986
		aq = g
		ar = bm
		as = bm
		at = bm
		au = bm
		goto b
	}
	l5 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[313])))
	ho = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ho {
		cJ = eN
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = ho + 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[313])))
	cJ = l7
cD:
	l8 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[311])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if hq == 0 {
		goto cE
	}
	ma = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, bf, hp)
	a = m.M
	bn = ma
cF:
	if bn == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hr = b + 164
	hs = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[314])))
	eO = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[315])))
	if eO != mc {
		goto cG
	}
	ht = 24
cH:
	hu = *(*int32)(unsafe.Add(a, uint32(c4+ht)))
	if hu == 0 {
		goto aR
	}
	mf = m.T0[hu].(func(*base.Module, int32, int32, int32, int32) int32)(m, c4, hr, -2147483646, 0)
	a = m.M
	v = mf
cI:
	hv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hv {
		goto aS
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hw
	if hw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aS:
	if v == 0 {
		goto au
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mh = m.G14
	if hx == mh {
		goto cJ
	}
	mi = m.G13
	if hx != mi {
		goto cK
	}
cJ:
	hy = *(*int32)(unsafe.Add(a, uint32(v)))
	if hy <= 1073741823 {
		goto cL
	}
	i = v
	c9 = 0
	cL = 0
T:
	bp = 0
	aB = bp
	aC = bp
	aD = bp
	aE = cJ
	aF = bp
	aG = bp
	aH = bp
	aI = c9
	j = aB
	o = aC
	p = aD
	c = aE
	q = aF
	k = aG
	n = aH
	T = aI
U:
	if cL != 0 {
		goto cM
	}
	ml = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mm = m.G14
	hF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ml != mm {
		goto cN
	}
	if hF <= T {
		goto p
	}
	mn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(mn+T<<2)))
	hG = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if hG < 1073741824 {
		eS = eQ
		hI = hG
		goto aT
	}
	eT = eQ
aU:
	r = eT
	dc = T + 1
cO:
	hS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mv = m.G13
	if hS == mv {
		goto cP
	}
	mw = m.G14
	if hS != mw {
		goto cQ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hT != 2 {
		cM = hT
		goto aV
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hV {
		hW = hU
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hV + 1
	mx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hW = mx
cR:
	eV = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(eV)))
	if hX <= 1073741823 {
		eX = eV
		h3 = hX
		h4 = dd
		goto aW
	}
	cN = eV
	cO = dd
aX:
	h5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h5 {
		l = cN
		t = cO
		goto q
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h6
	if h6 == 0 {
		ib = r
		ic = cN
		id = cO
		goto aY
	}
	l = cN
	t = cO
q:
	if q == 0 {
		goto V
	}
	ie = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ie {
		goto V
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ig
	if ig != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if p == 0 {
		goto W
	}
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		goto W
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ij + 1
cS:
	if o == 0 {
		goto X
	}
	ik = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ik {
		goto X
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = il
	if il != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G26
	mJ = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[316])))
	if im != mI {
		goto cT
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eZ&1 == 0 {
		goto cU
	}
	in = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < in {
		x = bq
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = in + 1
	x = bq
aZ:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto a0
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = it
	if it != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	E = m.Env.PySequence_List(m, h)
	a = m.M
	if E == 0 {
		goto ax
	}
	mT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if mT <= e0 {
		goto cV
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e0 + 1
	mU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(mU+e0<<2))) = c
cX:
	K = m.Env.PyList_AsTuple(m, E)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iv {
		goto a1
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iw
	if iw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	if K == 0 {
		goto ax
	}
	if n == 0 {
		goto Y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ix {
		goto Y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iy
	if iy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	iz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iz {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iz + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	mW = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[317])))
	if aK != 0 {
		goto cZ
	}
	iF = l
c0:
	bJ = 0
	bK = l
	bL = iF
	bM = j
	bN = c
	bO = h
	bP = f
	bQ = 989
	bR = g
	bS = x
	bT = t
	bU = d
	bV = K
	bW = k
	bX = i
	goto k
cE:
	mb = m.Env.PyObject_GetAttr(m, bf, hp)
	a = m.M
	bn = mb
	goto cF
aR:
	mg = m.Env.PyObject_VectorcallDict(m, c4, hr, int32(-2147483646), int32(0))
	a = m.M
	v = mg
	goto cI
cG:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+85)))
	if md&8 == 0 {
		goto aR
	}
	me = *(*int32)(unsafe.Add(a, uint32(eO)+28))
	ht = me
	goto cH
a2:
	if 1073741823 < eP {
		i = c6
		c9 = c7
		cL = c8
		goto T
	}
	hE = eP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hE
	if hE != 0 {
		i = c6
		c9 = c7
		cL = c8
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = c6
	c9 = c7
	cL = c8
	goto T
cK:
	hB = 987
	hC = 0
	c5 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if c5 != 0 {
		goto c1
	}
	bo = 0
	V = v
	W = bo
	X = hC
	Y = bo
	Z = h
	aa = f
	ab = hB
	ac = g
	ad = cJ
	ae = bo
	af = d
	ag = bo
	ah = bo
	ai = bo
	goto c
cL:
	hz = hy + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = hz
	hA = 0
	eP = hz
	c6 = v
	c7 = hA
	c8 = hA
	goto a2
c1:
	mj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mj)+112))
	if hD == 0 {
		cK = 0
		V = v
		W = cK
		X = hC
		Y = cK
		Z = h
		aa = f
		ab = hB
		ac = g
		ad = cJ
		ae = cK
		af = d
		ag = cK
		ah = c5
		ai = cK
		goto c
	}
	mk = *(*int32)(unsafe.Add(a, uint32(v)))
	eP = mk
	c6 = c5
	c7 = -1
	c8 = hD
	goto a2
p:
	hL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hL {
		goto a3
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hM
	if hM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hN {
		goto a4
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hO
	if hO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	mr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mr == 0 {
		goto c2
	}
	da = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if da != 0 {
		goto c3
	}
	aj = b
	ak = j
	al = o
	am = p
	an = h
	ao = f
	ap = 996
	aq = g
	ar = q
	as = d
	at = k
	au = n
	goto b
cM:
	hJ = m.T0[cL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if hJ != 0 {
		r = hJ
		dc = T
		goto cO
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto p
	}
	mo = m.G25
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = Fn11570(m, hK, mp)
	a = m.M
	if mq != 0 {
		goto c4
	}
	aO = b
	aP = j
	aQ = o
	aR = p
	aS = h
	aT = f
	aU = 987
	aV = g
	aW = c
	aX = q
	aY = d
	aZ = k
	a0 = i
	a1 = n
	goto n
aT:
	*(*int32)(unsafe.Add(a, uint32(eS))) = hI + 1
	eT = eS
	goto aU
cN:
	if hF <= T {
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i+16+T<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < hH {
		eT = eR
		goto aU
	}
	eS = eR
	hI = hH
	goto aT
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
c2:
	eU = m.Env.PyList_AsTuple(m, g)
	a = m.M
	if eU != 0 {
		goto c5
	}
	aj = b
	ak = j
	al = o
	am = p
	an = h
	ao = f
	ap = 998
	aq = g
	ar = q
	as = d
	at = k
	au = n
	goto b
c3:
	hP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hP + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = L
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hQ + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(da)+20)) = d
	A = b
	a3 = da
	a4 = j
	a5 = o
	a6 = p
	cB = h
	a7 = f
	a8 = g
	a9 = q
	ba = d
	bb = k
	bc = n
	goto x
c5:
	db = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if db == 0 {
		dP = b
		dQ = j
		dR = o
		dS = p
		dT = h
		dU = f
		dV = 998
		dW = g
		dX = eU
		dY = q
		dZ = d
		d0 = k
		d1 = n
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = eU
	ms = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < hR {
		goto c8
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = hR + 1
c8:
	mu = m.G5
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = mu
	A = b
	a3 = db
	a4 = j
	a5 = o
	a6 = p
	cB = h
	a7 = f
	a8 = g
	a9 = q
	ba = d
	bb = k
	bc = n
	goto x
aY:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	l = ic
	t = id
	goto q
c9:
	h7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	mF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(mF)+112))
	aJ = m.T0[eY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aJ != 0 {
		goto da
	}
	ji = 0
	goto av
a6:
	V = r
	W = j
	X = o
	Y = p
	Z = h
	aa = f
	ab = 987
	ac = g
	ad = c
	ae = q
	af = d
	ag = k
	ah = i
	ai = n
	goto c
cQ:
	w = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if w != 0 {
		goto c9
	}
	goto a6
aW:
	*(*int32)(unsafe.Add(a, uint32(eX))) = h3 + 1
	cN = eX
	cO = h4
	goto aX
db:
	de = *(*int32)(unsafe.Add(a, uint32(r)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < h1 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = h1 + 1
dc:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741824 <= h2 {
		cN = eW
		cO = de
		goto aX
	}
	eX = eW
	h3 = h2
	h4 = de
	goto aW
aV:
	if cM < 3 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	my = m.G1
	mz = m.G9
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_Format(m, mA, my+124945, b+48)
	a = m.M
	goto a6
cP:
	hY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hY == 2 {
		goto db
	}
	cM = hY
	goto aV
dd:
	if cM < 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	hZ = m.G1
	if cM == 1 {
		goto df
	}
	h0 = 27635
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ + h0
	mC = m.G9
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_Format(m, mD, hZ+53039, b+64)
	a = m.M
de:
	V = r
	W = j
	X = o
	Y = p
	Z = h
	aa = f
	ab = 987
	ac = g
	ad = c
	ae = q
	af = d
	ag = k
	ah = i
	ai = n
	goto c
df:
	h0 = 125320
	goto dg
da:
	cP = m.T0[eY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if cP == 0 {
		ji = 1
		goto av
	}
	mG = m.T0[eY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mH = Fn11684(m, mG)
	a = m.M
	if !(0 <= mH) {
		bt = w
		bu = p
		bv = cP
		bw = j
		bx = o
		by = h
		bz = f
		bA = 987
		bB = g
		bC = aJ
		bD = c
		bE = q
		bF = d
		bG = n
		bH = k
		bI = i
		goto L
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h9 {
		l = cP
		t = aJ
		goto q
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ia
	if ia != 0 {
		l = cP
		t = aJ
		goto q
	}
	ib = w
	ic = cP
	id = aJ
	goto aY
f:
	if br != 0 {
		x = br
		goto aZ
	}
	aO = b
	aP = j
	aQ = c
	aR = l
	aS = h
	aT = f
	aU = 987
	aV = g
	aW = c
	aX = t
	aY = d
	aZ = k
	a0 = i
	a1 = n
	goto n
dh:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if io != 0 {
		goto di
	}
	ir = iq
dj:
	mS = m.Env.PyLong_FromLong(m, ir+1)
	a = m.M
	br = mS
	goto f
cT:
	mP = m.G10
	if im != mP {
		goto dk
	}
	nA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mQ = m.Env.PyFloat_FromDouble(m, base.F64_add(nA, float64(1)))
	a = m.M
	br = mQ
	goto f
cU:
	io = eZ & 2
	ip = int32(uint32(eZ) >> 3)
	if ip == 1 {
		goto dh
	}
	if ip != 2 {
		goto dl
	}
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kx = ny<<30 | nz
	if io != 0 {
		goto dm
	}
	ky = kx
dn:
	mK = m.Env.PyLong_FromLongLong(m, ky+1)
	a = m.M
	br = mK
	goto f
dl:
	mL = m.G26
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+48))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	br = mO
	goto f
dm:
	ky = 0 - kx
	goto dn
dk:
	mR = m.Env.PyNumber_Add(m, c, bq)
	a = m.M
	br = mR
	goto f
di:
	ir = 0 - iq
	goto dj
cV:
	mV = m.Env.PyList_Append(m, E, c)
	a = m.M
	if 0 <= mV {
		goto cX
	}
	V = E
	W = j
	X = c
	Y = l
	Z = h
	aa = f
	ab = 988
	ac = g
	ad = x
	ae = t
	af = d
	ag = k
	ah = i
	ai = n
	goto c
do:
	iG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mZ = m.G13
	if iG == mZ {
		goto dp
	}
	m0 = m.G14
	if iG != m0 {
		goto dq
	}
	iH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if iH != 2 {
		cQ = iH
		goto a7
	}
	iI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	df = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iJ {
		iK = iI
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = iJ + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iK = m1
dr:
	e1 = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(e1)))
	if iL <= 1073741823 {
		e3 = e1
		iS = iL
		iT = df
		goto a8
	}
	cR = e1
	cS = df
a9:
	iU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iU {
		s = cR
		z = cS
		goto r
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iV
	if iV == 0 {
		i0 = u
		i1 = cR
		i2 = cS
		goto ba
	}
	s = cR
	z = cS
r:
	if k == 0 {
		goto Z
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i3 {
		goto Z
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i4
	if i4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	if j == 0 {
		goto aa
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i5 {
		goto aa
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i6
	if i6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	nc = m.G18
	if s == nc {
		goto bb
	}
	nd = m.G17
	if s == nd {
		goto bb
	}
	ne = m.G5
	if s != ne {
		goto ds
	}
bb:
	nf = m.G18
	i8 = base.B2i32(s == nf)
dt:
	if i8 == 0 {
		goto du
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i9 <= dh {
		goto bc
	}
	if dh <= i9>>1 {
		goto bc
	}
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ja {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ja + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dh + 1
	ng = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ng+dh<<2))) = s
dw:
	aB = s
	aC = c
	aD = l
	aE = x
	aF = t
	aG = z
	aH = K
	aI = dc
	j = aB
	o = aC
	p = aD
	c = aE
	q = aF
	k = aG
	n = aH
	T = aI
	goto U
cZ:
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iA {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = iA + 1
dx:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[318])))
	u = m.Env.PyObject_VectorcallMethod(m, mY, b+160, int32(-2147483645), aK)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iB {
		goto bd
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iC
	if iC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bd:
	iD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iD {
		goto be
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iE
	if iE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
be:
	if u != 0 {
		goto do
	}
	iF = 0
	goto c0
ba:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	s = i1
	z = i2
	goto r
dq:
	y = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if y != 0 {
		goto dy
	}
	dj = 989
	goto o
a8:
	*(*int32)(unsafe.Add(a, uint32(e3))) = iS + 1
	cR = e3
	cS = iT
	goto a9
dz:
	dg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < iQ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = iQ + 1
dA:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741824 <= iR {
		cR = e2
		cS = dg
		goto a9
	}
	e3 = e2
	iS = iR
	iT = dg
	goto a8
a7:
	if cQ < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	m2 = m.G1
	m3 = m.G9
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, m2+124945, b)
	a = m.M
	dj = 989
	goto o
dp:
	iM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if iM == 2 {
		goto dz
	}
	cQ = iM
	goto a7
dB:
	iN = 989
	if cQ < 0 {
		dj = iN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	iO = m.G1
	if cQ == 1 {
		goto dC
	}
	iP = 27635
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iO + iP
	m6 = m.G9
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_Format(m, m7, iO+53039, b+16)
	a = m.M
	dj = iN
	goto o
dC:
	iP = 125320
	goto dD
dy:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iW {
		goto bf
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	if iX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bf:
	m9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(m9)+112))
	aL = m.T0[e4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aL == 0 {
		jd = 0
		goto ay
	}
	cT = m.T0[e4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if cT == 0 {
		jd = 1
		goto ay
	}
	na = m.T0[e4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nb = Fn11684(m, na)
	a = m.M
	if !(0 <= nb) {
		bt = y
		bu = l
		bv = cT
		bw = j
		bx = c
		by = h
		bz = f
		bA = 989
		bB = g
		bC = aL
		bD = x
		bE = t
		bF = d
		bG = K
		bH = k
		bI = i
		goto L
	}
	iY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iY {
		s = cT
		z = aL
		goto r
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iZ
	if iZ != 0 {
		s = cT
		z = aL
		goto r
	}
	i0 = y
	i1 = cT
	i2 = aL
	goto ba
ab:
	aO = b
	aP = s
	aQ = c
	aR = l
	aS = h
	aT = f
	aU = e5
	aV = g
	aW = x
	aX = t
	aY = d
	aZ = z
	a0 = i
	a1 = K
	goto n
ds:
	i7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= i7 {
		i8 = i7
		goto dt
	}
	e5 = 990
	goto ab
du:
	jb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	di = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jb <= di {
		goto bg
	}
	if di <= jb>>1 {
		goto bg
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jc {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jc + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = di + 1
	ni = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ni+di<<2))) = z
	goto dw
bc:
	nh = m.Env.PyList_Append(m, d, s)
	a = m.M
	if nh != -1 {
		aB = s
		aC = c
		aD = l
		aE = x
		aF = t
		aG = z
		aH = K
		aI = dc
		j = aB
		o = aC
		p = aD
		c = aE
		q = aF
		k = aG
		n = aH
		T = aI
		goto U
	}
	e5 = 991
	goto ab
bg:
	nj = m.Env.PyList_Append(m, g, z)
	a = m.M
	if nj != -1 {
		aB = s
		aC = c
		aD = l
		aE = x
		aF = t
		aG = z
		aH = K
		aI = dc
		j = aB
		o = aC
		p = aD
		c = aE
		q = aF
		k = aG
		n = aH
		T = aI
		goto U
	}
	e5 = 993
	goto ab
bZ:
	jh = 125320
	goto b0
bW:
	jm = 125320
	goto bX
aq:
	cb = bZ
	cc = b0
	cd = bY
	ce = b1
	cf = b2
	cg = b3
	ch = b4
	ci = b5
	cj = b6
	ck = b7
	cl = b9
	cm = ca
	cn = b8
	goto l
}
