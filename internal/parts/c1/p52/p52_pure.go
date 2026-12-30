//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p51"
	"unsafe"
)

func Fn829(m *base.Module, l0 int32) int32 {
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
	Fn849(m, cl+24863, c, cl+2265)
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
	m.Env.PyErr_SetString(m, g8, g6+94458)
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
	cs = m.Env.PyImport_AddModuleRef(m, cr+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2]))) = cs
	if cs == 0 {
		b = bp
		c = 1
		goto a
	}
	ct = m.G1
	cu = m.Env.PyImport_AddModuleRef(m, ct+60428)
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
	hb = m.Env.PyObject_SetAttrString(m, g9, bq+79331, ha)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs + 24868
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bs + 50919
	cx = d + 48
	hd = m.Env.PyOS_snprintf(m, cx, int32(200), bs+70480, d+cw)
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
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+99017, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5]))) = cD
	if cD == 0 {
		b = cB
		c = 1
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+99017, cE)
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
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+125744+bv))))
	ag = cI
	bc = hh | 65280
	J = bv + 1
aU:
	if bc&1 == 0 {
		goto aV
	}
	hi = m.G1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi+125744+J))))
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
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+125184+bg))))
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
	cL = hk + 125744 + J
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
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+125744+J+2))))
	bx = J + 3
	bd = hm
	by = aN<<7&16256 + bw
	goto u
aY:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+69012)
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
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+125664+bj+76))))
	cV = m.Env.PyBytes_FromStringAndSize(m, aM+bD, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT+882804+bj+720))) = cV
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
	*(*int32)(unsafe.Add(a, uint32(hq+882804+bg+168))) = bi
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
	hs = *(*int32)(unsafe.Add(a, uint32(hr+882804+bG)))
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
	hz = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	c7 = 1
	aO = m.Env.PyTuple_Pack(m, c7, d)
	a = m.M
	if aO == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn830(m, 0, c8+700336, aO)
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
	dd = Fn830(m, hE, bH+700424, 0)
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
	hN = m.Env.PyDict_GetItemString(m, bJ, hM+24868)
	a = m.M
	if hN != 0 {
		goto be
	}
	de = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[0])))
	hP = m.Env.PyDict_SetItemString(m, bJ, de+24868, hO)
	a = m.M
	if hP < 0 {
		goto c
	}
be:
	hQ = Fn831(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn832(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	hS = Fn833(m)
	a = m.M
	if hS < 0 {
		goto c
	}
	hT = Fn834(m)
	a = m.M
	if hT < 0 {
		goto c
	}
	hU = Fn835(m)
	a = m.M
	if hU < 0 {
		goto c
	}
	r = 1
	hV = Fn836(m)
	a = m.M
	if !(0 <= hV) {
		b = r
		c = 1
		goto a
	}
	bK = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[16])))
	ai = Fn837(m, hX, bK, bK)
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
	aj = Fn837(m, h2, bL, bL)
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
	ak = Fn837(m, h7, bM, bM)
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
	al = Fn837(m, ic, bl, bl)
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
	s = Fn837(m, ij, d+48, 2)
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
	am = Fn838(m, s, dt)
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
	an = Fn838(m, s, ds)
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
	K = Fn837(m, ir, d+48, 1)
	a = m.M
	if K == 0 {
		b = 1
		c = 47
		goto a
	}
	dD = 47
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[23])))
	ao = Fn838(m, K, dE)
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
	ap = Fn839(m, d+48, 8)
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
	A = Fn840(m, iI)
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
	B = Fn840(m, iO)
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
	C = Fn841(m, aq, d+52, -2147483647)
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
	ar = Fn842(m, aP+700176, iZ, i0, i1, i2)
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
	as = Fn841(m, t, d+52, -2147483646)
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
	N = Fn842(m, aQ+700192, i7, i8, i9, ja)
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
	jf = m.G23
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
	k = Fn843(m, j)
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
	n = Fn844(m, k)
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
	i = Fn845(m, n, k, em, em, jg)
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
	ji = m.Env.PyDict_SetItemString(m, i, jh+79663, j)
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
	D = Fn840(m, jk)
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
	au = Fn841(m, at, d+52, -2147483647)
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
	E = Fn840(m, ju)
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
	aw = Fn841(m, av, d+52, -2147483647)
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
	O = Fn846(m, u, aw)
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
	jC = m.G23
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
	F = Fn842(m, aS+700208, jG, jH, jI, jJ)
	a = m.M
	if F == 0 {
		gi = eQ
		goto H
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G23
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
	P = Fn847(m, n, jR, k, i)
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
	aT = Fn840(m, jX)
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
	ax = Fn841(m, aT, d+52, -2147483648)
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
	ay = Fn840(m, j2)
	a = m.M
	if ay == 0 {
		b = 1
		c = 87
		goto a
	}
	fe = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[51])))
	j5 = Fn848(m, ay, j4)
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
	Q = Fn842(m, aU+700224, j6, j7, j8, j9)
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
	R = Fn842(m, aV+700240, ke, kf, kg, kh)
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
	S = Fn842(m, aW+700256, km, kn, ko, kp)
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
	T = Fn842(m, aX+700272, ku, kv, kw, kx)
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
	U = Fn842(m, aY+700288, kC, kD, kE, kF)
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
	az = Fn840(m, kL)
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
	aA = Fn840(m, kQ)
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
	V = Fn842(m, aZ+700304, kX, kY, kZ, k0)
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
	aB = Fn840(m, k6)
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
	aC = Fn840(m, lb)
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
	aD = Fn840(m, lj)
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
	aE = Fn840(m, lo)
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
	G = Fn842(m, a0+700320, lv, lw, lx, ly)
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
	m.Env.PyErr_SetString(m, lR, lP+24863)
	a = m.M
	goto e
