//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p56"
	"unsafe"
)

func Fn599(m *base.Module, l0 int32) int32 {
	a := m.M
	var g4, d, g5, cn, g6, g7, g8, co, cp, bb, bp, cq, cr, cs, ct, cu int32
	var cv, bq, g9, ha, hb, hc, br, cw, bs, cx, hd, cy, bt, he, cz, hf int32
	var cA, cB, cC, cD, cE, cF, cG, bu, l, aM, cH, cI, bv, hg, hh, ag int32
	var bc, J, hi, hj, cJ, cK, hk, cL, cM, bw, aN, hl, hm, bx, bd, by int32
	var bz, be, bf, bA, bB, bg, bC, hn, ho, cN, cO, bh, hp, bi, cP, cQ int32
	var hq, cR, cS, bD, bj, cT, cU, cV, bE, bF, cW, cX, cY, cZ, c0, bG int32
	var c1, hr, hs, ht, c2, ah, hu, c3, bk, hv, c4, hw, c5, hx, c6, hy int32
	var hz, c7, aO, c8, c9, da, db, hA, hB, dc, hC, hD, bH, hE, dd, hF int32
	var hG, hH, bI, hI, hJ, hK, hL, bJ, hM, hN, de, hO, hP, hQ, hR, hS int32
	var hT, hU, r, hV, bK, hW, hX, ai, df, hY, hZ, h0, dg, dh, bL, h1 int32
	var h2, aj, di, h3, h4, h5, dj, dk, bM, h6, h7, ak, dl, h8, h9, ia int32
	var dm, dn, bl, ib, ic, al, do, id, ie, ig, dp, dq, bN, ih, ii, ij int32
	var s, dr, ds, bm, dt, am, du, ik, il, im, dv, dw, an, dx, in, io int32
	var ip, dy, dz, dA, dB, dC, iq, ir, K, dD, is, dE, ao, dF, it, iu int32
	var iv, dG, dH, dI, dJ, z, iw, ix, iy, iz, iA, iB, iC, iD, ap, dK int32
	var dL, iE, iF, iG, dM, dN, iH, iI, A, iJ, dO, iK, dP, iL, iM, t int32
	var dQ, dR, dS, bO, iN, iO, B, iP, dT, iQ, dU, iR, iS, aq, dV, dW int32
	var dX, iT, iU, C, dY, dZ, iV, d0, iW, d1, iX, iY, L, d2, d3, d4 int32
	var aP, iZ, i0, i1, i2, ar, bP, i3, as, d5, d6, d7, d8, d9, ea, eb int32
	var ec, i4, i5, i6, ed, ee, aQ, i7, i8, i9, ja, N, jb, aR, ef, jc int32
	var jd, je, eg, eh, jf, j, ei, bn, k, ej, ek, n, bQ, el, em, jg int32
	var i, en, eo, jh, ji, ep, eq, bR, bS, jj, jk, D, jl, er, jm, es int32
	var jn, jo, at, et, eu, ev, jp, jq, au, ew, ex, jr, js, u, ey, ez int32
	var bT, bU, jt, ju, E, jv, eA, jw, eB, jx, jy, av, eC, eD, eE, jz int32
	var jA, aw, eF, eG, O, eH, eI, eJ, eK, jB, jC, jD, eL, jE, jF, eM int32
	var eN, eO, eP, eQ, aS, jG, jH, jI, jJ, F, jK, jL, jM, jN, eR, jO int32
	var jP, eS, eT, eU, eV, eW, jQ, jR, P, jS, eX, eY, jT, jU, jV, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, jW, jX, aT, ax, e8, e9, fa, fb int32
	var jY, jZ, j0, fc, fd, j1, j2, ay, fe, j3, j4, j5, ff, fg, aU, j6 int32
	var j7, j8, j9, Q, ka, fh, fi, kb, kc, kd, fj, fk, aV, ke, kf, kg int32
	var kh, R, ki, fl, fm, kj, kk, kl, fn, fo, aW, km, kn, ko, kp, S int32
	var kq, fp, fq, kr, ks, kt, fr, fs, aX, ku, kv, kw, kx, T, ky, ft int32
	var fu, kz, kA, kB, fv, fw, aY, kC, kD, kE, kF, U, kG, bV, fx, kH int32
	var kI, kJ, fy, fz, o, bW, kK, kL, az, fA, kM, kN, kO, fB, fC, kP int32
	var kQ, aA, fD, fE, kR, kS, kT, fF, fG, fH, fI, kU, kV, kW, fJ, fK int32
	var aZ, kX, kY, kZ, k0, V, k1, bX, fL, k2, k3, k4, fM, fN, p, bY int32
	var k5, k6, aB, fO, k7, k8, k9, fP, fQ, la, lb, aC, fR, fS, lc, ld int32
	var le, fT, fU, bZ, fV, lf, lg, lh, fW, fX, q, b0, li, lj, aD, fY int32
	var lk, ll, lm, fZ, f0, ln, lo, aE, f1, f2, lp, lq, lr, f3, f4, f5 int32
	var f6, ls, lt, lu, f7, f8, a0, lv, lw, lx, ly, G, lz, lA, b1, f9 int32
	var ga, gb, lB, lC, lD, gc, gd, aF, ge, gf, lE, lF, lG, gg, gh, b2 int32
	var b3, b4, e, f, g, h, b5, gi, a1, a2, a3, b6, b7, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, b8, b9, ca, cb int32
	var cc, v, w, x, gz, gA, gB, gC, gD, gE, gF, W, H, X, Y, y int32
	var Z, aa, gG, gH, gI, gJ, a4, aG, aH, aI, aJ, aK, I, aL, gK, gL int32
	var cd, ce, cf, cg, ch, ci, a5, a6, a7, a8, a9, ba, gM, gN, ab, ac int32
	var ad, ae, af, gO, gP, gQ, gR, gS, gT, gU, gV, gW, lH, lI, lJ, cj int32
	var ck, gX, gY, b, c, lK, gZ, lL, lM, cl, g0, bo, lN, g1, g2, lO int32
	var lP, lQ, lR, lS, lT, g3, cm int32
	_, _, _, _, _, _, _, _, _, _, _, _ = hd, i3, jb, jK, jS, ka, ki, kq, ky, kG, k1, lz
	g4 = m.G0
	d = g4 - 256
	m.G0 = d
	g5 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[0])))
	if cn == 0 {
		goto aJ
	}
	if cn != l0 {
		goto aK
	}
	cm = 0
r:
	m.G0 = d + 256
	return cm
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < co {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = co + 1
aL:
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[0]))) = l0
	bb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1]))) = bb
	bp = 0
	if bb != 0 {
		goto aM
	}
	b = bp
	c = 1
a:
	lK = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[0])))
	if gZ == 0 {
		goto aN
	}
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[1])))
	if b^1|base.B2i32(lM == 0) != 0 {
		bo = gZ
		goto aO
	}
	cl = m.G1
	Fn619(m, cl+27576, c, cl+2155)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[0])))
	if g0 == 0 {
		goto e
	}
	bo = g0
aO:
	lN = m.G1
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[0]))) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto e
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
e:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[0])))
	if lT != 0 {
		goto aP
	}
	g3 = -1
aQ:
	cm = g3
	goto r
aK:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+103183)
	a = m.M
	cm = -1
	goto r
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
aR:
	cr = m.G1
	cs = m.Env.PyImport_AddModuleRef(m, cr+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2]))) = cs
	if cs == 0 {
		b = bp
		c = 1
		goto a
	}
	ct = m.G1
	cu = m.Env.PyImport_AddModuleRef(m, ct+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[3]))) = cu
	if cu == 0 {
		b = bp
		c = 1
		goto a
	}
	cv = 0
	bq = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[0])))
	ha = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	hb = m.Env.PyObject_SetAttrString(m, g9, bq+88571, ha)
	a = m.M
	if !(cv <= hb) {
		b = cv
		c = 1
		goto a
	}
	hc = m.G7
	br = *(*int32)(unsafe.Add(a, uint32(hc)))
	if br&-65536 == 51314688 {
		goto aS
	}
	cw = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(br) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(br)>>(uint(cw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs + 27581
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bs + 58132
	cx = d + 48
	hd = m.Env.PyOS_snprintf(m, cx, int32(200), bs+79590, d+cw)
	a = m.M
	cy = 1
	bt = 0
	he = m.Env.PyErr_WarnEx(m, bt, cx, cy)
	a = m.M
	if he < bt {
		b = bt
		c = cy
		goto a
	}
aS:
	cz = 0
	hf = m.G1
	cA = m.Env.PyTuple_New(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[4]))) = cA
	if cA == 0 {
		b = cz
		c = 1
		goto a
	}
	cB = 0
	cC = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+107423, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5]))) = cD
	if cD == 0 {
		b = cB
		c = 1
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+107423, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[6]))) = cG
	if cG == 0 {
		b = cE
		c = 1
		goto a
	}
	bu = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bu, int32(1842))
	a = m.M
	if l == bu {
		b = bu
		c = 1
		goto a
	}
	aM = l + 16
	cH = 0
	cI = cH
	bv = cH
aT:
	hg = m.G1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+125776+bv))))
	ag = cI
	bc = hh | 65280
	J = bv + 1
aU:
	if bc&1 == 0 {
		goto aV
	}
	hi = m.G1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi+125776+J))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ag))) = uint8(hj)
	cJ = 1
	be = ag + cJ
	bf = J + cJ
aW:
	if 1842 <= uint32(be) {
		goto aX
	}
	if bc&512 == 0 {
		cI = be
		bv = bf
		goto aT
	}
	ag = be
	bc = int32(uint32(bc) >> 1)
	J = bf
	goto aU
aX:
	if bf != 1512 {
		goto aY
	}
	bA = 0
	bB = bA
	bg = bA
	bC = bA
aZ:
	hn = m.G1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+125216+bg))))
	cN = ho & 63
	cO = 0
	bh = m.Env.PyUnicode_DecodeUTF8(m, aM+bB, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh
	if bh == cO {
		bi = bh
		goto s
	}
	if uint32(bC) < 17 {
		bi = bh
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = hp
s:
	if bi != 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b = 0
	c = 1
	goto a
aV:
	cK = J + 2
	hk = m.G1
	cL = hk + 125776 + J
	cM = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	bw = cM & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cL+1))))
	if cM <= -1 {
		goto a1
	}
	bx = cK
	bd = aN
	by = bw
u:
	bz = bd + 3
	if bz == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ag, aM+(ag-(by+bd))+-3, bz)
a2:
	be = bz + ag
	bf = bx
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bx = cK
		bd = aN & 31
		by = aN<<2&384 + bw
		goto u
	}
	hl = m.G1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+125776+J+2))))
	bx = J + 3
	bd = hm
	by = aN<<7&16256 + bw
	goto u
aY:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+78094)
	a = m.M
	cj = 0
	ck = 1
	gX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gX {
		b = cj
		c = ck
		goto a
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gY
	if gY != 0 {
		b = cj
		c = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = cj
	c = ck
	goto a
a3:
	bD = cR
	bj = -76
a4:
	cT = m.G1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+125696+bj+76))))
	cV = m.Env.PyBytes_FromStringAndSize(m, aM+bD, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT+911748+bj+720))) = cV
	if cV != 0 {
		goto a5
	}
	bE = 0
	bF = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		b = bE
		c = bF
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX != 0 {
		b = bE
		c = bF
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = bE
	c = bF
	goto a
a0:
	hq = m.G1
	*(*int32)(unsafe.Add(a, uint32(hq+911748+bg+168))) = bi
	cR = bB + cN
	cS = bC + 1
	if cS != 119 {
		bB = cR
		bg = bg + 4
		bC = cS
		goto aZ
	}
	goto a3
a6:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bG = 168
a7:
	c1 = 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr+911748+bG)))
	ht = m.Env.PyObject_Hash(m, hs)
	a = m.M
	if ht == -1 {
		goto a8
	}
	c2 = bG + 4
	if c2 != 720 {
		bG = c2
		goto a7
	}
	ah = 0
	hu = m.G1
	c3 = m.Env.PyLong_FromLong(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[7]))) = c3
	if c3 == ah {
		b = ah
		c = c1
		goto a
	}
	bk = 1
	hv = m.G1
	c4 = m.Env.PyLong_FromLong(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[8]))) = c4
	if c4 == 0 {
		b = ah
		c = bk
		goto a
	}
	hw = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[9]))) = c5
	if c5 == 0 {
		b = ah
		c = bk
		goto a
	}
	hx = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[10]))) = c6
	if c6 == 0 {
		b = ah
		c = bk
		goto a
	}
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	c7 = 1
	aO = m.Env.PyTuple_Pack(m, c7, d)
	a = m.M
	if aO == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn600(m, 0, c8+713024, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[11]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < da {
		dc = c9
		goto ba
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = db
	if db != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bb:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[11])))
	dc = hB
ba:
	if dc != 0 {
		goto w
	}
a9:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto w
	}
	b = 1
	c = c7
	goto a
a5:
	cY = bj + 4
	if cY != 0 {
		bD = bD + cU
		bj = cY
		goto a4
	}
	goto a6
c:
	gW = 1
	b = gW
	c = gW
	goto a
i:
	if ac == 0 {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto j
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gP
	if gP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if af == 0 {
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	if ad == 0 {
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gS {
		goto l
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gT
	if gT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	if ae == 0 {
		b = r
		c = ab
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gU {
		b = r
		c = ab
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gV
	if gV != 0 {
		b = r
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b = r
	c = ab
	goto a
m:
	gM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gM {
		ab = a5
		ac = a6
		ad = a7
		ae = a9
		af = ba
		goto i
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gN
	if gN != 0 {
		ab = a5
		ac = a6
		ad = a7
		ae = a9
		af = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ab = a5
	ac = a6
	ad = a7
	ae = a9
	af = ba
	goto i
x:
	if cg == 0 {
		ab = cd
		ac = ce
		ad = cf
		ae = ch
		af = ci
		goto i
	}
	a5 = cd
	a6 = ce
	a7 = cf
	a8 = cg
	a9 = ch
	ba = ci
	goto m
f:
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gK {
		goto y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gL
	if gL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cd = aG
	ce = aH
	cf = aI
	cg = aJ
	ch = aK
	ci = aL
	goto x
g:
	gG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gG {
		goto z
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gH
	if gH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	if y == 0 {
		goto n
	}
	gI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gI {
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gJ
	if gJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a4 = 0
	if Z == a4 {
		cd = W
		ce = a4
		cf = X
		cg = Y
		ch = a4
		ci = aa
		goto x
	}
	aG = W
	aH = a4
	aI = X
	aJ = Y
	aK = a4
	I = Z
	aL = aa
	goto f
A:
	gF = 0
	W = gA
	H = gB
	X = gC
	Y = gD
	y = gF
	Z = gF
	aa = gE
	goto g
d:
	gz = 0
	gA = v
	gB = w
	gC = x
	gD = gz
	gE = gz
	goto A
o:
	cc = 0
	W = b8
	H = b9
	X = ca
	Y = cc
	y = cb
	Z = cc
	aa = cc
	goto g
B:
	v = gx
	w = gy
	x = 0
	goto d
C:
	b = 1
	c = 64
	goto a
D:
	gw = 0
	a5 = 64
	a6 = gu
	a7 = gw
	a8 = t
	a9 = gw
	ba = gv
	goto m
E:
	gu = gt
	gv = 0
	goto D
F:
	W = gq
	H = gr
	X = i
	Y = n
	y = 0
	Z = k
	aa = gs
	goto g
G:
	gp = 0
	aG = gj
	aH = gp
	aI = gk
	aJ = gl
	aK = gm
	I = gn
	aL = gp
	goto f
p:
	gj = b6
	gk = i
	gl = n
	gm = b7
	gn = k
	goto G
h:
	aG = a1
	aH = 0
	aI = i
	aJ = n
	aK = a2
	I = k
	aL = a3
	goto f
H:
	b6 = gi
	b7 = 0
	goto p
b:
	b5 = 0
	aG = e
	aH = b5
	aI = f
	aJ = b5
	aK = g
	I = h
	aL = b5
	goto f
q:
	e = b2
	f = 0
	g = b3
	h = b4
	goto b
a8:
	b = 0
	c = c1
	goto a
w:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD != 0 {
		goto c
	}
	bH = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[11])))
	dd = Fn600(m, hE, bH+713112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[12]))) = dd
	if dd != 0 {
		goto bc
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto c
	}
bc:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[13])))
	if hH == 0 {
		goto bd
	}
	bI = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[0])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[14])))
	hK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[15])))
	hL = m.Env.PyObject_SetAttr(m, hI, hJ, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
bd:
	bJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bJ == 0 {
		goto c
	}
	hM = m.G1
	hN = m.Env.PyDict_GetItemString(m, bJ, hM+27581)
	a = m.M
	if hN != 0 {
		goto be
	}
	de = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[0])))
	hP = m.Env.PyDict_SetItemString(m, bJ, de+27581, hO)
	a = m.M
	if hP < 0 {
		goto c
	}
be:
	hQ = Fn601(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn602(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	hS = Fn603(m)
	a = m.M
	if hS < 0 {
		goto c
	}
	hT = Fn604(m)
	a = m.M
	if hT < 0 {
		goto c
	}
	hU = Fn605(m)
	a = m.M
	if hU < 0 {
		goto c
	}
	r = 1
	hV = Fn606(m)
	a = m.M
	if !(0 <= hV) {
		b = r
		c = 1
		goto a
	}
	bK = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[16])))
	ai = Fn607(m, hX, bK, bK)
	a = m.M
	if ai == 0 {
		b = r
		c = 42
		goto a
	}
	df = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	hZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[16])))
	h0 = m.Env.PyDict_SetItem(m, hY, hZ, ai)
	a = m.M
	if !(0 <= h0) {
		v = 42
		w = ai
		x = bK
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	bL = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[17])))
	aj = Fn607(m, h2, bL, bL)
	a = m.M
	if aj == 0 {
		b = r
		c = 43
		goto a
	}
	di = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	h4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[17])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, aj)
	a = m.M
	if !(0 <= h5) {
		v = 43
		w = aj
		x = bL
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	bM = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[18])))
	ak = Fn607(m, h7, bM, bM)
	a = m.M
	if ak == 0 {
		b = r
		c = 44
		goto a
	}
	dl = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	h9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[18])))
	ia = m.Env.PyDict_SetItem(m, h8, h9, ak)
	a = m.M
	if !(0 <= ia) {
		v = 44
		w = ak
		x = bM
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	bl = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[19])))
	al = Fn607(m, ic, bl, bl)
	a = m.M
	if al == 0 {
		b = r
		c = 45
		goto a
	}
	do = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	ie = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[19])))
	ig = m.Env.PyDict_SetItem(m, id, ie, al)
	a = m.M
	if !(0 <= ig) {
		v = 45
		w = al
		x = bl
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto L
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	bN = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[22])))
	s = Fn607(m, ij, d+48, 2)
	a = m.M
	if s == 0 {
		b = r
		c = 46
		goto a
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[21])))
	bm = 46
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[20])))
	am = Fn608(m, s, dt)
	a = m.M
	if am == 0 {
		v = bm
		w = s
		x = bl
		goto d
	}
	du = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	im = m.Env.PyDict_SetItem(m, il, dt, am)
	a = m.M
	if im < du {
		b8 = bm
		b9 = s
		ca = du
		cb = am
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto M
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	an = Fn608(m, s, ds)
	a = m.M
	if an == 0 {
		gx = bm
		gy = s
		goto B
	}
	dx = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	ip = m.Env.PyDict_SetItem(m, io, ds, an)
	a = m.M
	if ip < dx {
		b8 = bm
		b9 = s
		ca = dx
		cb = an
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dy {
		goto N
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dz
	if dz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto O
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dC = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[24])))
	K = Fn607(m, ir, d+48, 1)
	a = m.M
	if K == 0 {
		b = 1
		c = 47
		goto a
	}
	dD = 47
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[23])))
	ao = Fn608(m, K, dE)
	a = m.M
	if ao == 0 {
		gx = dD
		gy = K
		goto B
	}
	dF = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	iv = m.Env.PyDict_SetItem(m, iu, dE, ao)
	a = m.M
	if iv < dF {
		b8 = dD
		b9 = K
		ca = dF
		cb = ao
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto Q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	z = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = iD
	ap = Fn609(m, d+48, 8)
	a = m.M
	if ap == 0 {
		b = 1
		c = 49
		goto a
	}
	dK = 0
	dL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[33])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, ap)
	a = m.M
	if !(dK <= iG) {
		v = 49
		w = ap
		x = dK
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[19])))
	A = Fn610(m, iI)
	a = m.M
	if A == 0 {
		goto C
	}
	iJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[34])))
	iK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dP == 0 {
		goto bf
	}
	iL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, A, dO)
	a = m.M
	t = iL
bg:
	if t != 0 {
		goto bh
	}
	dQ = 0
	e = 64
	f = dQ
	g = dQ
	h = A
	goto b
bf:
	iM = m.Env.PyObject_GetAttr(m, A, dO)
	a = m.M
	t = iM
	goto bg
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bO = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[16])))
	B = Fn610(m, iO)
	a = m.M
	if B == bO {
		gt = bO
		goto E
	}
	iP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[35])))
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dU == 0 {
		goto bi
	}
	iR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, B, dT)
	a = m.M
	aq = iR
bj:
	if aq == 0 {
		gu = bO
		gv = B
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		goto T
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dX
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iU
	C = Fn611(m, aq, d+52, -2147483647)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		goto U
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	if C == 0 {
		gt = dX
		goto E
	}
	iV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[37])))
	iW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d1 == 0 {
		goto bk
	}
	iX = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, C, d0)
	a = m.M
	L = iX
bl:
	if L != 0 {
		goto bm
	}
	d2 = 0
	gj = 64
	gk = d2
	gl = t
	gm = d2
	gn = C
	goto G
bi:
	iS = m.Env.PyObject_GetAttr(m, B, dT)
	a = m.M
	aq = iS
	goto bj
bk:
	iY = m.Env.PyObject_GetAttr(m, C, d0)
	a = m.M
	L = iY
	goto bl
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto V
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	aP = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
	ar = Fn612(m, aP+712864, iZ, i0, i1, i2)
	a = m.M
	if ar == 0 {
		bP = 0
		a5 = 65
		a6 = bP
		a7 = L
		a8 = t
		a9 = bP
		ba = bP
		goto m
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = L
	as = Fn611(m, t, d+52, -2147483646)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto W
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d7 {
		goto X
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d8
	if d8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto Y
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	if as == 0 {
		goto C
	}
	eb = 0
	ec = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[41])))
	i6 = m.Env.PyDict_SetItem(m, i4, i5, as)
	a = m.M
	if !(eb <= i6) {
		v = 64
		w = as
		x = eb
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ed {
		goto Z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ee
	if ee != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	aQ = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[42])))
	N = Fn612(m, aQ+712880, i7, i8, i9, ja)
	a = m.M
	if N == 0 {
		b = 1
		c = 67
		goto a
	}
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aR = 0
	ef = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	jd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[25])))
	je = m.Env.PyDict_SetItem(m, jc, jd, N)
	a = m.M
	if !(aR <= je) {
		v = 67
		w = N
		x = aR
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	jf = m.G9
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jf
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == 0 {
		b = 1
		c = 73
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ei + 1
bn:
	bn = 73
	k = Fn613(m, j)
	a = m.M
	if k == 0 {
		gA = bn
		gB = j
		gC = aR
		gD = j
		gE = 0
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto ab
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	n = Fn614(m, k)
	a = m.M
	if n == 0 {
		bQ = 0
		W = bn
		H = j
		X = aR
		Y = bQ
		y = bQ
		Z = k
		aa = bQ
		goto g
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[43])))
	jg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[39])))
	i = Fn615(m, n, k, em, em, jg)
	a = m.M
	if i == 0 {
		en = 0
		W = bn
		H = j
		X = aR
		Y = n
		y = en
		Z = k
		aa = en
		goto g
	}
	if k == j {
		goto bo
	}
	eo = 0
	jh = m.G1
	ji = m.Env.PyDict_SetItemString(m, i, jh+88903, j)
	a = m.M
	if ji < eo {
		gq = bn
		gr = j
		gs = eo
		goto F
	}
bo:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto ac
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	bR = 0
	bS = 75
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[20])))
	D = Fn610(m, jk)
	a = m.M
	if D == bR {
		b6 = bS
		b7 = bR
		goto p
	}
	jl = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[32])))
	jm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if es == 0 {
		goto bp
	}
	jn = m.T0[es].(func(*base.Module, int32, int32) int32)(m, D, er)
	a = m.M
	at = jn
bq:
	if at != 0 {
		goto br
	}
	aG = bS
	aH = D
	aI = i
	aJ = n
	aK = bR
	I = k
	aL = 0
	goto f
bp:
	jo = m.Env.PyObject_GetAttr(m, D, er)
	a = m.M
	at = jo
	goto bq
br:
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ev
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jq
	au = Fn611(m, at, d+52, -2147483647)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	if au == 0 {
		b6 = bS
		b7 = ev
		goto p
	}
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[45])))
	u = m.Env.PyNumber_Add(m, js, au)
	a = m.M
	if u == 0 {
		gq = 75
		gr = au
		gs = 0
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	bT = 0
	bU = 75
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[21])))
	E = Fn610(m, ju)
	a = m.M
	if E == bT {
		a1 = bU
		a2 = bT
		a3 = u
		goto h
	}
	jv = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[32])))
	jw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if eB == 0 {
		goto bs
	}
	jx = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, E, eA)
	a = m.M
	av = jx
bt:
	if av != 0 {
		goto bu
	}
	aG = bU
	aH = E
	aI = i
	aJ = n
	aK = bT
	I = k
	aL = u
	goto f
bs:
	jy = m.Env.PyObject_GetAttr(m, E, eA)
	a = m.M
	av = jy
	goto bt
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eE
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jA
	aw = Fn611(m, av, d+52, -2147483647)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eF {
		goto ah
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eG
	if eG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	if aw == 0 {
		a1 = bU
		a2 = eE
		a3 = u
		goto h
	}
	O = Fn616(m, u, aw)
	a = m.M
	if O == 0 {
		W = 75
		H = aw
		X = i
		Y = n
		y = 0
		Z = k
		aa = u
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto ai
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jC = m.G9
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[46])))
	if jB != jC {
		goto bv
	}
	jE = m.Env.PyDict_SetItem(m, i, eL, O)
	a = m.M
	eM = jE
bw:
	eN = 0
	if eN <= eM {
		goto bx
	}
	a1 = 75
	a2 = O
	a3 = eN
	goto h
bv:
	jF = m.Env.PyObject_SetItem(m, i, eL, O)
	a = m.M
	eM = jF
	goto bw
bx:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	eQ = 77
	aS = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[47])))
	jH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[39])))
	jI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48])))
	F = Fn612(m, aS+712896, jG, jH, jI, jJ)
	a = m.M
	if F == 0 {
		gi = eQ
		goto H
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G9
	jN = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[49])))
	if jL != jM {
		goto by
	}
	jO = m.Env.PyDict_SetItem(m, i, eR, F)
	a = m.M
	eS = jO
bz:
	eT = 0
	if eS < eT {
		a1 = eQ
		a2 = F
		a3 = eT
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eU {
		goto al
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eV
	if eV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	eW = 73
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[43])))
	P = Fn617(m, n, jR, k, i)
	a = m.M
	if P == 0 {
		gi = eW
		goto H
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	eX = 0
	eY = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	jU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[43])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, P)
	a = m.M
	if jV < eX {
		a1 = eW
		a2 = P
		a3 = eX
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto an
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto ao
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		goto ap
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	e7 = 84
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[43])))
	aT = Fn610(m, jX)
	a = m.M
	if aT != 0 {
		goto bA
	}
	b = 1
	c = e7
	goto a
by:
	jP = m.Env.PyObject_SetItem(m, i, eR, F)
	a = m.M
	eS = jP
	goto bz
bA:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ax = Fn611(m, aT, d+52, -2147483648)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto aq
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e9
	if e9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if ax == 0 {
		b = 1
		c = e7
		goto a
	}
	fa = 0
	fb = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[50])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, ax)
	a = m.M
	if !(fa <= j0) {
		e = 84
		f = 0
		g = fa
		h = ax
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[50])))
	ay = Fn610(m, j2)
	a = m.M
	if ay == 0 {
		b = 1
		c = 87
		goto a
	}
	fe = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[51])))
	j5 = Fn618(m, ay, j4)
	a = m.M
	if !(fe <= j5) {
		e = 87
		f = 0
		g = fe
		h = ay
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		goto as
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fg
	if fg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	aU = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	j9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[52])))
	Q = Fn612(m, aU+712912, j6, j7, j8, j9)
	a = m.M
	if Q == 0 {
		b = 1
		c = 89
		goto a
	}
	ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fh = 0
	fi = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	kc = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[26])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, Q)
	a = m.M
	if !(fh <= kd) {
		e = 89
		f = 0
		g = fh
		h = Q
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	aV = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
	kf = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	kg = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	kh = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[53])))
	R = Fn612(m, aV+712928, ke, kf, kg, kh)
	a = m.M
	if R == 0 {
		b = 1
		c = 92
		goto a
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	fl = 0
	fm = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	kk = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[29])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, R)
	a = m.M
	if !(fl <= kl) {
		e = 92
		f = 0
		g = fl
		h = R
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fn {
		goto au
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	aW = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[27])))
	kn = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	ko = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	kp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	S = Fn612(m, aW+712944, km, kn, ko, kp)
	a = m.M
	if S == 0 {
		b = 1
		c = 100
		goto a
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	fp = 0
	fq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[1])))
	ks = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[27])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, S)
	a = m.M
	if !(fp <= kt) {
		e = 100
		f = 0
		g = fp
		h = S
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fr {
		goto av
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fs
	if fs != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	aX = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	kv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
	kw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	kx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	T = Fn612(m, aX+712960, ku, kv, kw, kx)
	a = m.M
	if T == 0 {
		b = 1
		c = 138
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	ft = 0
	fu = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[1])))
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[28])))
	kB = m.Env.PyDict_SetItem(m, kz, kA, T)
	a = m.M
	if !(ft <= kB) {
		e = 138
		f = 0
		g = ft
		h = T
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	aY = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	kD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[39])))
	kE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	kF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	U = Fn612(m, aY+712976, kC, kD, kE, kF)
	a = m.M
	if U == 0 {
		b = 1
		c = 141
		goto a
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	bV = 0
	fx = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	kI = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[30])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, U)
	a = m.M
	if !(bV <= kJ) {
		e = 141
		f = 0
		g = bV
		h = U
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 148
		goto a
	}
	bW = 148
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[25])))
	az = Fn610(m, kL)
	a = m.M
	if az == 0 {
		b2 = bW
		b3 = bV
		b4 = o
		goto q
	}
	fA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[57])))
	kO = m.Env.PyDict_SetItem(m, o, kN, az)
	a = m.M
	if kO < fA {
		e = bW
		f = az
		g = fA
		h = o
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[27])))
	aA = Fn610(m, kQ)
	a = m.M
	if aA == 0 {
		fD = 0
		e = 149
		f = fD
		g = fD
		h = o
		goto b
	}
	fE = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[58])))
	kT = m.Env.PyDict_SetItem(m, o, kS, aA)
	a = m.M
	if kT < fE {
		e = bW
		f = aA
		g = fE
		h = o
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fF {
		goto az
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fG
	if fG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	fH = 0
	fI = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	kV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[59])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, o)
	a = m.M
	if !(fH <= kW) {
		e = 147
		f = 0
		g = fH
		h = o
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto aA
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	aZ = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	kY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	V = Fn612(m, aZ+712992, kX, kY, kZ, k0)
	a = m.M
	if V == 0 {
		b = 1
		c = 152
		goto a
	}
	k1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	bX = 0
	fL = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[31])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, V)
	a = m.M
	if !(bX <= k4) {
		e = 152
		f = 0
		g = bX
		h = V
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto aB
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 195
		goto a
	}
	bY = 195
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[26])))
	aB = Fn610(m, k6)
	a = m.M
	if aB == 0 {
		b2 = bY
		b3 = bX
		b4 = p
		goto q
	}
	fO = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[57])))
	k9 = m.Env.PyDict_SetItem(m, p, k8, aB)
	a = m.M
	if k9 < fO {
		e = bY
		f = aB
		g = fO
		h = p
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[28])))
	aC = Fn610(m, lb)
	a = m.M
	if aC == 0 {
		fR = 0
		e = 196
		f = fR
		g = fR
		h = p
		goto b
	}
	fS = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[58])))
	le = m.Env.PyDict_SetItem(m, p, ld, aC)
	a = m.M
	if le < fS {
		e = bY
		f = aC
		g = fS
		h = p
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	bZ = 0
	fV = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	lg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[61])))
	lh = m.Env.PyDict_SetItem(m, lf, lg, p)
	a = m.M
	if !(bZ <= lh) {
		e = 194
		f = 0
		g = bZ
		h = p
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto aE
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = 1
		c = 200
		goto a
	}
	b0 = 200
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[29])))
	aD = Fn610(m, lj)
	a = m.M
	if aD == 0 {
		b2 = b0
		b3 = bZ
		b4 = q
		goto q
	}
	fY = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[57])))
	lm = m.Env.PyDict_SetItem(m, q, ll, aD)
	a = m.M
	if lm < fY {
		e = b0
		f = aD
		g = fY
		h = q
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[30])))
	aE = Fn610(m, lo)
	a = m.M
	if aE == 0 {
		f1 = 0
		e = 201
		f = f1
		g = f1
		h = q
		goto b
	}
	f2 = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[58])))
	lr = m.Env.PyDict_SetItem(m, q, lq, aE)
	a = m.M
	if lr < f2 {
		e = b0
		f = aE
		g = f2
		h = q
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f3 {
		goto aG
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f4
	if f4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	f5 = 0
	f6 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	lt = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[62])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, q)
	a = m.M
	if !(f5 <= lu) {
		e = 199
		f = 0
		g = f5
		h = q
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f7 {
		goto aH
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f8
	if f8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	a0 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
	lw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
	lx = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	ly = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	G = Fn612(m, a0+713008, lv, lw, lx, ly)
	a = m.M
	if G == 0 {
		b = 1
		c = 204
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	lA = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = b1
	f9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9 + 1
bB:
	ga = 0
	gb = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	lC = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[32])))
	lD = m.Env.PyDict_SetItem(m, lB, lC, G)
	a = m.M
	if !(ga <= lD) {
		e = 204
		f = 0
		g = ga
		h = G
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		goto c
	}
	ge = 0
	gf = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	lF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[65])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, aF)
	a = m.M
	if !(ge <= lG) {
		e = 1
		f = 0
		g = ge
		h = aF
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gg {
		goto e
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gh
	if gh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
aN:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO != 0 {
		goto e
	}
	lP = m.G1
	lQ = m.G3
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+27576)
	a = m.M
	goto e
aP:
	g3 = 0
	goto aQ
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bg, eA, ay, bK, bh, bL, bi, bM, bj, bN, bk, bO, eB, eC int32
	var bl, bP, bm, bQ, bn, bR, bo, bS, az, eD, eE, eF, eG, eH, bT, bU int32
	var bp, bV, bq, eI, bW, bX, br, S, T, eJ, eK, eL, eM, bY, bZ, eN int32
	var b0, b1, b2, c, q, eO, b3, eP, eQ, U, b4, b5, eR, b6, eS, b7 int32
	var eT, b8, eU, eV, V, W, eW, eX, aA, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, bs, eY, eZ, af, ck, cl, aB, e0, e1, d, cm, cn int32
	var co, cp, bt, bu, bv, bw, X, e2, bx, w, e3, cq, by, cr, bz, cs int32
	var e4, x, y, z, e5, e6, e7, bA, e8, e9, fa, fb, fc, fd, fe, e int32
	var ff, fg, fh, aC, ct, cu, cv, fi, cw, fj, fk, cx, cy, cz, cA, cB int32
	var cC, fl, cD, fm, fn, cE, aD, cF, cG, cH, cI, cJ, Y, fo, bB, A int32
	var fp, cK, bC, cL, bD, cM, fq, B, C, D, fr, fs, cN, ft, cO, fu int32
	var fv, fw, fx, h, fy, fz, fA, aE, cP, cQ, cR, fB, cS, fC, fD, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, aF, fE, fF, aG, c3, c4, c5 int32
	var c6, fG, c7, fH, c8, fI, fJ, i, c9, fK, da, fL, db, fM, fN, Z int32
	var dc, fO, fP, aH, dd, de, df, dg, dh, di, dj, dk, dl, dm, fQ, fR int32
	var dn, do, dp, aI, fS, dq, bE, f, aJ, r, t, fT, fU, dr, fV, bF int32
	var ds, bG, dt, du, bH, bI, dv, dw, fW, fX, fY, dx, dy, dz, dA, dB int32
	var u, aK, dC, dD, fZ, dE, f0, dF, f1, f2, g, aL, dG, dH, f3, dI int32
	var f4, dJ, f5, f6, E, s, dK, dL, f7, f8, dM, aM, dN, f9, dO, ga int32
	var gb, gc, dP, aN, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bJ, aa int32
	var ab, ac, ad, ae, F, d0, d1, ag, ah, ai, aj, ak, al, am, an, d2 int32
	var d3, ao, ap, aq, ar, as, at, au, aO, aP, aQ, aR, aS, aT, aU, d4 int32
	var d5, G, H, I, J, K, L, d6, d7, k, l, n, o, p, d8, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, d9, ea, N, O, P int32
	var Q, R, eb, ec, ed, ee, ef, eg, j, v, a7, eh, ei, a8, ej, ek int32
	var a9, el, em, ba, en, eo, av, bb, gd, ge, gf, bc, ep, eq, bd, er int32
	var es, be, et, eu, bf, ev, ew, ex, aw, ax int32
	var ey, gg, gh int64
	_, _ = eF, gf
	ez = m.G0
	b = ez - 112
	m.G0 = b
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	bg = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eA
	gg = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	if l3 == 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto e
	}
	if ay == 0 {
		goto H
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 79009
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29060
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, az+106803, b)
	a = m.M
f:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ev {
		goto p
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew
	if ew != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
p:
	ex = m.G1
	Fn2071(m, ex+78909, 447, ex+2406)
	a = m.M
	aw = b
	ax = 0
g:
	m.G0 = aw + 112
	return ax
e:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb + 79009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb + 29060
	gd = m.G16
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, bb+106803, b+32)
	a = m.M
	goto e
as:
	av = T + 2
	goto b
at:
	av = T + 3
	goto b
h:
	eN = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[69])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b3 == 0 {
		goto au
	}
	eP = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, q, b0)
	a = m.M
	U = eP
av:
	if U != 0 {
		goto aw
	}
	bu = 0
	bv = 453
L:
	bw = 0
	k = bu
	l = bv
	n = bw
	o = bw
	p = bw
a:
	d8 = m.G1
	Fn2071(m, d8+78909, l, d8+2406)
	a = m.M
	aV = k
	aW = b
	aX = 0
	aY = n
	aZ = o
	a0 = p
M:
	if a0 == 0 {
		N = aV
		O = aW
		P = aX
		Q = aY
		R = aZ
		goto q
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d9 {
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ea
	if ea != 0 {
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	N = a1
	O = a2
	P = a3
	Q = a4
	R = a5
q:
	if R == 0 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if Q == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto s
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	if N == 0 {
		j = O
		v = P
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		j = O
		v = P
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		j = O
		v = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	j = O
	v = P
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if a7 == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if a8 == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if a9 == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if ba == 0 {
		aw = j
		ax = v
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < en {
		aw = j
		ax = v
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eo
	if eo != 0 {
		aw = j
		ax = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aw = j
	ax = v
	goto g
N:
	bT = 0
	bU = (bT - l2) & 3
	if bU == bT {
		br = l2
		goto ay
	}
	bp = b + 96 + l2<<2
	bV = bU
	bq = l2
az:
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if eI == 0 {
		av = bq
		goto b
	}
	bW = bq + 1
	bX = bV + -1
	if bX != 0 {
		bp = bp + 4
		bV = bX
		bq = bW
		goto az
	}
	br = bW
ay:
	if uint32(l2+-1) < 3 {
		goto h
	}
	S = b + 96 + br<<2
	T = br
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eJ == 0 {
		av = T
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if eK != 0 {
		goto aB
	}
	av = T + 1
	goto b
ap:
	eG = m.G1
	eH = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eG+79009)
	a = m.M
	if eH < 0 {
		goto e
	}
	goto N
H:
	if l2 != 4 {
		goto ar
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bR + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto h
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	eB = m.G1
	eC = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eB+79009)
	a = m.M
	if eC < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto N
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	goto I
K:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	goto J
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	goto K
aB:
	eL = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if eL == 0 {
		goto as
	}
	eM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eM == 0 {
		goto at
	}
	bY = 4
	bZ = T + bY
	if bZ != bY {
		S = S + 16
		T = bZ
		goto aA
	}
	goto h
au:
	eQ = m.Env.PyObject_GetAttr(m, q, b0)
	a = m.M
	U = eQ
	goto av
i:
	if I == 0 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	l = H
	n = J
	o = K
	p = L
	goto a
O:
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5
	if d5 != 0 {
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	G = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	goto i
j:
	if ao == 0 {
		G = ap
		H = aq
		I = ar
		J = as
		K = at
		L = au
		goto i
	}
	aO = ao
	aP = ap
	aQ = aq
	aR = ar
	aS = as
	aT = at
	aU = au
	goto O
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		ao = ag
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		ao = ag
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ao = ag
	ap = ah
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	goto j
aK:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bx = e2
aL:
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	if w == 0 {
		goto aM
	}
	e3 = m.G5
	if w != e3 {
		goto aN
	}
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if cq != 0 {
		bx = cq
		goto aL
	}
	by = 0
	x = by
	y = by
	z = by
aO:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G11
	e7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[70])))
	if e5 != e6 {
		goto aP
	}
	e8 = Fn2183(m, d, bA)
	a = m.M
	e = e8
P:
	if e != 0 {
		goto aQ
	}
	ff = m.G19
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn2206(m, X, fg)
	a = m.M
	if fh == 0 {
		goto aR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X)+88))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = ct
	if aC == ct {
		goto x
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cu {
		goto x
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cv
	if cv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	fi = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cw {
		goto aS
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = cw + 1
aS:
	Fn2180(m, X, x, y, z)
	a = m.M
	fk = m.G5
	cT = fk
	cU = 0
aT:
	cV = 0
	a1 = cV
	a2 = b
	a3 = cT
	a4 = cV
	a5 = cU
	a6 = d
	goto ax
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	eR = m.G5
	if U != eR {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aV:
	eS = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[71])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b8 == 0 {
		goto aW
	}
	eU = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	V = eU
aX:
	if V != 0 {
		goto aY
	}
	W = 0
	ag = W
	ah = W
	ai = c
	aj = 454
	ak = W
	al = W
	am = W
	an = W
	goto w
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ci + 1
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a0:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, eZ, b+64, int32(-2147483647), bs)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if af != 0 {
		goto a1
	}
	aB = 0
	aO = q
	aP = aB
	aQ = 463
	aR = aB
	aS = aB
	aT = aB
	aU = bs
	goto O
aW:
	eV = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	V = eV
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483644), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if aA == 0 {
		bu = 0
		bv = 454
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		j = b
		v = cf
		goto c
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	j = b
	v = ch
	goto c
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	d = m.Env.PyObject_VectorcallMethod(m, e1, b+64, int32(-2147483645), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	bt = 0
	if d != 0 {
		goto aK
	}
	bu = bt
	bv = 463
	goto L
aN:
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
a3:
	e4 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = bz
	y = w
	z = e4
	goto aO
aP:
	e9 = m.G5
	if bA == e9 {
		fa = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		fb = Fn2184(m, d, fa)
		a = m.M
		e = fb
		goto P
	}
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fe = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), int32(0))
	a = m.M
	e = fe
	goto P
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	fG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[76])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if c8 == 0 {
		goto a5
	}
	fI = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	i = fI
a6:
	if i != 0 {
		goto a7
	}
	k = aF
	l = 479
	n = h
	o = e
	p = d
	goto a
a8:
	Fn2180(m, Y, B, C, D)
	a = m.M
	k = bt
	l = 474
	n = 0
	o = e
	p = d
	goto a
a9:
	if B == 0 {
		goto y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cY {
		goto z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ
	if cZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
ba:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483647), aF)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if aG != 0 {
		goto a4
	}
	k = aF
	l = 478
	n = h
	o = e
	p = d
	goto a
k:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bB = fo
bb:
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	if A == 0 {
		goto bc
	}
	fp = m.G5
	if A != fp {
		goto bd
	}
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if cK != 0 {
		bB = cK
		goto bb
	}
	bC = 0
	B = bC
	C = bC
	D = bC
be:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = m.G11
	if fr != fs {
		goto bf
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cN <= ft>>1 {
		goto bg
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cO
	fu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+cO<<2)))
	h = fv
Z:
	if h != 0 {
		goto a9
	}
	fy = m.G19
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn2206(m, Y, fz)
	a = m.M
	if fA == 0 {
		goto a8
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = cP
	if aE == cP {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	fB = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cS {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cS + 1
bh:
	Fn2180(m, Y, B, C, D)
	a = m.M
	fD = m.G5
	cT = fD
	cU = e
	goto aT
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
aR:
	Fn2180(m, X, x, y, z)
	a = m.M
	cH = 0
	k = bt
	l = 467
	n = cH
	o = cH
	p = d
	goto a
aQ:
	if x == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if z == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	fl = m.G5
	if e == fl {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cE = 0
	aD = m.Env.PyObject_VectorcallMethod(m, fn, b+64, int32(-2147483645), cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aD != 0 {
		goto bi
	}
	k = 0
	l = 472
	n = cE
	o = e
	p = d
	goto a
bd:
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cL + 1
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cM + 1
bl:
	fq = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = bD
	C = A
	D = fq
	goto be
bf:
	fx = Fn2215(m, d)
	a = m.M
	h = fx
	goto Z
bg:
	fw = Fn2214(m, d)
	a = m.M
	h = fw
	goto Z
a5:
	fJ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	i = fJ
	goto a6
a7:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c9 + 1
bm:
	fK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[79])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if db == 0 {
		goto bn
	}
	fM = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	Z = fM
bo:
	if Z != 0 {
		goto bp
	}
	dc = 0
	ag = i
	ah = dc
	ai = i
	aj = 479
	ak = dc
	al = h
	am = e
	an = d
	goto w
bn:
	fN = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	Z = fN
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = m.Env.PyObject_VectorcallMethod(m, fP, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	dj = 0
	if aH == 0 {
		k = dj
		l = 479
		n = h
		o = e
		p = d
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto ae
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dl
	if dl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G11
	if dm == fQ {
		goto bq
	}
	fR = m.G13
	if dm != fR {
		goto br
	}
bq:
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		bE = dn
		f = d
		aJ = dn
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
	dp = 0
	bE = dp
	f = d
	aJ = dp
af:
	r = 0
	t = bE
F:
	if aJ != 0 {
		goto bs
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fT != fU {
		goto bt
	}
	if dr <= t {
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(fV+t<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ds < 1073741824 {
		du = ds
		bH = bF
		goto ag
	}
	bI = bF
ah:
	u = bI
	aK = t + 1
bu:
	if r == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	fZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[81])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dF == 0 {
		goto bv
	}
	f1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	g = f1
bw:
	aL = 482
	dG = 0
	if g != 0 {
		goto bx
	}
	dH = 0
	aa = dH
	ab = u
	ac = dH
	ad = aL
	ae = dG
	F = f
m:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if ac == 0 {
		ao = aa
		ap = ab
		aq = ad
		ar = ae
		as = h
		at = e
		au = d
		goto j
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = h
	am = e
	an = d
	goto w
aj:
	bJ = 0
	aa = bJ
	ab = dX
	ac = bJ
	ad = dY
	ae = bJ
	F = dZ
	goto m
br:
	aI = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aI == 0 {
		k = dj
		l = 481
		n = h
		o = e
		p = d
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if dq != 0 {
		bE = -1
		f = aI
		aJ = dq
		goto af
	}
	dX = 0
	dY = 481
	dZ = aI
	goto aj
l:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	dz = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < dA {
		aV = r
		aW = b
		aX = dz
		aY = h
		aZ = e
		a0 = d
		goto M
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA + 1
	aV = r
	aW = b
	aX = dB
	aY = h
	aZ = e
	a0 = d
	goto M
bs:
	dv = m.T0[aJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dv != 0 {
		u = dv
		aK = t
		goto bu
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto l
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn2093(m, dw, fX)
	a = m.M
	if fY != 0 {
		goto by
	}
	dX = r
	dY = 481
	dZ = f
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = du + 1
	bI = bH
	goto ah
bt:
	if dr <= t {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dt {
		bI = bG
		goto ah
	}
	du = dt
	bH = bG
	goto ag
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bv:
	f2 = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	g = f2
	goto bw
bx:
	f3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[79])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dJ == 0 {
		goto bz
	}
	f5 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	E = f5
bA:
	if E != 0 {
		goto bB
	}
	aa = g
	ab = u
	ac = 0
	ad = aL
	ae = dG
	F = f
	goto m
bz:
	f6 = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	E = f6
	goto bA
bB:
	s = Fn2182(m, E, u, 0)
	a = m.M
	if s == 0 {
		aa = g
		ab = u
		ac = 0
		ad = aL
		ae = E
		F = f
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f8 = m.G11
	if f7 != f8 {
		goto bC
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dM <= aM {
		goto am
	}
	if aM <= dM>>1 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dN + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(f9+aM<<2))) = s
d:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		r = u
		t = aK
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		r = u
		t = aK
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = u
	t = aK
	goto F
bE:
	dR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dR {
		goto d
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dS
	if dS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
ao:
	aa = g
	ab = u
	ac = s
	ad = aL
	ae = dQ
	F = f
	goto m
bC:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	dP = 0
	aN = m.Env.PyObject_VectorcallMethod(m, gc, b+64, int32(-2147483646), dP)
	a = m.M
	if aN != 0 {
		goto bE
	}
	dQ = dP
	goto ao
am:
	dO = 0
	ga = m.Env.PyList_Append(m, g, s)
	a = m.M
	if ga < dO {
		dQ = dO
		goto ao
	}
	goto d
	goto d
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3248(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3373(m *base.Module, l0 int32) int32 {
	a := m.M
	var gJ, b, gK, cf, gL, gM, gN, cg, ch, aR, ba, ci, cj, ck, cl, cm int32
	var cn, bb, gO, gP, gQ, gR, bc, co, bd, cp, gS, cq, be, gT, cr, gU int32
	var cs, ct, cu, cv, cw, cx, cy, bf, n, aS, cz, cA, bg, gV, gW, ad int32
	var aT, s, gX, gY, cB, cC, gZ, cD, cE, bh, aL, g0, g1, bi, aU, bj int32
	var bk, aV, aW, bl, aX, bm, bn, g2, g3, cF, cG, aY, g4, aZ, cH, cI int32
	var g5, cJ, cK, cL, bo, g6, g7, g8, cM, g9, ha, bp, hb, hc, hd, he int32
	var bq, hf, hg, cN, hh, hi, br, hj, hk, hl, t, cO, hm, cP, ae, hn int32
	var ho, hp, cQ, cR, cS, cT, bs, hq, j, hr, hs, u, cU, ht, cV, af int32
	var hu, hv, hw, cW, cX, cY, cZ, bt, hx, hy, hz, v, c0, hA, c1, ag int32
	var hB, hC, hD, c2, c3, c4, c5, bu, hE, hF, hG, w, c6, hH, c7, ah int32
	var hI, hJ, hK, c8, c9, da, db, bv, hL, hM, hN, x, dc, hO, dd, ai int32
	var hP, hQ, hR, de, df, dg, dh, bw, hS, hT, hU, y, di, hV, dj, aj int32
	var hW, hX, hY, dk, dl, dm, dn, bx, hZ, h0, h1, z, do, h2, dp, ak int32
	var h3, h4, h5, dq, dr, ds, dt, by, h6, h7, h8, A, du, h9, dv, al int32
	var ia, ib, ic, dw, dx, dy, dz, bz, id, ie, ig, B, dA, ih, dB, am int32
	var ii, ij, ik, dC, dD, dE, dF, bA, il, im, in, C, dG, io, dH, an int32
	var ip, iq, ir, dI, dJ, dK, dL, bB, is, it, iu, D, dM, iv, dN, ao int32
	var iw, ix, iy, dO, dP, dQ, dR, bC, iz, iA, iB, E, dS, iC, dT, ap int32
	var iD, iE, iF, dU, dV, dW, dX, bD, iG, iH, iI, F, dY, iJ, dZ, aq int32
	var iK, iL, iM, d0, d1, d2, d3, bE, iN, iO, iP, G, d4, iQ, d5, ar int32
	var iR, iS, iT, d6, d7, d8, d9, bF, iU, iV, iW, H, ea, iX, eb, as int32
	var iY, iZ, i0, ec, ed, ee, ef, bG, i1, i2, i3, I, eg, i4, eh, at int32
	var i5, i6, i7, ei, ej, ek, el, bH, i8, i9, ja, J, em, jb, en, au int32
	var jc, jd, je, eo, ep, eq, er, bI, jf, jg, jh, K, es, ji, et, av int32
	var jj, jk, jl, eu, ev, ew, ex, bJ, jm, jn, jo, L, ey, jp, ez, aw int32
	var jq, jr, js, eA, eB, eC, eD, bK, jt, ju, jv, N, eE, jw, eF, ax int32
	var jx, jy, jz, eG, eH, eI, eJ, bL, jA, jB, jC, O, eK, jD, eL, ay int32
	var jE, jF, jG, eM, eN, eO, eP, bM, jH, jI, jJ, P, eQ, jK, eR, az int32
	var jL, jM, jN, eS, eT, eU, eV, bN, jO, jP, jQ, Q, eW, jR, eX, aA int32
	var jS, jT, jU, eY, eZ, e0, e1, bO, jV, jW, jX, R, e2, jY, e3, aB int32
	var jZ, j0, j1, e4, e5, e6, e7, bP, j2, j3, j4, S, e8, j5, e9, aC int32
	var j6, j7, j8, fa, fb, fc, fd, bQ, j9, ka, kb, T, fe, kc, ff, aD int32
	var kd, ke, kf, fg, fh, fi, fj, bR, kg, kh, ki, U, fk, kj, fl, aE int32
	var kk, kl, km, fm, fn, fo, fp, bS, kn, ko, kp, V, fq, kq, fr, aF int32
	var kr, ks, kt, fs, ft, fu, fv, bT, ku, kv, kw, W, fw, kx, fx, aG int32
	var ky, kz, kA, fy, fz, fA, fB, bU, kB, kC, kD, X, fC, kE, fD, aH int32
	var kF, kG, kH, fE, fF, fG, fH, aI, fI, fJ, kI, kJ, kK, fK, fL, h int32
	var i, e, g, f, fM, fN, a0, fO, fP, fQ, kL, kM, kN, bV, bW, fR int32
	var fS, d, c, kO, kP, kQ, kR, kS, aM, aN, kT, a1, fT, kU, a2, bX int32
	var aO, bY, bZ, b0, kV, kW, kX, kY, kZ, fU, fV, b1, fW, k0, a3, fX int32
	var p, b2, Y, fY, o, fZ, f0, b3, f1, f2, f3, f4, f5, f6, k1, k2 int32
	var f7, f8, f9, aJ, aK, k, a4, ga, gb, gc, gd, ge, gf, k3, Z, a5 int32
	var gg, gh, k4, q, gi, k5, a6, b4, aP, b5, b6, b7, k6, gj, gk, aQ int32
	var b8, k7, b9, gl, gm, gn, aa, k8, k9, gp, ca, cb, la, r, a7, cc int32
	var a8, gq, gr, cd, ab, gs, gt, gu, gv, gw, lb, lc, gx, ld, gy, gz int32
	var l, le, lf, gA, ac, lg, gB, gC, gD, gE, gF, lh, a9, li, gG, gH int32
	var lj, lk, gI, ce int32
	var ll, lm, ln, lo, lp int64
	_, _, _ = gS, k2, lg
	gJ = m.G0
	b = gJ - 240
	m.G0 = b
	gK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[83])))
	if cf == 0 {
		goto aH
	}
	if cf != l0 {
		goto aI
	}
	ce = 0
o:
	m.G0 = b + 240
	return ce
aH:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg + 1
aJ:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[83]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[84]))) = aR
	ba = 0
	if aR != 0 {
		goto aK
	}
	d = ba
	c = 1
a:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[83])))
	if kP == 0 {
		goto aL
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[84])))
	if d^1|base.B2i32(kR == 0) != 0 {
		goto e
	}
	kS = m.G1
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[85])))
	if aN == 0 {
		goto h
	}
	kT = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[86])))
	if a1 < 1 {
		goto p
	}
	fT = a1 + -1
	kU = *(*int32)(unsafe.Add(a, uint32(aN+fT<<3)+4))
	if kU < c {
		goto h
	}
	if a1 == 1 {
		goto p
	}
	a2 = 0
	bX = fT
aM:
	aO = int32(uint32(bX-a2)>>1) + a2
	bY = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+4))
	if c < bY {
		bZ = a2
		b0 = aO
		goto aN
	}
	if c <= bY {
		b1 = aO
		goto aO
	}
	bZ = aO + 1
	b0 = bX