aP:
	g3 = 0
	goto aQ
}
func Fn1355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, h3, b, h4, bM, bN, cS, bO, h5, h6, S, a4, h7, h8, h9, a5 int32
	var cT, j, aw, cU, cV, ia, bP, ib, ax, cW, a6, ic, id, ie, cX, cY int32
	var cZ, ig, ih, ii, c0, bQ, c1, L, ij, ik, a7, bR, c2, c3, c4, c5 int32
	var aa, ay, c6, c7, c8, c, c9, da, db, dc, dd, bS, de, az, N, il int32
	var bT, T, im, df, bU, dg, bV, dh, in, U, q, r, di, dj, io, bW int32
	var ip, aA, dk, dl, iq, ir, is, dm, z, it, iu, a8, bX, dn, do, dp int32
	var dq, aB, dr, ds, dt, iv, a9, du, dv, dw, dx, dy, f, dz, iw, ix int32
	var dA, dB, bY, dC, iy, dD, ba, dE, dF, aC, iz, iA, iB, iC, bZ, dG int32
	var dH, dI, iD, iE, iF, bb, dJ, aD, dK, b0, b1, dL, dM, s, dN, dO int32
	var b2, iG, b3, A, aE, dP, dQ, dR, iH, dS, dT, iI, iJ, iK, bc, iL int32
	var iM, bd, b4, dU, dV, dW, dX, d, e, dY, dZ, iN, iO, d0, be, d1 int32
	var iP, iQ, iR, bf, d2, d3, iS, d4, d5, ab, ac, ad, ae, d6, d7, iT int32
	var iU, iV, iW, d8, d9, ea, iX, eb, iY, ec, iZ, i0, u, b5, ed, i1 int32
	var b6, i2, aF, ee, ef, i3, i4, i5, eg, B, i6, eh, i7, ei, i8, i9 int32
	var v, ej, ek, ja, af, el, jb, jc, O, em, en, eo, ep, jd, je, eq int32
	var jf, jg, jh, ji, jj, jk, bg, b7, er, es, et, eu, ev, ag, ew, aG int32
	var w, ex, ey, ez, eA, eB, eC, eD, jl, jm, eE, bh, eF, jn, eG, jo int32
	var jp, jq, eH, bi, eI, eJ, b8, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, bj, bk, ah, ai, aj, eV, C, D, b9, aH, bl, eW, eX, eY int32
	var eZ, e0, P, ca, e1, ak, e2, al, e3, E, g, e4, jr, cb, js, aI int32
	var e5, e6, jt, ju, jv, e7, F, jw, e8, jx, e9, jy, jz, h, fa, fb int32
	var jA, jB, jC, jD, fc, jE, fd, cc, fe, cd, ce, ff, fg, cf, fh, jF int32
	var aJ, fi, cg, ch, fj, jG, fk, ci, am, jH, jI, jJ, bm, cj, fl, ck int32
	var fm, jK, fn, cl, fo, jL, fp, aK, cm, jM, bn, fq, fr, jN, jO, bo int32
	var fs, ft, fu, fv, fw, fx, aL, fy, G, fz, fA, jP, cn, jQ, aM, fB int32
	var fC, jR, jS, jT, fD, H, jU, jV, co, cp, fE, fF, fG, fH, an, aN int32
	var fI, fJ, V, fK, fL, fM, fN, bp, fO, fP, fQ, jW, cq, jX, aO, fR int32
	var fS, jY, jZ, j0, fT, I, j1, j2, cr, cs, fU, fV, fW, fX, ao, aP int32
	var fY, fZ, Q, f0, f1, f2, f3, aQ, f4, f5, j3, f6, j4, f7, j5, j6 int32
	var i, ct, f8, j7, cu, j8, aR, f9, ga, j9, ka, kb, gb, J, kc, gc int32
	var kd, gd, ke, kf, t, bq, ge, gf, kg, ap, gg, kh, ki, cv, R, gh int32
	var gi, gj, kj, kk, gk, kl, km, kn, ko, kp, kq, cw, cx, gl, gm, gn int32
	var gp, aS, aq, gq, gr, x, gs, gt, gu, gv, gw, gx, gy, kr, ks, gz int32
	var br, gA, kt, gB, ku, kv, kw, gC, bs, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, bt, gM, gN, gO, bu, gP, gQ, gR, bv, gS, gT, gU, bw, gV int32
	var gW, gX, gY, gZ, g0, g1, cy, cz, cA, aT, aU, aV, aW, aX, cB, cC int32
	var g2, cD, ar, cE, cF, cG, as, at, au, aY, bx, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, K, cH, kx, hc, hd, cI, he, aZ, hf, cJ, hg, hh int32
	var a0, a1, hi, hj, hk, by, hl, hm, hn, ho, hp, hq, av, bz, bA, ky int32
	var kz, bB, hr, hs, ht, hu, hv, hw, bC, k, l, n, o, p, hx, bD int32
	var hy, hz, hA, hB, hC, hD, cK, a2, bE, cL, hE, bF, hF, hG, bG, hH int32
	var hI, hJ, hK, bH, hL, hM, hN, kA, hO, hP, hQ, y, W, X, hR, hS int32
	var cM, hT, cN, hU, hV, hW, cO, cP, cQ, bI, bJ, bK, hX, hY, Y, Z int32
	var hZ, h0, bL, h1, h2, a3 int32
	var kB int64
	_, _, _, _, _, _, _, _, _ = h9, ie, iC, iF, iK, ji, jO, ko, kz
	cR = 0
	h3 = m.G0
	b = h3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	h4 = m.G1
	kB = *(*int64)(unsafe.Add(a, uint32(h4)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kB
	if l3 == cR {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto b
	}
	if bM == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6 + 67924
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6 + 99017
	ic = m.G26
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, a6+98397, b+80)
	a = m.M
b:
	c1 = m.G1
	Fn1009(m, c1+67897, 2178, c1+2354)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 176
	return a3
i:
	if Y == 0 {
		goto p
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto p
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bL == 0 {
		a3 = Z
		goto h
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h1 {
		a3 = Z
		goto h
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h2
	if h2 != 0 {
		a3 = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	a3 = Z
	goto h
al:
	hX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hX {
		Y = bI
		Z = bJ
		goto i
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hY
	if hY != 0 {
		Y = bI
		Z = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	Y = bI
	Z = bJ
	goto i
am:
	if cQ == 0 {
		Y = cO
		Z = cP
		goto i
	}
	bI = cO
	bJ = cP
	bK = cQ
	goto al
an:
	if 1073741823 < cM {
		goto ao
	}
	hW = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hW
	if hW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ao:
	cO = hU
	cP = hT
	cQ = hV
	goto am
c:
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if hR <= 1073741823 {
		goto bu
	}
	bI = W
	bJ = y
	bK = X
	goto al
ap:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = hO
	W = hP
	X = hQ
	goto c
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bF == 0 {
		goto q
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto q
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG == 0 {
		goto r
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hH {
		goto r
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hI
	if hI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	if a2 == 0 {
		goto s
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hJ {
		goto s
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hK
	if hK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bH == 0 {
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto t
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	hN = m.G1
	Fn1009(m, hN+67897, hE, hN+2354)
	a = m.M
	if bE != 0 {
		goto bv
	}
	cO = cK
	cP = 0
	cQ = cL
	goto am
bw:
	az = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bT = il
bx:
	T = *(*int32)(unsafe.Add(a, uint32(bT)))
	if T == 0 {
		goto by
	}
	im = m.G5
	if T != im {
		goto bz
	}
by:
	df = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if df != 0 {
		bT = df
		goto bx
	}
	bU = 0
	U = bU
	q = bU
	r = bU
bA:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[67])))
	bW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[68])))
	ip = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, io, bW, ip)
	a = m.M
	if aA == di {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		z = aA
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk + 1
	z = aA
ar:
	it = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iu = m.G32
	if it == iu {
		goto bC
	}
	aB = z
	dr = 0
	ds = az
	dt = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	iv = Fn1001(m, aB, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iv
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if f == 0 {
		eU = dw
		goto at
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iw = m.G16
	if dz == iw {
		goto bE
	}
	ix = m.G22
	if dz != ix {
		goto bF
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dA != 2 {
		aC = dA
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dC {
		dD = dB
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dC + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = iy
bG:
	ba = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	b0 = ba
	b1 = bY
av:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto aw
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = b0
	e = b1
v:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iO = m.G22
	if iN != iO {
		goto bI
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d0 <= be {
		goto ay
	}
	if be <= d0>>1 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be + 1
	iP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+be<<2))) = e
j:
	iT = m.G33
	if d == iT {
		goto az
	}
	iU = m.G34
	if d == iU {
		goto az
	}
	iV = m.G5
	if d != iV {
		goto bK
	}
az:
	iW = m.G33
	ea = base.B2i32(d == iW)
bL:
	if ea == 0 {
		goto aA
	}
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[69])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if ec == 0 {
		goto bM
	}
	iZ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	u = iZ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	b5 = 0
	if u != 0 {
		goto bO
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
a:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = U
	if bD == 0 {
		goto w
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hy {
		goto w
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hz
	if hz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	hA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hA {
		goto x
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hB
	if hB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	hC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hC {
		goto y
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hD
	if hD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cK = n
	a2 = k
	bE = l
	cL = o
	hE = p
	goto aq
z:
	de = 0
	cK = j
	a2 = bS
	bE = de
	cL = de
	hE = 2181
	goto aq
aB:
	ij = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ik = m.G32
	if ij == ik {
		goto bP
	}
	aa = 0
	ay = L
	c6 = b + 172
	c7 = -2147483648
bQ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	c = Fn1001(m, ay, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if aa == c8 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	db = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	if c != 0 {
		goto bw
	}
	bS = dd
	goto z
bR:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aD
	}
	ig = m.G8
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, cZ, ih)
	a = m.M
	if ii != 0 {
		goto bS
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	bS = c0
	goto z
bT:
	if S == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cX {
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cY
	if cY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
B:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aw
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cU + 1
bU:
	cV = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[67])))
	bP = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[70])))
	ib = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bP, ib)
	a = m.M
	if ax == 0 {
		goto bR
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	L = ax
	goto aB
aj:
	if l2 != 1 {
		goto bt
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cT + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	j = a5
	goto B
ak:
	bO = 0
	h5 = m.G1
	h6 = Fn1155(m, l3, l1+l2<<2, b+168, bO, b+140, l2, bM, h5+67924, bO)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h6 < bO {
		goto bT
	}
	if l2 != 0 {
		j = S
		goto B
	}
	if S != 0 {
		j = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4 + 67924
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4 + 99017
	h7 = m.G26
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, a4+98397, b+112)
	a = m.M
	goto b
bs:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	goto ak
aD:
	bQ = Fn1012(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bQ != 0 {
		L = bQ
		goto aB
	}
	bS = 0
	goto z
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bP:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
bY:
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto aE
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aE:
	aa = bR
	ay = a7
	c6 = b + 168
	c7 = 1
	goto bQ
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
b0:
	bV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dh {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dh + 1
b1:
	in = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	q = bV
	r = in
	goto bA
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bl == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eY
	if aH == eY {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	P = *(*int32)(unsafe.Add(a, uint32(N)+88))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = P
	if P != 0 {
		goto b2
	}
	e1 = 0
	E = e1
	g = e1
E:
	e4 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[67])))
	cb = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[71])))
	js = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jr, cb, js)
	a = m.M
	if aI == 0 {
		goto b3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e5 {
		F = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5 + 1
	F = aI
aG:
	jw = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[72])))
	jx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if e9 == 0 {
		goto b4
	}
	jy = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, F, e8)
	a = m.M
	h = jy
b5:
	if h != 0 {
		goto b6
	}
	k = F
	l = c
	n = C
	o = D
	p = 2185
	goto a
d:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eV
	C = ah
	D = ai
	b9 = aj
	aH = eV
	goto aF
aH:
	ah = j
	ai = 0
	aj = 2183
	goto d
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto b7
	}
	iq = m.G8
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_GivenExceptionMatches(m, dl, ir)
	a = m.M
	if is == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dm = Fn1012(m, bW)
	a = m.M
	if dm == 0 {
		goto aH
	}
	z = dm
	goto ar
bC:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	bX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dn {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dn + 1
b8:
	do = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < do {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = do + 1
b9:
	dp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	aB = bX
	dr = a8
	ds = b + 168
	dt = 2
	goto bD
k:
	C = j
	D = 0
	b9 = bj
	aH = bk
	goto aF
at:
	bj = 2183
	bk = eU
	goto k
l:
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d6 {
		ah = ac
		ai = ad
		aj = ae
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d7
	if d7 != 0 {
		ah = ac
		ai = ad
		aj = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = ac
	ai = ad
	aj = ae
	goto d
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto aJ
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	iG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	A = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if A == b2 {
		dP = b2
		goto cb
	}
	aE = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	if aE != 0 {
		goto cc
	}
	dP = 1
cb:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto aK
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	iH = Fn1263(m)
	a = m.M
	if iH != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	dS = m.G1
	if A != 0 {
		goto ce
	}
	dT = 26280
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	iI = m.G39
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, dS+49410, b+64)
	a = m.M
cd:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	if A == bc {
		eU = bc
		goto at
	}
	bd = bc
cg:
	b4 = 2183
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		bj = b4
		bk = bd
		goto k
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		bj = b4
		bk = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bj = b4
	bk = bd
	goto k
aL:
	ab = f
	ac = j
	ad = 0
	ae = 2183
	goto l
bF:
	s = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if s != 0 {
		goto ca
	}
	goto aL
ch:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ + 1
ci:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		b0 = aD
		b1 = bb
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	b0 = aD
	b1 = bb
	goto av
au:
	if aC < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iz = m.G1
	iA = m.G39
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+98481, b+32)
	a = m.M
	goto aL
bE:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dF == 2 {
		goto ch
	}
	aC = dF
	goto au
cj:
	bZ = 0
	dG = 2183
	if !(bZ <= aC) {
		ab = f
		ac = j
		ad = bZ
		ae = dG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dH = m.G1
	if aC == 1 {
		goto ck
	}
	dI = 26280
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH + dI
	iD = m.G39
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, dH+49410, b+48)
	a = m.M
	ab = f
	ac = j
	ad = bZ
	ae = dG
	goto l
ck:
	dI = 99017
	goto cl
cm:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		d = aE
		e = A
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		d = aE
		e = A
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aE
	e = A
	goto v
cc:
	iL = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iM = Fn1266(m, iL, 2)
	a = m.M
	if -1 < iM {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bd = s
	goto cg
ce:
	dT = 99017
	goto cf
ay:
	iS = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= iS {
		goto j
	}
	d4 = 2184
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 == 0 {
		ah = d
		ai = e
		aj = d4
		goto d
	}
	ab = d5
	ac = d
	ad = e
	ae = d4
	goto l
bI:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, iR, b+168, int32(-2147483646), int32(0))
	a = m.M
	if bf == 0 {
		ah = d
		ai = e
		aj = 2184
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d2 {
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d3
	if d3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto j
bK:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bL
	}
	k = d8
	l = c
	n = d
	o = e
	p = 2192
	goto a
aA:
	if q == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if U == 0 {
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto G
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if r == 0 {
		y = c
		W = d
		X = e
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eS {
		y = c
		W = d
		X = e
		goto c
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	if eT != 0 {
		y = c
		W = d
		X = e
		goto c
	}
	hO = c
	hP = d
	hQ = e
	goto ap
bM:
	i0 = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	u = i0
	goto bN
bO:
	ed = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[67])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[71])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b6, i2)
	a = m.M
	if aF == 0 {
		goto cn
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		B = aF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee + 1
	B = aF
aM:
	i6 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[74])))
	i7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ei == 0 {
		goto co
	}
	i8 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, B, eh)
	a = m.M
	v = i8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if v != 0 {
		goto cq
	}
	k = B
	l = c
	n = d
	o = e
	p = 2193
	goto a
cn:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aN
	}
	i3 = m.G8
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ef, i4)
	a = m.M
	if i5 != 0 {
		goto cr
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
	goto a
aN:
	eg = Fn1012(m, b6)
	a = m.M
	if eg != 0 {
		B = eg
		goto aM
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
co:
	i9 = m.Env.PyObject_GetAttr(m, B, eh)
	a = m.M
	v = i9
	goto cp
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aO
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	ja = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[75])))
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	O = m.Env.PyObject_VectorcallMethod(m, jc, b+168, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < em {
		goto aP
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = en
	if en != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	eo = 2194
	if O == 0 {
		k = 0
		l = c
		n = d
		o = e
		p = eo
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jd = m.G15
	if ep == jd {
		goto ct
	}
	je = m.G5
	if O != je {
		eq = m.G1
		jf = *(*int32)(unsafe.Add(a, uint32(ep)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eq + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf
		jg = m.G26
		jh = *(*int32)(unsafe.Add(a, uint32(jg)))
		ji = m.Env.PyErr_Format(m, jh, eq+26051, b+16)
		a = m.M
		k = O
		l = c
		n = d
		o = e
		p = eo
		goto a
	}
ct:
	jj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jk = m.G32
	if jj == jk {
		goto cu
	}
	ev = -2147483647
	ag = 0
	ew = az
	aG = v
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	w = Fn1001(m, aG, ew, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	if ag == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto aQ
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto aR
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	if w != 0 {
		goto cw
	}
	k = eD
	l = c
	n = d
	o = e
	p = 2193
	goto a
cu:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < er {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = er + 1
cx:
	es = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < es {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = es + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	ev = 2
	ag = b7
	ew = b + 168
	aG = bg
	goto cv
cw:
	jl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jm = m.G22
	if jl != jm {
		goto cz
	}
	eE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eE <= bh {
		goto aT
	}
	if bh <= eE>>1 {
		goto aT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eF + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh + 1
	jn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(jn+bh<<2))) = w
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eK {
		goto aU
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eL
	if eL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eM {
		goto aV
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eN
	if eN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto aA
cz:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	eH = 0
	bi = m.Env.PyObject_VectorcallMethod(m, jq, b+168, int32(-2147483646), eH)
	a = m.M
	if bi != 0 {
		goto cB
	}
	k = eH
	l = c
	n = d
	o = e
	p = 2193
	goto a
aT:
	eG = 0
	jo = m.Env.PyList_Append(m, u, w)
	a = m.M
	if eG <= jo {
		goto m
	}
	k = eG
	l = c
	n = d
	o = e
	p = 2193
	goto a
cB:
	eI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto m
b2:
	ak = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2 + 1
cC:
	al = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	if al == 0 {
		E = 0
		g = ak
		goto E
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		E = al
		g = ak
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e3 + 1
	E = al
	g = ak
	goto E
aW:
	k = 0
	l = c
	n = C
	o = D
	p = 2185
	goto a
b3:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cD
	}
	jt = m.G8
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, e6, ju)
	a = m.M
	if jv == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	e7 = Fn1012(m, cb)
	a = m.M
	if e7 == 0 {
		goto aW
	}
	F = e7
	goto aG
b4:
	jz = m.Env.PyObject_GetAttr(m, F, e8)
	a = m.M
	h = jz
	goto b5
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto aX
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	if g == h {
		bn = 1
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+84))
	if -1 < jB {
		goto J
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if jC&64 == 0 {
		goto J
	}
	jD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jD)+84))
	if -1 < fc {
		goto aY
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if jE&64 == 0 {
		goto aY
	}
	fd = 1
	if g == h {
		aJ = fd
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cc == 0 {
		goto cE
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if 1 <= fe {
		goto cF
	}
	fi = 0
cG:
	bn = fi
I:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fq {
		goto aZ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fr
	if fr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aZ:
	if P == 0 {
		goto a0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if jN == E {
		goto a0
	}
	jO = m.Env.PyException_SetTraceback(m, P, E)
	a = m.M
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = P
	if bo == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if E == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if bn == aL {
		k = aL
		l = c
		n = C
		o = D
		p = b9
		goto a
	}
	fy = m.G1
	Fn1009(m, fy+67897, b9, fy+2354)
	a = m.M
	Fn1169(m, N, b+156, b+164, b+160)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fz {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fz + 1
cH:
	fA = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[67])))
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[77])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jP, cn, jQ)
	a = m.M
	if aM == 0 {
		goto cI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fB {
		H = aM
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fB + 1
	H = aM
a1:
	jU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jV = m.G32
	if jU == jV {
		goto cJ
	}
	an = 0
	aN = H
	fI = -2147483647
	fJ = az
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	V = Fn1001(m, aN, fJ, fI)
	a = m.M
	if an == 0 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto N
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fM {
		goto a2
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fN
	if fN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	bp = 0
	if V == bp {
		g2 = bp
		goto a3
	}
	if D == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	fQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[67])))
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[78])))
	jX = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jW, cq, jX)
	a = m.M
	if aO == 0 {
		goto cL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fR {
		I = aO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fR + 1
	I = aO
a4:
	j1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cM
	}
	ao = 0
	aP = I
	fY = -2147483647
	fZ = az
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	Q = Fn1001(m, aP, fZ, fY)
	a = m.M
	if ao == 0 {
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f0 {
		goto P
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	aQ = 0
	if Q == aQ {
		cB = aQ
		goto Q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto a6
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	j3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[69])))
	j4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if f7 == 0 {
		goto cO
	}
	j5 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, Q, f6)
	a = m.M
	i = j5
cP:
	if i != 0 {
		goto cQ
	}
	ct = 0
	aT = ct
	aU = 2188
	aV = aQ
	aW = ct
	aX = ct
n:
	ar = aT
	cE = Q
	cF = V
	cG = aU
	as = aV
	at = aW
	au = aX
a7:
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	if ar == bx {
		goto R
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g3 {
		goto R
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g4
	if g4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	if as == 0 {
		goto S
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g5 {
		goto S
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	if at == 0 {
		goto T
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g7 {
		goto T
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g8
	if g8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	if au == 0 {
		goto U
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto U
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	hb = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	K = *(*int32)(unsafe.Add(a, uint32(hb)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(hb))) = cH
	if K == cH {
		goto cR
	}
	kx = m.G5
	if K != kx {
		goto cS
	}
cR:
	if K == 0 {
		goto V
	}
	hc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hc {
		goto V
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hd
	if hd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	hg = 0
	hh = cH
	a0 = hg
	a1 = hg
cT:
	Fn1169(m, aY, b+152, b+148, b+144)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hi {
		goto a8
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hj
	if hj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	hk = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	by = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hh
	if by == 0 {
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto W
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hm
	if hm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	if a1 == 0 {
		goto X
	}
	hn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hn {
		goto X
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ho
	if ho != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
X:
	if a0 == 0 {
		goto Y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hp {
		goto Y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hq
	if hq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == 0 {
		goto a9
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if ky == av {
		goto a9
	}
	kz = m.Env.PyException_SetTraceback(m, bA, av)
	a = m.M
a9:
	bB = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = bA
	if bB == 0 {
		goto Z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hr {
		goto Z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs
	if hs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Z:
	if bz == 0 {
		goto aa
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ht {
		goto aa
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hu
	if hu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aa:
	if av == 0 {
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hv {
		goto ab
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hw
	if hw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	k = bC
	l = cE
	n = C
	o = cF
	p = cG
	goto a
J:
	jM = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bn = jM
	goto I
aY:
	if fc&67108864 == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cg {
		goto cU
	}
	cm = 0
ba:
	bn = cm
	goto I
e:
	fi = aJ
	goto cG
cE:
	cf = g
cV:
	if cf == 0 {
		goto cW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if fh != h {
		cf = fh
		goto cV
	}
	aJ = fd
	goto e
cF:
	cd = cc + 16
	ce = fe + -1
cX:
	ff = *(*int32)(unsafe.Add(a, uint32(cd)))
	fg = base.B2i32(ff == h)
	if ff == h {
		aJ = fg
		goto e
	}
	if ce != 0 {
		cd = cd + 4
		ce = ce + -1
		goto cX
	}
	aJ = fg
	goto e
cW:
	jF = m.G30
	aJ = base.B2i32(h == jF)
	goto e
cU:
	ch = h + 16
	fj = cg
cY:
	jG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == jG {
		goto cZ
	}
	fk = fj + -1
	if fk != 0 {
		ch = ch + 4
		fj = fk
		goto cY
	}
	ci = 0
c0:
	am = *(*int32)(unsafe.Add(a, uint32(h+16+ci<<2)))
	jH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+84))
	if -1 < jI {
		goto f
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if jJ&64 == 0 {
		goto f
	}
	bm = 1
	if g == am {
		aK = bm
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cj == 0 {
		goto c1
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if fl < 1 {
		goto f
	}
	ck = cj + 16
	fm = fl
c2:
	jK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jK == am {
		aK = bm
		goto g
	}
	fn = fm + -1
	if fn == 0 {
		goto f
	}
	ck = ck + 4
	fm = fn
	goto c2
cZ:
	cm = 1
	goto ba
g:
	cm = aK
	goto ba
c3:
	aK = 0
	goto g
f:
	fp = ci + 1
	if fp != cg {
		ci = fp
		goto c0
	}
	goto c3
c1:
	cl = g
c4:
	if cl == 0 {
		goto c5
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if fo != am {
		cl = fo
		goto c4
	}
	aK = bm
	goto g
c5:
	jL = m.G30
	if am == jL {
		aK = bm
		goto g
	}
	goto f
a3:
	cD = 0
	ar = cD
	cE = c
	cF = D
	cG = 2186
	as = g2
	at = cD
	au = cD
	goto a7
bb:
	g2 = 0
	goto a3
cI:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c6
	}
	jR = m.G8
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fC, jS)
	a = m.M
	if jT == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fD = Fn1012(m, cn)
	a = m.M
	if fD == 0 {
		goto bb
	}
	H = fD
	goto a1
cJ:
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fE + 1
c7:
	fF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fF + 1
c8:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto bc
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	an = cp
	aN = co
	fI = 2
	fJ = b + 168
	goto cK
Q:
	cC = 0
	ar = cC
	cE = c
	cF = V
	cG = 2187
	as = cB
	at = cC
	au = cC
	goto a7
cL:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto c9
	}
	jY = m.G8
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fS, jZ)
	a = m.M
	if j0 == 0 {
		cB = bp
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fT = Fn1012(m, cq)
	a = m.M
	if fT == 0 {
		cB = bp
		goto Q
	}
	I = fT
	goto a4
cM:
	cr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fU {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fU + 1
da:
	fV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fV {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fV + 1
db:
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		goto bd
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	ao = cs
	aP = cr
	fY = 2
	fZ = b + 168
	goto cN
cO:
	j6 = m.Env.PyObject_GetAttr(m, Q, f6)
	a = m.M
	i = j6
	goto cP
cQ:
	f8 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[67])))
	cu = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[71])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, j7, cu, j8)
	a = m.M
	if aR == 0 {
		goto dc
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f9 {
		J = aR
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f9 + 1
	J = aR
be:
	kc = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[74])))
	kd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if gd == 0 {
		goto dd
	}
	ke = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, J, gc)
	a = m.M
	t = ke
de:
	bq = 2189
	if t == 0 {
		cy = J
		cz = bq
		cA = aQ
		goto ac
	}
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto bf
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gf
	if gf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	kg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[79])))
	gg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gg + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	cv = 0
	R = m.Env.PyObject_VectorcallMethod(m, ki, b+168, int32(-2147483646), cv)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto bg
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gi
	if gi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	if R != 0 {
		goto dg
	}
	aT = 0
	aU = bq
	aV = t
	aW = i
	aX = cv
	goto n
ac:
	aT = cy
	aU = cz
	aV = cA
	aW = i
	aX = 0
	goto n
bh:
	cy = 0
	cz = 2189
	cA = aQ
	goto ac
dc:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto dh
	}
	j9 = m.G8
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, ga, ka)
	a = m.M
	if kb == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	gb = Fn1012(m, cu)
	a = m.M
	if gb == 0 {
		goto bh
	}
	J = gb
	goto be
dd:
	kf = m.Env.PyObject_GetAttr(m, J, gc)
	a = m.M
	t = kf
	goto de
dg:
	gj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G15
	if gj == kj {
		goto di
	}
	kk = m.G5
	if R != kk {
		gk = m.G1
		kl = *(*int32)(unsafe.Add(a, uint32(gj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gk + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kl
		km = m.G26
		kn = *(*int32)(unsafe.Add(a, uint32(km)))
		ko = m.Env.PyErr_Format(m, kn, gk+26051, b)
		a = m.M
		aT = R
		aU = bq
		aV = t
		aW = i
		aX = cv
		goto n
	}
di:
	kp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kq = m.G32
	if kp == kq {
		goto dj
	}
	aS = t
	aq = 0
	gq = -2147483647
	gr = az
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	x = Fn1001(m, aS, gr, gq)
	a = m.M
	if aq == 0 {
		goto ad
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gs {
		goto ad
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt
	if gt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto bi
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	gw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gw {
		goto bj
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gx
	if gx != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bj:
	if x != 0 {
		goto dl
	}
	gy = 0
	cy = gy
	cz = bq
	cA = gy
	goto ac
dj:
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gl + 1
dm:
	gm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gm {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gm + 1
dn:
	gn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gn {
		goto bk
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gp
	if gp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bk:
	aS = cw
	aq = cx
	gq = 2
	gr = b + 168
	goto dk
dl:
	kr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ks = m.G22
	if kr != ks {
		goto do
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gz <= br {
		goto bl
	}
	if br <= gz>>1 {
		goto bl
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gA + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = br + 1
	kt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(kt+br<<2))) = x
o:
	gG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gG {
		goto bm
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gH
	if gH != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bm:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gI {
		goto bn
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gJ
	if gJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bn:
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bo:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bt == 0 {
		goto ae
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gM {
		goto ae
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gN
	if gN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ae:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gO
	bu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bu == gO {
		goto af
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gP {
		goto af
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gQ
	if gQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
af:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gR
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv == gR {
		goto ag
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gS {
		goto ag
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gT
	if gT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ag:
	gU = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = U
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gV
	if bw == gV {
		goto ah
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		goto ah
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	if q == 0 {
		goto ai
	}
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto ai
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	if gZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if r == 0 {
		goto bp
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bp
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g1
	if g1 == 0 {
		hO = Q
		hP = C
		hQ = V
		goto ap
	}
	y = Q
	W = C
	X = V
	goto c
dq:
	gE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gE {
		goto o
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gF
	if gF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto o
bq:
	aT = 0
	aU = 2188
	aV = gD
	aW = i
	aX = x
	goto n
do:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	gC = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kw, b+168, int32(-2147483646), gC)
	a = m.M
	if bs != 0 {
		goto dq
	}
	gD = gC
	goto bq
bl:
	gB = 0
	ku = m.Env.PyList_Append(m, i, x)
	a = m.M
	if ku < gB {
		gD = gB
		goto bq
	}
	goto o
bp:
	y = Q
	W = C
	X = V
	goto c
cS:
	cI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	he = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < he {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = he + 1
dr:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aZ != 0 {
		goto ds
	}
	cJ = 0
br:
	hh = K
	a0 = cJ
	a1 = cI
	goto cT
ds:
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		cJ = aZ
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf + 1
	cJ = aZ
	goto br
bv:
	kA = *(*int32)(unsafe.Add(a, uint32(bE)))
	cM = kA
	hT = 0
	cN = bE
	hU = cK
	hV = cL
	goto an
bu:
	hS = hR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	cM = hS
	hT = y
	cN = y
	hU = W
	hV = X
	goto an
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bu, eh, aS, aT, bv, aU, bw, aV, ei, ej, bx, ek, by, el int32
	var bz, aW, em, aw, en, eo, ep, ax, bA, bB, ay, bC, aX, aY, bD, eq int32
	var bE, er, bF, p, E, aZ, bG, es, z, bH, Y, et, bI, bJ, bK, eu int32
	var ev, ew, az, bL, bM, bN, bO, bP, ex, ey, d, bQ, bR, ez, bS, a0 int32
	var bT, bU, bV, eA, eB, a1, a2, e, eC, bW, eD, eE, eF, eG, eH, bX int32
	var bY, bZ, F, b0, eI, a3, b1, eJ, eK, a4, h, ac, ad, ae, eL, a5 int32
	var G, eM, b2, a6, b3, a7, b4, eN, H, t, q, b5, w, b6, b7, eO int32
	var eP, I, b8, a8, b9, ca, cb, cc, cd, eQ, eR, eS, a9, eT, eU, ce int32
	var eV, cf, eW, eX, eY, eZ, Z, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var x, A, aA, cp, e0, i, e1, J, e2, v, e3, e4, e5, af, ba, bb int32
	var cq, cr, bc, bd, cs, be, e6, bf, ct, e7, cu, bg, cv, bh, bi, cw int32
	var cx, bj, cy, e8, u, aB, e9, fa, cz, cA, ag, ah, cB, aC, cC, cD int32
	var cE, cF, fb, cG, cH, aD, cI, cJ, cK, aE, cL, cM, cN, aF, cO, cP int32
	var cQ, aG, cR, cS, cT, cU, cV, fc, fd, cW, cX, fe, cY, ff, cZ, c0 int32
	var fg, c1, c2, c3, c4, c5, f, g, B, C, c, K, fh, bk, L, fi int32
	var c6, bl, c7, bm, c8, fj, N, r, s, c9, fk, aa, da, fl, fm, db int32
	var O, dc, dd, fn, de, df, dg, dh, di, dj, dk, dl, dm, dn, fo, ab int32
	var bn, fp, fq, bo, do, dp, fr, aH, dq, dr, ds, aI, dt, du, bp, ai int32
	var fs, P, D, ft, dv, fu, fv, fw, fx, fy, bq, dw, br, dx, fz, dy int32
	var bs, dz, fA, fB, bt, fC, aJ, dA, aK, dB, dC, dD, dE, aL, dF, dG int32
	var dH, dI, dJ, dK, dL, aM, dM, dN, dO, dP, aj, ak, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j, k, l, n, o, aN, dY, dZ, aO, d0, d1, al int32
	var am, an, ao, ap, aP, d2, d3, fD, Q, R, S, T, aq, ar, as, at int32
	var d4, d5, U, y, V, W, X, d6, d7, d8, d9, ea, eb, aQ, ec, ed int32
	var aR, ee, ef, au, av int32
	var fE int64
	_, _, _ = ep, et, ew
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bu = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	fE = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	if l3 == 0 {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 11616
	et = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto am
	}
	bI = Y + 7019
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto ao
	}
	bJ = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto aq
	}
	bK = Y + 26280
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	eu = m.G26
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, Y+98397, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	bN = m.G1
	Fn2814(m, bN+11594, 925, bN+3024)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 96
	return av
h:
	if U == 0 {
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto o
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto p
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if aQ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if aR == 0 {
		au = y
		av = V
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		au = y
		av = V
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef
	if ef != 0 {
		au = y
		av = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	au = y
	av = V
	goto g
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = aq
	y = b
	V = ar
	W = as
	X = at
	goto h
d:
	if z == 0 {
		U = Q
		y = b
		V = R
		W = S
		X = T
		goto h
	}
	aq = Q
	ar = R
	as = S
	at = T
	goto s
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	fD = m.G1
	Fn2814(m, fD+11594, ap, al)
	a = m.M
	Q = am
	R = 0
	S = an
	T = ao
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bP = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	d = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ez = m.G1
	bS = ez + 3024
	if d != 0 {
		goto au
	}
	a0 = 0
	j = bS
	k = a0
	l = a0
	n = a0
	o = 933
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	al = j
	am = k
	an = l
	ao = n
	ap = o
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[84])))
	z = Fn2806(m, es, b+76, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto as
	}
	bH = 0
	al = bG + 3024
	am = bH
	an = aZ
	ao = bH
	ap = 932
	goto e
T:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto X
	case 1:
		goto av
	default:
		goto al
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
U:
	aV = 0
	ei = m.G1
	ej = Fn2916(m, l3, l1+l2<<2, b+72, aV, b+64, l2, aS, ei+11616, aV)
	a = m.M
	if ej < aV {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx != 0 {
		aW = bx
		goto aw
	}
	ek = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < by {
		goto ax
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	aW = bz
aw:
	if l2 != 0 {
		p = aW
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if em != 0 {
		p = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 11616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 99017
	en = m.G26
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aw+98397, b+32)
	a = m.M
	goto m
V:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto U
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bv + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aX != 0 {
		p = aX
		goto i
	}
	eq = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto aB
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
aB:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	p = bF
	goto i
av:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	aX = ay
	goto X
am:
	bI = Y + 7679
	goto an
ao:
	bJ = 1
	goto ap
aq:
	bK = Y + 99017
	goto ar
au:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if d != z {
		goto aD
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if bV <= 1073741823 {
		goto aE
	}
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&4 != 0 {
		goto aF
	}
	a1 = 0
	f = a1
	g = a1
	B = bT
	C = a1
	c = d
c:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bk = fh
aG:
	L = *(*int32)(unsafe.Add(a, uint32(bk)))
	if L == 0 {
		goto aH
	}
	fi = m.G5
	if L != fi {
		goto aI
	}
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c6 != 0 {
		bk = c6
		goto aG
	}
	bl = 0
	N = bl
	r = bl
	s = bl
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		aa = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = fk
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	da = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[86])))
	db = 0
	O = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if aa == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	fn = m.G1
	if O == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if r == dg {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		ab = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = fo
aM:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[87])))
	bo = m.Env.PyObject_VectorcallMethod(m, fq, b+72, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	if ab == bn {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fr = m.G1
	if bo != 0 {
		goto aN
	}
	j = fr + 3024
	k = c
	l = f
	n = g
	o = 953
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = bV + 1
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
Z:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	j = dS
	k = dT
	l = dU
	n = dV
	o = dW
	goto b
aF:
	a2 = 0
	e = Fn2930(m, d, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	eC = m.G1
	bW = 938
	if e == 0 {
		j = eC + 3024
		k = d
		l = a2
		n = 0
		o = bW
		goto b
	}
	eD = m.G33
	if e == eD {
		goto aa
	}
	eE = m.G34
	if e == eE {
		goto aa
	}
	eF = m.G5
	if e != eF {
		goto aO
	}
aa:
	eG = m.G33
	bZ = base.B2i32(e == eG)
aP:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ != 0 {
		goto aQ
	}
	if 1073741823 < F {
		goto ab
	}
	b0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[85])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		a4 = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[85])))
	a4 = eK
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	h = a4
j:
	if d != 0 {
		goto aS
	}
	ac = 933
aT:
	if d != 0 {
		goto aU
	}
	ad = bS
aV:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	a5 = eL
aW:
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	if G == 0 {
		goto aX
	}
	eM = m.G5
	if G != eM {
		goto aY
	}
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b2 != 0 {
		a5 = b2
		goto aW
	}
	a6 = 0
	H = a6
	t = a6
	q = a6
aZ:
	b5 = 0
	w = Fn2930(m, d, 2, b5)
	a = m.M
	if w != 0 {
		goto a0
	}
	x = 0
	A = 943
ac:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cp == aA {
		i = b5
		goto a1
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	i = e0
a1:
	e1 = m.G55
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = m.G59
	if i == J {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	if i == v {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+84))
	if -1 < e4 {
		goto ad
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e5&64 == 0 {
		goto ad
	}
	if J == 0 {
		goto a2
	}
	af = 1
	if i == J {
		u = af
		goto a
	}
	if i == v {
		u = af
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto a3
	}
	bb = i
a4:
	if bb == 0 {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cq != J {
		bb = cq
		goto a4
	}
	u = af
a:
	aB = u
B:
	cz = aB
a6:
	if cz == 0 {
		ah = A
		goto a7
	}
A:
	cA = m.G1
	Fn2814(m, cA+11594, A, cA+3024)
	a = m.M
	Fn2927(m, ae, b+92, b+84, b+88)
	a = m.M
	ag = Fn2930(m, d, 2, 0)
	a = m.M
	if ag != 0 {
		goto a8
	}
	ah = 946
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = H
	if aC == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	fb = m.G1
	if t != 0 {
		goto a9
	}
	j = fb + 3024
	k = d
	l = x
	n = h
	o = ah
	goto b
aO:
	eH = m.G1
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aP
	}
	j = eH + 3024
	k = d
	l = bX
	n = 0
	o = bW
	goto b
aQ:
	if !(F < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if F == 1073741823 {
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		h = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto j
aS:
	ac = 0
	goto aT
aU:
	ad = 0
	goto aV
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b3 + 1
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
bb:
	eN = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	t = eN
	q = a7
	goto aZ
ae:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = c2
	g = h
	B = c3
	C = c4
	c = c5
	goto c
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 + 1
bc:
	b7 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	I = m.Env.PyObject_VectorcallMethod(m, eP, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b8 < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
E:
	if I != 0 {
		goto be
	}
	x = 0
	A = 943
	goto ac
bd:
	a8 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = a8
bg:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto E
bf:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9
	goto bg
be:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = b + 76
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[89])))
	eS = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eR != a9 {
		goto bh
	}
	ce = 24
bi:
	eV = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(eV+ce)))
	if cf == 0 {
		goto af
	}
	eW = m.G15
	eX = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, eW, cd, -2147483646, 0)
	a = m.M
	Z = eX
bj:
	if Z != 0 {
		goto bk
	}
	x = I
	A = 944
	goto ac
af:
	eY = m.G15
	eZ = m.Env.PyObject_VectorcallDict(m, eY, cd, int32(-2147483646), int32(0))
	a = m.M
	Z = eZ
	goto bj
bh:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+85)))
	if eT&8 == 0 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ce = eU
	goto bi
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if q == ci {
		goto F
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if t == 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	c2 = I
	c3 = ac
	c4 = ad
	c5 = Z
	goto ae
a9:
	ff = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cZ <= 1073741823 {
		goto bl
	}
	j = ff + 3024
	k = d
	l = x
	n = h
	o = ah
	goto b
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = H
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aG == cR {
		goto K
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if q == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	fc = m.G1
	if t != 0 {
		goto bm
	}
	f = x
	g = h
	B = A
	C = fc + 3024
	c = ag
	goto c
ad:
	e9 = m.Env.PyErr_GivenExceptionMatches(m, i, J)
	a = m.M
	if e9 != 0 {
		goto A
	}
	fa = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	cz = fa
	goto a6
a2:
	cu = 1
	if i == v {
		u = cu
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cv {
		goto bo
	}
	aB = 0
	goto B
a5:
	e6 = m.G30
	if J == e6 {
		u = af
		goto a
	}
	bf = i
bp:
	if bf == 0 {
		goto bq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if ct != v {
		bf = ct
		goto bp
	}
	u = af
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cr) {
		aB = 0
		goto B
	}
	bc = ba + 16
	bd = cr + -1
br:
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cs == J) | base.B2i32(cs == v)
	if be != 0 {
		u = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto br
	}
	u = be
	goto a
bq:
	e7 = m.G30
	aB = base.B2i32(v == e7)
	goto B
bn:
	bj = i
bs:
	if bj == 0 {
		goto bt
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cy != v {
		bj = cy
		goto bs
	}
	u = cu
	goto a
bo:
	bh = bg + 16
	bi = cv + -1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	cx = base.B2i32(cw == v)
	if cw == v {
		u = cx
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bu
	}
	u = cx
	goto a
bt:
	e8 = m.G30
	u = base.B2i32(v == e8)
	goto a
bm:
	fd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(cW <= 1073741823) {
		f = x
		g = h
		B = A
		C = fd + 3024
		c = ag
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	fe = m.G1
	cY = fe + 3024
	if cX == 0 {
		c2 = x
		c3 = A
		c4 = cY
		c5 = ag
		goto ae
	}
	f = x
	g = h
	B = A
	C = cY
	c = ag
	goto c
bl:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	fg = m.G1
	c1 = fg + 3024
	if c0 != 0 {
		j = c1
		k = d
		l = x
		n = h
		o = ah
		goto b
	}
	dS = c1
	dT = d
	dU = x
	dV = h
	dW = ah
	dX = t
	goto Z
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 + 1
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bw:
	fj = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	r = bm
	s = fj
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Q = c
	R = bo
	S = f
	T = g
	goto d
aL:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	ai = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fs = m.G59
	if ai == bp {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	if P != D {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	aK = ai
by:
	dB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = N
	if aL == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if r == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if s != 0 {
		goto bA
	}
	Q = c
	R = p
	S = f
	T = g
	goto d
k:
	dL = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	if aM == 0 {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if O != 0 {
		goto bB
	}
	aj = 949
bC:
	if O != 0 {
		goto bD
	}
	ak = fn + 3024
bE:
	if s != 0 {
		goto bF
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if dv&67108864 == 0 {
		goto bG
	}
	fu = Fn2926(m, P, D)
	a = m.M
	bt = fu
ai:
	if bt == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aJ = fC
aj:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = dA
	if aJ == dA {
		goto O
	}
	aK = aJ
	goto by
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto l
	}
	if -1 < dv {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fx&1073741824 == 0 {
		goto l
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fy&64 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bq == 0 {
		goto bH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dw < 1 {
		goto k
	}
	br = bq + 16
	dx = dw
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	if fz == D {
		aJ = ai
		goto aj
	}
	dy = dx + -1
	if dy == 0 {
		goto k
	}
	br = br + 4
	dx = dy
	goto bI
l:
	fB = m.Env.PyErr_GivenExceptionMatches(m, P, D)
	a = m.M
	bt = fB
	goto ai
bH:
	bs = P
bJ:
	if bs == 0 {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dz != D {
		bs = dz
		goto bJ
	}
	aJ = ai
	goto aj
bK:
	fA = m.G30
	bt = base.B2i32(D == fA)
	goto ai
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dJ <= 1073741823) {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = c
	R = p
	S = f
	T = g
	goto d
bB:
	aj = B
	goto bC
bD:
	ak = C
	goto bE
bF:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dQ <= 1073741823) {
		j = ak
		k = c
		l = f
		n = g
		o = aj
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR == 0 {
		dS = ak
		dT = c
		dU = f
		dV = g
		dW = aj
		dX = s
		goto Z
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
}
func Fn3592(m *base.Module, l0 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[90]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[91]))) = aR
	ba = 0
	if aR != 0 {
		goto aK
	}
	d = ba
	c = 1
a:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[90])))
	if kP == 0 {
		goto aL
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[91])))
	if d^1|base.B2i32(kR == 0) != 0 {
		goto e
	}
	kS = m.G1
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[92])))
	if aN == 0 {
		goto h
	}
	kT = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[93])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[91])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[90])))
	if a9 == 0 {
		goto f
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[90]))) = 0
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
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[90])))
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
	m.Env.PyErr_SetString(m, gN, gL+91838)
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
	ck = m.Env.PyImport_AddModuleRef(m, cj+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94]))) = ck
	if ck == 0 {
		d = ba
		c = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[95]))) = cm
	if cm == 0 {
		d = ba
		c = 1
		goto a
	}
	cn = 0
	bb = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[90])))
	gP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[94])))
	gQ = m.Env.PyObject_SetAttrString(m, gO, bb+79331, gP)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd + 13180
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 50919
	cp = b + 32
	gS = m.Env.PyOS_snprintf(m, cp, int32(200), bd+70480, b)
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
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[96]))) = cs
	if cs == 0 {
		d = cr
		c = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+99017, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[97]))) = cv
	if cv == 0 {
		d = ct
		c = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+99017, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[98]))) = cy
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
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+275504+bg))))
	ad = cA
	aT = gW | 65280
	s = bg + 1