aN:
	if bZ < b0 {
		a2 = bZ
		bX = b0
		goto aM
	}
	fU = aO
	fV = bY
aP:
	b1 = fU + base.B2i32(fV < c)
aO:
	if a1 <= b1 {
		goto h
	}
	fW = aN + b1<<3
	k0 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	if k0 != c {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fX {
		l = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fX + 1
	l = a3
d:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[84])))
	gA = 0
	ac = m.Env.PyFrame_New(m, aM, l, lf, gA)
	a = m.M
	if ac == gA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = c
	lg = m.Env.PyTraceBack_Here(m, ac)
	a = m.M
aQ:
	gB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ac == 0 {
		goto e
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gD {
		goto e
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gE
	if gE != 0 {
		goto e
	}
	gF = ac
aR:
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
e:
	lh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[83])))
	if a9 == 0 {
		goto f
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[83]))) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
f:
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[83])))
	if lk != 0 {
		goto aS
	}
	gI = -1
aT:
	ce = gI
	goto o
aI:
	gL = m.G1
	gM = m.G6
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+100807)
	a = m.M
	ce = -1
	goto o
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci + 1
aU:
	cj = m.G1
	ck = m.Env.PyImport_AddModuleRef(m, cj+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[87]))) = ck
	if ck == 0 {
		d = ba
		c = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88]))) = cm
	if cm == 0 {
		d = ba
		c = 1
		goto a
	}
	cn = 0
	bb = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	gP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[87])))
	gQ = m.Env.PyObject_SetAttrString(m, gO, bb+88571, gP)
	a = m.M
	if !(cn <= gQ) {
		d = cn
		c = 1
		goto a
	}
	gR = m.G7
	bc = *(*int32)(unsafe.Add(a, uint32(gR)))
	if bc&-65536 == 51314688 {
		goto aV
	}
	co = 16
	*(*int32)(unsafe.Add(a, uint32(b+co))) = int32(uint32(bc) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(bc)>>(uint(co)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd + 14378
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 58132
	cp = b + 32
	gS = m.Env.PyOS_snprintf(m, cp, int32(200), bd+79590, b)
	a = m.M
	cq = 1
	be = 0
	gT = m.Env.PyErr_WarnEx(m, be, cp, cq)
	a = m.M
	if gT < be {
		d = be
		c = cq
		goto a
	}
aV:
	cr = 0
	gU = m.G1
	cs = m.Env.PyTuple_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[89]))) = cs
	if cs == 0 {
		d = cr
		c = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+107423, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[90]))) = cv
	if cv == 0 {
		d = ct
		c = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+107423, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[91]))) = cy
	if cy == 0 {
		d = cw
		c = 1
		goto a
	}
	bf = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bf, int32(792))
	a = m.M
	if n == bf {
		d = bf
		c = 1
		goto a
	}
	aS = n + 16
	cz = 0
	cA = cz
	bg = cz
aW:
	gV = m.G1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+275536+bg))))
	ad = cA
	aT = gW | 65280
	s = bg + 1
aX:
	if aT&1 == 0 {
		goto aY
	}
	gX = m.G1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+275536+s))))
	*(*uint8)(unsafe.Add(a, uint32(aS+ad))) = uint8(gY)
	cB = 1
	aV = ad + cB
	aW = s + cB
aZ:
	if 792 <= uint32(aV) {
		goto a0
	}
	if aT&512 == 0 {
		cA = aV
		bg = aW
		goto aW
	}
	ad = aV
	aT = int32(uint32(aT) >> 1)
	s = aW
	goto aX
a0:
	if aW != 515 {
		goto a1
	}
	bl = 0
	aX = bl
	bm = bl
	bn = bl
a2:
	g2 = m.G1
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+275360+aX))))
	cF = g3 & 63
	cG = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, aS+bm, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	if aY == cG {
		aZ = aY
		goto r
	}
	if uint32(bn) < 4 {
		aZ = aY
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = g4
r:
	if aZ != 0 {
		goto a3
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	d = 0
	c = 1
	goto a
aY:
	cC = s + 2
	gZ = m.G1
	cD = gZ + 275536 + s
	cE = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	bh = cE & 255
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	if cE <= -1 {
		goto a4
	}
	bi = cC
	aU = aL
	bj = bh
s:
	bk = aU + 3
	if bk == 0 {
		goto a5
	}
	base.MemoryCopy(m, aS+ad, aS+(ad-(bj+aU))+-3, bk)
a5:
	aV = bk + ad
	aW = bi
	goto aZ
a4:
	if !(base.I32_extend8_s(aL) < 0) {
		bi = cC
		aU = aL & 31
		bj = aL<<2&384 + bh
		goto s
	}
	g0 = m.G1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+275536+s+2))))
	bi = s + 3
	aU = g1
	bj = aL<<7&16256 + bh
	goto s
a1:
	kL = m.G1
	kM = m.G6
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	m.Env.PyErr_SetString(m, kN, kL+78094)
	a = m.M
	bV = 0
	bW = 1
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		d = bV
		c = bW
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		d = bV
		c = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = bV
	c = bW
	goto a
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bo = 24
a7:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+935988+bo)))
	g8 = m.Env.PyObject_Hash(m, g7)
	a = m.M
	if g8 == -1 {
		goto i
	}
	cM = bo + 4
	if cM != 196 {
		bo = cM
		goto a7
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[92])))
	if ha == 0 {
		goto a8
	}
	bp = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[83])))
	hc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[93])))
	hd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[94])))
	he = m.Env.PyObject_SetAttr(m, hb, hc, hd)
	a = m.M
	if he < 0 {
		goto g
	}
a8:
	bq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bq == 0 {
		goto g
	}
	hf = m.G1
	hg = m.Env.PyDict_GetItemString(m, bq, hf+14378)
	a = m.M
	if hg != 0 {
		goto a9
	}
	cN = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[83])))
	hi = m.Env.PyDict_SetItemString(m, bq, cN+14378, hh)
	a = m.M
	if hi < 0 {
		goto g
	}
a9:
	br = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[96])))
	hl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[97])))
	t = Fn3374(m, hk, b+32, hl)
	a = m.M
	if t == 0 {
		goto g
	}
	cO = 1
	hm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[95])))
	ae = Fn3375(m, t, cP)
	a = m.M
	if ae == 0 {
		h = cO
		i = t
		goto c
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[84])))
	hp = m.Env.PyDict_SetItem(m, ho, cP, ae)
	a = m.M
	if hp < 0 {
		e = cO
		g = t
		f = ae
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bs = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	j = 1
	hr = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[96])))
	hs = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[97])))
	u = Fn3374(m, hr, b+32, hs)
	a = m.M
	if u != 0 {
		goto ba
	}
	d = j
	c = 2
	goto a
a3:
	g5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g5+935988+aX+24))) = aZ
	cJ = bn + 1
	if cJ != 43 {
		aX = aX + 4
		bm = bm + cF
		bn = cJ
		goto a2
	}
	goto a6
g:
	fQ = 1
	d = fQ
	c = fQ
	goto a
b:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a0 = 1
	if f == 0 {
		d = a0
		c = e
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		d = a0
		c = e
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		d = a0
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = a0
	c = e
	goto a
c:
	e = h
	g = i
	f = 0
	goto b
ba:
	cU = 2
	ht = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[98])))
	af = Fn3375(m, u, cV)
	a = m.M
	if af == 0 {
		h = cU
		i = u
		goto c
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[84])))
	hw = m.Env.PyDict_SetItem(m, hv, cV, af)
	a = m.M
	if hw < 0 {
		e = cU
		g = u
		f = af
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bt = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[96])))
	hz = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
	v = Fn3374(m, hy, b+32, hz)
	a = m.M
	if v == 0 {
		d = j
		c = 3
		goto a
	}
	c0 = 3
	hA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[99])))
	ag = Fn3375(m, v, c1)
	a = m.M
	if ag == 0 {
		h = c0
		i = v
		goto c
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[84])))
	hD = m.Env.PyDict_SetItem(m, hC, c1, ag)
	a = m.M
	if hD < 0 {
		e = c0
		g = v
		f = ag
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bu = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[96])))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[97])))
	w = Fn3374(m, hF, b+32, hG)
	a = m.M
	if w == 0 {
		d = j
		c = 4
		goto a
	}
	c6 = 4
	hH = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[100])))
	ah = Fn3375(m, w, c7)
	a = m.M
	if ah == 0 {
		h = c6
		i = w
		goto c
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[84])))
	hK = m.Env.PyDict_SetItem(m, hJ, c7, ah)
	a = m.M
	if hK < 0 {
		e = c6
		g = w
		f = ah
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto B
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9
	if c9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bv = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[96])))
	hN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97])))
	x = Fn3374(m, hM, b+32, hN)
	a = m.M
	if x == 0 {
		d = j
		c = 7
		goto a
	}
	dc = 7
	hO = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[101])))
	ai = Fn3375(m, x, dd)
	a = m.M
	if ai == 0 {
		h = dc
		i = x
		goto c
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[84])))
	hR = m.Env.PyDict_SetItem(m, hQ, dd, ai)
	a = m.M
	if hR < 0 {
		e = dc
		g = x
		f = ai
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bw = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[96])))
	hU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
	y = Fn3374(m, hT, b+32, hU)
	a = m.M
	if y == 0 {
		d = j
		c = 8
		goto a
	}
	di = 8
	hV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[102])))
	aj = Fn3375(m, y, dj)
	a = m.M
	if aj == 0 {
		h = di
		i = y
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[84])))
	hY = m.Env.PyDict_SetItem(m, hX, dj, aj)
	a = m.M
	if hY < 0 {
		e = di
		g = y
		f = aj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bx = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[96])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	z = Fn3374(m, h0, b+32, h1)
	a = m.M
	if z == 0 {
		d = j
		c = 11
		goto a
	}
	do = 11
	h2 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[103])))
	ak = Fn3375(m, z, dp)
	a = m.M
	if ak == 0 {
		h = do
		i = z
		goto c
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[84])))
	h5 = m.Env.PyDict_SetItem(m, h4, dp, ak)
	a = m.M
	if h5 < 0 {
		e = do
		g = z
		f = ak
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	by = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[96])))
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[97])))
	A = Fn3374(m, h7, b+32, h8)
	a = m.M
	if A == 0 {
		d = j
		c = 12
		goto a
	}
	du = 12
	h9 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[104])))
	al = Fn3375(m, A, dv)
	a = m.M
	if al == 0 {
		h = du
		i = A
		goto c
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[84])))
	ic = m.Env.PyDict_SetItem(m, ib, dv, al)
	a = m.M
	if ic < 0 {
		e = du
		g = A
		f = al
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bz = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[96])))
	ig = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97])))
	B = Fn3374(m, ie, b+32, ig)
	a = m.M
	if B == 0 {
		d = j
		c = 13
		goto a
	}
	dA = 13
	ih = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[105])))
	am = Fn3375(m, B, dB)
	a = m.M
	if am == 0 {
		h = dA
		i = B
		goto c
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[84])))
	ik = m.Env.PyDict_SetItem(m, ij, dB, am)
	a = m.M
	if ik < 0 {
		e = dA
		g = B
		f = am
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	bA = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[96])))
	in = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[97])))
	C = Fn3374(m, im, b+32, in)
	a = m.M
	if C == 0 {
		d = j
		c = 16
		goto a
	}
	dG = 16
	io = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[106])))
	an = Fn3375(m, C, dH)
	a = m.M
	if an == 0 {
		h = dG
		i = C
		goto c
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[84])))
	ir = m.Env.PyDict_SetItem(m, iq, dH, an)
	a = m.M
	if ir < 0 {
		e = dG
		g = C
		f = an
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto O
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	bB = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[96])))
	iu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	D = Fn3374(m, it, b+32, iu)
	a = m.M
	if D == 0 {
		d = j
		c = 19
		goto a
	}
	dM = 19
	iv = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[107])))
	ao = Fn3375(m, D, dN)
	a = m.M
	if ao == 0 {
		h = dM
		i = D
		goto c
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[84])))
	iy = m.Env.PyDict_SetItem(m, ix, dN, ao)
	a = m.M
	if iy < 0 {
		e = dM
		g = D
		f = ao
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	bC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[96])))
	iB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[97])))
	E = Fn3374(m, iA, b+32, iB)
	a = m.M
	if E == 0 {
		d = j
		c = 20
		goto a
	}
	dS = 20
	iC = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[108])))
	ap = Fn3375(m, E, dT)
	a = m.M
	if ap == 0 {
		h = dS
		i = E
		goto c
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[84])))
	iF = m.Env.PyDict_SetItem(m, iE, dT, ap)
	a = m.M
	if iF < 0 {
		e = dS
		g = E
		f = ap
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	bD = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[96])))
	iI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[97])))
	F = Fn3374(m, iH, b+32, iI)
	a = m.M
	if F == 0 {
		d = j
		c = 21
		goto a
	}
	dY = 21
	iJ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[109])))
	aq = Fn3375(m, F, dZ)
	a = m.M
	if aq == 0 {
		h = dY
		i = F
		goto c
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[84])))
	iM = m.Env.PyDict_SetItem(m, iL, dZ, aq)
	a = m.M
	if iM < 0 {
		e = dY
		g = F
		f = aq
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d2 {
		goto U
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d3
	if d3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	bE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[111])))
	iP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[112])))
	G = Fn3374(m, iO, b+32, iP)
	a = m.M
	if G == 0 {
		d = j
		c = 22
		goto a
	}
	d4 = 22
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[110])))
	ar = Fn3375(m, G, d5)
	a = m.M
	if ar == 0 {
		h = d4
		i = G
		goto c
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[84])))
	iT = m.Env.PyDict_SetItem(m, iS, d5, ar)
	a = m.M
	if iT < 0 {
		e = d4
		g = G
		f = ar
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto V
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	bF = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[111])))
	iW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[112])))
	H = Fn3374(m, iV, b+32, iW)
	a = m.M
	if H == 0 {
		d = j
		c = 23
		goto a
	}
	ea = 23
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[113])))
	as = Fn3375(m, H, eb)
	a = m.M
	if as == 0 {
		h = ea
		i = H
		goto c
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[84])))
	i0 = m.Env.PyDict_SetItem(m, iZ, eb, as)
	a = m.M
	if i0 < 0 {
		e = ea
		g = H
		f = as
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	bG = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[111])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[112])))
	I = Fn3374(m, i2, b+32, i3)
	a = m.M
	if I == 0 {
		d = j
		c = 24
		goto a
	}
	eg = 24
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[114])))
	at = Fn3375(m, I, eh)
	a = m.M
	if at == 0 {
		h = eg
		i = I
		goto c
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[84])))
	i7 = m.Env.PyDict_SetItem(m, i6, eh, at)
	a = m.M
	if i7 < 0 {
		e = eg
		g = I
		f = at
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto aa
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	bH = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[111])))
	ja = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[112])))
	J = Fn3374(m, i9, b+32, ja)
	a = m.M
	if J == 0 {
		d = j
		c = 25
		goto a
	}
	em = 25
	jb = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[115])))
	au = Fn3375(m, J, en)
	a = m.M
	if au == 0 {
		h = em
		i = J
		goto c
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[84])))
	je = m.Env.PyDict_SetItem(m, jd, en, au)
	a = m.M
	if je < 0 {
		e = em
		g = J
		f = au
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eq {
		goto ac
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = er
	if er != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	bI = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[111])))
	jh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[112])))
	K = Fn3374(m, jg, b+32, jh)
	a = m.M
	if K == 0 {
		d = j
		c = 26
		goto a
	}
	es = 26
	ji = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[116])))
	av = Fn3375(m, K, et)
	a = m.M
	if av == 0 {
		h = es
		i = K
		goto c
	}
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[84])))
	jl = m.Env.PyDict_SetItem(m, jk, et, av)
	a = m.M
	if jl < 0 {
		e = es
		g = K
		f = av
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto ad
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	bJ = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111])))
	jo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[112])))
	L = Fn3374(m, jn, b+32, jo)
	a = m.M
	if L == 0 {
		d = j
		c = 27
		goto a
	}
	ey = 27
	jp = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[117])))
	aw = Fn3375(m, L, ez)
	a = m.M
	if aw == 0 {
		h = ey
		i = L
		goto c
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[84])))
	js = m.Env.PyDict_SetItem(m, jr, ez, aw)
	a = m.M
	if js < 0 {
		e = ey
		g = L
		f = aw
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eA {
		goto af
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eB
	if eB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	bK = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[111])))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[112])))
	N = Fn3374(m, ju, b+32, jv)
	a = m.M
	if N == 0 {
		d = j
		c = 28
		goto a
	}
	eE = 28
	jw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[118])))
	ax = Fn3375(m, N, eF)
	a = m.M
	if ax == 0 {
		h = eE
		i = N
		goto c
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[84])))
	jz = m.Env.PyDict_SetItem(m, jy, eF, ax)
	a = m.M
	if jz < 0 {
		e = eE
		g = N
		f = ax
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto ah
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto ai
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bL = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[111])))
	jC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[112])))
	O = Fn3374(m, jB, b+32, jC)
	a = m.M
	if O == 0 {
		d = j
		c = 29
		goto a
	}
	eK = 29
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[119])))
	ay = Fn3375(m, O, eL)
	a = m.M
	if ay == 0 {
		h = eK
		i = O
		goto c
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[84])))
	jG = m.Env.PyDict_SetItem(m, jF, eL, ay)
	a = m.M
	if jG < 0 {
		e = eK
		g = O
		f = ay
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	bM = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[111])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[112])))
	P = Fn3374(m, jI, b+32, jJ)
	a = m.M
	if P == 0 {
		d = j
		c = 30
		goto a
	}
	eQ = 30
	jK = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[120])))
	az = Fn3375(m, P, eR)
	a = m.M
	if az == 0 {
		h = eQ
		i = P
		goto c
	}
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[84])))
	jN = m.Env.PyDict_SetItem(m, jM, eR, az)
	a = m.M
	if jN < 0 {
		e = eQ
		g = P
		f = az
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto al
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto am
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	bN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[111])))
	jQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[112])))
	Q = Fn3374(m, jP, b+32, jQ)
	a = m.M
	if Q == 0 {
		d = j
		c = 31
		goto a
	}
	eW = 31
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[121])))
	aA = Fn3375(m, Q, eX)
	a = m.M
	if aA == 0 {
		h = eW
		i = Q
		goto c
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[84])))
	jU = m.Env.PyDict_SetItem(m, jT, eX, aA)
	a = m.M
	if jU < 0 {
		e = eW
		g = Q
		f = aA
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eY {
		goto an
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	if eZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	bO = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[111])))
	jX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[112])))
	R = Fn3374(m, jW, b+32, jX)
	a = m.M
	if R == 0 {
		d = j
		c = 32
		goto a
	}
	e2 = 32
	jY = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[122])))
	aB = Fn3375(m, R, e3)
	a = m.M
	if aB == 0 {
		h = e2
		i = R
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[84])))
	j1 = m.Env.PyDict_SetItem(m, j0, e3, aB)
	a = m.M
	if j1 < 0 {
		e = e2
		g = R
		f = aB
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e4 {
		goto ap
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5
	if e5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	bP = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[111])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[112])))
	S = Fn3374(m, j3, b+32, j4)
	a = m.M
	if S == 0 {
		d = j
		c = 33
		goto a
	}
	e8 = 33
	j5 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[123])))
	aC = Fn3375(m, S, e9)
	a = m.M
	if aC == 0 {
		h = e8
		i = S
		goto c
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[84])))
	j8 = m.Env.PyDict_SetItem(m, j7, e9, aC)
	a = m.M
	if j8 < 0 {
		e = e8
		g = S
		f = aC
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto ar
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto as
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	bQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111])))
	kb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112])))
	T = Fn3374(m, ka, b+32, kb)
	a = m.M
	if T == 0 {
		d = j
		c = 34
		goto a
	}
	fe = 34
	kc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[124])))
	aD = Fn3375(m, T, ff)
	a = m.M
	if aD == 0 {
		h = fe
		i = T
		goto c
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[84])))
	kf = m.Env.PyDict_SetItem(m, ke, ff, aD)
	a = m.M
	if kf < 0 {
		e = fe
		g = T
		f = aD
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fh
	if fh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	fi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fi {
		goto au
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fj
	if fj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	bR = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[111])))
	ki = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[112])))
	U = Fn3374(m, kh, b+32, ki)
	a = m.M
	if U == 0 {
		d = j
		c = 35
		goto a
	}
	fk = 35
	kj = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[125])))
	aE = Fn3375(m, U, fl)
	a = m.M
	if aE == 0 {
		h = fk
		i = U
		goto c
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[84])))
	km = m.Env.PyDict_SetItem(m, kl, fl, aE)
	a = m.M
	if km < 0 {
		e = fk
		g = U
		f = aE
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fm {
		goto av
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fo {
		goto aw
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	if fp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	bS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[111])))
	kp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[112])))
	V = Fn3374(m, ko, b+32, kp)
	a = m.M
	if V == 0 {
		d = j
		c = 36
		goto a
	}
	fq = 36
	kq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[126])))
	aF = Fn3375(m, V, fr)
	a = m.M
	if aF == 0 {
		h = fq
		i = V
		goto c
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[84])))
	kt = m.Env.PyDict_SetItem(m, ks, fr, aF)
	a = m.M
	if kt < 0 {
		e = fq
		g = V
		f = aF
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fs {
		goto ax
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	bT = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[111])))
	kw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[112])))
	W = Fn3374(m, kv, b+32, kw)
	a = m.M
	if W == 0 {
		d = j
		c = 37
		goto a
	}
	fw = 37
	kx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[127])))
	aG = Fn3375(m, W, fx)
	a = m.M
	if aG == 0 {
		h = fw
		i = W
		goto c
	}
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[84])))
	kA = m.Env.PyDict_SetItem(m, kz, fx, aG)
	a = m.M
	if kA < 0 {
		e = fw
		g = W
		f = aG
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aA:
	bU = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[111])))
	kD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[112])))
	X = Fn3374(m, kC, b+32, kD)
	a = m.M
	if X == 0 {
		d = j
		c = 38
		goto a
	}
	fC = 38
	kE = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[128])))
	aH = Fn3375(m, X, fD)
	a = m.M
	if aH == 0 {
		h = fC
		i = X
		goto c
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[84])))
	kH = m.Env.PyDict_SetItem(m, kG, fD, aH)
	a = m.M
	if kH < 0 {
		e = fC
		g = X
		f = aH
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto aB
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto aC
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	fI = 0
	fJ = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[84])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[129])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, aI)
	a = m.M
	if !(fI <= kK) {
		e = 1
		g = aI
		f = fI
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fK {
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fL
	if fL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = b2
	if p == b2 {
		goto bb
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fY + 1
bc:
	o = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if o == 0 {
		goto aD
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fZ + 1
aD:
	f0 = m.G1
	b3 = m.Env.PyCode_NewEmpty(m, f0+3195, f0+14373, c)
	a = m.M
	if b3 != 0 {
		goto bd
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f1 {
		goto aE
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f2
	if f2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	f3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f3 {
		goto aF
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f4
	if f4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	if o == 0 {
		goto e
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f5 {
		goto e
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f6
	if f6 == 0 {
		gF = o
		goto aR
	}
	goto e
p:
	kZ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fU = 0
	fV = kZ
	goto aP
aL:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV != 0 {
		goto f
	}
	kW = m.G1
	kX = m.G3
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+14373)
	a = m.M
	goto f
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = p
	if a4 == 0 {
		goto k
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto k
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gb
	if gb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
k:
	if aK == 0 {
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	if aJ == 0 {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ge {
		goto m
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gf
	if gf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	k3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[85])))
	if Z != 0 {
		goto be
	}
	a5 = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if a5 == 0 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a5))) = k
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[85]))) = a5
	*(*int64)(unsafe.Add(a, uint32(gg)+uint32(_consts[86]))) = 274877906945
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gh + 1
	l = k
	goto d
bb:
	f7 = 0
	f8 = m.G1
	f9 = m.Env.PyCode_NewEmpty(m, f8+3195, f8+14373, c)
	a = m.M
	if f9 == f7 {
		goto e
	}
	aJ = f7
	aK = b2
	k = f9
	goto j
bd:
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if k1 == o {
		aJ = o
		aK = Y
		k = b3
		goto j
	}
	k2 = m.Env.PyException_SetTraceback(m, p, o)
	a = m.M
	aJ = o
	aK = Y
	k = b3
	goto j
be:
	k4 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[86])))
	if q < 1 {
		goto aG
	}
	gi = q + -1
	k5 = *(*int32)(unsafe.Add(a, uint32(Z+gi<<3)+4))
	if k5 < c {
		aa = q
		goto n
	}
	if q == 1 {
		goto aG
	}
	a6 = 0
	b4 = gi
bf:
	aP = int32(uint32(b4-a6)>>1) + a6
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+aP<<3)+4))
	if c < b5 {
		b6 = a6
		b7 = aP
		goto bg
	}
	if c <= b5 {
		aQ = aP
		goto bh
	}
	b6 = aP + 1
	b7 = b4
bg:
	if b6 < b7 {
		a6 = b6
		b4 = b7
		goto bf
	}
	gj = aP
	gk = b5
bi:
	aQ = gj + base.B2i32(gk < c)
bh:
	if q <= aQ {
		aa = aQ
		goto n
	}
	b8 = Z + aQ<<3
	k7 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if k7 != c {
		aa = aQ
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gl + 1
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gm {
		l = k
		goto d
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gn
	if gn != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = k
	goto d
n:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[130])))
	if q != k9 {
		r = q
		a7 = Z
		goto bk
	}
	gp = q + 64
	ca = m.Env.PyMem_Realloc(m, Z, gp<<3)
	a = m.M
	if ca == 0 {
		l = k
		goto d
	}
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[130]))) = gp
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[85]))) = ca
	la = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[86])))
	r = la
	a7 = ca
bk:
	if r <= aa {
		gx = r
		goto bl
	}
	cc = (r - aa) & 3
	if cc == 0 {
		cd = r
		goto bm
	}
	a8 = r<<3 + a7 + -8
	gq = cc
bn:
	ll = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a8+8))) = ll
	gr = gq + -1
	if gr != 0 {
		a8 = a8 + -8
		gq = gr
		goto bn
	}
	cd = r - cc
bm:
	if 4294967292 < uint32(aa-r) {
		goto bo
	}
	ab = cd<<3 + a7 + -32
	gs = cd
bp:
	gt = ab + 24
	lm = *(*int64)(unsafe.Add(a, uint32(gt)))
	*(*int64)(unsafe.Add(a, uint32(ab+32))) = lm
	gu = ab + 16
	ln = *(*int64)(unsafe.Add(a, uint32(gu)))
	gv = ab + 8
	lo = *(*int64)(unsafe.Add(a, uint32(gv)))
	*(*int64)(unsafe.Add(a, uint32(gu))) = lo
	*(*int64)(unsafe.Add(a, uint32(gt))) = ln
	lp = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(gv))) = lp
	gw = gs + -4
	if aa < gw {
		ab = ab + -32
		gs = gw
		goto bp
	}
bo:
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[86])))
	gx = lc
bl:
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[86]))) = gx + 1
	gy = a7 + aa<<3
	*(*int32)(unsafe.Add(a, uint32(gy))) = k
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = c
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gz + 1
	l = k
	goto d
aG:
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gj = 0
	gk = k6
	goto bi
aS:
	gI = 0
	goto aT
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, hP, b, hQ, b0, b1, cR, hR, hS, O, bd, hT, hU, hV, be, cS int32
	var q, b2, cT, hW, b3, hX, aQ, cU, bf, hY, hZ, h0, cV, cW, cX, h1 int32
	var h2, h3, bg, b4, bh, P, h4, cY, h5, cZ, h6, h7, A, c0, c1, h8 int32
	var h9, bi, b5, c2, c3, c4, c5, c6, aR, as, c7, b6, r, c8, c9, da int32
	var db, b7, dc, dd, ia, de, df, Q, ib, dg, dh, di, f, ic, dj, dk int32
	var R, dl, dm, dn, bj, id, do, S, ie, bk, b8, dp, dq, dr, ds, at int32
	var aS, dt, du, b9, aT, dv, dw, dx, dy, dz, dA, dB, dC, dD, bl, bm int32
	var ig, ca, T, ih, dE, cb, dF, cc, dG, ii, B, bn, C, dH, ij, cd int32
	var ik, aU, dI, dJ, il, im, in, dK, E, io, dL, ip, dM, iq, ir, U int32
	var bo, dN, dO, dP, is, it, F, iu, iv, iw, ix, iy, ce, dQ, dR, aV int32
	var dS, dT, cf, dU, iz, cg, dV, iA, au, bp, iB, iC, s, aW, dW, dX int32
	var dY, dZ, iD, ch, iE, aX, d0, d1, iF, iG, iH, d2, ci, iI, iJ, d3 int32
	var d4, iK, iL, d5, d6, d7, av, V, iM, d8, iN, d9, iO, iP, G, ea int32
	var eb, iQ, iR, cj, ck, ec, ed, ee, ef, W, aw, eg, eh, ei, iS, aY int32
	var ej, iT, ek, el, cl, em, en, eo, ep, eq, bq, cm, cn, ax, er, es int32
	var et, d, eu, iU, co, iV, aZ, ev, ew, iW, iX, iY, ex, cp, I, iZ int32
	var ey, i0, ez, i1, i2, ay, eA, i3, i4, az, a0, eB, eC, cq, cr, eD int32
	var eE, br, J, X, bs, eF, c, eG, eH, eI, eJ, eK, eL, cs, eM, i5 int32
	var i6, eN, i7, i8, i9, bt, eO, eP, h, ja, eQ, jb, jc, eR, jd, je int32
	var jf, Y, eS, a1, jg, eT, eU, eV, jh, ct, ji, a2, eW, eX, jj, jk int32
	var jl, eY, i, eZ, jm, jn, e0, jo, jp, jq, g, a3, jr, e1, js, jt int32
	var ju, jv, a4, e2, e3, cu, jw, cv, e4, e5, H, jx, e6, jy, e7, jz int32
	var jA, e8, jB, cw, jC, jD, e9, Z, fa, fb, fc, fd, jE, cx, jF, jG int32
	var fe, ff, fg, fh, fi, fj, jH, e, fk, fl, fm, fn, fo, jI, cy, jJ int32
	var bu, fp, fq, jK, jL, jM, fr, fs, ft, jN, cz, jO, a5, fu, fv, jP int32
	var jQ, jR, fw, p, fx, jS, cA, jT, a6, fy, fz, jU, jV, jW, fA, K int32
	var fB, jX, cB, jY, a7, fC, fD, jZ, j0, j1, fE, D, fF, fG, fH, fI int32
	var j2, j3, j4, j5, a8, fJ, fK, j6, j7, a9, ba, fL, fM, cC, cD, fN int32
	var fO, bv, L, aa, bw, fP, ab, fQ, fR, fS, fT, cE, fU, fV, fW, fX int32
	var fY, j8, fZ, j9, f0, ka, kb, ac, ad, kc, kd, bx, cF, f1, f2, f3 int32
	var f4, by, f5, f6, bb, ke, N, f7, ae, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, cG, cH, cI, cJ, gh, kf, gi, kg, gj, kh, ki, gk, gl, gm int32
	var gn, gp, kj, gq, kk, gr, kl, km, kn, gs, ko, kp, kq, kr, af, gt int32
	var gu, gv, gw, gx, cK, ag, ah, ai, aj, ak, al, aA, bz, bA, bB, bC int32
	var bD, bE, gy, gz, bF, bG, bH, bI, bJ, bK, gA, am, bL, bM, aB, bN int32
	var bO, bP, an, gB, gC, gD, gE, gF, gG, gH, aC, aD, aE, gI, j, k int32
	var l, n, o, cL, cM, cN, t, u, v, ao, bQ, bR, gJ, gK, gL, gM int32
	var gN, bS, gO, gP, bT, gQ, gR, gS, aF, aG, aH, aI, ks, gT, kt, ku int32
	var kv, gU, kw, kx, ky, kz, w, gV, gW, gX, gY, kA, kB, kC, kD, kE int32
	var cO, gZ, g0, kF, cP, g1, bU, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, bV, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, ap, aq, ar, hs, ht, hu, hv, hw, hx, hy, x, y, z, bW int32
	var hz, hA, aJ, aK, aL, bX, hB, hC, bY, hD, hE, hF, aM, aN, aO, aP int32
	var hG, hH, hI, hJ, hK, hL, bZ, hM, hN, hO, bc int32
	var kG int64
	_, _ = hV, h0
	cQ = 0
	hP = m.G0
	b = hP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	hQ = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kG
	if l3 == cQ {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto c
	}
	if b0 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 82789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 107423
	hY = m.G16
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, bf+106803, b)
	a = m.M
c:
	hO = m.G1
	Fn3552(m, hO+82759, 141, hO+3459)
	a = m.M
	bc = 0
i:
	m.G0 = b + 80
	return bc
l:
	if aP == 0 {
		goto m
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hG {
		goto m
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hH
	if hH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	if aN == 0 {
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hI {
		goto n
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hJ
	if hJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if aO == 0 {
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hK {
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hL
	if hL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bZ == 0 {
		bc = aM
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hM {
		bc = aM
		goto i
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hN
	if hN != 0 {
		bc = aM
		goto i
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bc = aM
	goto i
d:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bX == 0 {
		goto p
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hB {
		goto p
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hC
	if hC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
p:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bY == 0 {
		goto q
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hD {
		goto q
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hE
	if hE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	hF = m.G1
	Fn3552(m, hF+82759, 142, hF+3459)
	a = m.M
	aM = 0
	aN = aJ
	aO = aK
	aP = aL
	goto l
W:
	h4 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[132])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cZ == 0 {
		goto bh
	}
	h6 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, P, cY)
	a = m.M
	A = h6
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto bj
	}
	dc = 0
bk:
	dd = 0
	x = dd
	y = dd
	z = dc
b:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bW == 0 {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hz {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hA
	if hA != 0 {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	aJ = x
	aK = y
	aL = z
	goto d
bl:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto X
	}
	h1 = m.G20
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, cX, h2)
	a = m.M
	if h3 != 0 {
		goto bm
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	aJ = bg
	aK = bg
	aL = bg
	goto d
bn:
	if O == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
r:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	cT = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[133])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[134])))
	hX = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, hW, b3, hX)
	a = m.M
	if aQ == b2 {
		goto bl
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cU + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	P = aQ
	goto W
U:
	if l2 != 1 {
		goto bg
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cS {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	q = be
	goto r
V:
	hR = m.G1
	hS = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, b0, hR+82789)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hS < 0 {
		goto bn
	}
	if l2 != 0 {
		q = O
		goto r
	}
	if O != 0 {
		q = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 82789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 107423
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bd+106803, b+32)
	a = m.M
	goto c
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cR {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cR + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	goto V
X:
	b4 = Fn3555(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	bh = 0
	if b4 == bh {
		aJ = bh
		aK = bh
		aL = bh
		goto d
	}
	P = b4
	goto W
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bh:
	h7 = m.Env.PyObject_GetAttr(m, P, cY)
	a = m.M
	A = h7
	goto bi
br:
	ia = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[135])))
	Q = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if Q == 0 {
		goto bs
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if dg != 0 {
		goto bt
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		f = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh + 1
	f = Q
Y:
	ic = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[136])))
	R = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if R == 0 {
		goto bu
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	do = dl
	S = R
bx:
	ie = m.G32
	if do == ie {
		goto by
	}
	at = 0
	aS = S
	dt = b + 60
	du = -2147483648
bz:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	aT = Fn3548(m, aS, dt, du, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if at == b9 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dx {
		goto Z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dy
	if dy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
Z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dz
	if aT == dz {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ab
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	bl = b + 60
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	ca = ig
bA:
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	if T == 0 {
		goto bB
	}
	ih = m.G5
	if T != ih {
		goto bC
	}
bB:
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if dE != 0 {
		ca = dE
		goto bA
	}
	cb = 0
	B = cb
	bn = cb
	C = cb
bD:
	dH = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[133])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[137])))
	ik = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cd, ik)
	a = m.M
	if aU == 0 {
		goto bE
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dI {
		E = aU
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dI + 1
	E = aU
ac:
	io = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[138])))
	ip = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dM == 0 {
		goto bF
	}
	iq = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, E, dL)
	a = m.M
	U = iq
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	if U != 0 {
		goto bH
	}
	bo = 0
	ag = E
	ah = bo
	ai = bo
	aj = bo
	ak = bo
	al = 147
e:
	aA = ag
	bz = ah
	bA = ai
	bB = aj
	bC = ak
	bD = al
	bE = 0
u:
	gy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	bF = bz
	bG = bE
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
ae:
	if bG != 0 {
		goto bI
	}
	j = bF
	k = bH
	l = bI
	n = bJ
	o = bK
a:
	t = j
	u = k
	v = n
	ao = l
	bQ = o
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bR == 0 {
		goto w
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gJ {
		goto w
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gK
	if gK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	if ao == gL {
		goto x
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gM {
		goto x
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gN
	if gN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS == 0 {
		goto y
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gO {
		goto y
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gP
	if gP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == 0 {
		goto z
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		goto z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gR
	if gR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	gS = m.G1
	Fn3552(m, gS+82759, bQ, gS+3459)
	a = m.M
	Fn3667(m, bm, b+72, b+76, b+68)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if aI == 0 {
		goto A
	}
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ks)+64))
	if gT != 0 {
		goto bJ
	}
	kt = m.Env.PyObject_Call(m, f, aI, int32(0))
	a = m.M
	w = kt
af:
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gV {
		goto ag
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gW
	if gW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	gX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gX {
		goto ah
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gY
	if gY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	if w == 0 {
		goto A
	}
	kA = m.G26
	if w == kA {
		goto ai
	}
	kB = m.G14
	if w == kB {
		goto ai
	}
	kC = m.G5
	if w != kC {
		goto bK
	}
ai:
	kD = m.G26
	cO = base.B2i32(w == kD)
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gZ {
		goto aj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	if g0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if cO < 0 {
		goto A
	}
	if cO != 0 {
		goto bM
	}
	kF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3577(m, kF, aF, aG, aH)
	a = m.M
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
A:
	g1 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = bn
	if bU == 0 {
		goto B
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g2 {
		goto B
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g3
	if g3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g4 {
		goto C
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	if g5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if B == 0 {
		x = t
		y = u
		z = v
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g6 {
		x = t
		y = u
		z = v
		goto b
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g7
	if g7 == 0 {
		hv = B
		hw = t
		hx = u
		hy = v
		goto ak
	}
	x = t
	y = u
	z = v
	goto b
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h9 = m.G32
	if h8 == h9 {
		goto bN
	}
	c6 = b + 60
	aR = A
	as = 0
	c7 = -2147483648
bO:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	r = Fn3548(m, aR, c6, c7, b6)
	a = m.M
	if as == b6 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	if r != 0 {
		goto br
	}
	dc = b7
	goto bk
bN:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bP:
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	c6 = b + 56
	aR = bi
	as = b5
	c7 = 1
	goto bO
ak:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	x = hw
	y = hx
	z = hy
	goto b
f:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		aM = hs
		aN = ap
		aO = aq
		aP = ar
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	aM = hu
	aN = ap
	aO = aq
	aP = ar
	goto l
ao:
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	ap = hp
	aq = hq
	ar = hr
	goto f
E:
	cN = 0
	t = cN
	u = cN
	v = cN
	ao = cL
	bQ = cM
	goto v
ap:
	cL = 0
	cM = 147
	goto E
g:
	gI = 0
	j = gI
	k = gI
	l = aC
	n = aD
	o = aE
	goto a
aq:
	aC = 0
	aD = s
	aE = 150
	goto g
ar:
	j = c
	k = 0
	l = eO
	n = d
	o = eP
	goto a
as:
	gH = 0
	j = c
	k = gH
	l = gH
	n = d
	o = 161
	goto a
j:
	gB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if an == 0 {
		goto F
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto F
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if am == 0 {
		goto G
	}
	gF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gF {
		goto G
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gG
	if gG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	j = bL
	k = bM
	l = bN
	n = bO
	o = bP
	goto a
au:
	eu = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[133])))
	co = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[139])))
	iV = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, co, iV)
	a = m.M
	if aZ == 0 {
		goto bR
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	I = aZ
bT:
	iZ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[140])))
	i0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if ez == 0 {
		goto bU
	}
	i1 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, q, ey)
	a = m.M
	ay = i1
bV:
	eA = 155
	if ay != 0 {
		goto bW
	}
	aC = 0
	aD = d
	aE = eA
	goto g
av:
	iM = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[141])))
	iN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if d9 == 0 {
		goto bX
	}
	iO = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, V, d8)
	a = m.M
	G = iO
bY:
	if G == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	iQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iR = m.G32
	if iQ == iR {
		goto bZ
	}
	W = 0
	aw = G
	eg = -2147483647
	eh = bl
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ei = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	aY = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	if aY != 0 {
		goto b1
	}
	cm = W
	cn = aw
b2:
	ax = 0
	er = 150
	if cm != 0 {
		aA = cm
		bz = ax
		bA = ax
		bB = cn
		bC = s
		bD = er
		bE = ax
		goto u
	}
	bF = ax
	bG = ax
	bH = ax
	bI = cn
	bJ = s
	bK = er
	goto ae
h:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		x = d5
		y = d5
		z = b7
		goto b
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	av = 0
	if d7 != 0 {
		x = av
		y = av
		z = av
		goto b
	}
	hv = r
	hw = av
	hx = av
	hy = av
	goto ak
bs:
	iK = m.G4
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	m.Env.PyErr_SetObject(m, iL, df)
	a = m.M
	goto h
bt:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, de)
	a = m.M
	if di == 0 {
		goto h
	}
	f = di
	goto Y
t:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bu:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto t
bv:
	bj = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, R, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	if bj == 0 {
		goto t
	}
	id = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	do = id
	S = bj
	goto bx
by:
	bk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dp + 1
b3:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dr {
		goto ax
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ds
	if ds != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	at = b8
	aS = bk
	dt = b + 56
	du = 1
	goto bz
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
b5:
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dG {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dG + 1
b6:
	ii = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	B = ii
	bn = T
	C = cc
	goto bD
bE:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto b7
	}
	il = m.G20
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dJ, im)
	a = m.M
	if in == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dK = Fn3555(m, cd)
	a = m.M
	if dK == 0 {
		goto ap
	}
	E = dK
	goto ac
bF:
	ir = m.Env.PyObject_GetAttr(m, E, dL)
	a = m.M
	U = ir
	goto bG
bH:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	dP = 147
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[144])))
	F = m.Env.PyObject_RichCompare(m, U, it, int32(5))
	a = m.M
	if F == 0 {
		cL = 0
		cM = dP
		goto E
	}
	iu = m.G26
	if F == iu {
		goto az
	}
	iv = m.G14
	if F == iv {
		goto az
	}
	iw = m.G5
	if F != iw {
		goto b8
	}
az:
	ix = m.G26
	ce = base.B2i32(F == ix)
b9:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	aV = 0
	if ce < aV {
		t = aV
		u = aV
		v = aV
		ao = aV
		bQ = dP
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	if ce == cf {
		d = cf
		goto au
	}
	dU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	cg = 0
	dV = 148
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[146])))
	au = Fn3540(m, iA, b+56, 1)
	a = m.M
	if au == cg {
		cL = cg
		cM = dV
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	bp = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[145])))
	s = Fn3541(m, au, iC)
	a = m.M
	if s == bp {
		t = bp
		u = bp
		v = bp
		ao = cg
		bQ = dV
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	if aW == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	dZ = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[133])))
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[134])))
	iE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ch, iE)
	a = m.M
	if aX == dY {
		goto ca
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	V = aX
	goto av
b8:
	iy = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ce = iy
	goto b9
ca:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aD
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, d1, iG)
	a = m.M
	if iH != 0 {
		goto cc
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d2
	aC = d2
	aD = s
	aE = 150
	goto g
aD:
	ci = Fn3555(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	if ci != 0 {
		V = ci
		goto av
	}
	goto aq
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bX:
	iP = m.Env.PyObject_GetAttr(m, V, d8)
	a = m.M
	G = iP
	goto bY
bZ:
	cj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ed {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed + 1
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	W = ck
	aw = cj
	eg = 2
	eh = b + 56
	goto b0
cf:
	es = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < es {
		goto aF
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = et
	if et != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = s
	goto au
b1:
	ej = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ej {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej + 1
cg:
	iT = m.Env.PyObject_Vectorcall(m, aw, eh, eg, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iT
	if W == 0 {
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ek {
		goto I
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = el
	if el != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	em = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aG:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto aH
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bq != 0 {
		goto cf
	}
	cm = 0
	cn = eo
	goto b2
bR:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aI
	}
	iW = m.G20
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, ew, iX)
	a = m.M
	if iY != 0 {
		goto ch
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	aC = ex
	aD = d
	aE = 155
	goto g
aI:
	cp = Fn3555(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	if cp != 0 {
		I = cp
		goto bT
	}
	aC = 0
	aD = d
	aE = 155
	goto g
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
bU:
	i2 = m.Env.PyObject_GetAttr(m, q, ey)
	a = m.M
	ay = i2
	goto bV
bW:
	i3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i4 = m.G32
	if i3 == i4 {
		goto ci
	}
	br = -2147483647
	J = 0
	X = I
	bs = bl
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	eF = 0
	c = Fn3548(m, X, bs, br, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if J == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto aJ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aK
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if c == cs {
		aC = cs
		aD = d
		aE = eA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G9
	i6 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[147])))
	if eM == i5 {
		goto cj
	}
	i7 = m.G10
	if eM != i7 {
		goto ck
	}
cj:
	i8 = Fn3666(m, c, eN)
	a = m.M
	bt = i8
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	eO = 0
	eP = 157
	if bt == eO {
		goto ar
	}
	h = m.Env.PyList_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ja = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ja))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jb = m.G9
	jc = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[148])))
	if eQ == jb {
		goto cm
	}
	jd = m.G10
	if eQ != jd {
		goto cn
	}
cm:
	je = Fn3666(m, c, eR)
	a = m.M
	Y = je
co:
	if Y != 0 {
		goto cp
	}
	eS = 0
	j = c
	k = eS
	l = eS
	n = d
	o = 158
	goto a
ci:
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eB + 1
cq:
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eC + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	cq = 2
	cr = b + 56
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		br = cq
		J = a0
		X = az
		bs = cr
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		br = cq
		J = a0
		X = az
		bs = cr
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	br = cq
	J = a0
	X = az
	bs = cr
	goto J
ck:
	i9 = m.Env.PyObject_GetItem(m, c, eN)
	a = m.M
	bt = i9
	goto cl
cn:
	jf = m.Env.PyObject_GetItem(m, c, eR)
	a = m.M
	Y = jf
	goto co
cp:
	a1 = 0
	jg = m.Env.PyList_Extend(m, h, Y)
	a = m.M
	if !(a1 <= jg) {
		ag = Y
		ah = c
		ai = a1
		aj = 0
		ak = d
		al = 158
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto aL
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	eV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[133])))
	ct = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[149])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jh, ct, ji)
	a = m.M
	if a2 == 0 {
		goto cs
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		i = a2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW + 1
	i = a2
aM:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jm = m.G9
	jn = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[150])))
	if eZ == jm {
		goto ct
	}
	jo = m.G10
	if eZ != jo {
		goto cu
	}
ct:
	jp = Fn3666(m, c, e0)
	a = m.M
	g = jp
cv:
	a3 = 161
	if g == 0 {
		goto L
	}
	jr = m.G1
	e1 = m.G5
	js = m.G16
	if g != e1 {
		goto cw
	}
	fh = jr + 67586
	fi = e1
	fj = js
cx:
	jH = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, jH, fh)
	a = m.M
	ag = i
	ah = c
	ai = a1
	aj = fi
	ak = d
	al = a3
	goto e
cs:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cy
	}
	jj = m.G20
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, eX, jk)
	a = m.M
	if jl == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eY = Fn3555(m, ct)
	a = m.M
	if eY == 0 {
		goto as
	}
	i = eY
	goto aM
cu:
	jq = m.Env.PyObject_GetItem(m, c, e0)
	a = m.M
	g = jq
	goto cv
L:
	ag = i
	ah = c
	ai = a1
	aj = 0
	ak = d
	al = a3
	goto e
aN:
	e = m.Env.PyList_AsTuple(m, h)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto aO
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e != 0 {
		goto cz
	}
	fm = 0
	j = c
	k = fm
	l = fm
	n = d
	o = eP
	goto a
cw:
	jt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ju = m.G9
	if jt != ju {
		goto cA
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)))
	if jv != 1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	H = g
k:
	jx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[151])))
	jy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if e7 == 0 {
		goto cC
	}
	jz = m.G1
	jA = m.Env.Py_EnterRecursiveCall(m, jz+14034)
	a = m.M
	if jA != 0 {
		goto L
	}
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, i, e6, H)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e8 != 0 {
		Z = e8
		goto aP
	}
	jB = m.G1
	cw = 0
	jC = m.G24
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == cw {
		goto cD
	}
	ag = i
	ah = c
	ai = 0
	aj = cw
	ak = d
	al = a3
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	jw = m.G9
	cv = Fn3548(m, jw, b+60, -2147483647, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		goto cE
	}
	aA = i
	bz = c
	bA = 0
	bB = g
	bC = d
	bD = a3
	bE = cu
	goto u
cB:
	a4 = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if a4 == 0 {
		ag = i
		ah = c
		ai = a1
		aj = g
		ak = d
		al = a3
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(e2 <= 1073741823) {
		H = a4
		goto k
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		H = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = a4
	goto k
cE:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto aQ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e5
	if e5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	H = cv
	goto k
cD:
	fh = jB + 53319
	fi = cw
	fj = jC
	goto cx
aP:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto aR
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto aS
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jE <= cx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx + 1
	jF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(jF+cx<<2))) = Z
	goto aN
cC:
	e9 = m.Env.PyObject_Call(m, i, e6, H)
	a = m.M
	if e9 == 0 {
		goto L
	}
	Z = e9
	goto aP
cF:
	jG = m.Env.PyList_Append(m, h, Z)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fe {
		goto aT
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff
	if ff != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aT:
	fg = 0
	if fg <= jG {
		goto aN
	}
	j = c
	k = fg
	l = Z
	n = d
	o = 161
	goto a
cz:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[133])))
	cy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[152])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, jI, cy, jJ)
	a = m.M
	if bu == fn {
		goto cG
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
cI:
	ft = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[133])))
	cz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[153])))
	jO = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cz, jO)
	a = m.M
	if a5 == 0 {
		goto cJ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fu {
		p = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fu + 1
	p = a5
aU:
	fx = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[133])))
	cA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[154])))
	jT = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cA, jT)
	a = m.M
	if a6 == 0 {
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fy {
		K = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fy + 1
	K = a6
aV:
	fB = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[133])))
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[155])))
	jY = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cB, jY)
	a = m.M
	if a7 == 0 {
		goto cL
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		D = a7
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC + 1
	D = a7
aW:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+52))
	fH = *(*int32)(unsafe.Add(a, uint32(fF)+56))
	if fH == 0 {
		goto aX
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	if fI == 0 {
		goto aX
	}
	j2 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, D, e)
	a = m.M
	a8 = j2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	if a8 != 0 {
		goto cM
	}
	am = D
	bL = c
	bM = e
	aB = p
	bN = 0
	bO = d
	bP = 164
	an = K
	goto j
cG:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aZ
	}
	jK = m.G20
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, fq, jL)
	a = m.M
	if jM != 0 {
		goto cN
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fr
	j = c
	k = e
	l = fr
	n = d
	o = 163
	goto a
aZ:
	fs = Fn3555(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fs
	if fs != 0 {
		goto cI
	}
	j = c
	k = e
	l = 0
	n = d
	o = 163
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
a0:
	j = c
	k = e
	l = 0
	n = d
	o = 164
	goto a
cJ:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cO
	}
	jP = m.G20
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fv, jQ)
	a = m.M
	if jR == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	fw = Fn3555(m, cz)
	a = m.M
	if fw == 0 {
		goto a0
	}
	p = fw
	goto aU
a1:
	cK = 0
	am = cK
	bL = c
	bM = e
	aB = p
	bN = cK
	bO = d
	bP = 164
	an = cK
	goto j
cK:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cP
	}
	jU = m.G20
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, fz, jV)
	a = m.M
	if jW == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	fA = Fn3555(m, cA)
	a = m.M
	if fA == 0 {
		goto a1
	}
	K = fA
	goto aV
a2:
	gx = 0
	am = gx
	bL = c
	bM = e
	aB = p
	bN = gx
	bO = d
	bP = 164
	an = K
	goto j
cL:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cQ
	}
	jZ = m.G20
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, fD, j0)
	a = m.M
	if j1 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	fE = Fn3555(m, cB)
	a = m.M
	if fE == 0 {
		goto a2
	}
	D = fE
	goto aW
aX:
	if fG == 0 {
		goto cR
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if j3 != 0 {
		j4 = Fn3560(m, D, e)
		a = m.M
		a8 = j4
		goto aY
	}
cR:
	j5 = Fn3561(m, D, e)
	a = m.M
	a8 = j5
	goto aY
cM:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j7 = m.G32
	if j6 == j7 {
		goto cS
	}
	bv = -2147483646
	L = 0
	aa = p
	bw = bl
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	fP = 0
	ab = Fn3548(m, aa, bw, bv, fP)
	a = m.M
	if L == fP {
		goto N
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto N
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto a4
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fU {
		goto a5
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fV
	if fV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a5:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	if ab != 0 {
		goto cT
	}
	j = c
	k = e
	l = fW
	n = d
	o = 164
	goto a
cS:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
cU:
	fM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM + 1
cV:
	cC = 3
	cD = b + 56
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		bv = cC
		L = ba
		aa = a9
		bw = cD
		goto M
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		bv = cC
		L = ba
		aa = a9
		bw = cD
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bv = cC
	L = ba
	aa = a9
	bw = cD
	goto M
cT:
	j8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[156])))
	j9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if f0 == 0 {
		goto cW
	}
	ka = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, q, fZ)
	a = m.M
	ac = ka