aX:
	if aT&1 == 0 {
		goto aY
	}
	gX = m.G1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+275504+s))))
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
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+275328+aX))))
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
	cD = gZ + 275504 + s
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
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+275504+s+2))))
	bi = s + 3
	aU = g1
	bj = aL<<7&16256 + bh
	goto s
a1:
	kL = m.G1
	kM = m.G6
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	m.Env.PyErr_SetString(m, kN, kL+69012)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+907044+bo)))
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
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[99])))
	if ha == 0 {
		goto a8
	}
	bp = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[90])))
	hc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	hd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[101])))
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
	hg = m.Env.PyDict_GetItemString(m, bq, hf+13180)
	a = m.M
	if hg != 0 {
		goto a9
	}
	cN = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[90])))
	hi = m.Env.PyDict_SetItemString(m, bq, cN+13180, hh)
	a = m.M
	if hi < 0 {
		goto g
	}
a9:
	br = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[103])))
	hl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[104])))
	t = Fn3593(m, hk, b+32, hl)
	a = m.M
	if t == 0 {
		goto g
	}
	cO = 1
	hm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[102])))
	ae = Fn3594(m, t, cP)
	a = m.M
	if ae == 0 {
		h = cO
		i = t
		goto c
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[91])))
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
	hq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	j = 1
	hr = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[103])))
	hs = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	u = Fn3593(m, hr, b+32, hs)
	a = m.M
	if u != 0 {
		goto ba
	}
	d = j
	c = 2
	goto a
a3:
	g5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g5+907044+aX+24))) = aZ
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
	cV = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[105])))
	af = Fn3594(m, u, cV)
	a = m.M
	if af == 0 {
		h = cU
		i = u
		goto c
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[91])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[103])))
	hz = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[104])))
	v = Fn3593(m, hy, b+32, hz)
	a = m.M
	if v == 0 {
		d = j
		c = 3
		goto a
	}
	c0 = 3
	hA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[106])))
	ag = Fn3594(m, v, c1)
	a = m.M
	if ag == 0 {
		h = c0
		i = v
		goto c
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[91])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[104])))
	w = Fn3593(m, hF, b+32, hG)
	a = m.M
	if w == 0 {
		d = j
		c = 4
		goto a
	}
	c6 = 4
	hH = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[107])))
	ah = Fn3594(m, w, c7)
	a = m.M
	if ah == 0 {
		h = c6
		i = w
		goto c
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[91])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[103])))
	hN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[104])))
	x = Fn3593(m, hM, b+32, hN)
	a = m.M
	if x == 0 {
		d = j
		c = 7
		goto a
	}
	dc = 7
	hO = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[108])))
	ai = Fn3594(m, x, dd)
	a = m.M
	if ai == 0 {
		h = dc
		i = x
		goto c
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[91])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[103])))
	hU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[104])))
	y = Fn3593(m, hT, b+32, hU)
	a = m.M
	if y == 0 {
		d = j
		c = 8
		goto a
	}
	di = 8
	hV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[109])))
	aj = Fn3594(m, y, dj)
	a = m.M
	if aj == 0 {
		h = di
		i = y
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[91])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[103])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[104])))
	z = Fn3593(m, h0, b+32, h1)
	a = m.M
	if z == 0 {
		d = j
		c = 11
		goto a
	}
	do = 11
	h2 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[110])))
	ak = Fn3594(m, z, dp)
	a = m.M
	if ak == 0 {
		h = do
		i = z
		goto c
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[91])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[103])))
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[104])))
	A = Fn3593(m, h7, b+32, h8)
	a = m.M
	if A == 0 {
		d = j
		c = 12
		goto a
	}
	du = 12
	h9 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[111])))
	al = Fn3594(m, A, dv)
	a = m.M
	if al == 0 {
		h = du
		i = A
		goto c
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[91])))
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
	id = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[103])))
	ig = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	B = Fn3593(m, ie, b+32, ig)
	a = m.M
	if B == 0 {
		d = j
		c = 13
		goto a
	}
	dA = 13
	ih = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[112])))
	am = Fn3594(m, B, dB)
	a = m.M
	if am == 0 {
		h = dA
		i = B
		goto c
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[91])))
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
	il = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[103])))
	in = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104])))
	C = Fn3593(m, im, b+32, in)
	a = m.M
	if C == 0 {
		d = j
		c = 16
		goto a
	}
	dG = 16
	io = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[113])))
	an = Fn3594(m, C, dH)
	a = m.M
	if an == 0 {
		h = dG
		i = C
		goto c
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[91])))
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
	is = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[103])))
	iu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[104])))
	D = Fn3593(m, it, b+32, iu)
	a = m.M
	if D == 0 {
		d = j
		c = 19
		goto a
	}
	dM = 19
	iv = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[114])))
	ao = Fn3594(m, D, dN)
	a = m.M
	if ao == 0 {
		h = dM
		i = D
		goto c
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[91])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[103])))
	iB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[104])))
	E = Fn3593(m, iA, b+32, iB)
	a = m.M
	if E == 0 {
		d = j
		c = 20
		goto a
	}
	dS = 20
	iC = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[115])))
	ap = Fn3594(m, E, dT)
	a = m.M
	if ap == 0 {
		h = dS
		i = E
		goto c
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[91])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[103])))
	iI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[104])))
	F = Fn3593(m, iH, b+32, iI)
	a = m.M
	if F == 0 {
		d = j
		c = 21
		goto a
	}
	dY = 21
	iJ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[116])))
	aq = Fn3594(m, F, dZ)
	a = m.M
	if aq == 0 {
		h = dY
		i = F
		goto c
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[91])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[118])))
	iP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[119])))
	G = Fn3593(m, iO, b+32, iP)
	a = m.M
	if G == 0 {
		d = j
		c = 22
		goto a
	}
	d4 = 22
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[117])))
	ar = Fn3594(m, G, d5)
	a = m.M
	if ar == 0 {
		h = d4
		i = G
		goto c
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[91])))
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
	iU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	iW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[119])))
	H = Fn3593(m, iV, b+32, iW)
	a = m.M
	if H == 0 {
		d = j
		c = 23
		goto a
	}
	ea = 23
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[120])))
	as = Fn3594(m, H, eb)
	a = m.M
	if as == 0 {
		h = ea
		i = H
		goto c
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[91])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[118])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[119])))
	I = Fn3593(m, i2, b+32, i3)
	a = m.M
	if I == 0 {
		d = j
		c = 24
		goto a
	}
	eg = 24
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[121])))
	at = Fn3594(m, I, eh)
	a = m.M
	if at == 0 {
		h = eg
		i = I
		goto c
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[91])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	ja = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[119])))
	J = Fn3593(m, i9, b+32, ja)
	a = m.M
	if J == 0 {
		d = j
		c = 25
		goto a
	}
	em = 25
	jb = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[122])))
	au = Fn3594(m, J, en)
	a = m.M
	if au == 0 {
		h = em
		i = J
		goto c
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[91])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[118])))
	jh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[119])))
	K = Fn3593(m, jg, b+32, jh)
	a = m.M
	if K == 0 {
		d = j
		c = 26
		goto a
	}
	es = 26
	ji = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[123])))
	av = Fn3594(m, K, et)
	a = m.M
	if av == 0 {
		h = es
		i = K
		goto c
	}
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[91])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[118])))
	jo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[119])))
	L = Fn3593(m, jn, b+32, jo)
	a = m.M
	if L == 0 {
		d = j
		c = 27
		goto a
	}
	ey = 27
	jp = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[124])))
	aw = Fn3594(m, L, ez)
	a = m.M
	if aw == 0 {
		h = ey
		i = L
		goto c
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[91])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[118])))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[119])))
	N = Fn3593(m, ju, b+32, jv)
	a = m.M
	if N == 0 {
		d = j
		c = 28
		goto a
	}
	eE = 28
	jw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[125])))
	ax = Fn3594(m, N, eF)
	a = m.M
	if ax == 0 {
		h = eE
		i = N
		goto c
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[91])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[118])))
	jC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[119])))
	O = Fn3593(m, jB, b+32, jC)
	a = m.M
	if O == 0 {
		d = j
		c = 29
		goto a
	}
	eK = 29
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[126])))
	ay = Fn3594(m, O, eL)
	a = m.M
	if ay == 0 {
		h = eK
		i = O
		goto c
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[91])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[118])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[119])))
	P = Fn3593(m, jI, b+32, jJ)
	a = m.M
	if P == 0 {
		d = j
		c = 30
		goto a
	}
	eQ = 30
	jK = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[127])))
	az = Fn3594(m, P, eR)
	a = m.M
	if az == 0 {
		h = eQ
		i = P
		goto c
	}
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[91])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[118])))
	jQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[119])))
	Q = Fn3593(m, jP, b+32, jQ)
	a = m.M
	if Q == 0 {
		d = j
		c = 31
		goto a
	}
	eW = 31
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[128])))
	aA = Fn3594(m, Q, eX)
	a = m.M
	if aA == 0 {
		h = eW
		i = Q
		goto c
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[91])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[118])))
	jX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[119])))
	R = Fn3593(m, jW, b+32, jX)
	a = m.M
	if R == 0 {
		d = j
		c = 32
		goto a
	}
	e2 = 32
	jY = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[129])))
	aB = Fn3594(m, R, e3)
	a = m.M
	if aB == 0 {
		h = e2
		i = R
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[91])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[118])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[119])))
	S = Fn3593(m, j3, b+32, j4)
	a = m.M
	if S == 0 {
		d = j
		c = 33
		goto a
	}
	e8 = 33
	j5 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[130])))
	aC = Fn3594(m, S, e9)
	a = m.M
	if aC == 0 {
		h = e8
		i = S
		goto c
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[91])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[118])))
	kb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119])))
	T = Fn3593(m, ka, b+32, kb)
	a = m.M
	if T == 0 {
		d = j
		c = 34
		goto a
	}
	fe = 34
	kc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[131])))
	aD = Fn3594(m, T, ff)
	a = m.M
	if aD == 0 {
		h = fe
		i = T
		goto c
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[91])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
	ki = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	U = Fn3593(m, kh, b+32, ki)
	a = m.M
	if U == 0 {
		d = j
		c = 35
		goto a
	}
	fk = 35
	kj = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[132])))
	aE = Fn3594(m, U, fl)
	a = m.M
	if aE == 0 {
		h = fk
		i = U
		goto c
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[91])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[118])))
	kp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[119])))
	V = Fn3593(m, ko, b+32, kp)
	a = m.M
	if V == 0 {
		d = j
		c = 36
		goto a
	}
	fq = 36
	kq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[133])))
	aF = Fn3594(m, V, fr)
	a = m.M
	if aF == 0 {
		h = fq
		i = V
		goto c
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[91])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[118])))
	kw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[119])))
	W = Fn3593(m, kv, b+32, kw)
	a = m.M
	if W == 0 {
		d = j
		c = 37
		goto a
	}
	fw = 37
	kx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[134])))
	aG = Fn3594(m, W, fx)
	a = m.M
	if aG == 0 {
		h = fw
		i = W
		goto c
	}
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[91])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	kD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[119])))
	X = Fn3593(m, kC, b+32, kD)
	a = m.M
	if X == 0 {
		d = j
		c = 38
		goto a
	}
	fC = 38
	kE = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[135])))
	aH = Fn3594(m, X, fD)
	a = m.M
	if aH == 0 {
		h = fC
		i = X
		goto c
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[91])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[91])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[136])))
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
	b3 = m.Env.PyCode_NewEmpty(m, f0+3350, f0+13175, c)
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
	m.Env.PyErr_SetString(m, kY, kW+13175)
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
	Z = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[92]))) = a5
	*(*int64)(unsafe.Add(a, uint32(gg)+uint32(_consts[93]))) = 274877906945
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
	f9 = m.Env.PyCode_NewEmpty(m, f8+3350, f8+13175, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[93])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[137]))) = gp
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92]))) = ca
	la = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[93])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[93])))
	gx = lc
bl:
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[93]))) = gx + 1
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
func Fn4679(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4680(m, l0, a, 1)
	return b
}
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d9, jo, b, jp, dh, di, ea, jq, jr, R, cd, js, jt, ju, ce, eb int32
	var a8, ec, cf, ed, jv, ee, ef, a9, jw, cg, jx, jy, jz, eg, eh, jA int32
	var ei, ej, ek, el, em, en, f, eo, jB, dj, jC, ba, ep, eq, jD, jE int32
	var jF, er, F, jG, jH, dk, dl, es, et, eu, ev, ap, bb, ew, ex, ey int32
	var d, ez, eA, eB, eC, eD, l, u, eE, dm, aq, S, eF, jI, eG, jJ int32
	var jK, e, O, jL, eH, bc, ch, bd, dn, g, G, H, C, I, jM, eI int32
	var jN, jO, jP, jQ, k, eJ, jR, jS, eK, eL, ci, eM, jT, do, cj, eN int32
	var jU, eO, dp, eP, eQ, be, jV, jW, jX, jY, dq, eR, eS, eT, jZ, j0 int32
	var j1, ck, eU, cl, eV, dr, eW, eX, eY, ds, eZ, bf, bg, bh, e0, e1 int32
	var r, e2, e3, j2, e4, j3, cm, ar, j4, as, j5, bi, j6, j7, e5, e6 int32
	var e7, e8, e9, fa, i, j, c, fb, fc, fd, fe, ff, fg, fh, j8, dt int32
	var j9, bj, fi, fj, ka, kb, kc, fk, J, kd, ke, du, dv, fl, fm, fn int32
	var fo, T, at, fp, fq, kf, U, fr, n, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, kg, kh, ki, fG, kj, fH, kk, kl int32
	var v, fI, km, fJ, kn, fK, ko, kp, au, kq, kr, co, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, ks, fT, kt, fU, ku, kv, s, fV, kw, fW, kx, fX int32
	var ky, kz, av, kA, kB, cp, fY, fZ, f0, f1, f2, f3, f4, f5, kC, f6 int32
	var kD, f7, kE, kF, t, f8, kG, f9, kH, ga, kI, kJ, aw, gb, kK, kL int32
	var cq, gc, gd, ge, gf, gg, gh, gi, gj, kM, gk, kN, gl, kO, kP, w int32
	var gm, kQ, gn, kR, gp, kS, kT, ax, kU, kV, cr, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, kW, kX, gA, gB, gC, cs, gD, gE, gF, kY, dw int32
	var kZ, bk, gG, gH, k0, k1, k2, gI, K, k3, k4, dx, dy, gJ, gK, gL int32
	var gM, ay, V, gN, gO, k5, W, gP, x, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, k6, k7, g0, g1, g2, g3, g4, ct, k8, g5, k9, cu, cv int32
	var dz, cw, g6, p, cx, bl, y, h, la, lb, g7, lc, dA, g8, dB, g9 int32
	var dC, ha, dD, hb, hc, ld, le, lf, hd, he, lg, lh, li, lj, hf, hg int32
	var hh, lk, dE, ll, bm, hi, hj, lm, ln, lo, hk, D, lp, lq, cy, bn int32
	var hl, hm, hn, ho, lr, hp, dF, ls, hq, hr, X, bo, bp, hs, ht, E int32
	var hu, hv, hw, hx, hy, hz, lt, lu, lv, lw, hA, hB, hC, hD, hE, hF int32
	var lx, hG, ly, hH, lz, lA, q, z, hI, dG, hJ, lB, hK, lC, lD, hL int32
	var cz, hM, lE, hN, lF, lG, lH, dH, cA, hO, hP, hQ, hR, hS, hT, lI int32
	var hU, lJ, hV, lK, lL, az, hW, lM, lN, L, hX, hY, hZ, cB, h0, lO int32
	var h1, h2, Y, lP, lQ, h3, h4, h5, h6, P, h7, h8, lR, bq, lS, lT int32
	var lU, lV, lW, aA, h9, ia, ib, ic, lX, id, br, dI, ie, ig, ih, ii int32
	var ij, ik, il, cC, cD, cE, cF, Z, o, im, in, io, lY, ip, aa, lZ int32
	var l4, iq, cG, ir, l5, is, l6, l7, l8, dJ, cH, it, iu, iv, iw, ix int32
	var iy, iz, bs, iA, iB, iC, iD, iE, iF, iG, iH, bt, bu, bv, bw, dK int32
	var iI, iJ, dL, dM, dN, dO, dP, dQ, A, B, dR, dS, dT, iK, iL, l9 int32
	var ma, mb, mc, md, dU, dV, cI, cJ, cK, aB, cL, cM, cN, cO, cP, cQ int32
	var iM, iN, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, dW, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, iO, iP, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, iQ, iR int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, iS, iT, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, iU, iV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, iW, iX, iY, iZ, i0, aW, aX, aY, aZ, a0, a1 int32
	var b8, a2, a3, a4, a5, a6, a7, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, b9, ca, jj, Q, N, ao, jk int32
	var jl, df, jm, jn, cb, cc int32
	var me, dg int64
	_, _, _, _, _, _, _ = ju, jw, jz, jY, j1, lP, md
	d9 = 0
	jo = m.G0
	b = jo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d9
	jp = m.G1
	me = *(*int64)(unsafe.Add(a, uint32(jp)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = me
	if l3 == d9 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dh < 0 {
		goto b
	}
	if dh == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg + 71768
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg + 99017
	jx = m.G26
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, cg+98397, b+48)
	a = m.M
b:
	en = m.G1
	Fn5664(m, en+71746, 99, en+1996)
	a = m.M
	cb = 0
	cc = b
h:
	m.G0 = cc + 128
	return cb
d:
	jk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jk {
		goto T
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jl
	if jl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	df = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if df == 0 {
		cb = Q
		cc = N
		goto h
	}
	jm = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jm {
		cb = Q
		cc = N
		goto h
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = jn
	if jn != 0 {
		cb = Q
		cc = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	cb = Q
	cc = N
	goto h
e:
	jj = m.G1
	Fn5664(m, jj+71746, b9, jj+1996)
	a = m.M
	Q = 0
	N = b
	ao = ca
	goto d
U:
	eo = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[139])))
	dj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[140])))
	jC = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, jB, dj, jC)
	a = m.M
	if ba == 0 {
		goto bi
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ep {
		F = ba
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ep + 1
	F = ba
V:
	jG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jH = m.G32
	if jG == jH {
		goto bj
	}
	ap = 0
	bb = F
	ew = b + 116
	ex = -2147483648
bk:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	d = Fn5662(m, bb, ew, ex)
	a = m.M
	if ap == ey {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	eB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eB {
		goto W
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eC
	if eC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	if d != 0 {
		goto bl
	}
	b9 = 100
	ca = f
	goto e
X:
	jA = *(*int32)(unsafe.Add(a, uint32(cf)+152))
	ei = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, cf, 0)
	a = m.M
	if ei != 0 {
		f = ei
		goto U
	}
	ej = 99
	ek = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < el {
		b9 = ej
		ca = ek
		goto e
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = el + 1
	b9 = ej
	ca = em
	goto e
bm:
	if R == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
r:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[141])))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[142])))
	if ed < 1 {
		goto X
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if jv != 12 {
		goto X
	}
	ee = m.G1
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[142]))) = ef
	a9 = *(*int32)(unsafe.Add(a, uint32(ee+925300+ef<<2)+1868))
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	jw = m.Env.PyObject_Init(m, a9, cf)
	a = m.M
	m.Env.PyObject_GC_Track(m, a9)
	a = m.M
	f = a9
	goto U
R:
	if l2 != 1 {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	a8 = ce
	goto r
S:
	jq = m.G1
	jr = Fn5760(m, l3, l1+l2<<2, b+112, b+108, l2, dh, jq+71768)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr < 0 {
		goto bm
	}
	if l2 != 0 {
		a8 = R
		goto r
	}
	if R != 0 {
		a8 = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 71768
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 99017
	js = m.G26
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, cd+98397, b+80)
	a = m.M
	goto b
bg:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ea {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = ea + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	goto S
bi:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto Y
	}
	jD = m.G8
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, eq, jE)
	a = m.M
	if jF != 0 {
		goto bp
	}
	b9 = 100
	ca = f
	goto e