cX:
	if ac != 0 {
		goto cY
	}
	ag = ab
	ah = c
	ai = e
	aj = 0
	ak = d
	al = 165
	goto e
cW:
	kb = m.Env.PyObject_GetAttr(m, q, fZ)
	a = m.M
	ac = kb
	goto cX
cY:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kd = m.G32
	if kc == kd {
		goto cZ
	}
	by = 0
	f5 = bl
	f6 = -2147483647
	bb = ad
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	ke = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	if N == 0 {
		cH = ab
		cI = by
		cJ = ac
		goto c1
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f7 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f7 + 1
c2:
	ae = m.Env.PyObject_Vectorcall(m, bb, f5, f6, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn3529(m, by)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f8 {
		goto a7
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f9
	if f9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	ga = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ga {
		goto a8
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gb
	if gb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto a9
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	if ae != 0 {
		goto c3
	}
	cH = cG
	cI = cG
	cJ = ge
c1:
	gh = 163
	if cH != 0 {
		aA = cH
		bz = c
		bA = e
		bB = cI
		bC = d
		bD = gh
		bE = cJ
		goto u
	}
	bF = c
	bG = cJ
	bH = e
	bI = cI
	bJ = d
	bK = gh
	goto ae
cZ:
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f1 + 1
c4:
	f2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f2 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = f2 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bb:
	by = cF
	f5 = b + 56
	f6 = 2
	bb = bx
	goto c0
c3:
	kf = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[158])))
	kg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kg)+76))
	if gj == 0 {
		goto c6
	}
	kh = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, q, gi, ae)
	a = m.M
	gk = kh
c7:
	gl = 0
	if gl <= gk {
		goto c8
	}
	j = c
	k = e
	l = gl
	n = d
	o = 163
	goto a
c6:
	ki = m.Env.PyObject_SetAttr(m, q, gi, ae)
	a = m.M
	gk = ki
	goto c7
c8:
	gm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gm {
		goto bc
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gn
	if gn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bc:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	Fn3529(m, C)
	a = m.M
	Fn3529(m, bn)
	a = m.M
	Fn3529(m, B)
	a = m.M
	kj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[159])))
	kk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	if gr != 0 {
		goto c9
	}
	kl = m.Env.PyObject_Call(m, f, gq, int32(0))
	a = m.M
	af = kl
O:
	gt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gt {
		goto bd
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gu
	if gu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	if af != 0 {
		goto da
	}
	x = c
	y = e
	z = d
	goto b
c9:
	km = m.G1
	kn = m.Env.Py_EnterRecursiveCall(m, km+14034)
	a = m.M
	if kn != 0 {
		af = gp
		goto O
	}
	gs = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, f, gq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gs != 0 {
		af = gs
		goto O
	}
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko != 0 {
		goto db
	}
	kp = m.G1
	kq = m.G24
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+53319)
	a = m.M
db:
	af = 0
	goto O
da:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if !(gv <= 1073741823) {
		ap = c
		aq = e
		ar = d
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gw
	if gw != 0 {
		ap = c
		aq = e
		ar = d
		goto f
	}
	ho = af
	hp = c
	hq = e
	hr = d
	goto ao
bI:
	gA = 0
	am = gA
	bL = bF
	bM = bH
	aB = bG
	bN = bI
	bO = bJ
	bP = bK
	an = gA
	goto j
bM:
	if aF == 0 {
		goto P
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g8 {
		goto P
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g9
	if g9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ha
	if aG == ha {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hd
	if aH == hd {
		goto R
	}
	he = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < he {
		goto R
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hf
	if hf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	hg = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bn
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hh
	if bV == hh {
		goto S
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hi {
		goto S
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hj
	if hj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hk {
		goto T
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hl
	if hl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if B == 0 {
		ap = t
		aq = u
		ar = v
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hm {
		ap = t
		aq = u
		ar = v
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hn
	if hn != 0 {
		ap = t
		aq = u
		ar = v
		goto f
	}
	ho = B
	hp = t
	hq = u
	hr = v
	goto ao
bJ:
	ku = m.G1
	kv = m.Env.Py_EnterRecursiveCall(m, ku+14034)
	a = m.M
	if kv != 0 {
		goto be
	}
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, f, aI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gU != 0 {
		w = gU
		goto af
	}
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto be
	}
	kx = m.G1
	ky = m.G24
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+53319)
	a = m.M
be:
	w = 0
	goto af
bK:
	kE = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cO = kE
	goto bL
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hK, b, cs, hL, bd, ct, bA, cu, bB, cv, bC, hM, hN, bD, cw, bE int32
	var cx, be, hO, hP, hQ, bF, hR, hS, cy, bG, bH, cz, hT, cA, cB, bI int32
	var aG, aH, hU, hV, hW, hX, cC, cD, c, d, hY, bJ, hZ, aT, cE, cF int32
	var h0, h1, h2, cG, e, h3, cH, h4, cI, h5, h6, aj, bK, h7, cJ, h8 int32
	var cK, h9, ia, i, ib, cL, ic, cM, id, ie, ap, bL, W, ig, cN, ih int32
	var cO, ii, ij, at, L, cP, J, X, cQ, cR, cS, cT, ik, cU, il, cV int32
	var im, in, N, bf, bM, ab, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, io, ip, iq, db, dc, dd, Y, ir, bN, bg, de int32
	var n, is, df, it, dg, iu, iv, au, dh, iw, di, dj, ix, dk, iy, dl int32
	var iz, iA, O, bh, bO, dm, dn, Z, iB, iC, iD, do, dp, dq, ac, iE int32
	var bi, bP, dr, j, iF, ds, iG, dt, iH, iI, av, du, iJ, bQ, dv, dw int32
	var dx, iK, bR, iL, aU, dy, dz, iM, iN, iO, dA, ad, iP, dB, iQ, dC int32
	var iR, iS, aw, dD, dE, iT, dF, iU, dG, iV, iW, aI, iX, iY, bS, bT int32
	var dH, dI, dJ, dK, dL, aV, dM, aJ, dN, g, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, ak, bU, iZ, dW, i0, dX, i1, i2, o, aq, bV, i3, i4, i5 int32
	var i6, i7, dY, i8, i9, ja, bj, dZ, d0, d1, bW, jb, bk, d2, d3, d4 int32
	var d5, f, jc, d6, jd, d7, je, jf, al, jg, jh, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, jt, ju, d8, d9, jv, ea, jw, eb, jx, jy int32
	var P, bl, jz, jA, jB, ec, ed, ee, jC, bm, bX, ef, h, jD, eg, jE int32
	var eh, jF, jG, ax, ei, jH, ej, ek, jI, el, jJ, em, jK, jL, k, bY int32
	var ar, jM, jN, jO, jP, en, eo, ay, ep, az, eq, jQ, er, jR, es, jS int32
	var jT, an, aW, bZ, p, jU, et, jV, eu, jW, jX, l, ev, jY, jZ, j0 int32
	var j1, ew, ex, ey, aA, ez, j2, eA, j3, eB, j4, j5, ao, aX, b0, aa int32
	var eC, j6, b1, j7, aY, eD, eE, j8, j9, ka, eF, ae, kb, eG, kc, eH int32
	var kd, ke, aB, kf, eI, kg, eJ, kh, ki, aK, kj, kk, b2, b3, eK, eL int32
	var eM, eN, aL, eO, eP, aZ, eQ, q, eR, eS, eT, eU, eV, eW, eX, eY int32
	var bn, eZ, kl, b4, km, a0, e0, e1, kn, ko, kp, e2, af, kq, e3, kr int32
	var e4, ks, kt, aC, e5, e6, e7, e8, e9, ku, fa, kv, fb, kw, kx, aM int32
	var ky, kz, b5, b6, fc, fd, fe, ff, aN, fg, a1, fh, fi, ag, fj, fk int32
	var fl, fm, fn, fo, fp, fq, a2, kA, fr, kB, fs, kC, kD, ah, ft, kE int32
	var b7, kF, a3, fu, fv, kG, kH, kI, fw, ai, kJ, fx, kK, fy, kL, kM int32
	var aD, fz, kN, fA, kO, fB, kP, kQ, aO, kR, kS, b8, b9, fC, fD, fE int32
	var fF, fG, aP, fH, a4, fI, aQ, fJ, fK, fL, fM, fN, fO, fP, fQ, kT int32
	var kU, ca, cb, fR, fS, fT, fU, fV, aR, fW, am, kV, aE, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bo, bp, bq, br, a5 int32
	var a6, a7, a8, a9, gI, cc, cd, ce, cf, cg, ch, ci, cj, bs, bt, bu int32
	var gJ, gK, Q, R, S, T, U, V, gL, gM, gN, gO, gP, gQ, gR, aS int32
	var ck, cl, cm, gS, cn, co, cp, cq, cr, gT, gU, gV, gW, gX, gY, as int32
	var gZ, r, s, t, u, v, w, x, y, K, z, A, B, C, D, E int32
	var F, G, H, I, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, aF, hA, ba, bv, hB, hC, bw, hD int32
	var hE, bb, bx, kW, kX, kY, by, hF, hG, bz, hH, hI, hJ, bc int32
	var kZ int64
	_, _, _ = hQ, ju, kY
	hK = m.G0
	b = hK - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cs = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hL
	kZ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kZ
	if l3 == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto h
	}
	if bd == 0 {
		goto R
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto a8
	case 1:
		goto S
	case 2:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be + 68920
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 29060
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, be+106803, b+16)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bz == 0 {
		goto n
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hH {
		goto n
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hI
	if hI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
n:
	hJ = m.G1
	Fn6255(m, hJ+68882, 1499, hJ+2714)
	a = m.M
	bc = 0
j:
	m.G0 = b + 144
	return bc
h:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hF {
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hG
	if hG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx + 68920
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx + 29060
	kW = m.G16
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, bx+106803, b+48)
	a = m.M
	goto h
bb:
	bb = aG + 2
	goto f
bc:
	bb = aG + 3
	goto f
k:
	cD = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[162])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[163])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bJ, hZ)
	a = m.M
	if aT == 0 {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cE {
		e = aT
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cE + 1
	e = aT
T:
	h3 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[164])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if cI == 0 {
		goto be
	}
	h5 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	aj = h5
bf:
	bK = 0
	if aj != 0 {
		goto bg
	}
	gZ = 1503
bh:
	r = 0
	s = r
	t = r
	u = r
	v = bK
	w = r
	x = r
	y = r
	K = e
	z = gZ
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	I = r
b:
	g0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g0 {
		goto U
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g1
	if g1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if aj == 0 {
		goto o
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g2 {
		goto o
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g3
	if g3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g4 {
		goto p
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g5
	if g5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g6 {
		goto q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g7
	if g7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto r
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto s
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hb
	if hb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hi {
		goto w
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hj
	if hj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hk {
		goto x
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hl
	if hl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hm {
		goto y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hn
	if hn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ho {
		goto z
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hp
	if hp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if E == 0 {
		goto A
	}
	hq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hq {
		goto A
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hr
	if hr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hs {
		goto B
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ht
	if ht != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	hu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hu {
		goto C
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hv
	if hv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	hw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hw {
		goto D
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hx
	if hx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if s == 0 {
		aF = z
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hy {
		aF = z
		goto d
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hz
	if hz != 0 {
		aF = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aF = z
d:
	hA = m.G1
	Fn6255(m, hA+68882, aF, hA+2714)
	a = m.M
	ba = 0
bi:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv == 0 {
		goto E
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hB {
		goto E
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hC
	if hC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bw == 0 {
		bc = ba
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hD {
		bc = ba
		goto j
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hE
	if hE != 0 {
		bc = ba
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bc = ba
	goto j
V:
	cy = (2 - l2) & 3
	if cy == 0 {
		bI = l2
		goto bj
	}
	bG = l2
	bH = b + 72 + l2<<2
	cz = cy
bk:
	hT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hT == 0 {
		bb = bG
		goto f
	}
	cA = bG + 1
	cB = cz + -1
	if cB != 0 {
		bG = cA
		bH = bH + 4
		cz = cB
		goto bk
	}
	bI = cA
bj:
	if uint32(l2+1) < 3 {
		goto k
	}
	aG = bI
	aH = b + 72 + bI<<2
bl:
	hU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if hU == 0 {
		bb = aG
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if hV != 0 {
		goto bm
	}
	bb = aG + 1
	goto f
a8:
	bF = 0
	hR = m.G1
	hS = Fn6687(m, l3, ct, b+80, bF, b+72, l2, bd, hR+68920, bF)
	a = m.M
	if hS < bF {
		goto h
	}
	goto V
R:
	if l2 != 2 {
		goto ba
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	goto k
S:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cv + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = 0
	hM = m.G1
	hN = Fn6687(m, l3, ct, b+80, bC, b+72, l2, bd, hM+68920, bC)
	a = m.M
	if hN < bC {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto V
a9:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cu + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	goto S
bm:
	hW = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if hW == 0 {
		goto bb
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if hX == 0 {
		goto bc
	}
	cC = aG + 4
	if cC != 2 {
		aG = cC
		aH = aH + 16
		goto bl
	}
	goto k
bd:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto W
	}
	h0 = m.G20
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, cF, h1)
	a = m.M
	if h2 != 0 {
		goto br
	}
	aF = 1502
	goto d
W:
	cG = Fn6258(m, bJ)
	a = m.M
	if cG != 0 {
		e = cG
		goto T
	}
	aF = 1502
	goto d
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	h6 = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	aj = h6
	goto bf
bg:
	h7 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[165])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if cK == 0 {
		goto bs
	}
	h9 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	i = h9
bt:
	if i != 0 {
		goto bu
	}
	gZ = 1505
	goto bh
bs:
	ia = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	i = ia
	goto bt
bu:
	ib = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[166])))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if cM == 0 {
		goto bv
	}
	id = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, d, cL)
	a = m.M
	ap = id
bw:
	bL = 1506
	if ap != 0 {
		goto bx
	}
	W = 0
	cW = W
	cX = W
	cY = bK
	cZ = W
	c0 = W
	c1 = bL
	c2 = W
	c3 = W
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
by:
	da = 0
	s = cW
	t = cX
	u = da
	v = cY
	w = cZ
	x = da
	y = c0
	K = e
	z = c1
	A = i
	B = c2
	C = c3
	D = c4
	E = c5
	F = c6
	G = c7
	H = c8
	I = c9
	goto b
bv:
	ie = m.Env.PyObject_GetAttr(m, d, cL)
	a = m.M
	ap = ie
	goto bw
bz:
	io = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ip = m.G11
	if io != ip {
		goto X
	}
	iq = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, N)
	a = m.M
	if iq == 0 {
		goto X
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if db <= 1073741823 {
		goto bA
	}
	n = N
F:
	is = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[167])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dg == 0 {
		goto bB
	}
	iu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	au = iu
bC:
	if au == 0 {
		dm = bM
		dn = bf
		goto bD
	}
	dh = 0
	iw = m.Env.PyList_Extend(m, n, au)
	a = m.M
	if iw < dh {
		ck = au
		cl = dh
		cm = bf
		goto G
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	ix = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[168])))
	iy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dl == 0 {
		goto bE
	}
	iz = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, d, dk)
	a = m.M
	O = iz
bF:
	bh = 1508
	bO = 0
	if O != 0 {
		goto bG
	}
	dm = bO
	dn = bh
bD:
	Z = 0
	s = Z
	t = Z
	u = Z
	v = dm
	w = Z
	x = n
	y = Z
	K = e
	z = dn
	A = i
	B = Z
	C = Z
	D = Z
	E = Z
	F = Z
	G = Z
	H = Z
	I = J
	goto b
bx:
	ig = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[166])))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if cO == 0 {
		goto bH
	}
	ii = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	at = ii
bI:
	if at != 0 {
		goto bJ
	}
	L = 0
	s = L
	t = L
	u = ap
	v = bK
	w = L
	x = L
	y = L
	K = e
	z = bL
	A = i
	B = L
	C = L
	D = L
	E = L
	F = L
	G = L
	H = L
	I = L
	goto b
bH:
	ij = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	at = ij
	goto bI
bJ:
	cP = 0
	J = Fn6818(m, ap, at, cP)
	a = m.M
	if J == 0 {
		X = 0
		s = X
		t = X
		u = ap
		v = cP
		w = X
		x = at
		y = X
		K = e
		z = bL
		A = i
		B = X
		C = X
		D = X
		E = X
		F = X
		G = X
		H = X
		I = X
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	ik = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[167])))
	il = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if cV == 0 {
		goto bK
	}
	im = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, d, cU)
	a = m.M
	N = im
bL:
	bf = 1507
	bM = 0
	if N != 0 {
		goto bz
	}
	ab = 0
	cW = ab
	cX = ab
	cY = bM
	cZ = ab
	c0 = ab
	c1 = bf
	c2 = ab
	c3 = ab
	c4 = ab
	c5 = ab
	c6 = ab
	c7 = ab
	c8 = ab
	c9 = J
	goto by
bK:
	in = m.Env.PyObject_GetAttr(m, d, cU)
	a = m.M
	N = in
	goto bL
ab:
	if 1073741823 < bN {
		n = bg
		goto F
	}
	de = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = de
	if de != 0 {
		n = bg
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = bg
	goto F
X:
	dd = m.Env.PySequence_List(m, N)
	a = m.M
	if dd != 0 {
		goto bM
	}
	Y = 0
	s = Y
	t = Y
	u = N
	v = bM
	w = Y
	x = Y
	y = Y
	K = e
	z = bf
	A = i
	B = Y
	C = Y
	D = Y
	E = Y
	F = Y
	G = Y
	H = Y
	I = J
	goto b
bA:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	bN = dc
	bg = N
	goto ab
bM:
	ir = *(*int32)(unsafe.Add(a, uint32(N)))
	bN = ir
	bg = dd
	goto ab
bB:
	iv = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	au = iv
	goto bC
ac:
	as = 0
	s = as
	t = as
	u = gT
	v = gU
	w = as
	x = n
	y = gV
	K = e
	z = gW
	A = i
	B = gX
	C = gY
	D = as
	E = as
	F = as
	G = as
	H = as
	I = J
	goto b
H:
	gT = cn
	gU = co
	gV = cp
	gW = cq
	gX = cr
	gY = 0
	goto ac
G:
	gS = 0
	cn = ck
	co = cl
	cp = gS
	cq = cm
	cr = gS
	goto H
bG:
	iB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iC = m.G11
	if iB != iC {
		goto ad
	}
	iD = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, O)
	a = m.M
	if iD == 0 {
		goto ad
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	if do <= 1073741823 {
		goto bN
	}
	j = O
I:
	iF = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[168])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if dt == 0 {
		goto bO
	}
	iH = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	av = iH
bP:
	if av == 0 {
		ck = j
		cl = bO
		cm = bh
		goto G
	}
	du = 0
	iJ = m.Env.PyList_Extend(m, j, av)
	a = m.M
	if du <= iJ {
		goto bQ
	}
	bQ = 0
	Q = av
	R = du
	S = bQ
	T = bh
	U = bQ
	V = bQ
a:
	gL = Q
	gM = R
	gN = S
	gO = T
	gP = U
	gQ = V
	gR = 0
bR:
	aS = 0
	s = aS
	t = gL
	u = j
	v = gM
	w = aS
	x = n
	y = gN
	K = e
	z = gO
	A = i
	B = gP
	C = gQ
	D = gR
	E = aS
	F = aS
	G = aS
	H = aS
	I = J
	goto b
bE:
	iA = m.Env.PyObject_GetAttr(m, d, dk)
	a = m.M
	O = iA
	goto bF
ae:
	if 1073741823 < bP {
		j = bi
		goto I
	}
	dr = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dr
	if dr != 0 {
		j = bi
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = bi
	goto I
ad:
	dq = m.Env.PySequence_List(m, O)
	a = m.M
	if dq != 0 {
		goto bS
	}
	ac = 0
	s = ac
	t = O
	u = ac
	v = bO
	w = ac
	x = n
	y = ac
	K = e
	z = bh
	A = i
	B = ac
	C = ac
	D = ac
	E = ac
	F = ac
	G = ac
	H = ac
	I = J
	goto b
bN:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	bi = O
	bP = dp
	goto ae
bS:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	bi = dq
	bP = iE
	goto ae
bO:
	iI = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	av = iI
	goto bP
af:
	ck = j
	cl = 0
	cm = 1509
	goto G
bQ:
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	dx = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[162])))
	bR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[169])))
	iL = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bR, iL)
	a = m.M
	if aU == 0 {
		goto bT
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dy {
		ad = aU
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dy + 1
	ad = aU
ah:
	iP = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[170])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dC == 0 {
		goto bU
	}
	iR = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	aw = iR
bV:
	dD = 1510
	dE = 0
	if aw != 0 {
		goto bW
	}
	cn = j
	co = ad
	cp = 0
	cq = dD
	cr = dE
	goto H
bT:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bX
	}
	iM = m.G20
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, dz, iN)
	a = m.M
	if iO == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dA = Fn6258(m, bR)
	a = m.M
	if dA == 0 {
		goto af
	}
	ad = dA
	goto ah
bU:
	iS = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	aw = iS
	goto bV
bW:
	iT = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[170])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dG == 0 {
		goto bY
	}
	iV = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	aI = iV
bZ:
	if aI == 0 {
		cn = j
		co = ad
		cp = aw
		cq = dD
		cr = dE
		goto H
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iY = m.G32
	if iX == iY {
		goto b0
	}
	dL = b + 84
	aV = ad
	dM = -2147483646
	aJ = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	dN = 0
	g = Fn6235(m, aV, dL, dM, dN)
	a = m.M
	if aJ == dN {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	dU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dU {
		goto ak
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dV
	if dV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ak:
	ak = 0
	if g != 0 {
		goto b2
	}
	bU = 0
	gT = j
	gU = bU
	gV = bU
	gW = 1509
	gX = bU
	gY = ak
	goto ac
bY:
	iW = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	aI = iW
	goto bZ
b0:
	bS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dH {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
b3:
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dI {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dI + 1
b4:
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		goto al
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dL = b + 80
	aV = bS
	dM = 3
	aJ = bT
	goto b1
b2:
	iZ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[171])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if dX == 0 {
		goto b5
	}
	i1 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	o = i1
b6:
	aq = 1512
	if o != 0 {
		goto b7
	}
	bV = 0
	Q = g
	R = bV
	S = bV
	T = aq
	U = bV
	V = ak
	goto a
b5:
	i2 = m.Env.PyObject_GetAttr(m, d, dW)
	a = m.M
	o = i2
	goto b6
b7:
	i3 = m.G5
	if o == i3 {
		i4 = m.G1
		i5 = m.G16
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
		m.Env.PyErr_SetString(m, i6, i4+67586)
		a = m.M
		i7 = m.G5
		dY = 0
		Q = g
		R = dY
		S = dY
		T = aq
		U = i7
		V = ak
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i9 = m.G9
	if i8 != i9 {
		goto b8
	}
	ja = *(*int32)(unsafe.Add(a, uint32(o)))
	if ja != 1 {
		goto b9
	}
	f = o
g:
	jc = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[171])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if d7 == 0 {
		goto ca
	}
	je = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	al = je
cb:
	if al == 0 {
		gJ = aq
		goto am
	}
	jg = m.G5
	if al != jg {
		goto cc
	}
	jh = m.G1
	ji = m.G16
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.Env.PyErr_SetString(m, jj, jh+67586)
	a = m.M
	jk = m.G5
	Q = g
	R = f
	S = 0
	T = aq
	U = jk
	V = ak
	goto a
an:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d5
	goto g
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	jb = m.G9
	bk = Fn6235(m, jb, b+84, -2147483647, bW)
	a = m.M
	if bk != 0 {
		goto cd
	}
	d2 = 0
	Q = g
	R = d2
	S = bW
	T = aq
	U = o
	V = d2
	goto a
b9:
	bj = m.Env.PyDict_Copy(m, o)
	a = m.M
	if bj == 0 {
		dZ = 0
		Q = g
		R = dZ
		S = dZ
		T = aq
		U = o
		V = ak
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d0 {
		f = bj
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d1
	if d1 == 0 {
		d5 = bj
		goto an
	}
	f = bj
	goto g
cd:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		f = bk
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		f = bk
		goto g
	}
	d5 = bk
	goto an
ca:
	jf = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	al = jf
	goto cb
am:
	gK = 0
	Q = g
	R = f
	S = gK
	T = gJ
	U = gK
	V = ak
	goto a
cc:
	jl = m.Env.PyDict_Update(m, f, al)
	a = m.M
	if -1 < jl {
		goto ce
	}
	jm = m.G4
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_ExceptionMatches(m, jn)
	a = m.M
	if jo == 0 {
		bs = aq
		bt = al
		bu = ak
		goto l
	}
	jp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jq
	jr = m.G1
	js = m.G16
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, jr+59182, b)
	a = m.M
	Q = g
	R = f
	S = 0
	T = aq
	U = al
	V = ak
	goto a
l:
	Q = g
	R = f
	S = 0
	T = bs
	U = bt
	V = bu
	goto a
ce:
	d8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	jv = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[172])))
	jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if eb == 0 {
		goto cf
	}
	jx = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, d, ea)
	a = m.M
	P = jx
cg:
	bl = 1513
	if P == 0 {
		gJ = bl
		goto am
	}
	jz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jA = m.G11
	if jz != jA {
		goto ap
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, P)
	a = m.M
	if jB == 0 {
		goto ap
	}
	ec = *(*int32)(unsafe.Add(a, uint32(P)))
	if ec <= 1073741823 {
		goto ch
	}
	h = P
K:
	jD = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[172])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eh == 0 {
		goto ci
	}
	jF = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	ax = jF
cj:
	if ax == 0 {
		bs = bl
		bt = h
		bu = ak
		goto l
	}
	ei = 0
	jH = m.Env.PyList_Extend(m, h, ax)
	a = m.M
	if jH < ei {
		Q = g
		R = f
		S = ax
		T = bl
		U = h
		V = ei
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ej {
		goto aq
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek
	if ek != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aq:
	jI = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[173])))
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if em == 0 {
		goto ck
	}
	jK = m.T0[em].(func(*base.Module, int32, int32) int32)(m, d, el)
	a = m.M
	k = jK
cl:
	bY = 1514
	ar = 0
	if k == ar {
		bs = bY
		bt = h
		bu = ar
		goto l
	}
	jM = m.G26
	if k == jM {
		goto ar
	}
	jN = m.G14
	if k == jN {
		goto ar
	}
	jO = m.G5
	if k != jO {
		goto cm
	}
ar:
	jP = m.G26
	ep = base.B2i32(k == jP)
cn:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if ep != 0 {
		goto co
	}
	if 1073741823 < az {
		goto as
	}
	eq = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	jQ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[173])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if es == 0 {
		goto cp
	}
	jS = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	an = jS
cq:
	if an == 0 {
		bs = bY
		bt = h
		bu = ar
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		p = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
	if aW == 1073741823 {
		p = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW
	if aW == 0 {
		bZ = an
		goto at
	}
	p = an
e:
	jU = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[174])))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if eu == 0 {
		goto cr
	}
	jW = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, d, et)
	a = m.M
	l = jW
cs:
	ev = 1515
	if l != 0 {
		goto ct
	}
	Q = g
	R = f
	S = p
	T = ev
	U = h
	V = ar
	goto a
cf:
	jy = m.Env.PyObject_GetAttr(m, d, ea)
	a = m.M
	P = jy
	goto cg
au:
	if 1073741823 < bX {
		h = bm
		goto K
	}
	ef = bX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		h = bm
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = bm
	goto K
ap:
	ee = m.Env.PySequence_List(m, P)
	a = m.M
	if ee != 0 {
		goto cu
	}
	Q = g
	R = f
	S = P
	T = bl
	U = 0
	V = ak
	goto a
ch:
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = ed
	bm = P
	bX = ed
	goto au
cu:
	jC = *(*int32)(unsafe.Add(a, uint32(P)))
	bm = ee
	bX = jC
	goto au
ci:
	jG = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	ax = jG
	goto cj
ck:
	jL = m.Env.PyObject_GetAttr(m, d, el)
	a = m.M
	k = jL
	goto cl
cm:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if en <= eo {
		ep = eo
		goto cn
	}
	ay = 0
	s = ay
	t = g
	u = j
	v = f
	w = ay
	x = n
	y = en
	K = e
	z = bY
	A = i
	B = h
	C = ay
	D = ay
	E = ay
	F = ay
	G = ay
	H = k
	I = J
	goto b
at:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	p = bZ
	goto e
co:
	if 1073741823 < az {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
	if az == 1073741823 {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		p = k
		goto e
	}
	bZ = k
	goto at
cp:
	jT = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	an = jT
	goto cq
cr:
	jX = m.Env.PyObject_GetAttr(m, d, et)
	a = m.M
	l = jX
	goto cs
ct:
	jY = m.G26
	if l == jY {
		goto av
	}
	jZ = m.G14
	if l == jZ {
		goto av
	}
	j0 = m.G5
	if l != j0 {
		goto cv
	}
av:
	j1 = m.G26
	ey = base.B2i32(l == j1)
cw:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if ey == 0 {
		goto cx
	}
	if 1073741823 < aA {
		goto aw
	}
	ez = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	j2 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[174])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if eB == 0 {
		goto cy
	}
	j4 = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, eA)
	a = m.M
	ao = j4
cz:
	if ao != 0 {
		goto cA
	}
	Q = g
	R = f
	S = p
	T = 1516
	U = h
	V = ar
	goto a
cv:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ew <= ex {
		ey = ex
		goto cw
	}
	gL = g
	gM = f
	gN = p
	gO = ev
	gP = h
	gQ = l
	gR = ew
	goto bR
c:
	eC = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[162])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[169])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, j6, b1, j7)
	a = m.M
	if aY == 0 {
		goto cB
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eD {
		ae = aY
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eD + 1
	ae = aY
ax:
	kb = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[175])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if eH == 0 {
		goto cC
	}
	kd = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	aB = kd
cD:
	if aB != 0 {
		goto cE
	}
	gB = 1518
	gC = ar
	gD = ae
cF:
	gE = gB
	gF = gC
	gG = gD
cG:
	bo = gE
	bp = gF
	bq = 0
	br = gG
L:
	a5 = bo
	a6 = bp
	a7 = bq
	a8 = br
	a9 = 0
m:
	gI = 0
	cc = gI
	cd = e
	ce = a5
	cf = a6
	cg = a7
	ch = a8
	ci = a9
	cj = gI
ay:
	s = 0
	t = g
	u = j
	v = f
	w = cc
	x = n
	y = p
	K = cd
	z = ce
	A = i
	B = h
	C = cf
	D = cg
	E = ch
	F = ci
	G = cj
	H = aa
	I = J
	goto b
az:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aa = b0
	goto c
cA:
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		aa = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
	if aX == 1073741823 {
		aa = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX
	if aX != 0 {
		aa = ao
		goto c
	}
	b0 = ao
	goto az
cx:
	if 1073741823 < aA {
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
	if aA == 1073741823 {
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA == 0 {
		b0 = l
		goto az
	}
	aa = l
	goto c
cy:
	j5 = m.Env.PyObject_GetAttr(m, c, eA)
	a = m.M
	ao = j5
	goto cz
aA:
	gH = 0
	bo = 1517
	bp = ar
	bq = gH
	br = gH
	goto L
cB:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto cH
	}
	j8 = m.G20
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, eE, j9)
	a = m.M
	if ka == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	eF = Fn6258(m, b1)
	a = m.M
	if eF == 0 {
		goto aA
	}
	ae = eF
	goto ax
cC:
	ke = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	aB = ke
	goto cD
cE:
	kf = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[175])))
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if eJ == 0 {
		goto cI
	}
	kh = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, d, eI)
	a = m.M
	aK = kh