Y:
	er = Fn5667(m, dj)
	a = m.M
	if er != 0 {
		F = er
		goto V
	}
	b9 = 100
	ca = f
	goto e
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bj:
	dk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	es = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < es {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = es + 1
bq:
	et = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < et {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = et + 1
br:
	eu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eu {
		goto Z
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ev
	if ev != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	ap = dl
	bb = dk
	ew = b + 112
	ex = 1
	goto bk
bl:
	eD = 0
	l = m.Env.PyList_New(m, eD)
	a = m.M
	if l != 0 {
		goto bs
	}
	iX = 101
bt:
	iY = iX
	iZ = 0
bu:
	i0 = m.G1
	Fn5664(m, i0+71746, iY, i0+1996)
	a = m.M
	aW = 0
	aX = aW
	aY = b
	aZ = aW
	a0 = f
	a1 = aW
	b8 = d
	a2 = eD
	a3 = l
	a4 = iZ
	a5 = aW
	a6 = aW
	a7 = aW
aa:
	i1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i1 {
		goto ab
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i2
	if i2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ab:
	if a3 == 0 {
		goto s
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i3 {
		goto s
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i4
	if i4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if a4 == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if a5 == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jb {
		goto w
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jc
	if jc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a6 == 0 {
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jd {
		goto x
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = je
	if je != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jf {
		goto y
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jg
	if jg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if aZ == 0 {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jh {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ji
	if ji != 0 {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Q = aX
	N = aY
	ao = a0
	goto d
bs:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		iX = 102
		goto bt
	}
	eE = 0
	dm = m.Env.PyList_New(m, eE)
	a = m.M
	if dm == 0 {
		iY = 103
		iZ = u
		goto bu
	}
	aq = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aq != 0 {
		goto bv
	}
	S = 0
	cI = S
	cJ = eE
	cK = S
	aB = dm
	cL = S
	cM = S
	cN = 103
	cO = S
	cP = S
	cQ = S
z:
	iM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iM {
		goto ac
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iN
	if iN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	cR = cI
	cS = cL
	cT = 0
	cU = cK
	cV = cJ
	cW = cN
	cX = cO
	cY = cQ
	cZ = cM
	c0 = cP
ad:
	dW = 0
	if cS == dW {
		aC = cR
		aD = cT
		aE = cU
		aF = dW
		aG = cV
		aH = cW
		aI = cX
		aJ = cY
		aK = cZ
		aL = c0
		goto i
	}
	bx = cR
	by = cS
	bz = cT
	bA = cU
	bB = dW
	bC = cV
	bD = cW
	bE = cX
	bF = cY
	bG = cZ
	bH = c0
ae:
	iO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iO {
		aC = bx
		aD = bz
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		goto i
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iP
	if iP != 0 {
		aC = bx
		aD = bz
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aC = bx
	aD = bz
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	aL = bH
i:
	if aD == 0 {
		bI = aC
		bJ = b
		bK = aE
		bL = aF
		bM = f
		bN = d
		bO = aG
		bP = l
		bQ = u
		bR = aH
		bS = aI
		bT = aJ
		bU = aK
		bV = aL
		goto A
	}
	aM = aC
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	aS = aI
	aT = aJ
	aU = aK
	aV = aL
B:
	iQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iQ {
		bI = aM
		bJ = b
		bK = aO
		bL = aP
		bM = f
		bN = d
		bO = aQ
		bP = l
		bQ = u
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		bV = aV
		goto A
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iR
	if iR != 0 {
		bI = aM
		bJ = b
		bK = aO
		bL = aP
		bM = f
		bN = d
		bO = aQ
		bP = l
		bQ = u
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		bV = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bI = aM
	bJ = b
	bK = aO
	bL = aP
	bM = f
	bN = d
	bO = aQ
	bP = l
	bQ = u
	bR = aR
	bS = aS
	bT = aT
	bU = aU
	bV = aV
A:
	if bI == 0 {
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		ah = bP
		ai = bQ
		aj = bR
		ak = bS
		al = bT
		am = bU
		an = bV
		goto C
	}
	c1 = bI
	c2 = bJ
	c3 = bK
	c4 = bL
	c5 = bM
	c6 = bN
	c7 = bO
	c8 = bP
	c9 = bQ
	da = bR
	db = bS
	dc = bT
	dd = bU
	de = bV
bw:
	iS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iS {
		ab = c2
		ac = c3
		ad = c4
		ae = c5
		af = c6
		ag = c7
		ah = c8
		ai = c9
		aj = da
		ak = db
		al = dc
		am = dd
		an = de
		goto C
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iT
	if iT != 0 {
		ab = c2
		ac = c3
		ad = c4
		ae = c5
		af = c6
		ag = c7
		ah = c8
		ai = c9
		aj = da
		ak = db
		al = dc
		am = dd
		an = de
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	ab = c2
	ac = c3
	ad = c4
	ae = c5
	af = c6
	ag = c7
	ah = c8
	ai = c9
	aj = da
	ak = db
	al = dc
	am = dd
	an = de
C:
	if ad == 0 {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iU {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iV
	if iV != 0 {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bW = ab
	bX = ac
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
	b2 = ai
	b3 = aj
	b4 = ak
	b5 = al
	b6 = am
	b7 = an
j:
	dX = bW
	dY = bX
	dZ = bY
	d0 = b6
	d1 = bZ
	d2 = b0
	d3 = b1
	d4 = b2
	d5 = b3
	d6 = b4
	d7 = b7
	d8 = b5
af:
	iW = m.G1
	Fn5664(m, iW+71746, d5, iW+1996)
	a = m.M
	aX = 0
	aY = dX
	aZ = dY
	a0 = dZ
	a1 = d0
	b8 = d1
	a2 = d2
	a3 = d3
	a4 = d4
	a5 = d6
	a6 = d7
	a7 = d8
	goto aa
bv:
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = a8
	jI = m.G33
	eG = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < eG {
		goto by
	}
	jJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eG + 1
by:
	jK = m.G33
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = jK
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e == 0 {
		O = 0
		aM = O
		aN = aq
		aO = O
		aP = O
		aQ = O
		aR = 103
		aS = O
		aT = O
		aU = O
		aV = O
		goto B
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jL))) = aq
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eH != 0 {
		goto bz
	}
	bc = 0
	iB = bc
	iC = bc
	iD = bc
	iE = bc
	iF = bc
bA:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iG + 1
bB:
	aX = d
	aY = b
	aZ = iB
	a0 = f
	a1 = iC
	b8 = d
	a2 = e
	a3 = l
	a4 = u
	a5 = iF
	a6 = iD
	a7 = iE
	goto aa
D:
	cI = 0
	cJ = e
	cK = g
	aB = k
	cL = dU
	cM = G
	cN = dV
	cO = I
	cP = H
	cQ = C
	goto z
E:
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iK {
		goto ag
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iL
	if iL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	l9 = Fn5765(m)
	a = m.M
	if l9 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	ma = m.G1
	mb = m.G39
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, ma+49410, b+32)
	a = m.M
bC:
	cR = 0
	cS = dR
	cT = ar
	cU = g
	cV = e
	cW = 105
	cX = I
	cY = C
	cZ = G
	c0 = H
	goto ad
ah:
	bW = b
	bX = g
	bY = f
	bZ = d
	b0 = e
	b1 = l
	b2 = u
	b3 = 106
	b4 = c
	b5 = C
	b6 = i
	b7 = j
	goto j
a:
	dX = b
	dY = A
	dZ = f
	d0 = i
	d1 = d
	d2 = e
	d3 = l
	d4 = u
	d5 = B
	d6 = c
	d7 = j
	d8 = n
	goto af
ai:
	A = g
	B = 113
	goto a
F:
	bx = dL
	by = dM
	bz = dN
	bA = dO
	bB = dP
	bC = e
	bD = dQ
	bE = c
	bF = n
	bG = i
	bH = j
	goto ae
aj:
	dL = 0
	dM = dK
	dN = dK
	dO = g
	dP = iI
	dQ = iJ
	goto F
ak:
	A = g
	B = 114
	goto a
al:
	A = g
	B = 115
	goto a
am:
	A = g
	B = 116
	goto a
an:
	A = g
	B = 118
	goto a
f:
	c1 = bt
	c2 = b
	c3 = bu
	c4 = bv
	c5 = f
	c6 = d
	c7 = e
	c8 = l
	c9 = u
	da = bw
	db = c
	dc = n
	dd = i
	de = j
	goto bw
ao:
	bt = p
	bu = o
	bv = iH
	bw = 120
	goto f
bz:
	ch = b + 116
	bd = 0
	dn = eH
	g = bd
	G = bd
	H = bd
	C = bd
	I = bd
bD:
	jM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dn <= jM>>1 {
		goto bE
	}
	eI = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eI
	jN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+eI<<2)))
	k = jO
bF:
	if k != 0 {
		goto bG
	}
	dX = b
	dY = g
	dZ = f
	d0 = G
	d1 = d
	d2 = e
	d3 = l
	d4 = u
	d5 = 105
	d6 = I
	d7 = H
	d8 = C
	goto af
bH:
	iB = bs
	iC = i
	iD = j
	iE = n
	iF = c
	goto bA
bE:
	jP = m.G1
	jQ = Fn5761(m, jP+925416, e)
	a = m.M
	k = jQ
	goto bF
bG:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jR = m.G16
	if eJ == jR {
		goto bI
	}
	jS = m.G22
	if eJ != jS {
		goto bJ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eK != 3 {
		be = eK
		goto ap
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eM {
		do = eL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eM + 1
	jT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = jT
bK:
	cj = *(*int32)(unsafe.Add(a, uint32(do)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eN {
		eO = do
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eN + 1
	jU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eO = jU
bL:
	dp = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if eP <= 1073741823 {
		eX = eP
		eY = cj
		ds = dp
		eZ = ci
		goto aq
	}
	bf = cj
	bg = dp
	bh = ci
ar:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		i = bf
		j = bg
		c = bh
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 == 0 {
		e7 = k
		e8 = bf
		e9 = bg
		fa = bh
		goto as
	}
	i = bf
	j = bg
	c = bh
k:
	if I == 0 {
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		goto H
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if H == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ff {
		goto I
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	if fg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	fh = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[139])))
	dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[143])))
	j9 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j8, dt, j9)
	a = m.M
	if bj == 0 {
		goto bM
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fi {
		J = bj
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fi + 1
	J = bj
at:
	kd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ke = m.G32
	if kd == ke {
		goto bN
	}
	T = 0
	at = J
	fp = -2147483648
	fq = ch
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	kf = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[144])))
	if U == 0 {
		fz = T
		fA = at
		goto bP
	}
	fr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fr {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fr + 1
bQ:
	n = m.Env.PyObject_Vectorcall(m, at, fq, fp, U)
	a = m.M
	if T == 0 {
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fs {
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto au
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fw {
		goto av
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fx
	if fx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if n != 0 {
		goto bR
	}
	fy = 0
	fz = fy
	fA = fy
bP:
	cR = fz
	cS = fA
	cT = 0
	cU = g
	cV = e
	cW = 106
	cX = c
	cY = C
	cZ = i
	c0 = j
	goto ad
as:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	i = e8
	j = e9
	c = fa
	goto k
bS:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	j2 = m.G1
	e4 = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	ar = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ar != 0 {
		goto bT
	}
	dR = e4
	dS = j2 + 26280
	dT = 0
	goto E
ax:
	dU = 0
	dV = 105
	goto D
bJ:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto bS
	}
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(ds))) = eX + 1
	bf = eY
	bg = ds
	bh = eZ
	goto ar
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eU + 1
bV:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741824 <= eW {
		bf = cl
		bg = dr
		bh = ck
		goto ar
	}
	eX = eW
	eY = cl
	ds = dr
	eZ = ck
	goto aq
ap:
	if be < 4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	jV = m.G1
	jW = m.G39
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_Format(m, jX, jV+98481, b)
	a = m.M
	goto ax
bI:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eQ == 3 {
		goto bU
	}
	be = eQ
	goto ap
bX:
	dq = 0
	eR = 105
	if be < dq {
		dU = dq
		dV = eR
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	eS = m.G1
	if be == 1 {
		goto bY
	}
	eT = 26280
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS + eT
	jZ = m.G39
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eS+49410, b+16)
	a = m.M
	dU = dq
	dV = eR
	goto D
bY:
	eT = 99017
	goto bZ
bT:
	j4 = m.G1
	as = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		dR = e4
		dS = j4 + 99017
		dT = 1
		goto E
	}
	j5 = m.G1
	bi = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bi == 0 {
		dR = as
		dS = j5 + 26280
		dT = 2
		goto E
	}
	j6 = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	j7 = Fn5762(m, j6, 3)
	a = m.M
	if !(0 <= j7) {
		bx = bi
		by = as
		bz = ar
		bA = g
		bB = r
		bC = e
		bD = 105
		bE = I
		bF = C
		bG = G
		bH = H
		goto ae
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		i = as
		j = bi
		c = ar
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		i = as
		j = bi
		c = ar
		goto k
	}
	e7 = r
	e8 = as
	e9 = bi
	fa = ar
	goto as
bM:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto b0
	}
	ka = m.G8
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fj, kb)
	a = m.M
	if kc == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	fk = Fn5667(m, dt)
	a = m.M
	if fk == 0 {
		goto ah
	}
	J = fk
	goto at
bN:
	du = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fl {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fl + 1
b1:
	fm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fm {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = fm + 1
b2:
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto ay
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	T = dv
	at = du
	fp = 1
	fq = b + 112
	goto bO
bR:
	if C == 0 {
		goto K
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto K
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	fD = m.Env.PySequence_Contains(m, l, n)
	a = m.M
	if !(0 <= fD) {
		A = g
		B = 110
		goto a
	}
	if fD == 1 {
		bs = g
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fE <= cn {
		goto az
	}
	if cn <= fE>>1 {
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fF + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn + 1
	kg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(kg+cn<<2))) = n
b4:
	ki = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[145])))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fH == 0 {
		goto b5
	}
	kk = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, d, fG)
	a = m.M
	v = kk
b6:
	if v == 0 {
		goto ai
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fI + 1
b7:
	km = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[145])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fK == 0 {
		goto b8
	}
	ko = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	au = ko
b9:
	if au != 0 {
		goto ca
	}
	dK = v
	iI = 0
	iJ = 113
	goto aj
l:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iA != 0 {
		dn = iA
		g = bs
		G = i
		H = j
		C = n
		I = c
		goto bD
	}
	goto bH
az:
	kh = m.Env.PyList_Append(m, l, n)
	a = m.M
	if kh != -1 {
		goto b4
	}
	A = g
	B = 112
	goto a
b5:
	kl = m.Env.PyObject_GetAttr(m, d, fG)
	a = m.M
	v = kl
	goto b6
b8:
	kp = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	au = kp
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	co = m.Env.PyObject_VectorcallMethod(m, kr, b+112, int32(-2147483646), int32(0))
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aA
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	fN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fN {
		goto aB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fO
	if fO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	fP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	if co == 0 {
		goto ai
	}
	fR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fR {
		goto aD
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fS
	if fS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aD:
	ks = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[147])))
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fU == 0 {
		goto cb
	}
	ku = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	s = ku
cc:
	if s == 0 {
		goto ak
	}
	fV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fV {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fV + 1
cd:
	kw = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[147])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fX == 0 {
		goto ce
	}
	ky = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, c, fW)
	a = m.M
	av = ky
cf:
	if av != 0 {
		goto cg
	}
	aM = s
	aN = s
	aO = g
	aP = 0
	aQ = e
	aR = 114
	aS = c
	aT = n
	aU = i
	aV = j
	goto B
cb:
	kv = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	s = kv
	goto cc
ce:
	kz = m.Env.PyObject_GetAttr(m, c, fW)
	a = m.M
	av = kz
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cp = m.Env.PyObject_VectorcallMethod(m, kB, b+112, int32(-2147483646), int32(0))
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aF:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto aG
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if cp == 0 {
		goto ak
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < f4 {
		goto aH
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aH:
	kC = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[148])))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if f7 == 0 {
		goto ch
	}
	kE = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	t = kE
ci:
	if t == 0 {
		goto al
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f8 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f8 + 1
cj:
	kG = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[148])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if ga == 0 {
		goto ck
	}
	kI = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	aw = kI
cl:
	if aw != 0 {
		goto cm
	}
	gb = 0
	dL = t
	dM = t
	dN = gb
	dO = g
	dP = gb
	dQ = 115
	goto F
ch:
	kF = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	t = kF
	goto ci
ck:
	kJ = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	aw = kJ
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	cq = m.Env.PyObject_VectorcallMethod(m, kL, b+112, int32(-2147483646), int32(0))
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	if cq == 0 {
		goto al
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gi {
		goto aL
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gj
	if gj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aL:
	kM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[149])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if gl == 0 {
		goto cn
	}
	kO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, d, gk)
	a = m.M
	w = kO
co:
	if w == 0 {
		goto am
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gm + 1
cp:
	kQ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[149])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if gp == 0 {
		goto cq
	}
	kS = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	ax = kS
cr:
	if ax != 0 {
		goto cs
	}
	dK = w
	iI = 0
	iJ = 116
	goto aj
cn:
	kP = m.Env.PyObject_GetAttr(m, d, gk)
	a = m.M
	w = kP
	goto co
cq:
	kT = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	ax = kT
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	cr = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483646), int32(0))
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gq {
		goto aM
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gr
	if gr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	if cr == 0 {
		goto am
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aP:
	gy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gy + 1
ct:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gz
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	gA = m.Env.PyObject_VectorcallMethod(m, kX, b+112, int32(-2147483647), gz)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	if gA == 0 {
		A = g
		B = 117
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gA
	if cs == 0 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gD {
		goto L
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gE
	if gE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	gF = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[139])))
	dw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[151])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kY, dw, kZ)
	a = m.M
	if bk == 0 {
		goto cu
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gG {
		K = bk
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gG + 1
	K = bk
aR:
	k3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k4 = m.G32
	if k3 == k4 {
		goto cv
	}
	ay = K
	V = 0
	gN = -2147483648
	gO = ch
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	k5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[152])))
	if W == 0 {
		gX = ay
		gY = V
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gP {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gP + 1
cy:
	x = m.Env.PyObject_Vectorcall(m, ay, gO, gN, W)
	a = m.M
	if V == 0 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gQ {
		goto M
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gR
	if gR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	gS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gS {
		goto aS
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gT
	if gT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	gU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gU {
		goto aT
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gV
	if gV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	if x != 0 {
		goto cz
	}
	gW = 0
	gX = gW
	gY = gW
cx:
	aC = gX
	aD = gY
	aE = g
	aF = 0
	aG = e
	aH = 118
	aI = c
	aJ = n
	aK = i
	aL = j
	goto i
cu:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto cA
	}
	k0 = m.G8
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, gH, k1)
	a = m.M
	if k2 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gI = Fn5667(m, dw)
	a = m.M
	if gI == 0 {
		goto an
	}
	K = gI
	goto aR
cv:
	dx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gJ + 1
cB:
	gK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gK + 1
cC:
	gL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gL {
		goto aU
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gM
	if gM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	ay = dx
	V = dy
	gN = 1
	gO = b + 112
	goto cw
cz:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k6 = m.G22
	if gZ == k6 {
		goto cD
	}
	k7 = m.G16
	if gZ != k7 {
		goto cE
	}
cD:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if g0 <= 1073741823 {
		goto cF
	}
	p = x
	cx = 0
	bl = 0
N:
	y = cx
	h = g
c:
	if bl != 0 {
		goto cG
	}
	la = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lb = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if la != lb {
		goto cH
	}
	if g7 <= y {
		goto m
	}
	lc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(lc+y<<2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if g8 < 1073741824 {
		dC = dA
		ha = g8
		goto aV
	}
	dD = dA
aW:
	Z = y + 1
	o = dD
cI:
	if h == 0 {
		goto O
	}
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < im {
		goto O
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = in
	if in != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	io = 0
	lY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ip = m.Env.PySequence_Contains(m, lY, o)
	a = m.M
	if io <= ip {
		goto cJ
	}
	bt = p
	bu = o
	bv = io
	bw = 119
	goto f
aX:
	cI = iv
	cJ = e
	cK = iw
	aB = ix
	cL = iy
	cM = i
	cN = iz
	cO = c
	cP = j
	cQ = n
	goto z
aY:
	if 1073741823 < dz {
		p = cu
		cx = cv
		bl = cw
		goto N
	}
	g6 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		p = cu
		cx = cv
		bl = cw
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = cu
	cx = cv
	bl = cw
	goto N
cE:
	g3 = 118
	g4 = 0
	ct = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if ct != 0 {
		goto cK
	}
	cI = 0
	cJ = e
	cK = g
	aB = x
	cL = g4
	cM = i
	cN = g3
	cO = c
	cP = j
	cQ = n
	goto z
cF:
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = g1
	g2 = 0
	cu = x
	cv = g2
	dz = g1
	cw = g2
	goto aY
cK:
	k8 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(k8)+112))
	if g5 == 0 {
		iv = ct
		iw = g
		ix = x
		iy = g4
		iz = g3
		goto aX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = ct
	cv = -1
	dz = k9
	cw = g5
	goto aY
m:
	hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hd {
		goto aZ
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = he
	if he != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	lg = m.G33
	if j == lg {
		goto a0
	}
	lh = m.G34
	if j == lh {
		goto a0
	}
	li = m.G5
	if j != li {
		goto cL
	}
a0:
	lj = m.G33
	hg = base.B2i32(j == lj)
cM:
	if hg != 0 {
		goto g
	}
	hh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[139])))
	dE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[153])))
	ll = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dE, ll)
	a = m.M
	if bm == 0 {
		goto cN
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hi {
		D = bm
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hi + 1
	D = bm
a1:
	lp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lq = m.G32
	if lp != lq {
		goto cO
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hl {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hl + 1
cP:
	hm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hm {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hm + 1
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	lr = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[152])))
	if hp == 0 {
		goto cR
	}
	hr = b + 112
	X = hp
	bo = bn
	bp = cy
	hs = 1
cS:
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ht {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ht + 1
cT:
	E = m.Env.PyObject_Vectorcall(m, bp, hr, hs, X)
	a = m.M
	if bo == 0 {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto a3
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a3:
	hy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hy {
		goto a4
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hz
	if hz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	if E == 0 {
		goto n
	}
	lt = m.G33
	if E == lt {
		goto a5
	}
	lu = m.G34
	if E == lu {
		goto a5
	}
	lv = m.G5
	if E != lv {
		goto cU
	}
a5:
	lw = m.G33
	hD = base.B2i32(E == lw)
cV:
	hE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hE {
		goto a6
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hF
	if hF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	if hD == 0 {
		goto g
	}
	lx = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[154])))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if hH == 0 {
		goto cW
	}
	lz = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	q = lz
cX:
	if q != 0 {
		goto cY
	}
	A = h
	B = 122
	goto a
cG:
	hb = m.T0[bl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if hb != 0 {
		Z = y
		o = hb
		goto cI
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto m
	}
	ld = m.G37
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn5686(m, hc, le)
	a = m.M
	if lf != 0 {
		goto cZ
	}
	bt = p
	bu = h
	bv = 0
	bw = 118
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(dC))) = ha + 1
	dD = dC
	goto aW
cH:
	if g7 <= y {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p+16+y<<2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < g9 {
		dD = dB
		goto aW
	}
	dC = dB
	ha = g9
	goto aV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
n:
	A = h
	B = 121
	goto a
cL:
	hf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hf < 0 {
		goto n
	}
	hg = hf
	goto cM
o:
	dL = cC
	dM = cD
	dN = 0
	dO = h
	dP = cE
	dQ = cF
	goto F
a7:
	cC = q
	cD = z
	cE = il
	cF = 122
	goto o
g:
	lI = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[155])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if hV == 0 {
		goto c0
	}
	lK = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	az = lK
c1:
	hW = 127
	if az == 0 {
		A = h
		B = hW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	L = Fn5662(m, lN, ch, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hX {
		goto a8
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hY
	if hY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	if L == 0 {
		A = h
		B = hW
		goto a
	}
	hZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[157])))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[158])))
	if h0 < 1 {
		goto a9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if lO != 32 {
		goto a9
	}
	h1 = m.G1
	h2 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[158]))) = h2
	Y = *(*int32)(unsafe.Add(a, uint32(h1+925300+h2<<2)+1904))
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y))) = dg
	lP = m.Env.PyObject_Init(m, Y, cB)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	P = Y
c2:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	h7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h7 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h7 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = L
	h8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h8 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = h8 + 1
c4:
	lR = m.G2
	bq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[159])))
	lT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[160])))
	lU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[161])))
	lV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[162])))
	lW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[163])))
	aA = Fn5764(m, lS, lR+3033, lT, P, lU, lV, lW)
	a = m.M
	if aA == 0 {
		br = P
		goto Q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h9 {
		goto ba
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ia
	if ia != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ba:
	ib = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	lX = m.Env.PyList_Extend(m, e, aA)
	a = m.M
	if lX != -1 {
		goto c5
	}
	id = 0
	aM = id
	aN = aA
	aO = h
	aP = id
	aQ = e
	aR = 125
	aS = c
	aT = n
	aU = i
	aV = j
	goto B
cN:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto c6
	}
	lm = m.G8
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, hj, ln)
	a = m.M
	if lo == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	hk = Fn5667(m, dE)
	a = m.M
	if hk == 0 {
		goto n
	}
	D = hk
	goto a1
c7:
	hC = 0
	cC = hC
	cD = D
	cE = hC
	cF = 121
	goto o
cR:
	iv = 0
	iw = h
	ix = bn
	iy = cy
	iz = 121
	goto aX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dF
	ls = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[152])))
	if hq == dF {
		goto c7
	}
	hr = ch
	X = hq
	bo = dF
	bp = D
	hs = -2147483648
	goto cS
cU:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if hA <= hB {
		hD = hB
		goto cV
	}
	bt = E
	bu = h
	bv = hA
	bw = 121
	goto f
cW:
	lA = m.Env.PyObject_GetAttr(m, d, hG)
	a = m.M
	q = lA
	goto cX
cY:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		bt = q
		bu = h
		bv = 0
		bw = 123
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hJ {
		hK = dG
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = hJ + 1
	lB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hK = lB
c9:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = hK
	lC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lD = m.G22
	if lC != lD {
		goto da
	}
	hL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hL <= cz {
		goto bc
	}
	if cz <= hL>>1 {
		goto bc
	}
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
db:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cz + 1
	lE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+cz<<2))) = z
p:
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hQ {
		goto bd
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hR
	if hR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto g
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hT
	if hT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto g
da:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	dH = 0
	cA = m.Env.PyObject_VectorcallMethod(m, lH, b+112, int32(-2147483646), dH)
	a = m.M
	if cA == dH {
		il = dH
		goto a7
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hO {
		goto p
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hP
	if hP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto p
bc:
	hN = 0
	lF = m.Env.PyList_Append(m, q, z)
	a = m.M
	if hN <= lF {
		goto p
	}
	il = hN
	goto a7
c0:
	lL = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	az = lL
	goto c1
be:
	cC = 0
	cD = L
	cE = ig
	cF = dI
	goto o
c5:
	ij = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ij {
		bs = h
		goto l
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ik
	if ik != 0 {
		bs = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bs = h
	goto l
Q:
	dI = 126
	ie = m.G1
	Fn5664(m, ie+34090, dI, ie+1996)
	a = m.M
	ig = 0
	ih = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cC = 0
	cD = L
	cE = ig
	cF = dI
	goto o
a9:
	lQ = *(*int32)(unsafe.Add(a, uint32(cB)+152))
	h3 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, cB, 0)
	a = m.M
	if h3 != 0 {
		P = h3
		goto c2
	}
	h4 = m.G5
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < h5 {
		br = h4
		goto Q
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = h5 + 1
	br = h6
	goto Q
cJ:
	if ip != 0 {
		y = Z
		h = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l4 = m.G22
	if lZ != l4 {
		goto dc
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if iq <= cG {
		goto bf
	}
	if cG <= iq>>1 {
		goto bf
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ir {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ir + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cG + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+cG<<2))) = o
	y = Z
	h = o
	goto c
dc:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	dJ = 0
	cH = m.Env.PyObject_VectorcallMethod(m, l8, b+112, int32(-2147483646), dJ)
	a = m.M
	if cH == dJ {
		iH = dJ
		goto ao
	}
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < it {
		y = Z
		h = o
		goto c
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iu
	if iu != 0 {
		y = Z
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	y = Z
	h = o
	goto c
bf:
	is = 0
	l6 = m.Env.PyList_Append(m, aa, o)
	a = m.M
	if is <= l6 {
		y = Z
		h = o
		goto c
	}
	iH = is
	goto ao
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g0, b, c, g1, g2, bv, cz, g3, g4, g5, cA, g6, bw, g7, av int32
	var cB, cC, g8, g9, ha, cD, C, hb, cE, hc, cF, hd, he, z, cG, cH int32
	var cI, hf, hg, a6, bx, cJ, cK, cL, cM, cN, ag, aw, cO, hh, cP, ax int32
	var cQ, cR, cS, cT, by, cU, cV, ay, az, hi, hj, hk, hl, bz, aA, hm int32
	var hn, ho, hp, bA, bB, cW, hq, hr, cX, hs, ht, hu, a7, s, bC, cY int32
	var hv, hw, hx, H, bD, cZ, c0, hy, hz, hA, c1, c2, hB, hC, hD, bE int32
	var hE, hF, hG, c3, c4, bF, c5, hH, hI, c6, hJ, hK, hL, W, bG, hM int32
	var hN, hO, c7, c8, bH, c9, hP, hQ, da, hR, hS, hT, X, bI, hU, hV int32
	var hW, db, dc, bJ, dd, hX, hY, de, hZ, h0, h1, Y, df, h2, h3, h4 int32
	var dg, dh, a8, h5, h6, h7, h8, bK, di, h9, ia, dj, ib, ic, id, t int32
	var dk, dl, dm, ie, ig, dn, ah, do, bL, dp, dq, dr, ds, ih, ii, ij int32
	var dt, du, bM, dv, ik, il, dw, im, in, io, u, dx, dy, dz, ip, iq int32
	var dA, ai, dB, bN, dC, dD, dE, dF, ir, is, it, dG, dH, bO, dI, iu int32
	var iv, iw, aj, dJ, A, bP, dK, ix, iy, dL, iz, iA, iB, f, dM, iC int32
	var iD, dN, dO, dP, a9, dQ, iE, dR, iF, ba, bQ, bb, bc, dS, d, bd int32
	var aB, Z, iG, iH, dT, iI, bR, dU, bS, dV, dW, bT, bU, dX, dY, iJ int32
	var iK, iL, dZ, d0, iM, d1, ak, iN, be, iO, bV, d2, d3, bW, d4, iP int32
	var iQ, d5, iR, iS, iT, aa, d6, bX, iU, iV, iW, d7, d8, bY, d9, iX int32
	var iY, ea, iZ, i0, i1, ab, eb, i2, i3, i4, ec, ed, ee, i5, ef, bZ int32
	var i6, eg, i7, i8, k, eh, ei, b0, i9, ja, al, ej, b1, ek, el, em int32
	var en, eo, jb, jc, jd, ep, eq, bf, er, je, jf, jg, jh, ji, b2, aC int32
	var es, et, eu, b3, ev, ew, jj, jk, jl, jm, e, ex, ey, jn, jo, ez int32
	var eA, b4, eB, jp, eC, b5, eD, eE, aD, jq, jr, js, jt, b6, eF, eG int32
	var ju, jv, jw, b7, eH, b8, eI, b9, eJ, aE, eK, eL, l, eM, eN, jx int32
	var ca, cb, aF, eO, jy, jz, eP, eQ, eR, eS, aG, jA, jB, jC, bg, eT int32
	var eU, jD, cc, jE, bh, bi, eV, eW, jF, aH, jG, cd, aI, jH, jI, eX int32
	var jJ, jK, n, aJ, am, eY, an, eZ, bj, aK, jL, jM, aL, jN, e0, e1 int32
	var ao, bk, e2, e3, e4, jO, jP, jQ, ce, cf, jR, I, jS, e5, jT, e6 int32
	var jU, jV, D, e7, e8, jW, jX, cg, ch, e9, fa, fb, fc, ci, aM, fd int32
	var fe, ff, bl, fg, fh, fi, fj, jY, cj, jZ, j0, j1, j2, j3, aN, aO int32
	var j4, j5, j6, J, ac, j7, j8, j9, ka, kb, kc, E, bm, ad, kd, ke int32
	var kf, K, fk, kg, kh, ki, fl, fm, kj, kk, bn, ck, fn, fo, fp, fq int32
	var aP, cl, fr, fs, kl, km, kn, aQ, ft, fu, fv, fw, fx, fy, fz, fA int32
	var ko, fB, cm, kp, fC, kq, kr, B, fD, fE, ks, kt, cn, ku, kv, aR int32
	var fF, fG, fH, fI, fJ, F, kw, kx, ky, kz, kA, kB, ap, aq, kC, kD int32
	var kE, kF, ae, kG, kH, aS, fK, fL, fM, bo, fN, fO, fP, bp, fQ, fR int32
	var kI, fS, fT, kJ, co, kK, aT, fU, fV, kL, kM, kN, fW, cp, fX, L int32
	var cq, af, kO, kP, kQ, N, fY, fZ, kR, kS, kT, f0, f1, kU, kV, bq int32
	var br, f2, f3, f4, f5, f6, ar, aU, f7, kW, kX, kY, f8, aV, f9, ga int32
	var gb, gc, gd, ge, cr, gf, gg, kZ, gh, cs, k0, gi, k1, k2, v, gj int32
	var gk, k3, k4, k5, k6, aW, gl, ct, gm, gn, gp, gq, gr, gs, gt, k7 int32
	var gu, gv, gw, cu, k8, gx, gy, gz, gA, k9, la, lb, gB, as, at, au int32
	var aX, gC, o, cv, cw, cx, gD, p, q, g, h, i, j, gE, gF, gG int32
	var gH, gI, O, P, Q, R, S, T, lc, aY, aZ, a0, a1, a2, a3, a4 int32
	var gJ, gK, gL, gM, gN, gO, G, U, w, x, y, V, bs, gP, gQ, bt int32
	var gR, gS, gT, gU, gV, gW, ld, gX, a5, bu, cy, le, gY, gZ int32
	_, _, _ = jt, jw, lb
	r = 0
	g0 = m.G0
	b = g0 - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		gY = b
		gZ = r
	}
aK:
	m.G0 = gY + 112
	return gZ
G:
	le = *(*int32)(unsafe.Add(a, uint32(cy)+108))
	gY = cy
	gZ = le
	goto aK
i:
	*(*int32)(unsafe.Add(a, uint32(a5)+56)) = -1
	Fn7282(m, a5)
	a = m.M
	cy = bu
	goto G
d:
	bs = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if bs == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if bt == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gR {
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gS
	if gS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gT {
		goto p
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gU
	if gU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	gV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gV {
		goto q
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gW
	if gW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	ld = *(*int32)(unsafe.Add(a, uint32(U)+88))
	if ld == 0 {
		a5 = G
		bu = x
		goto i
	}
	gX = m.G1
	Fn7449(m)
	a = m.M
	Fn7271(m, gX+62495, V, gX+1091)
	a = m.M
	a5 = G
	bu = x
	goto i
H:
	if a4 == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if a3 == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if a0 == 0 {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gN {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gO
	if gO != 0 {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	G = l0
	U = aY
	w = aZ
	x = b
	y = a1
	V = a2
	goto d
e:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = O
	aZ = P
	a0 = Q
	a1 = R
	a2 = S
	a3 = T
	a4 = lc
	goto H
I:
	O = gE
	P = gF
	Q = gG
	R = gH
	S = gI
	T = 0
	goto e
a:
	gE = g
	gF = h
	gG = 0
	gH = i
	gI = j
	goto I
b:
	g = l1
	h = 0
	i = p
	j = q
	goto a
J:
	gD = 0
	g = l1
	h = gD
	i = gD
	j = 136
	goto a
t:
	cx = 0
	O = l1
	P = cx
	Q = cv
	R = cx
	S = cw
	T = cx
	goto e
c:
	g = l1
	h = 0
	i = o
	j = 166
	goto a
g:
	gC = 0
	g = l1
	h = gC
	i = gC
	j = aX
	goto a
f:
	O = l1
	P = 0
	Q = as
	R = at
	S = A
	T = au
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gz = m.G1
	if cb != 0 {
		goto aM
	}
	gA = 26280
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gz + gA
	k9 = m.G39
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, gz+49410, b+32)
	a = m.M
	gB = 0
	O = l1
	P = gB
	Q = d
	R = cu
	S = A
	T = gB
	goto e
K:
	gy = 0
	O = l1
	P = gy
	Q = d
	R = gx
	S = A
	T = gy
	goto e
L:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	cu = 0
	k8 = Fn7457(m)
	a = m.M
	if k8 == cu {
		goto aL
	}
	gx = cu
	goto K
N:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kI != 0 {
		goto aO
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fS
	fT = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[165])))
	co = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[166])))
	kK = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, co, kK)
	a = m.M
	if aT == fS {
		goto aP
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	L = aT
aR:
	cq = 188
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		aX = cq
		goto g
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kP = m.G34
	kQ = m.G33
	if kO != 0 {
		goto aS
	}
	N = kP
aT:
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fY + 1
aU:
	fZ = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[167])))
	kT = m.Env.PyDict_SetItem(m, af, kS, N)
	a = m.M
	if kT < fZ {
		gE = l1
		gF = fZ
		gG = af
		gH = N
		gI = cq
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto O
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	kU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kV = m.G32
	if kU == kV {
		goto aV
	}
	f6 = b + 48 | 4
	ar = 0
	aU = L
	f7 = -2147483645
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	kW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kW
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kY
	f8 = 0
	aV = Fn7264(m, aU, f6, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	if ar == f8 {
		goto u
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto u
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gb {
		goto P
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gc
	if gc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	gd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gd {
		goto Q
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ge
	if ge != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	if aV == cr {
		p = cr
		q = cq
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		goto R
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gg
	if gg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
aO:
	kZ = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[169])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gi == 0 {
		goto aX
	}
	k1 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, cs, gh)
	a = m.M
	v = k1
aY:
	gj = 189
	if v == 0 {
		aX = gj
		goto g
	}
	gk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gk + 1
aZ:
	k3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	aW = m.Env.PyObject_VectorcallMethod(m, k6, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	gl = *(*int32)(unsafe.Add(a, uint32(v)))
	if gl < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
v:
	if aW == 0 {
		aX = gj
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gq {
		goto S
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr
	if gr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < gt {
		a5 = l0
		bu = b
		goto i
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = gt + 1
	a5 = l0
	bu = b
	goto i
T:
	if aS == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
w:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fM
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == fM {
		goto x
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		goto x
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fP
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp == fP {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto N
z:
	n = 0
	Fn7241(m, n)
	a = m.M
	Fn7241(m, n)
	a = m.M
	Fn7241(m, n)
	a = m.M
	Fn7241(m, n)
	a = m.M
	Fn7241(m, n)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if aJ == n {
		bj = n
		aK = n
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eY + 1
a1:
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	if an != 0 {
		goto a2
	}
	bj = 0
	aK = am
A:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[171])))
	aL = Fn7263(m, jM)
	a = m.M
	if aL != 0 {
		goto a3
	}
	aN = 182
	aO = n
j:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7437(m, l1, j4, j5, j6)
	a = m.M
	J = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7241(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	Fn7241(m, J)
	a = m.M
	Fn7241(m, aO)
	a = m.M
	Fn7241(m, J)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7241(m, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7241(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	Fn7443(m, ac, b+80, b+76, b+72)
	a = m.M
	Fn7434(m, ac, b+84, b+88, b+92)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ka != 0 {
		goto a4
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[166])))
	E = Fn7263(m, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	bm = 188
	if E == 0 {
		ap = J
		aq = bm
		goto h
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad == 0 {
		ap = J
		aq = bm
		goto h
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ke = m.G34
	kf = m.G33
	if kd != 0 {
		goto a5
	}
	K = ke
a6:
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fk + 1
a7:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[167])))
	ki = m.Env.PyDict_SetItem(m, ad, kh, K)
	a = m.M
	if ki < 0 {
		ap = K
		aq = bm
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fl {
		goto U
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fm
	if fm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	kj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kk = m.G32
	if kj == kk {
		goto a8
	}
	aP = E
	cl = 0
	fr = b + 48 | 4
	fs = -2147483645
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	kl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kl
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aQ = Fn7264(m, aP, fr, fs, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn7241(m, cl)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ft {
		goto V
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fu
	if fu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fy
	if aQ == fy {
		ap = fv
		aq = bm
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fz {
		goto X
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	if fA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
a4:
	ko = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[169])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kp = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fC == 0 {
		goto ba
	}
	kq = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, cm, fB)
	a = m.M
	B = kq
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	fD = 189
	if B != 0 {
		goto bc
	}
	ap = 0
	aq = fD
h:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7437(m, ac, kC, kD, kE)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7241(m, kF)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	kG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7241(m, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	kH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7241(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	g = ac
	h = ae
	i = ap
	j = aq
	goto a
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	if l2 != 0 {
		aS = eX
		goto T
	}
	goto z
aI:
	g2 = m.G5
	if l2 == g2 {
		goto bd
	}
	bv = 0
	cz = 135
	if l2 == bv {
		p = bv
		q = cz
		goto b
	}
	g3 = m.G1
	g4 = m.G26
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+60006)
	a = m.M
	g = l1
	h = 0
	i = bv
	j = cz
	goto a
bd:
	cA = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[165])))
	bw = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[172])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bw, g7)
	a = m.M
	if av == 0 {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		C = av
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cB + 1
	C = av
Y:
	hb = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[173])))
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cF == 0 {
		goto bf
	}
	hd = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, C, cE)
	a = m.M
	z = hd
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	cG = 136
	if z == 0 {
		cv = C
		cw = cG
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	hf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hg = m.G32
	if hf == hg {
		goto bh
	}
	cN = b + 52
	ag = 0
	aw = z
	cO = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	hh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hh
	cP = 0
	ax = Fn7264(m, aw, cN, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ag == cP {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	cS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	if ax == by {
		p = by
		q = cG
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	az = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[174])))
	hj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[175])))
	hk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[165])))
	hl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[176])))
	bz = Fn7265(m, az+804772, 8, hi, c, hj, hk, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if bz != 0 {
		goto bj
	}
	G = l0
	U = l1
	w = ay
	x = b
	y = 0
	V = 140
	goto d
be:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bk
	}
	g8 = m.G8
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cC, g9)
	a = m.M
	if ha == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cD = Fn7274(m, bw)
	a = m.M
	if cD == 0 {
		goto J
	}
	C = cD
	goto Y
bf:
	he = m.Env.PyObject_GetAttr(m, C, cE)
	a = m.M
	z = he
	goto bg
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cJ + 1
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cK + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	cN = b + 48
	ag = bx
	aw = a6
	cO = 2
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	aA = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[177])))
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[175])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[165])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[178])))
	bA = Fn7265(m, aA+804788, 8, hm, c, hn, ho, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 150
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hq = m.G23
	hr = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[179])))
	if cW == hq {
		goto bn
	}
	hs = m.G18
	if cW != hs {
		goto bo
	}
bn:
	ht = Fn7456(m, bB, cX)
	a = m.M
	a7 = ht
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	if a7 != 0 {
		goto bq
	}
	G = l0
	U = l1
	w = ay
	x = b
	y = 0
	V = 164
	goto d