cJ:
	if aK != 0 {
		goto cK
	}
	e6 = 1519
	e7 = ar
	e8 = ae
	e9 = aB
cL:
	a5 = e6
	a6 = e7
	a7 = 0
	a8 = e8
	a9 = e9
	goto m
cI:
	ki = m.Env.PyObject_GetAttr(m, d, eI)
	a = m.M
	aK = ki
	goto cJ
aB:
	gB = 1521
	gC = q
	gD = bn
	goto cF
cM:
	ku = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[176])))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if fb == 0 {
		goto cN
	}
	kw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	aM = kw
cO:
	if aM != 0 {
		goto cP
	}
	a5 = e5
	a6 = q
	a7 = aC
	a8 = bn
	a9 = af
	goto m
cK:
	kj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kk = m.G32
	if kj == kk {
		goto cQ
	}
	aL = 0
	eO = b + 84
	eP = -2147483646
	aZ = ae
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	eQ = 0
	q = Fn6235(m, aZ, eO, eP, eQ)
	a = m.M
	if aL == eQ {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto aC
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aD:
	eX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eX {
		goto aE
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eY
	if eY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aE:
	bn = 0
	if q != 0 {
		goto cS
	}
	gE = 1517
	gF = 0
	gG = bn
	goto cG
cQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eK + 1
cT:
	eL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eL + 1
cU:
	eM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	aL = b3
	eO = b + 80
	eP = 3
	aZ = b2
	goto cR
cS:
	eZ = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[162])))
	b4 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[169])))
	km = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kl, b4, km)
	a = m.M
	if a0 == 0 {
		goto cV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		af = a0
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e0 + 1
	af = a0
aG:
	kq = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[176])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if e4 == 0 {
		goto cW
	}
	ks = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	aC = ks
cX:
	e5 = 1522
	if aC != 0 {
		goto cM
	}
	e6 = e5
	e7 = q
	e8 = bn
	e9 = af
	goto cL
cV:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto cY
	}
	kn = m.G20
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, e1, ko)
	a = m.M
	if kp == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	e2 = Fn6258(m, b4)
	a = m.M
	if e2 == 0 {
		goto aB
	}
	af = e2
	goto aG
cW:
	kt = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	aC = kt
	goto cX
cN:
	kx = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	aM = kx
	goto cO
cP:
	ky = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kz = m.G32
	if ky == kz {
		goto cZ
	}
	aN = 0
	fg = b + 84
	a1 = af
	fh = -2147483646
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	fi = 0
	ag = Fn6235(m, a1, fg, fh, fi)
	a = m.M
	if aN == fi {
		goto N
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fj {
		goto N
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fk
	if fk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	fl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	fp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	a2 = 0
	if ag != 0 {
		goto c1
	}
	bo = 1521
	bp = q
	bq = a2
	br = 0
	goto L
cZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fc {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fc + 1
c2:
	fd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fd {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fd + 1
c3:
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	aN = b6
	fg = b + 80
	a1 = b5
	fh = 3
	goto c0
c1:
	kA = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[177])))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if fs == 0 {
		goto c4
	}
	kC = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, d, fr)
	a = m.M
	ah = kC
c5:
	if ah != 0 {
		goto c6
	}
	bo = 1524
	bp = q
	bq = a2
	br = ag
	goto L
c4:
	kD = m.Env.PyObject_GetAttr(m, d, fr)
	a = m.M
	ah = kD
	goto c5
c6:
	ft = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[162])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[178])))
	kF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kE, b7, kF)
	a = m.M
	if a3 == 0 {
		goto c7
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		ai = a3
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fu + 1
	ai = a3
aL:
	kJ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[179])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fy == 0 {
		goto c8
	}
	kL = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	aD = kL
c9:
	fz = 1526
	if aD != 0 {
		goto da
	}
	cc = 0
	cd = e
	ce = fz
	cf = q
	cg = a2
	ch = ag
	ci = ah
	cj = ai
	goto ay
aM:
	a5 = 1525
	a6 = q
	a7 = a2
	a8 = ag
	a9 = ah
	goto m
c7:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto db
	}
	kG = m.G20
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, fv, kH)
	a = m.M
	if kI == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	fw = Fn6258(m, b7)
	a = m.M
	if fw == 0 {
		goto aM
	}
	ai = fw
	goto aL
c8:
	kM = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	aD = kM
	goto c9
da:
	kN = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[179])))
	kO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if fB == 0 {
		goto dc
	}
	kP = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, d, fA)
	a = m.M
	aO = kP
dd:
	if aO != 0 {
		goto de
	}
	s = aD
	t = g
	u = j
	v = f
	w = 0
	x = n
	y = p
	K = e
	z = fz
	A = i
	B = h
	C = q
	D = a2
	E = ag
	F = ah
	G = ai
	H = aa
	I = J
	goto b
dc:
	kQ = m.Env.PyObject_GetAttr(m, d, fA)
	a = m.M
	aO = kQ
	goto dd
de:
	kR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kS = m.G32
	if kR == kS {
		goto df
	}
	fG = b + 84
	aP = 0
	fH = -2147483646
	a4 = ai
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	fI = 0
	aQ = Fn6235(m, a4, fG, fH, fI)
	a = m.M
	if aP == fI {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fJ {
		goto O
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK
	if fK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	fL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fL {
		goto aN
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fM
	if fM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	fN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fN {
		goto aO
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fO
	if fO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aO:
	fP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aP:
	if aQ != 0 {
		goto dh
	}
	a5 = 1525
	a6 = q
	a7 = 0
	a8 = ag
	a9 = ah
	goto m
df:
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fC {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + 1
di:
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fD + 1
dj:
	fE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fE {
		goto aQ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fF
	if fF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	fG = b + 80
	aP = b9
	fH = 3
	a4 = b8
	goto dg
dh:
	kT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kU = m.G32
	if kT == kU {
		goto dk
	}
	fV = b + 80 | 4
	aR = e
	fW = -2147483648
	am = 0
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	kV = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[180])))
	if aE == 0 {
		goto dm
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX + 1
dn:
	fY = m.Env.PyObject_Vectorcall(m, aR, fV, fW, aE)
	a = m.M
	if am == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto aR
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aR:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f3 {
		goto aS
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f4
	if f4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto aT
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aU:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f9 {
		goto aV
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ga
	if ga != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aX
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gf {
		goto aY
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gg
	if gg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gh {
		goto aZ
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gi
	if gi != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gj {
		goto a0
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gk
	if gk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	gn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gn {
		goto a2
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gq {
		goto a3
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gr
	if gr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gs {
		goto a4
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gt
	if gt != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a4:
	gu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gu {
		goto a5
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gv
	if gv != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gw {
		goto a6
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gx
	if gx != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a6:
	if fY != 0 {
		ba = fY
		goto bi
	}
	aF = 1502
	goto d
dk:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fR {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fR + 1
do:
	fS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fS {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fS + 1
dp:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	fV = b + 80
	aR = ca
	fW = 1
	am = cb
	goto dl
dm:
	gy = 0
	if am == gy {
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gz {
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gA
	if gA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	cc = aQ
	cd = aR
	ce = 1502
	cf = q
	cg = gy
	ch = ag
	ci = ah
	cj = 0
	goto ay
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ku, b, eS, cy, eT, kv, eU, eV, bA, kw, dC, kx, eW, eX, eY, eZ int32
	var e0, c, dD, e1, e2, e3, aq, e4, ky, kz, e5, kA, kB, kC, Q, e6 int32
	var e7, e8, kD, kE, kF, kG, e9, fa, dE, fb, fc, fd, bB, kH, bC, kI int32
	var kJ, kK, kL, fe, ff, fg, kM, Z, kN, fh, dF, cz, kO, kP, kQ, fi int32
	var aa, fj, kR, kS, kT, fk, bD, ar, fl, fm, fn, kU, kV, bE, fo, fp int32
	var cA, aT, fq, fr, fs, kW, kX, kY, kZ, ft, k0, k1, fu, k2, cB, g int32
	var fv, fw, k3, cC, k4, cD, k5, fx, dG, k6, k7, k8, k9, fy, ab, fz int32
	var la, lb, fA, lc, fB, bF, fC, fD, fE, ld, le, bG, fF, fG, cE, lf int32
	var aU, fH, lg, fI, lh, fJ, fK, li, f, lj, fL, lk, fM, ll, fN, lm int32
	var ln, aV, lo, lp, d, aW, bH, fO, fP, fQ, lq, ac, fR, lr, fS, fT int32
	var ls, e, cF, bI, h, dH, bJ, fU, fV, fW, lt, fX, lu, fY, lv, lw int32
	var T, fZ, cG, lx, ly, cH, bK, f0, f1, f2, f3, lz, f4, dI, lA, f5 int32
	var as, bL, f6, f7, bM, f8, ad, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, dJ, lB, lC, aX, gj, gk, aY, gl, gm, v, gn, gp, gq, gr, gs int32
	var gt, gu, dK, gv, gw, gx, lD, lE, gy, gz, cI, gA, lF, gB, dL, gC int32
	var gD, bN, lG, lH, lI, lJ, dM, gE, gF, gG, lK, lL, lM, cJ, gH, dN int32
	var gI, gJ, dO, gK, bO, bP, gL, gM, D, gN, gO, lN, dP, ae, bQ, gP int32
	var lO, lP, gQ, gR, gS, gT, gU, bR, i, dQ, gV, gW, at, gX, lQ, lR int32
	var gY, lS, lT, lU, R, gZ, g0, lV, lW, lX, lY, g1, g2, dR, g3, g4 int32
	var g5, af, g6, dS, g7, lZ, l3, aZ, g8, g9, ha, hb, hc, l4, hd, dT int32
	var cK, l5, l6, l7, he, U, l8, dU, l9, cL, ma, mb, mc, hf, ag, dV int32
	var md, me, mf, hg, mg, mh, hh, hi, hj, hk, hl, bS, hm, hn, ho, hp int32
	var hq, mi, mj, bT, hr, hs, cM, a0, ht, hu, au, hv, hw, hx, hy, mk int32
	var ah, hz, hA, dW, ml, mm, hB, V, mn, dX, mo, cN, mp, mq, mr, hC int32
	var ai, dY, ms, mt, mu, hD, mv, mw, hE, hF, hG, hH, hI, bU, hJ, hK int32
	var hL, hM, hN, mx, my, bV, hO, hP, cO, a1, hQ, hR, hS, dZ, mz, mA int32
	var hT, S, mB, hU, hV, mC, cP, mD, mE, mF, hW, aj, d0, mG, mH, mI int32
	var hX, mJ, mK, hY, hZ, h0, h1, h2, bW, h3, h4, h5, h6, h7, h8, mL int32
	var mM, bX, h9, ia, cQ, a2, ib, ic, u, w, x, y, z, A, ak, id int32
	var ie, mN, d1, mO, bY, ig, ih, mP, mQ, mR, ii, av, ij, ik, il, im int32
	var in, mS, io, d2, mT, ip, mU, mV, C, iq, mW, mX, ir, is, it, iu int32
	var iv, cR, iw, ix, iy, iz, iA, iB, iC, iD, iE, mY, iF, iG, iH, iI int32
	var iJ, mZ, cS, d3, cT, cU, iK, B, cV, bZ, W, aw, m0, m1, iL, m2 int32
	var d4, iM, d5, iN, d6, iO, d7, iP, iQ, m3, m4, m5, iR, iS, b0, iT int32
	var iU, iV, m6, d8, iW, m7, m8, m9, na, nb, nc, nd, iX, ne, nf, d9 int32
	var iY, ng, nh, ni, nj, nk, nl, nm, ea, nn, no, E, np, iZ, i0, nq int32
	var nr, ns, nt, ax, i1, nu, nv, i2, i3, i4, i5, nw, eb, nx, b1, i6 int32
	var i7, ny, nz, nA, i8, X, nB, nC, ec, ed, i9, ja, jb, jc, b2, jd int32
	var a3, je, jf, jg, jh, ji, jj, jk, jl, cW, jm, jn, nD, ay, jo, nE int32
	var nF, nG, jp, jq, nH, nI, cX, jr, js, jt, ju, jv, ee, ef, eg, eh int32
	var ei, ej, ek, el, jw, jx, jy, jz, jA, nJ, jB, jC, nK, nL, nM, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, jD, jE, b3, b4, b5, b6, b7, b8, b9, ca, cb, c6, aJ, aK, Y int32
	var aL, aM, aN, aO, aP, aQ, aR, jF, jG, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, jH, F, G, H, I, J, K, L, N int32
	var O, P, jI, jJ, jK, a4, cc, cd, jL, jM, jN, jO, jP, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, jQ, jR, jS, dh, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, eK, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, j4, j5, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aS, j6, j7, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, j8 int32
	var j9, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bq, br, bs, al, am int32
	var an, ao, ap, ka, eL, eM, eN, eO, eP, eQ, eR, kb, j, k, l, n int32
	var o, p, q, r, s, t, kc, bt, ds, dt, du, dv, bu, bv, bw, bx int32
	var by, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, dw, dx, dy int32
	var dz, kp, kq, dA, dB, bz, kr, ks int32
	var kt, nN int64
	_, _, _, _, _, _, _, _, _, _ = kw, kC, lJ, lM, lU, m9, ni, ns, nG, nM
	ku = m.G0
	b = ku - 176
	m.G0 = b
	eS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[181])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[182])))
	if eT < 1 {
		goto L
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if kv != 16 {
		goto L
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[182]))) = eV
	bA = *(*int32)(unsafe.Add(a, uint32(eU+985956+eV<<2)+2940))
	kt = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = kt
	*(*int64)(unsafe.Add(a, uint32(bA))) = kt
	kw = m.Env.PyObject_Init(m, bA, cy)
	a = m.M
	m.Env.PyObject_GC_Track(m, bA)
	a = m.M
	c = bA
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dD
	e1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e1 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e2 + 1
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e3 + 1
a6:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4 + 1
a7:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	if kz != 0 {
		goto a8
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5 + 67231
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, e5+67870, b)
	a = m.M
a9:
	e6 = 0
	jL = aq
	jM = l2
	jN = 950
	jO = e6
	jP = e6
ba:
	c7 = 0
	c8 = jL
	c9 = jM
	da = jN
	db = jO
	dc = jP
	dd = c7
	de = c7
	df = c7
	dg = c7
bb:
	jQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if jQ <= 1073741823 {
		goto bc
	}
	jR = 0
	a5 = jR
	a6 = c9
	a7 = da
	a8 = db
	a9 = dc
	ba = dd
	bb = de
	bc = jR
	bd = df
	be = dg
i:
	eK = 0
	if bd == eK {
		ce = a5
		cf = a6
		cg = a7
		ch = eK
		ci = a8
		cj = a9
		ck = ba
		cl = bb
		cm = bc
		aS = be
		goto o
	}
	bf = a5
	bg = a6
	bh = a7
	bi = eK
	bj = a8
	bk = a9
	bl = ba
	bm = bb
	bn = bc
	bo = bd
	bp = be
p:
	j4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j4 {
		ce = bf
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		ck = bl
		cl = bm
		cm = bn
		aS = bp
		goto o
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = j5
	if j5 != 0 {
		ce = bf
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		ck = bl
		cl = bm
		cm = bn
		aS = bp
		goto o
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ce = bf
	cf = bg
	cg = bh
	ch = bi
	ci = bj
	cj = bk
	ck = bl
	cl = bm
	cm = bn
	aS = bp
o:
	if aS == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if ch == 0 {
		di = ce
		dj = cf
		dk = b
		dl = cg
		dm = c
		dn = ci
		do = cj
		dp = ck
		dq = cl
		dr = cm
		goto r
	}
	cn = ce
	co = cf
	cp = b
	cq = cg
	cr = ch
	cs = c
	ct = ci
	cu = cj
	cv = ck
	cw = cl
	cx = cm
M:
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		di = cn
		dj = co
		dk = cp
		dl = cq
		dm = cs
		dn = ct
		do = cu
		dp = cv
		dq = cw
		dr = cx
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		di = cn
		dj = co
		dk = cp
		dl = cq
		dm = cs
		dn = ct
		do = cu
		dp = cv
		dq = cw
		dr = cx
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	di = cn
	dj = co
	dk = cp
	dl = cq
	dm = cs
	dn = ct
	do = cu
	dp = cv
	dq = cw
	dr = cx
r:
	j = di
	k = dj
	l = dk
	n = dl
	o = dm
	p = dn
	q = do
	r = dr
	s = dp
	t = dq
a:
	kc = m.G1
	Fn8882(m, kc+40717, n, kc+1770)
	a = m.M
	bt = j
	ds = 0
	dt = k
	du = l
	dv = o
	bu = p
	bv = q
	bw = r
	bx = s
	by = t
N:
	if bu == 0 {
		goto s
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kd {
		goto s
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ke
	if ke != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bv == 0 {
		goto t
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kf {
		goto t
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kg
	if kg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
t:
	if by == 0 {
		goto u
	}
	kh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kh {
		goto u
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	if bx == 0 {
		goto v
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kj {
		goto v
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kk
	if kk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	if bw == 0 {
		goto w
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kl {
		goto w
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = km
	if km != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
w:
	if bt == 0 {
		goto x
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kn {
		goto x
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ko
	if ko != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
x:
	if dt == 0 {
		dA = ds
		dB = du
		bz = dv
		goto y
	}
	dw = ds
	dx = dt
	dy = du
	dz = dv
bd:
	kp = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kp {
		dA = dw
		dB = dy
		bz = dz
		goto y
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kq
	if kq != 0 {
		dA = dw
		dB = dy
		bz = dz
		goto y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dw
	dB = dy
	bz = dz
y:
	kr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kr {
		goto O
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ks
	if ks != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
O:
	m.G0 = dB + 176
	return dA
z:
	kb = 0
	j = kb
	k = eL
	l = b
	n = eM
	o = eN
	p = eO
	q = eP
	r = kb
	s = eQ
	t = eR
	goto a
c:
	ka = 0
	eL = al
	eM = am
	eN = an
	eO = ao
	eP = ap
	eQ = ka
	eR = ka
	goto z
e:
	al = l2
	am = bq
	an = br
	ao = bs
	ap = 0
	goto c
L:
	dC = 0
	kx = *(*int32)(unsafe.Add(a, uint32(cy)+152))
	eW = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, cy, dC)
	a = m.M
	if eW != 0 {
		c = eW
		goto a3
	}
	eX = 943
	eY = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < eZ {
		bq = eX
		br = eY
		bs = dC
		goto e
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ + 1
	al = l2
	am = eX
	an = e0
	ao = dC
	ap = 0
	goto c
A:
	a5 = eA
	a6 = eB
	a7 = eC
	a8 = eD
	a9 = eE
	ba = eG
	bb = eH
	bc = eF
	bd = eI
	be = eJ
	goto i
P:
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
	eA = jT
	eB = jV
	eC = jW
	eD = jX
	eE = jY
	eF = jZ
	eG = j0
	eH = j1
	eI = j2
	eJ = j3
	goto A
be:
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	kD = m.G26
	if Q == kD {
		goto R
	}
	kE = m.G14
	if Q == kE {
		goto R
	}
	kF = m.G5
	if Q != kF {
		goto bf
	}
R:
	kG = m.G26
	fb = base.B2i32(Q == kG)
bg:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto S
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if fb == 0 {
		goto bh
	}
	bB = 0
	kH = m.G5
	if l2 != kH {
		u = l2
		w = bB
		x = bB
		y = bB
		z = bB
		A = bB
		goto T
	}
	bC = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[183])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[184])))
	kK = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[185])))
	kL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[186])))
	fe = 0
	ff = m.G5
	fg = Fn8866(m, bC+856236, fe, kL, c, kK, kJ, kI)
	a = m.M
	if fg != 0 {
		dw = fg
		dx = ff
		dy = b
		dz = c
		goto bd
	}
	al = ff
	am = 952
	an = c
	ao = fe
	ap = 0
	goto c
a8:
	Q = Fn9169(m, aq)
	a = m.M
	if Q != 0 {
		goto be
	}
	goto a9
g:
	al = a4
	am = cc
	an = c
	ao = a4
	ap = cd
	goto c
b:
	jI = *(*int32)(unsafe.Add(a, uint32(G)))
	if jI <= 1073741823 {
		goto bi
	}
	eA = F
	eB = H
	eC = I
	eD = J
	eE = K
	eF = L
	eG = N
	eH = O
	eI = P
	eJ = 0
	goto A
B:
	jH = 0
	F = jH
	G = ex
	H = f
	I = ey
	J = g
	K = d
	L = jH
	N = h
	O = e
	P = ez
	goto b
C:
	ex = ew
	ey = 971
	ez = 0
	goto B
U:
	if em == 0 {
		goto bj
	}
	F = eo
	G = em
	H = en
	I = ep
	J = eq
	K = er
	L = es
	N = et
	O = eu
	P = ev
	goto b
d:
	jF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jF {
		goto V
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jG
	if jG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	em = aR
	en = aJ
	eo = 0
	ep = aK
	eq = aL
	er = aM
	es = aP
	et = aN
	eu = aO
	ev = aQ
	goto U
j:
	c6 = 0
	if b5 == c6 {
		a5 = c6
		a6 = b3
		a7 = b4
		a8 = b6
		a9 = b7
		ba = b8
		bb = b9
		bc = ca
		bd = cb
		be = c6
		goto i
	}
	aJ = b3
	aK = b4
	Y = b5
	aL = b6
	aM = b7
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
	aR = c6
	goto d
h:
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		b8 = aF
		b9 = aG
		ca = aH
		cb = aI
		goto j
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		b8 = aF
		b9 = aG
		ca = aH
		cb = aI
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	b3 = az
	b4 = aA
	b5 = aB
	b6 = aC
	b7 = aD
	b8 = aF
	b9 = aG
	ca = aH
	cb = aI
	goto j
D:
	c5 = 0
	if c2 == c5 {
		eL = cY
		eM = cZ
		eN = c
		eO = c0
		eP = c1
		eQ = c3
		eR = c4
		goto z
	}
	az = cY
	aA = cZ
	aB = c5
	aC = c0
	aD = c1
	aE = c2
	aF = c3
	aG = c4
	aH = c5
	aI = c5
	goto h
bf:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto bg
	}
	dE = 0
	cY = l2
	cZ = 950
	c0 = dE
	c1 = dE
	c2 = Q
	c3 = e9
	c4 = dE
	goto D
W:
	jy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jy {
		goto X
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jz
	if jz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	jA = 971
	nJ = Fn9078(m)
	a = m.M
	if nJ != 0 {
		cY = f
		cZ = jA
		c0 = g
		c1 = d
		c2 = ae
		c3 = h
		c4 = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jx
	jB = m.G1
	if ae != 0 {
		goto bk
	}
	jC = 29060
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jB + jC
	nK = m.G34
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, jB+55889, b+128)
	a = m.M
	cY = f
	cZ = jA
	c0 = g
	c1 = d
	c2 = ae
	c3 = h
	c4 = e
	goto D
E:
	jw = 0
	F = jw
	G = ee
	H = ef
	I = eg
	J = eh
	K = ei
	L = ej
	N = ek
	O = el
	P = jw
	goto b
Y:
	az = f
	aA = 976
	aB = dU
	aC = g
	aD = d
	aE = U
	aF = h
	aG = e
	aH = i
	aI = 0
	goto h
Z:
	aJ = f
	aK = 981
	Y = V
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = 0
	aR = dX
	goto d
aa:
	ee = ak
	ef = u
	eg = 989
	eh = w
	ei = x
	ej = y
	ek = z
	el = A
	goto E
k:
	np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(np)+12))
	if iZ != 0 {
		goto bm
	}
	i0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i0 + 50962
	nq = m.G17
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, i0+67870, b+48)
	a = m.M
	j = E
	k = u
	l = b
	n = 994
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
bn:
	nf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(nf)+32))
	if d9 != 0 {
		goto bo
	}
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iY + 293
	ng = m.G17
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, iY+67870, b+32)
	a = m.M
bp:
	j = 0
	k = u
	l = b
	n = 993
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
l:
	W = 0
	aw = cV
bq:
	if bZ != 0 {
		goto br
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m1 = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if m0 != m1 {
		goto bs
	}
	if iL <= aw {
		goto m
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(m2+aw<<2)))
	iM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if iM < 1073741824 {
		d6 = d4
		iO = iM
		goto ab
	}
	d7 = d4
ac:
	b0 = d7
	iT = aw + 1
bt:
	if W == 0 {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iU {
		goto F
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iV
	if iV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(m6)+32))
	if d8 != 0 {
		goto bu
	}
	iW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW + 293
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, iW+67870, b+80)
	a = m.M
bv:
	F = b0
	G = B
	H = u
	I = 991
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
ad:
	if 1073741823 < d3 {
		B = cS
		cV = cT
		bZ = cU
		goto l
	}
	iK = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iK
	if iK != 0 {
		B = cS
		cV = cT
		bZ = cU
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	B = cS
	cV = cT
	bZ = cU
	goto l
bw:
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	cS = cR
	d3 = mZ
	cT = -1
	cU = iF
	goto ad
ae:
	aJ = u
	aK = iH
	Y = iI
	aL = w
	aM = x
	aN = z
	aO = A
	aP = y
	aQ = iJ
	aR = iG
	goto d
bx:
	mY = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(mY)+112))
	if iF != 0 {
		goto bw
	}
	iG = cR
	iH = iv
	iI = C
	iJ = iu
	goto ae
af:
	aJ = iw
	aK = ix
	Y = iy
	aL = iz
	aM = iA
	aN = iC
	aO = iD
	aP = iB
	aQ = iE
	aR = 0
	goto d
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	id = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < id {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = id + 1
by:
	ie = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[184])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[187])))
	mO = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, mN, d1, mO)
	a = m.M
	if bY == 0 {
		goto bz
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ig {
		av = bY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ig + 1
	av = bY
ag:
	ij = m.Env.PyObject_IsInstance(m, ak, av)
	a = m.M
	if ij != -1 {
		goto bA
	}
	iG = ak
	iH = 989
	iI = av
	iJ = 0
	goto ae
bh:
	kM = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 == kM {
		goto bB
	}
	kN = m.G1
	fh = 957
	dF = 0
	cz = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if cz == dF {
		bq = fh
		br = c
		bs = dF
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[188])))
	kP = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	kQ = m.G33
	if kP == kQ {
		aa = cz
		goto bC
	}
	fi = Fn9105(m, cz, kO)
	a = m.M
	if fi == 0 {
		bq = fh
		br = c
		bs = dF
		goto e
	}
	aa = fi
bC:
	fj = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	kT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bD = Fn9097(m, b+144, 3, kT+70, fk<<25>>31+int32(uint32(fk)>>2)&7)
	a = m.M
	if bD != 0 {
		goto bD
	}
	ar = 0
	aJ = l2
	aK = 956
	Y = aa
	aL = ar
	aM = ar
	aN = ar
	aO = ar
	aP = ar
	aQ = ar
	aR = ar
	goto d
bB:
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fs + 1
bE:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[191])))
	kY = m.Env.PyObject_GetOptionalAttr(m, Z, kX, b+144)
	a = m.M
	if kY != 0 {
		goto bF
	}
	kZ = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < ft {
		goto bG
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = ft + 1
bG:
	k1 = m.G5
	g = k1
bH:
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto ah
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	k3 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != k3 {
		goto bI
	}
	k4 = m.G1
	cD = m.Env.PyObject_Repr(m, cC)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[188])))
	fx = 962
	dG = 0
	k6 = m.G5
	if cD == dG {
		a4 = k6
		cc = fx
		cd = dG
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	k8 = m.G33
	if k7 == k8 {
		ab = cD
		goto bJ
	}
	k9 = m.G5
	fy = Fn9105(m, cD, k5)
	a = m.M
	if fy == 0 {
		a4 = k9
		cc = fx
		cd = dG
		goto g
	}
	ab = fy
bJ:
	fz = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fB = m.G5
	bF = Fn9097(m, b+144, 3, lc+123, fA<<25>>31+int32(uint32(fA)>>2)&7)
	a = m.M
	if bF != 0 {
		goto bK
	}
	jL = ab
	jM = fB
	jN = 962
	jO = fB
	jP = 0
	goto ba
bD:
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	kU = m.G16
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	bE = Fn8870(m, kV, b+140, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	cA = 955
	if bE == 0 {
		bq = cA
		br = c
		bs = fn
		goto e
	}
	aT = 0
	Fn8915(m, bE, aT, aT, aT)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fq {
		bq = cA
		br = c
		bs = aT
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fr
	if fr != 0 {
		bq = cA
		br = c
		bs = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	al = l2
	am = cA
	an = c
	ao = aT
	ap = 0
	goto c
ak:
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		goto al
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	if g3 != 0 {
		u = f
		w = g
		x = d
		y = i
		z = h
		A = e
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = g6 + 1
bL:
	dS = 0
	g7 = 973
	lZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[187])))
	aZ = Fn8867(m, l3)
	a = m.M
	if aZ == dS {
		iw = f
		ix = g7
		iy = af
		iz = g
		iA = d
		iB = i
		iC = h
		iD = e
		iE = dS
		goto af
	}
	g8 = m.Env.PyObject_IsInstance(m, af, aZ)
	a = m.M
	if g8 != -1 {
		goto bM
	}
	aJ = f
	aK = g7
	Y = af
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = dS
	aR = aZ
	goto d
bN:
	dR = 0
	bf = dR
	bg = f
	bh = fZ
	bi = dR
	bj = g
	bk = d
	bl = h
	bm = e
	bn = dR
	bo = d
	bp = T
	goto p
bO:
	c8 = bK
	c9 = f
	da = 971
	db = g
	dc = d
	dd = h
	de = e
	df = cH
	dg = T
	goto bb
bP:
	gv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	gx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lD = m.G13
	if gx == lD {
		goto bQ
	}
	lE = m.G11
	if gx != lE {
		goto bR
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gy != 2 {
		bN = gy
		goto an
	}
	gz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gA {
		gB = gz
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gA + 1
	lF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gB = lF
bS:
	dL = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gC <= 1073741823 {
		gJ = gC
		dO = dL
		gK = cI
		goto ao
	}
	bO = dL
	bP = cI
ap:
	gL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gL {
		bR = bO
		i = bP
		goto n
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gM
	if gM == 0 {
		gS = v
		gT = bO
		gU = bP
		goto aq
	}
	bR = bO
	i = bP
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR
	gV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gV {
		goto ar
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gW
	if gW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ar:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
bT:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	if lR != 0 {
		goto bU
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gY + 67231
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, gY+67870, b+16)
	a = m.M
bV:
	ee = at
	ef = f
	eg = 972
	eh = g
	ei = d
	ej = i
	ek = h
	el = e
	goto E
as:
	dK = 0
	az = gn
	aA = gp
	aB = dK
	aC = gq
	aD = gr
	aE = gs
	aF = gt
	aG = gu
	aH = dK
	aI = dK
	goto h
bF:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k2 = m.G5
	if fu != 0 {
		g = fu
		goto bH
	}
	cB = 0
	gn = k2
	gp = 959
	gq = cB
	gr = cB
	gs = Z
	gt = cB
	gu = cB
	goto as
bI:
	fK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fK {
		f = cC
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fK + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = li
bW:
	lj = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < fL {
		goto at
	}
	lk = m.G5
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = fM
	if fM != 0 {
		goto at
	}
	ll = m.G5
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
at:
	fN = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[195])))
	aV = Fn8864(m, ln, b+144, 1)
	a = m.M
	if aV != 0 {
		goto bX
	}
	al = f
	am = 969
	an = c
	ao = g
	ap = 0
	goto c
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto au
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	ld = m.G16
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	bG = Fn8870(m, le, b+140, -2147483647)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fF {
		goto av
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fG
	if fG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	cE = 961
	lf = m.G5
	if bG == 0 {
		a4 = lf
		cc = cE
		cd = fE
		goto g
	}
	aU = 0
	Fn8915(m, bG, aU, aU, aU)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(bG)))
	lg = m.G5
	if 1073741823 < fH {
		a4 = lg
		cc = cE
		cd = aU
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fI
	lh = m.G5
	if fI != 0 {
		a4 = lh
		cc = cE
		cd = aU
		goto g
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	fJ = m.G5
	al = fJ
	am = cE
	an = c
	ao = fJ
	ap = aU
	goto c
bX:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[194])))
	d = Fn8865(m, aV, lp)
	a = m.M
	if d == 0 {
		aW = 0
		F = aW
		G = aV
		H = f
		I = 969
		J = g
		K = aW
		L = aW
		N = aW
		O = aW
		P = aW
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
	if bH == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	fO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fO {
		goto aw
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fP
	if fP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	fQ = m.G1
	nN = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nN
	lq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[197])))
	ac = Fn8864(m, lq, b+144, 2)
	a = m.M
	if ac == 0 {
		al = f
		am = 970
		an = c
		ao = g
		ap = d
		goto c
	}
	fR = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[198])))
	fS = 970
	fT = 0
	ls = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[196])))
	e = Fn8865(m, ac, ls)
	a = m.M
	if e == 0 {
		cF = 0
		F = cF
		G = ac
		H = f
		I = fS
		J = g
		K = d
		L = cF
		N = cF
		O = cF
		P = fT
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
	if bI == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	h = Fn8865(m, ac, lr)
	a = m.M
	if h == 0 {
		dH = 0
		F = dH
		G = ac
		H = f
		I = fS
		J = g
		K = d
		L = dH
		N = dH
		O = e
		P = fT
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
	if bJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	fU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fU {
		goto ax
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fV
	if fV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
bY:
	lt = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[199])))
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if fY == 0 {
		goto bZ
	}
	lv = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, e, fX)
	a = m.M
	T = lv
b0:
	fZ = 971
	if T != 0 {
		goto b1
	}
	cG = 0
	bf = cG
	bg = f
	bh = fZ
	bi = cG
	bj = g
	bk = d
	bl = h
	bm = e
	bn = cG
	bo = d
	bp = cG
	goto p
bZ:
	lw = m.Env.PyObject_GetAttr(m, e, fX)
	a = m.M
	T = lw
	goto b0
b1:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ly = m.G32
	if lx != ly {
		goto b2
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f0 + 1
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f1 + 1
b4:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f2 {
		goto ay
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f3
	if f3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	lz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[200])))
	if f4 == 0 {
		goto bO
	}
	as = f4
	bL = bK
	f6 = 2
	f7 = b + 144
	bM = cH
b5:
	f8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f8 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = f8 + 1
b6:
	ad = m.Env.PyObject_Vectorcall(m, bM, f7, f6, as)
	a = m.M
	if bL == 0 {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f9 {
		goto J
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ga
	if ga != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto az
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	gd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gd {
		goto aA
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ge
	if ge != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	gf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gf {
		goto aB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gg
	if gg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aB:
	gh = 971
	if ad == 0 {
		eL = f
		eM = gh
		eN = c
		eO = g
		eP = d
		eQ = h
		eR = e
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gi + 1
b7:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[201])))
	aX = m.Env.PyObject_VectorcallMethod(m, lC, b+144, int32(-2147483647), dJ)
	a = m.M
	Fn8841(m, ad)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gj {
		goto aC
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gk
	if gk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	if aX != 0 {
		goto b8
	}
	j = 0
	k = f
	l = b
	n = gh
	o = c
	p = g
	q = d
	r = dJ
	s = h
	t = e
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dI
	lA = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[200])))
	if f5 == dI {
		goto bN
	}
	as = f5
	bL = dI
	f6 = -2147483647
	f7 = b + 148
	bM = d
	goto b5
b8:
	aY = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	if aY == 0 {
		ew = aX
		goto C
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	v = Fn9095(m, aY)
	a = m.M
	if v != 0 {
		goto bP
	}
	gn = f
	gp = 971
	gq = g
	gr = d
	gs = aY
	gt = h
	gu = e
	goto as
aq:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	bR = gT
	i = gU
	goto n
bR:
	D = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if D == 0 {
		ew = v
		goto C
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(lN)+112))
	ae = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ae != 0 {
		goto b9
	}
	jx = 0
	goto W
ao:
	*(*int32)(unsafe.Add(a, uint32(dO))) = gJ + 1
	bO = dO
	bP = gK
	goto ap
ca:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gH + 1
cb:
	dN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741824 <= gI {
		bO = dN
		bP = cJ
		goto ap
	}
	gJ = gI
	dO = dN
	gK = cJ
	goto ao
an:
	if bN < 3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	lG = m.G1
	lH = m.G34
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_Format(m, lI, lG+106887, b+96)
	a = m.M
	ew = v
	goto C
bQ:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gD == 2 {
		goto ca
	}
	bN = gD
	goto an
cc:
	dM = 0
	gE = 971
	if bN < dM {
		ex = v
		ey = gE
		ez = dM
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	gF = m.G1
	if bN == 1 {
		goto cd
	}
	gG = 29060
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gF + gG
	lK = m.G34
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_Format(m, lL, gF+55889, b+112)
	a = m.M
	ex = v
	ey = gE
	ez = dM
	goto B
cd:
	gG = 107423
	goto ce
b9:
	bQ = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bQ == 0 {
		jx = 1
		goto W
	}
	gP = 0
	lO = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	lP = Fn9076(m, lO, 2)
	a = m.M
	if !(gP <= lP) {
		az = f
		aA = 971
		aB = bQ
		aC = g
		aD = d
		aE = ae
		aF = h
		aG = e
		aH = gP
		aI = D
		goto h
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gQ {
		bR = bQ
		i = ae
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gR
	if gR != 0 {
		bR = bQ
		i = ae
		goto n
	}
	gS = D
	gT = bQ
	gU = ae
	goto aq
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gZ {
		goto aF
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g0
	if g0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	lV = m.G26
	if R == lV {
		goto aG
	}
	lW = m.G14
	if R == lW {
		goto aG
	}
	lX = m.G5
	if R != lX {
		goto cg
	}
aG:
	lY = m.G26
	g3 = base.B2i32(R == lY)
	goto ak
bU:
	R = Fn9169(m, at)
	a = m.M
	if R != 0 {
		goto cf
	}
	goto bV
cg:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto ak
	}
	b3 = f
	b4 = 972
	b5 = R
	b6 = g
	b7 = d
	b8 = h
	b9 = e
	ca = i
	cb = g1
	goto j
bM:
	g9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g9 {
		goto aH
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ha
	if ha != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aH:
	hb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hb {
		goto aI
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hc
	if hc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aI:
	if g8 == 0 {
		goto ch
	}
	l4 = m.G1
	hd = 975
	dT = 0
	cK = m.Env.PyObject_Repr(m, i)
	a = m.M
	if cK == dT {
		j = dT
		k = f
		l = b
		n = hd
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[188])))
	l6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	l7 = m.G33
	if l6 == l7 {
		U = cK
		goto ci
	}
	he = Fn9105(m, cK, l5)
	a = m.M
	if he == 0 {
		j = dT
		k = f
		l = b
		n = hd
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	U = he
ci:
	l8 = m.G1
	dU = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = m.Env.PyObject_Repr(m, l9)
	a = m.M
	if cL == dU {
		goto Y
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[188])))
	mb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	mc = m.G33
	if mb == mc {
		ag = cL
		goto cj
	}
	hf = Fn9105(m, cL, ma)
	a = m.M
	if hf == 0 {
		goto Y
	}
	ag = hf
cj:
	dV = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	me = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	hg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	mg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hi = 25
	hj = 31
	hk = 2
	hl = 7
	bS = Fn9097(m, b+144, 5, mg+mh+56, hh<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hh)>>(uint(hk)%32))&hl|(hg<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hg)>>(uint(hk)%32))&hl))
	a = m.M
	if bS != 0 {
		goto ck
	}
	az = f
	aA = 975
	aB = dU
	aC = g
	aD = d
	aE = U
	aF = h
	aG = e
	aH = i
	aI = ag
	goto h
ch:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hv {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hv + 1
cl:
	hw = m.Env.PyObject_IsInstance(m, au, h)
	a = m.M
	if hw != -1 {
		goto cm
	}
	ee = au
	ef = f
	eg = 978
	eh = g
	ei = d
	ej = i
	ek = h
	el = e
	goto E
ck:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto aJ
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	ho = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aK:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	bT = Fn8870(m, mj, b+140, -2147483647)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aL:
	cM = 974
	if bT == 0 {
		j = hq
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a0 = 0
	Fn8915(m, bT, a0, a0, a0)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ht {
		j = a0
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hu
	if hu != 0 {
		j = a0
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	j = a0
	k = f
	l = b
	n = cM
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
cm:
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	mk = m.G1
	ah = m.Env.PyObject_Repr(m, i)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[188])))
	if hw == 0 {
		goto cn
	}
	hA = 980
	dW = 0
	if ah == dW {
		j = dW
		k = f
		l = b
		n = hA
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mm = m.G33
	if ml == mm {
		V = ah
		goto co
	}
	hB = Fn9105(m, ah, hz)
	a = m.M
	if hB == 0 {
		j = dW
		k = f
		l = b
		n = hA
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	V = hB
co:
	mn = m.G1
	dX = 0
	mo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = m.Env.PyObject_Repr(m, mo)
	a = m.M
	if cN == dX {
		goto Z
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[188])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mr = m.G33
	if mq == mr {
		ai = cN
		goto cp
	}
	hC = Fn9105(m, cN, mp)
	a = m.M
	if hC == 0 {
		goto Z
	}
	ai = hC
cp:
	dY = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	hD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	mv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	hF = 25
	hG = 31
	hH = 2
	hI = 7
	bU = Fn9097(m, b+144, 5, mv+mw+61, hE<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hE)>>(uint(hH)%32))&hI|(hD<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hD)>>(uint(hH)%32))&hI))
	a = m.M
	if bU != 0 {
		goto cq
	}
	aJ = f
	aK = 980
	Y = V
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = ai
	aR = dX
	goto d