bo:
	hu = m.Env.PyObject_GetItem(m, bB, cX)
	a = m.M
	a7 = hu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	s = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 166
		goto d
	}
	bC = 0
	cY = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[180])))
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[181])))
	hx = m.Env.PyDict_SetItem(m, s, hv, hw)
	a = m.M
	if hx < bC {
		o = bC
		goto c
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bD = 167
	if H == 0 {
		p = bC
		q = bD
		goto b
	}
	cZ = 0
	c0 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[182])))
	hz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[183])))
	hA = m.Env.PyDict_SetItem(m, H, hy, hz)
	a = m.M
	if hA < cZ {
		p = cZ
		q = bD
		goto b
	}
	c1 = 0
	c2 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[184])))
	hC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[185])))
	hD = m.Env.PyDict_SetItem(m, H, hB, hC)
	a = m.M
	if hD < c1 {
		p = c1
		q = bD
		goto b
	}
	bE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[186])))
	hG = m.Env.PyDict_SetItem(m, s, hF, H)
	a = m.M
	if hG < bE {
		o = bE
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hH = m.G23
	hI = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[187])))
	if c5 == hH {
		goto br
	}
	hJ = m.G18
	if c5 != hJ {
		goto bs
	}
br:
	hK = Fn7456(m, bF, c6)
	a = m.M
	W = hK
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = bE
	j = 168
	goto a
bs:
	hL = m.Env.PyObject_GetItem(m, bF, c6)
	a = m.M
	W = hL
	goto bt
bu:
	bG = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[187])))
	hO = m.Env.PyDict_SetItem(m, s, hN, W)
	a = m.M
	if hO < bG {
		o = bG
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hP = m.G23
	hQ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[188])))
	if c9 == hP {
		goto bv
	}
	hR = m.G18
	if c9 != hR {
		goto bw
	}
bv:
	hS = Fn7456(m, bH, da)
	a = m.M
	X = hS
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	if X != 0 {
		goto by
	}
	g = l1
	h = 0
	i = bG
	j = 169
	goto a
bw:
	hT = m.Env.PyObject_GetItem(m, bH, da)
	a = m.M
	X = hT
	goto bx
by:
	bI = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[188])))
	hW = m.Env.PyDict_SetItem(m, s, hV, X)
	a = m.M
	if hW < bI {
		o = bI
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hX = m.G23
	hY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[189])))
	if dd == hX {
		goto bz
	}
	hZ = m.G18
	if dd != hZ {
		goto bA
	}
bz:
	h0 = Fn7456(m, bJ, de)
	a = m.M
	Y = h0
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	if Y != 0 {
		goto bC
	}
	g = l1
	h = 0
	i = bI
	j = 170
	goto a
bA:
	h1 = m.Env.PyObject_GetItem(m, bJ, de)
	a = m.M
	Y = h1
	goto bB
bC:
	df = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[189])))
	h4 = m.Env.PyDict_SetItem(m, s, h3, Y)
	a = m.M
	if h4 < df {
		o = df
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[179])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h8 = m.Env.PyDict_SetItem(m, s, h6, h7)
	a = m.M
	if h8 < a8 {
		o = a8
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	h9 = m.G23
	ia = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[190])))
	if di == h9 {
		goto bD
	}
	ib = m.G18
	if di != ib {
		goto bE
	}
bD:
	ic = Fn7456(m, bK, dj)
	a = m.M
	t = ic
bF:
	dk = 172
	if t == 0 {
		p = a8
		q = dk
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dl + 1
bG:
	dm = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	dn = 0
	ah = m.Env.PyObject_VectorcallMethod(m, ig, b+48, int32(-2147483646), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto C
	}
	bL = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		dq = bL
		goto bH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp
bH:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if ah == 0 {
		p = dn
		q = dk
		goto b
	}
	ds = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[190])))
	ij = m.Env.PyDict_SetItem(m, s, ii, ah)
	a = m.M
	if ij < ds {
		o = ds
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ik = m.G23
	il = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[193])))
	if dv == ik {
		goto bI
	}
	im = m.G18
	if dv != im {
		goto bJ
	}
bI:
	in = Fn7456(m, bM, dw)
	a = m.M
	u = in
bK:
	dx = 173
	if u == 0 {
		aX = dx
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dy + 1
bL:
	dz = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	dA = 0
	ai = m.Env.PyObject_VectorcallMethod(m, iq, b+48, int32(-2147483646), dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dB {
		goto D
	}
	bN = dB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		dD = bN
		goto bM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC
bM:
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if ai == 0 {
		p = dA
		q = dx
		goto b
	}
	dF = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[194])))
	it = m.Env.PyDict_SetItem(m, s, is, ai)
	a = m.M
	if it < dF {
		o = dF
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	dI = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[195])))
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[196])))
	iw = m.Env.PyDict_SetItem(m, s, iu, iv)
	a = m.M
	if iw < bO {
		o = bO
		goto c
	}
	aj = 0
	dJ = m.Env.PyList_New(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	A = 175
	if dJ == aj {
		p = aj
		q = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ix = m.G23
	iy = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[197])))
	if dK == ix {
		goto bN
	}
	iz = m.G18
	if dK != iz {
		goto bO
	}
bN:
	iA = Fn7456(m, bP, dL)
	a = m.M
	f = iA
bP:
	if f == 0 {
		p = aj
		q = A
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G22
	if dM == iC {
		goto bQ
	}
	iD = m.G16
	if dM != iD {
		goto bR
	}
bQ:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if dN <= 1073741823 {
		goto bS
	}
	d = f
	bd = 0
	aB = 0
E:
	Z = bd
bT:
	if aB != 0 {
		goto bU
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iG != iH {
		goto bV
	}
	if dT <= Z {
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(iI+Z<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dU < 1073741824 {
		dW = dU
		bT = bR
		goto aj
	}
	bU = bR
ak:
	e = bU
	ex = Z + 1
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jn = m.G16
	if ey == jn {
		goto bX
	}
	jo = m.G22
	if ey != jo {
		goto bY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ez != 2 {
		aD = ez
		goto al
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eB {
		eC = eA
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eB + 1
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eC = jp
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eD <= 1073741823 {
		b9 = b5
		eJ = eD
		goto am
	}
	aE = b5
an:
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		aG = aE
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eL
	if eL == 0 {
		eR = aE
		eS = e
		goto ao
	}
	aG = aE
l:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	Fn7241(m, jA)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn7241(m, jC)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eT + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	eU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jD
	cc = 0
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[192])))
	bh = m.Env.PyObject_VectorcallMethod(m, jE, b+48, int32(-2147483646), cc)
	a = m.M
	Fn7241(m, bg)
	a = m.M
	if bh == cc {
		gx = cc
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	eW = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jF
	aH = 0
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[192])))
	cd = m.Env.PyObject_VectorcallMethod(m, jG, b+48, int32(-2147483646), aH)
	a = m.M
	Fn7241(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if cd == aH {
		as = d
		at = aH
		au = bh
		goto f
	}
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aI == 0 {
		O = l1
		P = cd
		Q = d
		R = aH
		S = A
		T = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = bh
	jH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jI = Fn7460(m, jH, aI)
	a = m.M
	if jI != 0 {
		cv = d
		cw = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Z = ex
	goto bT
bE:
	id = m.Env.PyObject_GetItem(m, bK, dj)
	a = m.M
	t = id
	goto bF
bJ:
	io = m.Env.PyObject_GetItem(m, bM, dw)
	a = m.M
	u = io
	goto bK
bO:
	iB = m.Env.PyObject_GetItem(m, bP, dL)
	a = m.M
	f = iB
	goto bP
ap:
	if 1073741823 < bQ {
		d = ba
		bd = bb
		aB = bc
		goto E
	}
	dS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		d = ba
		bd = bb
		aB = bc
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ba
	bd = bb
	aB = bc
	goto E
bR:
	a9 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if a9 != 0 {
		goto b2
	}
	dQ = 0
	O = l1
	P = dQ
	Q = dQ
	R = aj
	S = A
	T = f
	goto e
bS:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	dP = 0
	ba = f
	bQ = dO
	bb = dP
	bc = dP
	goto ap
b2:
	iE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iE)+112))
	if dR == 0 {
		as = a9
		at = aj
		au = f
		goto f
	}
	iF = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = a9
	bQ = iF
	bb = -1
	bc = dR
	goto ap
k:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto aq
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	iM = m.G1
	d1 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[197])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iO = m.Env.PyDict_SetItem(m, ak, iN, be)
	a = m.M
	if d1 <= iO {
		goto b3
	}
	bV = 0
	aY = l1
	aZ = bV
	a0 = bV
	a1 = d1
	a2 = 166
	a3 = bV
	a4 = ak
	goto H
bU:
	dX = m.T0[aB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dX != 0 {
		e = dX
		ex = Z
		goto bW
	}
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto k
	}
	iJ = m.G37
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = Fn7305(m, dY, iK)
	a = m.M
	if iL == 0 {
		cv = d
		cw = A
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dW + 1
	bU = bT
	goto ak
bV:
	if dT <= Z {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+16+Z<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dV {
		bU = bS
		goto ak
	}
	dW = dV
	bT = bS
	goto aj
b3:
	d2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	iP = m.G23
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[198])))
	if d4 == iP {
		goto b4
	}
	iR = m.G18
	if d4 != iR {
		goto b5
	}
b4:
	iS = Fn7456(m, bW, d5)
	a = m.M
	aa = iS
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa != 0 {
		goto b7
	}
	d6 = 0
	g = l1
	h = d6
	i = d6
	j = 176
	goto a
b5:
	iT = m.Env.PyObject_GetItem(m, bW, d5)
	a = m.M
	aa = iT
	goto b6
b7:
	bX = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[198])))
	iW = m.Env.PyDict_SetItem(m, ak, iV, aa)
	a = m.M
	if iW < bX {
		o = bX
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iX = m.G23
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[199])))
	if d9 == iX {
		goto b8
	}
	iZ = m.G18
	if d9 != iZ {
		goto b9
	}
b8:
	i0 = Fn7456(m, bY, ea)
	a = m.M
	ab = i0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab != 0 {
		goto cb
	}
	g = l1
	h = 0
	i = bX
	j = 177
	goto a
b9:
	i1 = m.Env.PyObject_GetItem(m, bY, ea)
	a = m.M
	ab = i1
	goto ca
cb:
	eb = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[199])))
	i4 = m.Env.PyDict_SetItem(m, ak, i3, ab)
	a = m.M
	if i4 < eb {
		o = eb
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	i5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[200])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eg == ee {
		goto cc
	}
	i7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bZ, ef)
	a = m.M
	k = i7
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	eh = 178
	if k == 0 {
		aX = eh
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ei + 1
ce:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	al = m.Env.PyObject_VectorcallMethod(m, ja, b+48, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ej {
		goto F
	}
	b1 = ej + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		el = b1
		goto cf
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto F
	}
	el = ek
cf:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = em
	if em != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = en
	if al == en {
		p = b0
		q = eh
		goto b
	}
	eo = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[200])))
	jd = m.Env.PyDict_SetItem(m, ak, jc, al)
	a = m.M
	if jd < eo {
		o = eo
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn7435(m, l1, b+92, b+88, b+84)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < er {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = er + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	je = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jg
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[202])))
	b2 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, ji, b+48, int32(-2147483644), b2)
	a = m.M
	Fn7241(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	if aC == b2 {
		goto z
	}
	es = Fn7448(m, l0, aC, b+108)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if es == 1 {
		goto ch
	}
	if es != 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ev = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = jj
	goto T
cc:
	i8 = m.Env.PyObject_GetAttr(m, bZ, ef)
	a = m.M
	k = i8
	goto cd
ch:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jm
	Fn7292(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cy = b
	goto G
ao:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aG = eR
	goto l
bY:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto ci
	}
	as = d
	at = 0
	au = e
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eJ + 1
	aE = b9
	goto an
cj:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	eH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eH + 1
ck:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= eI {
		aE = b8
		goto an
	}
	b9 = b8
	eJ = eI
	goto am
al:
	if aD < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jq = m.G1
	jr = m.G39
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+98481, b)
	a = m.M
	as = d
	at = 0
	au = e
	goto f
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eE == 2 {
		goto cj
	}
	aD = eE
	goto al
cl:
	b6 = 0
	if aD < b6 {
		as = d
		at = b6
		au = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	eF = m.G1
	if aD == 1 {
		goto cm
	}
	eG = 26280
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eF + eG
	ju = m.G39
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, eF+49410, b+16)
	a = m.M
	as = d
	at = b6
	au = e
	goto f
cm:
	eG = 99017
	goto cn
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	jx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jx)+112))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	if cb == 0 {
		gu = 0
		goto L
	}
	aF = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aF == 0 {
		gu = 1
		goto L
	}
	eO = 0
	jy = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jz = Fn7454(m, jy, 2)
	a = m.M
	if jz < eO {
		O = l1
		P = aF
		Q = d
		R = l
		S = A
		T = eO
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eP {
		aG = aF
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eQ
	if eQ != 0 {
		aG = aF
		goto l
	}
	eR = aF
	eS = l
	goto ao
a2:
	eZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eZ {
		bj = an
		aK = am
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eZ + 1
	bj = an
	aK = am
	goto A
a3:
	jN = Fn7305(m, aK, aL)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto ay
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e1
	if e1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	Fn7299(m, l1, aK, aJ, bj)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if jN == ao {
		goto co
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e2
	if bk == e2 {
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e3 {
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e4
	if e4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7437(m, l1, j1, j2, j3)
	a = m.M
	goto N
co:
	jO = m.G8
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = Fn7436(m, l1, jP)
	a = m.M
	if jQ == 0 {
		aN = 181
		aO = ao
		goto j
	}
	ce = m.G1
	Fn7271(m, ce+62472, 181, ce+1091)
	a = m.M
	Fn7434(m, l1, b+96, b+100, b+104)
	a = m.M
	cf = 185
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[203])))
	I = Fn7263(m, jR)
	a = m.M
	if I == 0 {
		aN = cf
		aO = ao
		goto j
	}
	jS = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[204])))
	jT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if e6 == 0 {
		goto cp
	}
	jU = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, I, e5)
	a = m.M
	D = jU
cq:
	if D != 0 {
		goto cr
	}
	aN = cf
	aO = I
	goto j
cp:
	jV = m.Env.PyObject_GetAttr(m, I, e5)
	a = m.M
	D = jV
	goto cq
cr:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto az
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	jW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jX = m.G32
	if jW == jX {
		goto cs
	}
	ci = 0
	aM = D
	fd = b + 52
	fe = -2147483648
ct:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	bl = Fn7264(m, aM, fd, fe, ff)
	a = m.M
	Fn7241(m, ci)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aA:
	if bl != 0 {
		goto cu
	}
	aN = cf
	aO = 0
	goto j
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < e9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = e9 + 1
cv:
	fa = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fa {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fa + 1
cw:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto aB
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ci = ch
	aM = cg
	fd = b + 48
	fe = 1
	goto ct
cu:
	fi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fi {
		goto aC
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fj
	if fj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aC:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7241(m, jY)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7241(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7241(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	goto m
a5:
	K = kf
	goto a6
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fn + 1
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fo {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fo + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	fp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fp {
		goto aD
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fq
	if fq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	aP = bn
	cl = ck
	fr = b + 48
	fs = 4
	goto a9
ba:
	kr = m.Env.PyObject_GetAttr(m, cm, fB)
	a = m.M
	B = kr
	goto bb
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fE + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	cn = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[170])))
	aR = m.Env.PyObject_VectorcallMethod(m, kv, b+48, int32(-2147483645), cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn7241(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto aE
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if aR == fH {
		ap = cn
		aq = fD
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto aF
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	kw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7437(m, ac, kw, kx, ky)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7299(m, ac, kz, kA, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	g = ac
	h = F
	i = F
	j = aN
	goto a
aP:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aG
	}
	kL = m.G8
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, fV, kM)
	a = m.M
	if kN != 0 {
		goto cA
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = fW
cB:
	g = l1
	h = 0
	i = fX
	j = 188
	goto a
aG:
	cp = Fn7274(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	if cp != 0 {
		L = cp
		goto aR
	}
	fX = 0
	goto cB
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aS:
	N = kQ
	goto aT
aV:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = f2 + 1
cC:
	f3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f3 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	f4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f4 {
		goto aH
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	f6 = b + 48
	ar = bq
	aU = br
	f7 = 4
	goto aW
aX:
	k2 = m.Env.PyObject_GetAttr(m, cs, gh)
	a = m.M
	v = k2
	goto aY
a0:
	ct = gl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gn = ct
cF:
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto v
cE:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gm {
		goto v
	}
	gn = gm
	goto cF
aM:
	gA = 99017
	goto aN
}
func Fn9324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hB, b, cz, hC, aY, cA, by, cB, bz, cC, bA, hD, hE, bB, cD, bC int32
	var cE, aZ, hF, hG, hH, bD, hI, hJ, cF, bE, bF, cG, hK, cH, cI, bG int32
	var ah, ai, hL, hM, hN, hO, cJ, d, c, bH, hP, cK, hQ, cL, hR, hS int32
	var S, bI, cM, cN, hT, hU, cO, hV, cP, hW, hX, s, hY, hZ, h0, h1 int32
	var cQ, cR, cS, cT, cU, bJ, cV, bK, h2, h3, aB, cW, cX, cY, cZ, h4 int32
	var c0, h5, c1, h6, c2, h7, h8, x, c3, h9, ia, a0, bL, c4, c5, c6 int32
	var c7, bM, c8, aC, c9, bN, aj, da, db, T, a1, dc, dd, ib, U, de int32
	var ic, id, df, dg, dh, bO, ak, di, dj, dk, bP, ie, dl, a2, bQ, ig int32
	var ih, ii, dm, dn, ij, ik, al, do, dp, dq, am, dr, ds, aD, il, im int32
	var in, io, dt, ip, du, iq, ir, V, dv, is, it, dw, dx, dy, a3, dz int32
	var iu, iv, aE, a4, dA, dB, dC, iw, ix, dD, e, dE, dF, dG, iy, iz int32
	var iA, dH, iB, dI, dJ, dK, iC, bR, iD, aF, dL, dM, iE, iF, iG, dN int32
	var y, iH, dO, iI, dP, iJ, iK, w, dQ, dR, dS, iL, iM, a5, a6, dT int32
	var dU, dV, dW, an, aG, dX, dY, iN, iO, dZ, aH, d0, d1, d2, d3, d4 int32
	var ao, d5, d6, aI, iP, bS, W, iQ, d7, bT, d8, bU, d9, iR, X, g int32
	var p, iS, ea, iT, eb, iU, iV, t, ec, iW, iX, a7, ed, bV, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bW, ep, eq, er, z, es, iY int32
	var a8, Y, L, iZ, et, i0, i1, i2, i3, i4, bX, eu, bY, ev, i5, ew int32
	var bZ, ex, i6, i7, b0, a9, ey, i8, b1, i9, aJ, ez, eA, ja, jb, jc int32
	var eB, A, jd, eC, je, eD, jf, jg, B, b2, eE, eF, jh, eG, ji, eH int32
	var jj, jk, Z, eI, eJ, eK, eL, eM, eN, jl, jm, eO, eP, eQ, ba, eR int32
	var jn, eS, h, b3, bb, q, C, jo, jp, eT, jq, b4, eU, b5, eV, eW int32
	var b6, b7, eX, eY, jr, js, jt, eZ, e0, bc, e1, e2, e3, bd, e4, e5 int32
	var e6, be, e7, e8, e9, bf, fa, fb, fc, fd, fe, ff, fg, aa, bg, fh int32
	var fi, ju, fj, jv, fk, jw, jx, u, fl, fm, fn, jy, jz, bh, fo, b8 int32
	var fp, fq, fr, fs, ft, jA, b9, jB, ca, fu, jC, jD, jE, jF, ap, cb int32
	var jG, jH, aK, fv, fw, aq, fx, fy, bi, fz, ab, fA, D, E, F, G int32
	var fB, bj, fC, fD, fE, fF, fG, fH, fI, fJ, N, fK, fL, fM, fN, O int32
	var P, Q, cc, fO, jI, fP, jJ, fQ, jK, jL, ac, fR, jM, jN, fS, fT int32
	var fU, cd, ce, fV, jO, jP, aL, cf, fW, fX, jQ, ad, fY, jR, fZ, jS int32
	var f0, jT, jU, ae, cg, jV, jW, f, f1, f2, f3, f4, bk, f5, f6, f7 int32
	var jX, R, jY, jZ, j0, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var j1, j2, ch, gj, gk, gl, gm, gn, H, gp, gq, j3, ci, j4, aM, gr int32
	var gs, j5, j6, j7, gt, cj, gu, gv, gw, gx, af, j8, gy, j9, gz, ka int32
	var kb, I, gA, gB, gC, kc, kd, ar, aN, gD, gE, ck, cl, gF, gG, ag int32
	var bl, bm, bn, ke, kf, gH, kg, bo, gI, gJ, gK, gL, bp, gM, gN, gO int32
	var kh, gP, ki, gQ, kj, kk, r, gR, gS, kl, km, aO, gT, cm, gU, gV int32
	var gW, cn, gX, gY, co, cp, gZ, cq, cr, cs, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, ct, i, j, k, l, n, o, bq, g8, g9, as, at, ha, hb int32
	var hc, cu, aP, aQ, aR, aS, aT, aU, br, hd, he, au, cv, av, cw, cx int32
	var cy, bs, hf, hg, hh, hi, hj, hk, hl, aw, ax, ay, az, aA, hm, hn int32
	var ho, hp, J, K, v, hq, hr, bt, hs, ht, bu, hu, hv, aV, bv, kn int32
	var ko, kp, bw, hw, hx, bx, hy, hz, hA, aW, aX int32
	var kq int64
	_, _ = hH, kp
	hB = m.G0
	b = hB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cz = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hC
	kq = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kq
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 66751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + 26280
	hF = m.G26
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, aZ+98397, b)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bx == 0 {
		goto r
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hy {
		goto r
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hz
	if hz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	hA = m.G1
	Fn9099(m, hA+66652, 1089, hA+1117)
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
	hw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hw {
		goto j
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hx
	if hx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 66751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 26280
	kn = m.G26
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, bv+98397, b+32)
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
	hP = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[207])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cL == bH {
		goto bb
	}
	hR = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	S = hR
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	bI = 0
	if S != 0 {
		goto bd
	}
	as = bI
	at = 1095
g:
	ha = 0
	hb = as
	hc = at
be:
	cu = 0
	aP = cu
	aQ = cu
	aR = cu
	aS = ha
	aT = hb
	aU = hc
m:
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if br == 0 {
		goto s
	}
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = he
	if he != 0 {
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
	hf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hf {
		goto t
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hg
	if hg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if au == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hj {
		goto v
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	hl = m.G1
	Fn9099(m, hl+66652, cy, hl+1117)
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
	hm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hm {
		goto w
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hn
	if hn != 0 {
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
	ho = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ho {
		J = aw
		K = ax
		v = ay
		goto h
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hp
	if hp != 0 {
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
	hq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hq {
		goto x
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hr
	if hr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bt == 0 {
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hs {
		goto y
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ht
	if ht != 0 {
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
	hu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hu {
		aW = K
		aX = v
		goto k
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hv
	if hv != 0 {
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
	hK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hK == 0 {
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
	hL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hL == 0 {
		aV = ah
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if hM != 0 {
		goto bi
	}
	aV = ah + 1
	goto f
a6:
	bD = 0
	hI = m.G1
	hJ = Fn9199(m, l3, cA, b+64, bD, b+56, l2, aY, hI+66751, bD)
	a = m.M
	if hJ < bD {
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
	hD = m.G1
	hE = Fn9199(m, l3, cA, b+64, bA, b+56, l2, aY, hD+66751, bA)
	a = m.M
	if hE < bA {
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
	hN = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if hN == 0 {
		goto a9
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if hO == 0 {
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
	hS = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	S = hS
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
	hT = m.G5
	if S != hT {
		goto n
	}
	hU = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[208])))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if cP == 0 {
		goto bn
	}
	hW = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	s = hW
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
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g8 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9
	if g9 != 0 {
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
	i = g7
	j = ct
	k = ct
	l = ct
	n = e
	o = 1107
	goto a
ad:
	if fO == 0 {
		goto z
	}
	jI = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[209])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if fQ == 0 {
		goto bq
	}
	jK = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	ac = jK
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
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[210])))
	in = m.Env.PyObject_HasAttrWithError(m, d, im)
	a = m.M
	switch in + 1 {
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
	io = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[209])))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if du == 0 {
		goto bu
	}
	iq = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	V = iq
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
	ie = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	dl = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[212])))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[213])))
	if bQ != ig {
		goto by
	}
	dm = 24
bz:
	dn = *(*int32)(unsafe.Add(a, uint32(a2+dm)))
	if dn == 0 {
		goto af
	}
	ij = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a2, dl, -2147483646, 0)
	a = m.M
	al = ij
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
	ib = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	U = ib
	goto aj
bD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[214])))
	x = Fn9080(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	c3 = 1099
	if x == c2 {
		dj = bJ
		dk = c3
		goto ai
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ia = m.G32
	if h9 == ia {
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
	aj = Fn9083(m, aC, c9, c8, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	Fn9066(m, bM)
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
	Fn9136(m, aj, a1, a1, a1)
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
	h4 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[209])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if c1 == 0 {
		goto bC
	}
	h6 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	U = h6
	goto aj
bn:
	hX = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	s = hX
	goto bo
bp:
	hY = m.G33
	if s == hY {
		goto am
	}
	hZ = m.G34
	if s == hZ {
		goto am
	}
	h0 = m.G5
	if s != h0 {
		goto bG
	}
am:
	h1 = m.G33
	cS = base.B2i32(s == h1)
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
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), bK)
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
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[216])))
	df = Fn9228(m, U, id)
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
	ik = m.Env.PyObject_VectorcallDict(m, a2, dl, int32(-2147483646), int32(0))
	a = m.M
	al = ik
	goto bA
by:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if ih&8 == 0 {
		goto af
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	dm = ii
	goto bz
bt:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[217])))
	bR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[218])))
	iD = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iC, bR, iD)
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
	iH = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[219])))
	iI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dP == 0 {
		goto bN
	}
	iJ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, y, dO)
	a = m.M
	w = iJ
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
	ir = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	V = ir
	goto bv
bw:
	dv = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[216])))
	dw = Fn9228(m, V, it)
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
	iu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[212])))
	aE = Fn9083(m, iv, b+68, -2147483647, a3)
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
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dD = 0
	e = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483646), dD)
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
	iy = m.G5
	iz = m.G34
	iA = m.G33
	dH = base.B2i32(e == iA) | (base.B2i32(e == iz) | base.B2i32(e == iy))
	if dH == 1 {
		iB = m.G33
		fO = base.B2i32(e == iB)
		goto ad
	}
	dI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dI {
		fO = dI
		goto ad
	}
	g7 = dG
	goto ac
au:
	fN = 0
	O = fN
	P = fN
	Q = 1115
	goto b
bM:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bT
	}
	iE = m.G8
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, dM, iF)
	a = m.M
	if iG == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dN = Fn9102(m, bR)
	a = m.M
	if dN == 0 {
		goto au
	}
	y = dN
	goto ar
bN:
	iK = m.Env.PyObject_GetAttr(m, y, dO)
	a = m.M
	w = iK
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
	iL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iM = m.G32
	if iL == iM {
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
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iO
	dZ = 0
	aH = Fn9083(m, aG, dX, dY, dZ)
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
	iP = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bS = iP
bW:
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	if W == 0 {
		goto bX
	}
	iQ = m.G5
	if W != iQ {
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
	iS = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[207])))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eb == 0 {
		goto b0
	}
	iU = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, c, ea)
	a = m.M
	t = iU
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
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	a7 = m.Env.PyObject_VectorcallMethod(m, iX, b+64, int32(-2147483646), int32(0))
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
	fJ = er
b4:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	N = fJ
e:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		J = N
		K = fK
		v = b
		goto h
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	J = N
	K = fM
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
	iR = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	g = bU
	p = iR
	goto bZ
b0:
	iV = m.Env.PyObject_GetAttr(m, c, ea)
	a = m.M
	t = iV
	goto b1
ay:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	es = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	iY = m.G26
	a8 = 1117
	if es == z {
		ab = a8
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(es)+4))
	L = *(*int32)(unsafe.Add(a, uint32(iY)))
	if Y == L {
		goto E
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if et&67108864 == 0 {
		goto b9
	}
	i0 = Fn9110(m, Y, L)
	a = m.M
	b0 = i0
aB:
	if b0 == 0 {
		ab = a8
		goto d
	}
E:
	a9 = m.G1
	ey = 1117
	Fn9099(m, a9+66652, ey, a9+ey)
	a = m.M
	Fn9200(m, aI, b+92, b+84, b+88)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[217])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[224])))
	i9 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i8, b1, i9)
	a = m.M
	if aJ == 0 {
		goto ca
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		A = aJ
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez + 1
	A = aJ
aC:
	jd = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[225])))
	je = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if eD == 0 {
		goto cb
	}
	jf = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, A, eC)
	a = m.M
	B = jf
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
	fB = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = X
	if bj == 0 {
		goto F
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fC {
		goto F
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fD
	if fD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fE {
		goto G
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fF
	if fF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	fG = 0
	if p == fG {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	i = D
	j = E
	k = F
	l = fG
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
	fA = 0
	D = fA
	E = z
	F = fA
	G = ab
	goto c
b9:
	i1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < i2 {
		goto p
	}
	if -1 < et {
		goto p
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if i3&1073741824 == 0 {
		goto p
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if i4&64 == 0 {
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
	i5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i5 == L {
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
	i7 = m.Env.PyErr_GivenExceptionMatches(m, Y, L)
	a = m.M
	b0 = i7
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
	i6 = m.G30
	b0 = base.B2i32(L == i6)
	goto aB
aD:
	ab = 1119
	goto d
ca:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto ck
	}
	ja = m.G8
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_GivenExceptionMatches(m, eA, jb)
	a = m.M
	if jc == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eB = Fn9102(m, b1)
	a = m.M
	if eB == 0 {
		goto aD
	}
	A = eB
	goto aC
cb:
	jg = m.Env.PyObject_GetAttr(m, A, eC)
	a = m.M
	B = jg
	goto cc
cd:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	jh = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[226])))
	ji = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if eH == 0 {
		goto cl
	}
	jj = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, B, eG)
	a = m.M
	Z = jj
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
	jk = m.Env.PyObject_GetAttr(m, B, eG)
	a = m.M
	Z = jk
	goto cm
cn:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto aF
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	eK = m.Env.PyObject_IsInstance(m, d, Z)
	a = m.M
	if eK == -1 {
		D = 0
		E = z
		F = Z
		G = b2
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	if eK == 0 {
		goto co
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jl = m.G22
	if eN == jl {
		goto cp
	}
	jm = m.G16
	if eN != jm {
		goto cq
	}
cp:
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if eO <= 1073741823 {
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
	jo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jp = m.G22
	eT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jo != jp {
		goto ct
	}
	if eT <= C {
		goto q
	}
	jq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(jq+C<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eU < 1073741824 {
		eW = eU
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
	fh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fh {
		goto J
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fi
	if fi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	ju = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[207])))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if fk == 0 {
		goto cv
	}
	jw = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, c, fj)
	a = m.M
	u = jw
cw:
	fl = 0
	fm = 1121
	if u != 0 {
		goto cx
	}
	D = fl
	E = aa
	F = h
	G = fm
	goto c
co:
	jA = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[227])))
	jB = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b9 == jB {
		goto cy
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	jD = m.G15
	if fu == jD {
		goto aK
	}
	if jC&268435456 == 0 {
		goto aK
	}
cy:
	jE = m.Env.PyNumber_Remainder(m, b9, ca)
	a = m.M
	ap = jE
cz:
	if ap != 0 {
		goto cA
	}
	ab = 1124
	goto d
cq:
	eQ = 1120
	ba = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ba == 0 {
		ab = eQ
		goto d
	}
	eR = 0
	jn = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jn)+112))
	if eS == eR {
		D = eR
		E = z
		F = ba
		G = eQ
		goto c
	}
	h = ba
	b3 = -1
	bb = eS
	goto aH
cr:
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
	eP = 0
	h = d
	b3 = eP
	bb = eP
	goto aH
q:
	eZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eZ {
		goto aL
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e0
	if e0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc == 0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e3
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == e3 {
		goto L
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == e6 {
		goto M
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e8
	if e8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
M:
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = X
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fa
	if bf == fa {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if p == 0 {
		N = q
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ff {
		N = q
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fg
	if fg == 0 {
		fJ = q
		goto b4
	}
	N = q
	goto e
cs:
	eX = m.T0[bb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eX != 0 {
		aa = eX
		bg = C
		goto cu
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto q
	}
	jr = m.G37
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = Fn9127(m, eY, js)
	a = m.M
	if jt != 0 {
		goto cB
	}
	D = 0
	E = q
	F = h
	G = 1120
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(b6))) = eW + 1
	b7 = b6
	goto aJ
ct:
	if eT <= C {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16+C<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eV {
		b7 = b5
		goto aJ
	}
	eW = eV
	b6 = b5
	goto aI
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
cv:
	jx = m.Env.PyObject_GetAttr(m, c, fj)
	a = m.M
	u = jx
	goto cw
cx:
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fn {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fn + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bh = m.Env.PyObject_VectorcallMethod(m, jz, b+64, int32(-2147483646), int32(0))
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto P
	}
	b8 = fo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		fq = b8
		goto cD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fp {
		goto P
	}
	fq = fp
cD:
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bh == 0 {
		D = fl
		E = aa
		F = h
		G = fm
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		q = aa
		C = bg
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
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
	jF = m.Env.PyUnicode_Format(m, b9, ca)
	a = m.M
	ap = jF
	goto cz
cA:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	jG = m.G26
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	aK = Fn9083(m, jH, b+68, -2147483647, cb)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fw
	if fw != 0 {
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
	Fn9136(m, aK, aq, aq, aq)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fx {
		bi = aq
		goto Q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fy
	if fy != 0 {
		bi = aq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bi = aq
Q:
	fz = 0
	D = bi
	E = fz
	F = fz
	G = 1123
	goto c
z:
	jQ = m.G33
	ad = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cF:
	jR = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[228])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if f0 == 0 {
		goto cG
	}
	jT = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	ae = jT
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	cg = 1109
	if ae == 0 {
		g1 = ad
		g2 = cg
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, jW, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f3 {
		goto aP
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f4
	if f4 != 0 {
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f5 + 1
cI:
	if ad == 0 {
		goto S
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f6 {
		goto S
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f7
	if f7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	jX = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jX == R {
		goto aQ
	}
	jY = m.G34
	if R == jY {
		goto aQ
	}
	jZ = m.G5
	if R != jZ {
		goto cJ
	}
aQ:
	j0 = m.G33
	ga = base.B2i32(R == j0)
cK:
	gb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gb {
		goto aR
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gc
	if gc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gd
	if ga == gd {
		goto cL
	}
	if dH != 0 {
		gg = base.B2i32(e == jQ)
		goto aS
	}
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ge <= gf {
		gg = gf
		goto aS
	}
	co = ge
	cp = 1110
aT:
	gZ = 0
	i = co
	j = gZ
	k = gZ
	l = f
	n = e
	o = cp
	goto a
bq:
	jL = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	ac = jL
	goto br
bs:
	fR = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[216])))
	fS = Fn9228(m, ac, jN)
	a = m.M
	if fS < fR {
		g7 = fR
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fT {
		goto aU
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fU
	if fU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	if fS == cd {
		goto z
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	fV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[212])))
	aL = Fn9083(m, jP, b+68, -2147483647, ce)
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
	fW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fW {
		goto aV
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fX
	if fX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto z
aW:
	g6 = 0
	i = g3
	j = g6
	k = g6
	l = g4
	n = e
	o = g5
	goto a
aN:
	g3 = 0
	g4 = g1
	g5 = g2
	goto aW
R:
	g0 = 0
	i = g0
	j = g0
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
	jU = m.Env.PyObject_GetAttr(m, c, fZ)
	a = m.M
	ae = jU
	goto cH
cJ:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if f9 < f8 {
		co = f8
		cp = cg
		goto aT
	}
	ga = f9
	goto cK
aX:
	goto cM
aY:
	j8 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[219])))
	j9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if gz == 0 {
		goto cN
	}
	ka = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, af, gy)
	a = m.M
	I = ka
cO:
	if I == 0 {
		goto aX
	}
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		goto aZ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gC
	kc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kd = m.G32
	if kc == kd {
		goto cP
	}
	ag = I
	bl = gC
	bm = -2147483645
	bn = b + 64 | 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kf
	gH = 0
	kg = Fn9083(m, ag, bn, bm, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kg
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo == gH {
		goto U
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gI {
		goto U
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ
	if gJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp != 0 {
		goto cQ
	}
	ha = H
	hb = e
	hc = 1112
	goto be
cL:
	gu = 0
	gv = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < gw {
		aw = gu
		ax = gv
		ay = b
		az = f
		aA = e
		goto Z
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = gw + 1
	aw = gu
	ax = gx
	ay = b
	az = f
	aA = e
	goto Z
aS:
	if gg != 0 {
		goto cR
	}
	H = f
cS:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gp
	gq = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[217])))
	ci = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[218])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j3, ci, j4)
	a = m.M
	if aM == gp {
		goto cT
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gr {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gr + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	af = aM
	goto aY
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	gh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gh {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gh + 1
cV:
	gi = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.Env.PyObject_VectorcallMethod(m, j2, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto a1
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a1:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gl
	if ch == 0 {
		co = gl
		cp = 1111
		goto aT
	}
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gm {
		goto a2
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gn
	if gn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = ch
	goto cS
cT:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto a3
	}
	j5 = m.G8
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, gs, j6)
	a = m.M
	if j7 != 0 {
		goto cW
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gt
	g3 = gt
	g4 = H
	g5 = 1112
	goto aW
a3:
	cj = Fn9102(m, ci)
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
	kb = m.Env.PyObject_GetAttr(m, af, gy)
	a = m.M
	I = kb
	goto cO
cP:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gD {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gD + 1
cX:
	gE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gE {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gE + 1
cY:
	ck = 4
	cl = b + 64
	gF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gF {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gG
	if gG != 0 {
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
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto a4
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gO
	kh = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[207])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if gQ == gO {
		goto cZ
	}
	kj = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, c, gP)
	a = m.M
	r = kj
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	gR = 1113
	if r == 0 {
		g1 = H
		g2 = gR
		goto aN
	}
	gS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gS {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gS + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aO = m.Env.PyObject_VectorcallMethod(m, km, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gT {
		goto V
	}
	cm = gT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		gV = cm
		goto c2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gU {
		goto V
	}
	gV = gU
c2:
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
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
		cs = gR
		goto R
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gX {
		goto a5
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gY
	if gY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ad = H
	goto cE
cZ:
	kk = m.Env.PyObject_GetAttr(m, c, gP)
	a = m.M
	r = kk
	goto c0
}