cn:
	hS = 985
	dZ = 0
	if ah == dZ {
		j = dZ
		k = f
		l = b
		n = hS
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mA = m.G33
	if mz == mA {
		S = ah
		goto cr
	}
	hT = Fn9105(m, ah, hz)
	a = m.M
	if hT == 0 {
		j = dZ
		k = f
		l = b
		n = hS
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	S = hT
cr:
	mB = m.G1
	hU = 986
	hV = 0
	mC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = m.Env.PyObject_Repr(m, mC)
	a = m.M
	if cP != 0 {
		goto cs
	}
	cn = hV
	co = f
	cp = b
	cq = hU
	cr = S
	cs = c
	ct = g
	cu = d
	cv = h
	cw = e
	cx = i
	goto M
cq:
	hJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	mx = m.G16
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	bV = Fn8870(m, my, b+140, -2147483647)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hO {
		goto aP
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP
	if hP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aP:
	cO = 979
	if bV == 0 {
		j = hN
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a1 = 0
	Fn8915(m, bV, a1, a1, a1)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hQ {
		j = a1
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hR
	if hR != 0 {
		j = a1
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	j = a1
	k = f
	l = b
	n = cO
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
cs:
	mD = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[188])))
	mE = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mF = m.G33
	if mE == mF {
		aj = cP
		goto aQ
	}
	hW = Fn9105(m, cP, mD)
	a = m.M
	if hW != 0 {
		aj = hW
		goto aQ
	}
	cn = hV
	co = f
	cp = b
	cq = hU
	cr = S
	cs = c
	ct = g
	cu = d
	cv = h
	cw = e
	cx = i
	goto M
aQ:
	d0 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	mJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hZ = 25
	h0 = 31
	h1 = 2
	h2 = 7
	bW = Fn9097(m, b+144, 5, mJ+mK+41, hY<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hY)>>(uint(h1)%32))&h2|(hX<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hX)>>(uint(h1)%32))&h2))
	a = m.M
	if bW == 0 {
		h3 = 0
		bf = h3
		bg = f
		bh = 985
		bi = S
		bj = g
		bk = d
		bl = h
		bm = e
		bn = i
		bo = aj
		bp = h3
		goto p
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h4 {
		goto aR
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h5
	if h5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aR:
	h6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h6 {
		goto aS
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h7
	if h7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	mL = m.G16
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	bX = Fn8870(m, mM, b+140, -2147483647)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aT:
	cQ = 984
	if bX == 0 {
		j = h8
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a2 = 0
	Fn8915(m, bX, a2, a2, a2)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ib {
		j = a2
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ic
	if ic != 0 {
		j = a2
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	j = a2
	k = f
	l = b
	n = cQ
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
bz:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto ct
	}
	mP = m.G20
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, ih, mQ)
	a = m.M
	if mR == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	ii = Fn8880(m, d1)
	a = m.M
	if ii == 0 {
		goto aa
	}
	av = ii
	goto ag
bA:
	ik = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ik {
		goto aU
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = il
	if il != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	im = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aV:
	if ij == 0 {
		goto bn
	}
	mS = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[207])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if ip == 0 {
		goto cu
	}
	mU = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, d2, io)
	a = m.M
	C = mU
cv:
	if C != 0 {
		goto cw
	}
	j = 0
	k = u
	l = b
	n = 990
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cu:
	mV = m.Env.PyObject_GetAttr(m, d2, io)
	a = m.M
	C = mV
	goto cv
cw:
	iq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mW = m.G11
	if iq == mW {
		goto cx
	}
	mX = m.G13
	if iq != mX {
		goto cy
	}
cx:
	ir = *(*int32)(unsafe.Add(a, uint32(C)))
	if ir <= 1073741823 {
		goto cz
	}
	B = C
	cV = 0
	bZ = 0
	goto l
cy:
	iu = 0
	iv = 990
	cR = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if cR != 0 {
		goto bx
	}
	iw = u
	ix = iv
	iy = C
	iz = w
	iA = x
	iB = y
	iC = z
	iD = A
	iE = iu
	goto af
cz:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = is
	it = 0
	cS = C
	d3 = is
	cT = it
	cU = it
	goto ad
cA:
	em = B
	en = u
	eo = b0
	ep = 991
	eq = w
	er = x
	es = y
	et = z
	eu = A
	ev = iX
	goto U
m:
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iR {
		E = W
		goto k
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iS
	if iS != 0 {
		E = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = W
	goto k
br:
	iP = m.T0[bZ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if iP != 0 {
		b0 = iP
		iT = aw
		goto bt
	}
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto m
	}
	m3 = m.G15
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = Fn8906(m, iQ, m4)
	a = m.M
	if m5 != 0 {
		goto cB
	}
	F = W
	G = B
	H = u
	I = 990
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(d6))) = iO + 1
	d7 = d6
	goto ac
bs:
	if iL <= aw {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(B+16+aw<<2)))
	iN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iN {
		d7 = d5
		goto ac
	}
	d6 = d5
	iO = iN
	goto ab
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cC:
	iX = 0
	ne = m.Env.PyDict_SetItem(m, d8, b0, u)
	a = m.M
	if iX <= ne {
		W = b0
		aw = iT
		goto bq
	}
	goto cA
bu:
	na = m.G5
	if d8 != na {
		goto cC
	}
	nb = m.G1
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+71457)
	a = m.M
	goto bv
cD:
	ea = 0
	nn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	no = m.Env.PyDict_SetItem(m, d9, nn, u)
	a = m.M
	if ea <= no {
		E = ea
		goto k
	}
	j = ea
	k = u
	l = b
	n = 993
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
bo:
	nj = m.G5
	if d9 != nj {
		goto cD
	}
	nk = m.G1
	nl = m.G16
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	m.Env.PyErr_SetString(m, nm, nk+71457)
	a = m.M
	goto bp
bm:
	nt = m.G5
	if iZ != nt {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i1 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = i1 + 1
cE:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[208])))
	i2 = m.Env.PyObject_HasAttrWithError(m, ax, nv)
	a = m.M
	if i2 != -1 {
		goto cF
	}
	F = E
	G = ax
	H = u
	I = 994
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
f:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(nD)+20))
	if ay != 0 {
		goto cG
	}
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jo + 72203
	nE = m.G17
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_Format(m, nF, jo+67870, b+64)
	a = m.M
	j = E
	k = u
	l = b
	n = 996
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cF:
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i3 {
		goto aW
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i4
	if i4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	if i2 == 0 {
		goto f
	}
	i5 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[184])))
	eb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[209])))
	nx = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nw, eb, nx)
	a = m.M
	if b1 == 0 {
		goto cH
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		X = b1
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = i6 + 1
	X = b1
aX:
	nB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nC = m.G32
	if nB == nC {
		goto cI
	}
	b2 = X
	jd = b + 148
	a3 = 0
	je = -2147483648
cJ:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	jg = Fn8870(m, b2, jd, je)
	a = m.M
	if a3 == jf {
		goto K
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jh {
		goto K
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ji
	if ji != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
K:
	jj = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jj {
		goto aY
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jk
	if jk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aY:
	if jg != 0 {
		goto cK
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cH:
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto aZ
	}
	ny = m.G20
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, i7, nz)
	a = m.M
	if nA != 0 {
		goto cL
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
aZ:
	i8 = Fn8880(m, eb)
	a = m.M
	if i8 != 0 {
		X = i8
		goto aX
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cI:
	ec = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i9 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = i9 + 1
cM:
	ja = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ja {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ja + 1
cN:
	jb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jb {
		goto a0
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jc
	if jc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	b2 = ec
	jd = b + 144
	a3 = ed
	je = 1
	goto cJ
cK:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	*(*int32)(unsafe.Add(a, uint32(jl)+12)) = jg
	if cW == 0 {
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jm {
		goto f
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jn
	if jn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto f
cG:
	jp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jp {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = jp + 1
cO:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jq
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	cX = m.Env.PyObject_VectorcallMethod(m, nI, b+144, int32(-2147483647), jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a1:
	if cX == 0 {
		j = E
		k = u
		l = b
		n = 996
		o = c
		p = w
		q = x
		r = y
		s = z
		t = A
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a2:
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jv <= 1073741823) {
		bt = E
		ds = u
		dt = u
		du = b
		dv = c
		bu = w
		bv = x
		bw = y
		bx = z
		by = A
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jv + 1
	bt = E
	ds = u
	dt = u
	du = b
	dv = c
	bu = w
	bv = x
	bw = y
	bx = z
	by = A
	goto N
bk:
	jC = 107423
	goto bl
bj:
	eA = eo
	eB = en
	eC = ep
	eD = eq
	eE = er
	eF = es
	eG = et
	eH = eu
	eI = ev
	eJ = 0
	goto A
bi:
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jJ
	jK = 0
	if jJ != 0 {
		a5 = F
		a6 = H
		a7 = I
		a8 = J
		a9 = K
		ba = N
		bb = O
		bc = L
		bd = P
		be = jK
		goto i
	}
	jT = F
	jU = G
	jV = H
	jW = I
	jX = J
	jY = K
	jZ = L
	j0 = N
	j1 = O
	j2 = P
	j3 = jK
	goto P
bc:
	jS = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jS
	dh = 0
	if jS != 0 {
		a5 = dh
		a6 = c9
		a7 = da
		a8 = db
		a9 = dc
		ba = dd
		bb = de
		bc = dh
		bd = df
		be = dg
		goto i
	}
	jT = dh
	jU = c8
	jV = c9
	jW = da
	jX = db
	jY = dc
	jZ = dh
	j0 = dd
	j1 = de
	j2 = df
	j3 = dg
	goto P
}
func Fn10276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hA, b, cz, hB, aY, cA, by, cB, bz, cC, bA, hC, hD, bB, cD, bC int32
	var cE, aZ, hE, hF, hG, bD, hH, hI, cF, bE, bF, cG, hJ, cH, cI, bG int32
	var ah, ai, hK, hL, hM, hN, cJ, d, c, bH, hO, cK, hP, cL, hQ, hR int32
	var S, bI, cM, cN, hS, hT, cO, hU, cP, hV, hW, s, hX, hY, hZ, h0 int32
	var cQ, cR, cS, cT, cU, bJ, cV, bK, h1, h2, aB, cW, cX, cY, cZ, h3 int32
	var c0, h4, c1, h5, c2, h6, h7, x, c3, h8, h9, a0, bL, c4, c5, c6 int32
	var c7, bM, c8, aC, c9, bN, aj, da, db, T, a1, dc, dd, ia, U, de int32
	var ib, ic, df, dg, dh, bO, ak, di, dj, dk, bP, id, dl, a2, bQ, ie int32
	var ig, ih, dm, dn, ii, ij, al, do, dp, dq, am, dr, ds, aD, ik, il int32
	var im, in, dt, io, du, ip, iq, V, dv, ir, is, dw, dx, dy, a3, dz int32
	var it, iu, aE, a4, dA, dB, dC, iv, iw, dD, e, dE, dF, dG, ix, iy int32
	var iz, dH, iA, dI, dJ, dK, iB, bR, iC, aF, dL, dM, iD, iE, iF, dN int32
	var y, iG, dO, iH, dP, iI, iJ, w, dQ, dR, dS, iK, iL, a5, a6, dT int32
	var dU, dV, dW, an, aG, dX, dY, iM, iN, dZ, aH, d0, d1, d2, d3, d4 int32
	var ao, d5, d6, aI, iO, bS, W, iP, d7, bT, d8, bU, d9, iQ, X, g int32
	var p, iR, ea, iS, eb, iT, iU, t, ec, iV, iW, a7, ed, bV, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bW, ep, eq, er, z, es, iX int32
	var a8, Y, L, iY, et, iZ, i0, i1, i2, i3, bX, eu, bY, ev, i4, ew int32
	var bZ, ex, i5, i6, b0, a9, i7, b1, i8, aJ, ey, ez, i9, ja, jb, eA int32
	var A, jc, eB, jd, eC, je, jf, B, b2, eD, eE, jg, eF, jh, eG, ji int32
	var jj, Z, eH, eI, eJ, eK, eL, eM, jk, jl, eN, eO, eP, ba, eQ, jm int32
	var eR, h, b3, bb, q, C, jn, jo, eS, jp, b4, eT, b5, eU, eV, b6 int32
	var b7, eW, eX, jq, jr, js, eY, eZ, bc, e0, e1, e2, bd, e3, e4, e5 int32
	var be, e6, e7, e8, bf, e9, fa, fb, fc, fd, fe, ff, aa, bg, fg, fh int32
	var jt, fi, ju, fj, jv, jw, u, fk, fl, fm, jx, jy, bh, fn, b8, fo int32
	var fp, fq, fr, fs, jz, b9, jA, ca, ft, jB, jC, jD, jE, ap, cb, jF int32
	var jG, aK, fu, fv, aq, fw, fx, bi, fy, ab, fz, D, E, F, G, fA int32
	var bj, fB, fC, fD, fE, fF, fG, fH, fI, N, fJ, fK, fL, fM, O, P int32
	var Q, cc, fN, jH, fO, jI, fP, jJ, jK, ac, fQ, jL, jM, fR, fS, fT int32
	var cd, ce, fU, jN, jO, aL, cf, fV, fW, jP, ad, fX, jQ, fY, jR, fZ int32
	var jS, jT, ae, cg, jU, jV, f, f0, f1, f2, f3, bk, f4, f5, f6, jW int32
	var R, jX, jY, jZ, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, j0 int32
	var j1, ch, gi, gj, gk, gl, gm, H, gn, gp, j2, ci, j3, aM, gq, gr int32
	var j4, j5, j6, gs, cj, gt, gu, gv, gw, af, j7, gx, j8, gy, j9, ka int32
	var I, gz, gA, gB, kb, kc, ar, aN, gC, gD, ck, cl, gE, gF, ag, bl int32
	var bm, bn, kd, ke, gG, kf, bo, gH, gI, gJ, gK, bp, gL, gM, gN, kg int32
	var gO, kh, gP, ki, kj, r, gQ, gR, kk, kl, aO, gS, cm, gT, gU, gV int32
	var cn, gW, gX, co, cp, gY, cq, cr, cs, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, ct, i, j, k, l, n, o, bq, g7, g8, as, at, g9, ha, hb int32
	var cu, aP, aQ, aR, aS, aT, aU, br, hc, hd, au, cv, av, cw, cx, cy int32
	var bs, he, hf, hg, hh, hi, hj, hk, aw, ax, ay, az, aA, hl, hm, hn int32
	var ho, J, K, v, hp, hq, bt, hr, hs, bu, ht, hu, aV, bv, km, kn int32
	var ko, bw, hv, hw, bx, hx, hy, hz, aW, aX int32
	var kp int64
	_, _ = hG, ko
	hA = m.G0
	b = hA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cz = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hB
	kp = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	if l3 == 0 {
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto i
	}
	if aY == 0 {
		goto W
	}
	cA = l1 + l2<<2
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto X
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 75685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + 29060
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, aZ+106803, b)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bx == 0 {
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hx {
		goto r
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hy
	if hy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	hz = m.G1
	Fn10050(m, hz+75586, 1089, hz+1036)
	a = m.M
	aW = 0
	aX = b
k:
	m.G0 = aX + 96
	return aW
i:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		goto j
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hv {
		goto j
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hw
	if hw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 75685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 29060
	km = m.G16
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, bv+106803, b+32)
	a = m.M
	goto i
a9:
	aV = ah + 2
	goto f
ba:
	aV = ah + 3
	goto f
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[213])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if cL == bH {
		goto bb
	}
	hQ = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	S = hQ
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	bI = 0
	if S != 0 {
		goto bd
	}
	as = bI
	at = 1095
g:
	g9 = 0
	ha = as
	hb = at
be:
	cu = 0
	aP = cu
	aQ = cu
	aR = cu
	aS = g9
	aT = ha
	aU = hb
m:
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if br == 0 {
		goto s
	}
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto s
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	au = aP
	cv = aQ
	av = aR
	cw = aS
	cx = aT
	cy = aU
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hg {
		goto u
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hh
	if hh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if au == 0 {
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hi {
		goto v
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	hk = m.G1
	Fn10050(m, hk+75586, cy, hk+1036)
	a = m.M
	aw = cv
	ax = 0
	ay = b
	az = cw
	aA = cx
Z:
	if aA == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if az == 0 {
		J = aw
		K = ax
		v = ay
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hn {
		J = aw
		K = ax
		v = ay
		goto h
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ho
	if ho != 0 {
		J = aw
		K = ax
		v = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	J = aw
	K = ax
	v = ay
h:
	if J == 0 {
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto x
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bt == 0 {
		goto y
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hr {
		goto y
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hs
	if hs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if bu == 0 {
		aW = K
		aX = v
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ht {
		aW = K
		aX = v
		goto k
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hu
	if hu != 0 {
		aW = K
		aX = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aW = K
	aX = v
	goto k
aa:
	cF = (2 - l2) & 3
	if cF == 0 {
		bG = l2
		goto bf
	}
	bE = l2
	bF = b + 56 + l2<<2
	cG = cF
bg:
	hJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hJ == 0 {
		aV = bE
		goto f
	}
	cH = bE + 1
	cI = cG + -1
	if cI != 0 {
		bE = cH
		bF = bF + 4
		cG = cI
		goto bg
	}
	bG = cH
bf:
	if uint32(l2+1) < 3 {
		goto l
	}
	ah = bG
	ai = b + 56 + bG<<2
bh:
	hK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hK == 0 {
		aV = ah
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if hL != 0 {
		goto bi
	}
	aV = ah + 1
	goto f
a6:
	bD = 0
	hH = m.G1
	hI = Fn10151(m, l3, cA, b+64, bD, b+56, l2, aY, hH+75685, bD)
	a = m.M
	if hI < bD {
		goto i
	}
	goto aa
W:
	if l2 != 2 {
		goto a8
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	goto l
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = 0
	hC = m.G1
	hD = Fn10151(m, l3, cA, b+64, bA, b+56, l2, aY, hC+75685, bA)
	a = m.M
	if hD < bA {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto aa
a7:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto X
bi:
	hM = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if hM == 0 {
		goto a9
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if hN == 0 {
		goto ba
	}
	cJ = ah + 4
	if cJ != 2 {
		ah = cJ
		ai = ai + 16
		goto bh
	}
	goto l
bb:
	hR = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	S = hR
	goto bc
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	hS = m.G5
	if S != hS {
		goto n
	}
	hT = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[214])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if cP == 0 {
		goto bn
	}
	hV = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	s = hV
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		goto bp
	}
	as = bI
	at = 1096
	goto g
a:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bq == 0 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g7 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g8
	if g8 != 0 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aP = i
	aQ = j
	aR = k
	aS = l
	aT = n
	aU = o
	goto m
ac:
	ct = 0
	i = g6
	j = ct
	k = ct
	l = ct
	n = e
	o = 1107
	goto a
ad:
	if fN == 0 {
		goto z
	}
	jH = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[215])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fP == 0 {
		goto bq
	}
	jJ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	ac = jJ
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	if ac != 0 {
		goto bs
	}
	as = e
	at = 1107
	goto g
b:
	cc = 0
	i = O
	j = cc
	k = P
	l = cc
	n = cc
	o = Q
	goto a
ae:
	aD = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[216])))
	im = m.Env.PyObject_HasAttrWithError(m, d, il)
	a = m.M
	switch im + 1 {
	case 0:
		i = aD
		j = aD
		k = aD
		l = aD
		n = aD
		o = 1103
		goto a
	case 1:
		goto bt
	default:
	}
	in = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[215])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if du == 0 {
		goto bu
	}
	ip = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	V = ip
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if V != 0 {
		goto bw
	}
	as = 0
	at = 1104
	goto g
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	bP = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = id
	dl = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[218])))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[219])))
	if bQ != ie {
		goto by
	}
	dm = 24
bz:
	dn = *(*int32)(unsafe.Add(a, uint32(a2+dm)))
	if dn == 0 {
		goto af
	}
	ii = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a2, dl, -2147483646, 0)
	a = m.M
	al = ii
bA:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if al == am {
		i = do
		j = am
		k = am
		l = am
		n = am
		o = di
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ae
ai:
	O = dj
	P = 0
	Q = dk
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		goto bB
	}
	as = bI
	at = 1101
	goto g
bC:
	ia = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	U = ia
	goto aj
bD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[220])))
	x = Fn10031(m, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	c3 = 1099
	if x == c2 {
		dj = bJ
		dk = c3
		goto ai
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G32
	if h8 == h9 {
		goto bE
	}
	bM = 0
	c8 = -2147483648
	aC = x
	c9 = b + 68
bF:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	aj = Fn10034(m, aC, c9, c8, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	Fn10017(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ak:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if aj == T {
		i = T
		j = T
		k = T
		l = T
		n = T
		o = c3
		goto a
	}
	a1 = 0
	Fn10087(m, aj, a1, a1, a1)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dc {
		goto al
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd
	if dd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = a1
	at = 1099
	goto g
n:
	h3 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[215])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if c1 == 0 {
		goto bC
	}
	h5 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	U = h5
	goto aj
bn:
	hW = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	s = hW
	goto bo
bp:
	hX = m.G26
	if s == hX {
		goto am
	}
	hY = m.G14
	if s == hY {
		goto am
	}
	hZ = m.G5
	if s != hZ {
		goto bG
	}
am:
	h0 = m.G26
	cS = base.B2i32(s == h0)
bH:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto an
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	if cS == bJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bI:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, h2, b+64, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aB != 0 {
		goto bJ
	}
	O = bK
	P = 0
	Q = 1097
	goto b
bG:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bH
	}
	O = cQ
	P = 0
	Q = 1096
	goto b
bJ:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cY {
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cZ
	if cZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto n
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c4 + 1
bK:
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	bM = bL
	c8 = 1
	aC = a0
	c9 = b + 64
	goto bF
bB:
	de = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[222])))
	df = Fn10180(m, U, ic)
	a = m.M
	if !(de <= df) {
		O = de
		P = 0
		Q = 1101
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	if df == bO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ak = m.Env.PyObject_Repr(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	di = 1102
	if ak != 0 {
		goto bx
	}
	dj = bO
	dk = di
	goto ai
af:
	ij = m.Env.PyObject_VectorcallDict(m, a2, dl, int32(-2147483646), int32(0))
	a = m.M
	al = ij
	goto bA
by:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if ig&8 == 0 {
		goto af
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	dm = ih
	goto bz
bt:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[223])))
	bR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[224])))
	iC = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iB, bR, iC)
	a = m.M
	if aF == dJ {
		goto bM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		y = aF
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dL + 1
	y = aF
ar:
	iG = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[225])))
	iH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dP == 0 {
		goto bN
	}
	iI = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, y, dO)
	a = m.M
	w = iI
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	dQ = 1115
	if w != 0 {
		goto bP
	}
	O = 0
	P = y
	Q = dQ
	goto b
bu:
	iq = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	V = iq
	goto bv
bw:
	dv = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[222])))
	dw = Fn10180(m, V, is)
	a = m.M
	if !(dv <= dw) {
		O = dv
		P = 0
		Q = 1104
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	if dw == 0 {
		goto o
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	dz = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[218])))
	aE = Fn10034(m, iu, b+68, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE != 0 {
		goto bQ
	}
	a4 = 0
	au = a3
	cv = a4
	av = a4
	cw = a4
	cx = a4
	cy = 1105
	goto Y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dD = 0
	e = m.Env.PyObject_VectorcallMethod(m, iw, b+64, int32(-2147483646), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto at
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if e != 0 {
		goto bS
	}
	O = dD
	P = 0
	Q = 1106
	goto b
bQ:
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto o
bS:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dG
	ix = m.G5
	iy = m.G14
	iz = m.G26
	dH = base.B2i32(e == iz) | (base.B2i32(e == iy) | base.B2i32(e == ix))
	if dH == 1 {
		iA = m.G26
		fN = base.B2i32(e == iA)
		goto ad
	}
	dI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dI {
		fN = dI
		goto ad
	}
	g6 = dG
	goto ac
au:
	fM = 0
	O = fM
	P = fM
	Q = 1115
	goto b
bM:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bT
	}
	iD = m.G20
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dM, iE)
	a = m.M
	if iF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dN = Fn10053(m, bR)
	a = m.M
	if dN == 0 {
		goto au
	}
	y = dN
	goto ar
bN:
	iJ = m.Env.PyObject_GetAttr(m, y, dO)
	a = m.M
	w = iJ
	goto bO
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	iK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iL = m.G32
	if iK == iL {
		goto bU
	}
	an = 0
	aG = w
	dX = b + 64 | 4
	dY = -2147483645
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iN
	dZ = 0
	aH = Fn10034(m, aG, dX, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	if an == dZ {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto aw
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	if aH == ao {
		i = d2
		j = ao
		k = ao
		l = ao
		n = ao
		o = dQ
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto ax
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bS = iO
bW:
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	if W == 0 {
		goto bX
	}
	iP = m.G5
	if W != iP {
		goto bY
	}
bX:
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if d7 != 0 {
		bS = d7
		goto bW
	}
	bT = 0
	X = bT
	g = bT
	p = bT
bZ:
	iR = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[213])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if eb == 0 {
		goto b0
	}
	iT = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, c, ea)
	a = m.M
	t = iT
b1:
	if t == 0 {
		goto ay
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ec + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	a7 = m.Env.PyObject_VectorcallMethod(m, iW, b+64, int32(-2147483646), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if ed < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
B:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	if a7 == eh {
		goto ay
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
az:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ek
	if g == ek {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if X == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	bW = 0
	if p == bW {
		N = bW
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		N = bW
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	er = 0
	if eq != 0 {
		N = er
		goto e
	}
	fI = er
b4:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	N = fI
e:
	fJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < fK {
		J = N
		K = fJ
		v = b
		goto h
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK + 1
	J = N
	K = fL
	v = b
	goto h
bU:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dT {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dT + 1
b5:
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dU + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	an = a5
	aG = a6
	dX = b + 64
	dY = 4
	goto bV
bY:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d8 + 1
b7:
	bU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d9 + 1
b8:
	iQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	g = bU
	p = iQ
	goto bZ
b0:
	iU = m.Env.PyObject_GetAttr(m, c, ea)
	a = m.M
	t = iU
	goto b1
ay:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	es = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	iX = m.G16
	a8 = 1117
	if es == z {
		ab = a8
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(es)+4))
	L = *(*int32)(unsafe.Add(a, uint32(iX)))
	if Y == L {
		goto E
	}
	iY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if et&67108864 == 0 {
		goto b9
	}
	iZ = Fn10061(m, Y, L)
	a = m.M
	b0 = iZ
aB:
	if b0 == 0 {
		ab = a8
		goto d
	}
E:
	a9 = m.G1
	Fn10050(m, a9+75586, 1117, a9+1036)
	a = m.M
	Fn10152(m, aI, b+92, b+84, b+88)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[223])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[230])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i7, b1, i8)
	a = m.M
	if aJ == 0 {
		goto ca
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		A = aJ
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey + 1
	A = aJ
aC:
	jc = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[231])))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eC == 0 {
		goto cb
	}
	je = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, A, eB)
	a = m.M
	B = je
cc:
	b2 = 1119
	if B != 0 {
		goto cd
	}
	D = 0
	E = z
	F = A
	G = b2
c:
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = X
	if bj == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	fF = 0
	if p == fF {
		goto H
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fG {
		goto H
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fH
	if fH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	i = D
	j = E
	k = F
	l = fF
	n = 0
	o = G
	goto a
b3:
	bV = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ef = bV
cf:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto B
ce:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto B
	}
	ef = ee
	goto cf
d:
	fz = 0
	D = fz
	E = z
	F = fz
	G = ab
	goto c
b9:
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < i1 {
		goto p
	}
	if -1 < et {
		goto p
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if i2&1073741824 == 0 {
		goto p
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if i3&64 == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bX == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eu < 1 {
		ab = a8
		goto d
	}
	bY = bX + 16
	ev = eu
ch:
	i4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i4 == L {
		goto E
	}
	ew = ev + -1
	if ew == 0 {
		ab = a8
		goto d
	}
	bY = bY + 4
	ev = ew
	goto ch
p:
	i6 = m.Env.PyErr_GivenExceptionMatches(m, Y, L)
	a = m.M
	b0 = i6
	goto aB
cg:
	bZ = Y
ci:
	if bZ == 0 {
		goto cj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if ex != L {
		bZ = ex
		goto ci
	}
	goto E
cj:
	i5 = m.G23
	b0 = base.B2i32(L == i5)
	goto aB
aD:
	ab = 1119
	goto d
ca:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto ck
	}
	i9 = m.G20
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, ez, ja)
	a = m.M
	if jb == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eA = Fn10053(m, b1)
	a = m.M
	if eA == 0 {
		goto aD
	}
	A = eA
	goto aC
cb:
	jf = m.Env.PyObject_GetAttr(m, A, eB)
	a = m.M
	B = jf
	goto cc
cd:
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eD {
		goto aE
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	if eE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	jg = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[232])))
	jh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if eG == 0 {
		goto cl
	}
	ji = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, B, eF)
	a = m.M
	Z = ji
cm:
	if Z != 0 {
		goto cn
	}
	D = B
	E = z
	F = 0
	G = b2
	goto c
cl:
	jj = m.Env.PyObject_GetAttr(m, B, eF)
	a = m.M
	Z = jj
	goto cm
cn:
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	eJ = m.Env.PyObject_IsInstance(m, d, Z)
	a = m.M
	if eJ == -1 {
		D = 0
		E = z
		F = Z
		G = b2
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	if eJ == 0 {
		goto co
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jk = m.G11
	if eM == jk {
		goto cp
	}
	jl = m.G13
	if eM != jl {
		goto cq
	}
cp:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if eN <= 1073741823 {
		goto cr
	}
	h = d
	b3 = 0
	bb = 0
aH:
	q = 0
	C = b3
I:
	if bb != 0 {
		goto cs
	}
	jn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jo = m.G11
	eS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jn != jo {
		goto ct
	}
	if eS <= C {
		goto q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(jp+C<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eT < 1073741824 {
		eV = eT
		b6 = b4
		goto aI
	}
	b7 = b4
aJ:
	aa = b7
	bg = C + 1
cu:
	if q == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	jt = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[213])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fj == 0 {
		goto cv
	}
	jv = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	u = jv
cw:
	fk = 0
	fl = 1121
	if u != 0 {
		goto cx
	}
	D = fk
	E = aa
	F = h
	G = fl
	goto c
co:
	jz = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[233])))
	jA = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b9 == jA {
		goto cy
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	jC = m.G33
	if ft == jC {
		goto aK
	}
	if jB&268435456 == 0 {
		goto aK
	}
cy:
	jD = m.Env.PyNumber_Remainder(m, b9, ca)
	a = m.M
	ap = jD
cz:
	if ap != 0 {
		goto cA
	}
	ab = 1124
	goto d
cq:
	eP = 1120
	ba = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ba == 0 {
		ab = eP
		goto d
	}
	eQ = 0
	jm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jm)+112))
	if eR == eQ {
		D = eQ
		E = z
		F = ba
		G = eP
		goto c
	}
	h = ba
	b3 = -1
	bb = eR
	goto aH
cr:
	*(*int32)(unsafe.Add(a, uint32(d))) = eN + 1
	eO = 0
	h = d
	b3 = eO
	bb = eO
	goto aH
q:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc == 0 {
		goto K
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e0 {
		goto K
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e1
	if e1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == e2 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e3 {
		goto L
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e4
	if e4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == e5 {
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto M
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
M:
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = X
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	if bf == e9 {
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fa {
		goto N
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fb
	if fb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if p == 0 {
		N = q
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		N = q
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff == 0 {
		fI = q
		goto b4
	}
	N = q
	goto e
cs:
	eW = m.T0[bb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eW != 0 {
		aa = eW
		bg = C
		goto cu
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto q
	}
	jq = m.G15
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn10078(m, eX, jr)
	a = m.M
	if js != 0 {
		goto cB
	}
	D = 0
	E = q
	F = h
	G = 1120
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(b6))) = eV + 1
	b7 = b6
	goto aJ
ct:
	if eS <= C {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16+C<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eU {
		b7 = b5
		goto aJ
	}
	eV = eU
	b6 = b5
	goto aI
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
cv:
	jw = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	u = jw
	goto cw
cx:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fm + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bh = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483646), int32(0))
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fn {
		goto P
	}
	b8 = fn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		fp = b8
		goto cD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto P
	}
	fp = fo
cD:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fq
	if fq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bh == 0 {
		D = fk
		E = aa
		F = h
		G = fl
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fr {
		q = aa
		C = bg
		goto I
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fs
	if fs != 0 {
		q = aa
		C = bg
		goto I
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	q = aa
	C = bg
	goto I
aK:
	jE = m.Env.PyUnicode_Format(m, b9, ca)
	a = m.M
	ap = jE
	goto cz
cA:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	jF = m.G16
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	aK = Fn10034(m, jG, b+68, -2147483647, cb)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fu {
		goto aM
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fv
	if fv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	if aK == 0 {
		bi = cb
		goto Q
	}
	aq = 0
	Fn10087(m, aK, aq, aq, aq)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fw {
		bi = aq
		goto Q
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fx
	if fx != 0 {
		bi = aq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bi = aq
Q:
	fy = 0
	D = bi
	E = fy
	F = fy
	G = 1123
	goto c
z:
	jP = m.G26
	ad = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
cF:
	jQ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[234])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fZ == 0 {
		goto cG
	}
	jS = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	ae = jS
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	cg = 1109
	if ae == 0 {
		g0 = ad
		g1 = cg
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	if f == bk {
		cq = bk
		cr = ad
		cs = cg
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
cI:
	if ad == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	jW = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jW == R {
		goto aQ
	}
	jX = m.G14
	if R == jX {
		goto aQ
	}
	jY = m.G5
	if R != jY {
		goto cJ
	}
aQ:
	jZ = m.G26
	f9 = base.B2i32(R == jZ)
cK:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gc
	if f9 == gc {
		goto cL
	}
	if dH != 0 {
		gf = base.B2i32(e == jP)
		goto aS
	}
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gd <= ge {
		gf = ge
		goto aS
	}
	co = gd
	cp = 1110
aT:
	gY = 0
	i = co
	j = gY
	k = gY
	l = f
	n = e
	o = cp
	goto a
bq:
	jK = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	ac = jK
	goto br
bs:
	fQ = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[222])))
	fR = Fn10180(m, ac, jM)
	a = m.M
	if fR < fQ {
		g6 = fQ
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto aU
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	if fR == cd {
		goto z
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	fU = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[218])))
	aL = Fn10034(m, jO, b+68, -2147483647, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	if aL == 0 {
		cf = 0
		au = cd
		cv = cf
		av = cf
		cw = cf
		cx = e
		cy = 1108
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto z
aW:
	g5 = 0
	i = g2
	j = g5
	k = g5
	l = g3
	n = e
	o = g4
	goto a
aN:
	g2 = 0
	g3 = g0
	g4 = g1
	goto aW
R:
	gZ = 0
	i = gZ
	j = gZ
	k = cq
	l = cr
	n = e
	o = cs
	goto a
cM:
	cq = bk
	cr = H
	cs = 1112
	goto R
cG:
	jT = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	ae = jT
	goto cH
cJ:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if f8 < f7 {
		co = f7
		cp = cg
		goto aT
	}
	f9 = f8
	goto cK
aX:
	goto cM
aY:
	j7 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[225])))
	j8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gy == 0 {
		goto cN
	}
	j9 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, af, gx)
	a = m.M
	I = j9
cO:
	if I == 0 {
		goto aX
	}
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto aZ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gB
	kb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kc = m.G32
	if kb == kc {
		goto cP
	}
	ag = I
	bl = gB
	bm = -2147483645
	bn = b + 64 | 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ke
	gG = 0
	kf = Fn10034(m, ag, bn, bm, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kf
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo == gG {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp != 0 {
		goto cQ
	}
	g9 = H
	ha = e
	hb = 1112
	goto be
cL:
	gt = 0
	gu = m.G5
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < gv {
		aw = gt
		ax = gu
		ay = b
		az = f
		aA = e
		goto Z
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = gv + 1
	aw = gt
	ax = gw
	ay = b
	az = f
	aA = e
	goto Z
aS:
	if gf != 0 {
		goto cR
	}
	H = f
cS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gn
	gp = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[223])))
	ci = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[224])))
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j2, ci, j3)
	a = m.M
	if aM == gn {
		goto cT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gq + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	af = aM
	goto aY
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gg {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gg + 1
cV:
	gh = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.Env.PyObject_VectorcallMethod(m, j1, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gi {
		goto a1
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gj
	if gj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a1:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gk
	if ch == 0 {
		co = gk
		cp = 1111
		goto aT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gl {
		goto a2
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gm
	if gm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = ch
	goto cS
cT:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto a3
	}
	j4 = m.G20
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gr, j5)
	a = m.M
	if j6 != 0 {
		goto cW
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gs
	g2 = gs
	g3 = H
	g4 = 1112
	goto aW
a3:
	cj = Fn10053(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	if cj != 0 {
		af = cj
		goto aY
	}
	goto aX
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cN:
	ka = m.Env.PyObject_GetAttr(m, af, gx)
	a = m.M
	I = ka
	goto cO
cP:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gC {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC + 1
cX:
	gD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gD {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gD + 1
cY:
	ck = 4
	cl = b + 64
	gE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gE {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ag = aN
	bl = ar
	bm = ck
	bn = cl
	goto T
cQ:
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto a4
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gN
	kg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[213])))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gP == gN {
		goto cZ
	}
	ki = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, c, gO)
	a = m.M
	r = ki
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	gQ = 1113
	if r == 0 {
		g0 = H
		g1 = gQ
		goto aN
	}
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gR {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gR + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aO = m.Env.PyObject_VectorcallMethod(m, kl, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	gS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gS {
		goto V
	}
	cm = gS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		gU = cm
		goto c2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gT {
		goto V
	}
	gU = gT
c2:
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gV
	if gV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	if aO == cn {
		cq = cn
		cr = H
		cs = gQ
		goto R
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ad = H
	goto cE
cZ:
	kj = m.Env.PyObject_GetAttr(m, c, gO)
	a = m.M
	r = kj
	goto c0
}
