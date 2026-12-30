//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p45"
	"unsafe"
)

func Fn307(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2333(m *base.Module, l0 int32) int32 {
	a := m.M
	var hI, b, hJ, cw, hK, hL, hM, cx, cy, bj, bJ, cz, cA, cB, cC, cD int32
	var cE, bK, hN, hO, hP, hQ, bL, cF, bM, cG, hR, cH, bN, hS, cI, hT int32
	var cJ, cK, cL, cM, cN, cO, cP, bO, Y, bk, cQ, cR, bP, hU, hV, aC int32
	var bl, ak, hW, hX, cS, cT, hY, cU, cV, bQ, a0, hZ, h0, bR, bm, bS int32
	var bT, bn, bo, bU, bp, bV, bW, h1, h2, cW, cX, bq, h3, br, cY, cZ int32
	var h4, c0, c1, c2, bX, bs, bt, h5, h6, h7, c3, h8, c4, h9, c5, ia int32
	var c6, ib, ic, bY, id, ie, ig, ih, bZ, ii, ij, c7, ik, il, c8, c9 int32
	var b0, im, in, da, a1, io, ip, aD, db, iq, ir, is, dc, dd, de, it int32
	var b1, df, iu, al, dg, iv, iw, aE, dh, di, ix, iy, iz, dj, dk, dl int32
	var dm, dn, iA, b2, do, iB, am, dp, iC, dq, aF, dr, iD, iE, iF, ds int32
	var dt, du, dv, D, iG, iH, iI, iJ, iK, iL, iM, dw, iN, iO, aG, N int32
	var iP, iQ, iR, iS, iT, iU, iV, b3, dx, aH, iW, iX, iY, dy, dz, dA int32
	var dB, dC, a2, iZ, i0, aI, i1, i2, W, bu, dD, dE, dF, a3, dG, aJ int32
	var dH, i3, i4, i5, dI, dJ, aK, dK, i6, i7, i8, dL, dM, aL, dN, i9 int32
	var ja, jb, dO, dP, aM, dQ, jc, jd, je, dR, dS, dT, dU, jf, jg, ag int32
	var jh, dV, ji, dW, jj, jk, an, dX, dY, bv, jl, jm, jn, dZ, d0, d1 int32
	var d2, jo, b4, jp, ao, jq, jr, aN, d3, d4, js, jt, ju, d5, d6, d7 int32
	var d8, d9, jv, b5, jw, ap, jx, jy, aO, ea, eb, jz, jA, jB, ec, ed int32
	var ee, ef, eg, jC, jD, ah, jE, eh, jF, ei, jG, jH, aq, ej, ek, b6 int32
	var jI, jJ, jK, el, em, en, eo, jL, b7, jM, ar, ep, jN, jO, aP, eq int32
	var er, jP, jQ, jR, es, et, eu, ev, ew, jS, b8, jT, as, ex, jU, jV int32
	var aQ, ey, ez, jW, jX, jY, eA, eB, eC, eD, eE, k, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, aR, bw, eF, kd, ke, kf int32
	var eG, eH, kg, kh, aS, eI, z, eJ, eK, eL, l, eM, eN, v, X, eO int32
	var eP, ki, o, kj, kk, eQ, eR, r, eS, kl, km, kn, eT, ko, kp, kq int32
	var eU, kr, ks, kt, eV, ku, kv, kw, eW, kx, ky, kz, eX, kA, kB, kC int32
	var kD, kE, kF, eY, kG, kH, eZ, e0, e1, kI, kJ, at, kK, e2, kL, kM int32
	var kN, e3, e4, e5, e6, e7, e8, e9, fa, kO, kP, aT, A, fb, fc, fd int32
	var bx, s, fe, ff, fg, E, fh, fi, kQ, w, kR, kS, fj, fk, G, a4 int32
	var fl, kT, kU, kV, fm, kW, kX, kY, fn, kZ, k0, k1, fo, k2, k3, k4 int32
	var k5, k6, k7, fp, k8, k9, fq, fr, fs, la, lb, au, lc, ft, ld, le int32
	var lf, fu, fv, fw, fx, fy, fz, fA, fB, lg, lh, aU, B, fC, fD, fE int32
	var n, fF, fG, fH, x, b9, fI, li, lj, p, lk, ll, fJ, fK, ab, t int32
	var fL, lm, ln, lo, fM, lp, lq, lr, fN, ls, lt, lu, fO, lv, lw, lx int32
	var fP, ly, lz, lA, fQ, lB, lC, lD, lE, lF, lG, fR, lH, lI, fS, fT int32
	var fU, lJ, lK, av, lL, fV, lM, lN, lO, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, lP, lQ, aV, f4, f5, C, f6, f7, f8, u, f9, ga, Z, F, ca int32
	var gb, lR, lS, y, lT, lU, gc, gd, H, ge, lV, lW, lX, gf, lY, lZ int32
	var l1, gg, l2, l3, l4, gh, l5, l6, l7, l8, l9, ma, gi, mb, mc, gj int32
	var gk, gl, md, me, aw, mf, gm, mg, mh, mi, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, mj, mk, a5, ml, mm, aW, gy, gz, gA, gB, mn, mo int32
	var mp, gC, gD, aX, gE, gF, mq, mr, ms, gG, gH, I, J, K, L, O int32
	var P, Q, gI, d, e, f, g, h, gJ, gK, R, S, T, U, gL, gM int32
	var a6, a7, a8, a9, ba, bb, gN, gO, bc, bd, by, bz, gP, gQ, ac, ad int32
	var mt, mu, mv, cb, cc, gR, gS, i, j, c, mw, mx, my, mz, mA, be int32
	var bf, mB, bA, gT, mC, bB, cd, bg, ce, cf, cg, mD, mE, mF, mG, mH int32
	var gU, gV, ch, gW, mI, bC, gX, ae, ci, ax, gY, aa, gZ, g0, cj, g1 int32
	var g2, g3, g4, g5, g6, mJ, mK, g7, g8, g9, aY, aZ, q, bD, ha, hb int32
	var hc, hd, he, hf, mL, ay, bE, hg, hh, mM, ai, hi, mN, bF, ck, bh int32
	var cl, cm, cn, mO, hj, hk, bi, co, mP, cp, hl, hm, hn, az, mQ, mR int32
	var ho, cq, cr, mS, aj, bG, cs, bH, hp, hq, ct, aA, hr, hs, ht, hu int32
	var hv, mT, mU, hw, mV, hx, hy, V, mW, mX, hz, aB, mY, hA, hB, hC int32
	var hD, hE, mZ, bI, m0, hF, hG, af, m1, m2, hH, cu, cv int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni int64
	var nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	_, _, _, _, _, _, _ = hR, kK, lc, lL, mf, mK, mY
	hI = m.G0
	b = hI - 240
	m.G0 = b
	hJ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[0])))
	if cw == 0 {
		goto aO
	}
	if cw != l0 {
		goto aP
	}
	cu = 0
	cv = b
v:
	m.G0 = cv + 240
	return cu
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cx + 1
aQ:
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[0]))) = l0
	bj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1]))) = bj
	bJ = 0
	if bj != 0 {
		goto aR
	}
	i = b
	j = bJ
	c = 1
b:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[0])))
	if mx == 0 {
		goto aS
	}
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	if j^1|base.B2i32(mz == 0) != 0 {
		goto h
	}
	mA = m.G1
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[2])))
	if bf == 0 {
		goto m
	}
	mB = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[3])))
	if bA < 1 {
		goto w
	}
	gT = bA + -1
	mC = *(*int32)(unsafe.Add(a, uint32(bf+gT<<3)+4))
	if mC < c {
		goto m
	}
	if bA == 1 {
		goto w
	}
	bB = 0
	cd = gT
aT:
	bg = int32(uint32(cd-bB)>>1) + bB
	ce = *(*int32)(unsafe.Add(a, uint32(bf+bg<<3)+4))
	if c < ce {
		cf = bB
		cg = bg
		goto aU
	}
	if c <= ce {
		ch = bg
		goto aV
	}
	cf = bg + 1
	cg = cd
aU:
	if cf < cg {
		bB = cf
		cd = cg
		goto aT
	}
	gU = bg
	gV = ce
aW:
	ch = gU + base.B2i32(gV < c)
aV:
	if bA <= ch {
		goto m
	}
	gW = bf + ch<<3
	mI = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	if mI != c {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		V = bC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gX + 1
	V = bC
f:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	hz = 0
	aB = m.Env.PyFrame_New(m, be, V, mX, hz)
	a = m.M
	if aB == hz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = c
	mY = m.Env.PyTraceBack_Here(m, aB)
	a = m.M
aX:
	hA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hA {
		goto x
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hB
	if hB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if aB == 0 {
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hC {
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hD
	if hD != 0 {
		goto h
	}
	hE = aB
aY:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
h:
	mZ = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[0])))
	if bI == 0 {
		af = i
		goto i
	}
	m0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[0]))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hF {
		af = i
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hG
	if hG != 0 {
		af = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	af = i
i:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[0])))
	if m2 != 0 {
		goto aZ
	}
	hH = -1
a0:
	cu = hH
	cv = af
	goto v
aP:
	hK = m.G1
	hL = m.G6
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+98681)
	a = m.M
	cu = -1
	cv = b
	goto v
aR:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz + 1
a1:
	cA = m.G1
	cB = m.Env.PyImport_AddModuleRef(m, cA+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4]))) = cB
	if cB == 0 {
		i = b
		j = bJ
		c = 1
		goto b
	}
	cC = m.G1
	cD = m.Env.PyImport_AddModuleRef(m, cC+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5]))) = cD
	if cD == 0 {
		i = b
		j = bJ
		c = 1
		goto b
	}
	cE = 0
	bK = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[0])))
	hO = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	hP = m.Env.PyObject_SetAttrString(m, hN, bK+80526, hO)
	a = m.M
	if !(cE <= hP) {
		i = b
		j = cE
		c = 1
		goto b
	}
	hQ = m.G7
	bL = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if bL&-65536 == 51314688 {
		goto a2
	}
	cF = 16
	*(*int32)(unsafe.Add(a, uint32(b+cF))) = int32(uint32(bL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(bL)>>(uint(cF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM + 52911
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM + 43845
	cG = b + 32
	hR = m.Env.PyOS_snprintf(m, cG, int32(200), bM+65154, b)
	a = m.M
	cH = 1
	bN = 0
	hS = m.Env.PyErr_WarnEx(m, bN, cG, cH)
	a = m.M
	if hS < bN {
		i = b
		j = bN
		c = cH
		goto b
	}
a2:
	cI = 0
	hT = m.G1
	cJ = m.Env.PyTuple_New(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[6]))) = cJ
	if cJ == 0 {
		i = b
		j = cI
		c = 1
		goto b
	}
	cK = 0
	cL = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, cL+100125, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[7]))) = cM
	if cM == 0 {
		i = b
		j = cK
		c = 1
		goto b
	}
	cN = 0
	cO = m.G1
	cP = m.Env.PyUnicode_FromStringAndSize(m, cO+100125, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[8]))) = cP
	if cP == 0 {
		i = b
		j = cN
		c = 1
		goto b
	}
	bO = 0
	Y = m.Env.PyBytes_FromStringAndSize(m, bO, int32(1136))
	a = m.M
	if Y == bO {
		i = b
		j = bO
		c = 1
		goto b
	}
	bk = Y + 16
	cQ = 0
	cR = cQ
	bP = cQ
a3:
	hU = m.G1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+175008+bP))))
	aC = cR
	bl = hV | 65280
	ak = bP + 1
a4:
	if bl&1 == 0 {
		goto a5
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+175008+ak))))
	*(*uint8)(unsafe.Add(a, uint32(bk+aC))) = uint8(hX)
	cS = 1
	bn = aC + cS
	bo = ak + cS
a6:
	if 1136 <= uint32(bn) {
		goto a7
	}
	if bl&512 == 0 {
		cR = bn
		bP = bo
		goto a3
	}
	aC = bn
	bl = int32(uint32(bl) >> 1)
	ak = bo
	goto a4
a7:
	if bo != 734 {
		goto a8
	}
	bU = 0
	bp = bU
	bV = bU
	bW = bU
a9:
	h1 = m.G1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+174640+bp))))
	cW = h2 & 63
	cX = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, bk+bV, cW, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bq == cX {
		br = bq
		goto y
	}
	if uint32(bW) < 14 {
		br = bq
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	br = h3
y:
	if br != 0 {
		goto ba
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	i = b
	j = 0
	c = 1
	goto b
a5:
	cT = ak + 2
	hY = m.G1
	cU = hY + 175008 + ak
	cV = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	bQ = cV & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+1))))
	if cV <= -1 {
		goto bb
	}
	bR = cT
	bm = a0
	bS = bQ
A:
	bT = bm + 3
	if bT == 0 {
		goto bc
	}
	base.MemoryCopy(m, bk+aC, bk+(aC-(bS+bm))+-3, bT)
bc:
	bn = bT + aC
	bo = bR
	goto a6
bb:
	if !(base.I32_extend8_s(a0) < 0) {
		bR = cT
		bm = a0 & 31
		bS = a0<<2&384 + bQ
		goto A
	}
	hZ = m.G1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+175008+ak+2))))
	bR = ak + 3
	bm = h0
	bS = a0<<7&16256 + bQ
	goto A
a8:
	mt = m.G1
	mu = m.G6
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+64376)
	a = m.M
	cb = 0
	cc = 1
	gR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gR {
		i = b
		j = cb
		c = cc
		goto b
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gS
	if gS != 0 {
		i = b
		j = cb
		c = cc
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = b
	j = cb
	c = cc
	goto b
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto B
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	bX = 32
be:
	bs = 0
	bt = 1
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+853828+bX)))
	h7 = m.Env.PyObject_Hash(m, h6)
	a = m.M
	if h7 == -1 {
		i = b
		j = bs
		c = bt
		goto b
	}
	c3 = bX + 4
	if c3 != 392 {
		bX = c3
		goto be
	}
	h8 = m.G1
	c4 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[9]))) = c4
	if c4 == 0 {
		i = b
		j = bs
		c = bt
		goto b
	}
	h9 = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[10]))) = c5
	if c5 == 0 {
		i = b
		j = bs
		c = bt
		goto b
	}
	ia = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[11]))) = c6
	if c6 == 0 {
		i = b
		j = bs
		c = bt
		goto b
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[12])))
	if ic == 0 {
		goto bf
	}
	bY = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[0])))
	ie = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[13])))
	ig = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[14])))
	ih = m.Env.PyObject_SetAttr(m, id, ie, ig)
	a = m.M
	if ih < 0 {
		goto j
	}
bf:
	bZ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bZ == 0 {
		goto j
	}
	ii = m.G1
	ij = m.Env.PyDict_GetItemString(m, bZ, ii+52911)
	a = m.M
	if ij != 0 {
		goto bg
	}
	c7 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[0])))
	il = m.Env.PyDict_SetItemString(m, bZ, c7+52911, ik)
	a = m.M
	if il < 0 {
		goto j
	}
bg:
	c8 = m.G1
	m3 = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m3
	c9 = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[15]))) = c9
	if c9 == 0 {
		goto j
	}
	b0 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = im
	in = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = in
	da = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16]))) = da
	if da == 0 {
		goto j
	}
	a1 = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[17])))
	aD = Fn2334(m, ip, a1, a1, a1, a1)
	a = m.M
	if aD != 0 {
		goto bh
	}
	ac = b
	ad = 3
g:
	i = ac
	j = 1
	c = ad
	goto b
ba:
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h4+853828+bp+32))) = br
	c0 = bW + 1
	if c0 != 90 {
		bp = bp + 4
		bV = bV + cW
		bW = c0
		goto a9
	}
	goto bd
j:
	ac = b
	ad = 1
	goto g
bh:
	db = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	ir = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
	is = m.Env.PyDict_SetItem(m, iq, ir, aD)
	a = m.M
	if 0 <= is {
		goto bi
	}
	O = aD
	P = 3
	Q = a1
d:
	gI = 0
	d = O
	e = P
	f = Q
	g = gI
	h = gI
a:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		goto C
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
	if gK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if g == 0 {
		a6 = e
		a7 = f
		a8 = h
		goto o
	}
	R = e
	S = f
	T = g
	U = h
e:
	gL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gL {
		a6 = R
		a7 = S
		a8 = U
		goto o
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gM
	if gM != 0 {
		a6 = R
		a7 = S
		a8 = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	a6 = R
	a7 = S
	a8 = U
o:
	if a8 == 0 {
		bc = a6
		bd = a7
		goto p
	}
	a9 = a6
	ba = a7
	bb = a8
D:
	gN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gN {
		bc = a9
		bd = ba
		goto p
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gO
	if gO != 0 {
		bc = a9
		bd = ba
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	bc = a9
	bd = ba
p:
	if bd == 0 {
		ac = b
		ad = bc
		goto g
	}
	by = bc
	bz = bd
bj:
	gP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gP {
		ac = b
		ad = by
		goto g
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gQ
	if gQ != 0 {
		ac = b
		ad = by
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ac = b
	ad = by
	goto g
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	de = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = it
	b1 = 0
	df = 1
	iu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[20])))
	al = Fn2334(m, iu, b+32, df, b1, b1)
	a = m.M
	if al == 0 {
		i = b
		j = df
		c = 4
		goto b
	}
	dg = 4
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[19])))
	aE = Fn2335(m, al, iw)
	a = m.M
	if aE == 0 {
		O = al
		P = dg
		Q = b1
		goto d
	}
	dh = 0
	di = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	iy = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[21])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, aE)
	a = m.M
	if iz < dh {
		I = al
		J = dg
		K = dh
		L = aE
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	dn = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iA
	b2 = 0
	do = 1
	iB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[23])))
	am = Fn2334(m, iB, b+32, do, b2, b2)
	a = m.M
	if am != 0 {
		goto bk
	}
	i = b
	j = do
	c = 6
	goto b
n:
	O = W
	P = a3
	Q = 0
	goto d
c:
	d = I
	e = J
	f = K
	g = L
	h = 0
	goto a
bk:
	dp = 6
	iC = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[22])))
	aF = Fn2335(m, am, dq)
	a = m.M
	if aF == 0 {
		O = am
		P = dp
		Q = b2
		goto d
	}
	dr = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	iF = m.Env.PyDict_SetItem(m, iE, dq, aF)
	a = m.M
	if iF < dr {
		I = am
		J = dp
		K = dr
		L = aF
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	D = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iI
	m4 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = m8
	iJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iK
	m9 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = m9
	iL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iM
	na = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = na
	dw = 1
	iN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	iO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	aG = Fn2334(m, iN, b+32, 21, iO, dw)
	a = m.M
	if aG == 0 {
		i = b
		j = dw
		c = 8
		goto b
	}
	N = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iR
	nb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = nf
	iS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iT
	ng = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ng
	iU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iV
	nh = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = nh
	b3 = 0
bl:
	dx = *(*int32)(unsafe.Add(a, uint32(b+32+b3)))
	aH = Fn2335(m, aG, dx)
	a = m.M
	if aH == 0 {
		goto J
	}
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
	iY = m.Env.PyDict_SetItem(m, iX, dx, aH)
	a = m.M
	if iY < 0 {
		goto J
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	dA = b3 + 4
	if dA != 84 {
		b3 = dA
		goto bl
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dB {
		goto L
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC
	if dC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
L:
	a2 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iZ
	ni = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ni
	i0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i0
	aI = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	i2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[44])))
	W = Fn2334(m, i1, b+32, 4, i2, aI)
	a = m.M
	if W != 0 {
		goto bm
	}
	i = b
	j = aI
	c = 31
	goto b
J:
	I = aG
	J = 8
	K = 0
	L = aH
	goto c
bm:
	bu = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[42])))
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
	dF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	a3 = 31
	dG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	aJ = Fn2335(m, W, dG)
	a = m.M
	if aJ == 0 {
		goto n
	}
	dH = 0
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	i5 = m.Env.PyDict_SetItem(m, i4, dG, aJ)
	a = m.M
	if i5 < dH {
		I = W
		J = a3
		K = dH
		L = aJ
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dI {
		goto M
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dJ
	if dJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	aK = Fn2335(m, W, dF)
	a = m.M
	if aK == 0 {
		goto n
	}
	dK = 0
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	i8 = m.Env.PyDict_SetItem(m, i7, dF, aK)
	a = m.M
	if i8 < dK {
		I = W
		J = a3
		K = dK
		L = aK
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dL {
		goto N
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dM
	if dM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	aL = Fn2335(m, W, dE)
	a = m.M
	if aL == 0 {
		goto n
	}
	dN = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[1])))
	jb = m.Env.PyDict_SetItem(m, ja, dE, aL)
	a = m.M
	if jb < dN {
		I = W
		J = a3
		K = dN
		L = aL
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	aM = Fn2335(m, W, dD)
	a = m.M
	if aM == 0 {
		goto n
	}
	dQ = 0
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	je = m.Env.PyDict_SetItem(m, jd, dD, aM)
	a = m.M
	if je < dQ {
		I = W
		J = a3
		K = dQ
		L = aM
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dR {
		goto P
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
P:
	dT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dT {
		goto Q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dU
	if dU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[18])))
	ag = Fn2336(m, jg)
	a = m.M
	if ag == 0 {
		i = b
		j = aI
		c = 33
		goto b
	}
	jh = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[46])))
	ji = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if dW == 0 {
		goto bn
	}
	jj = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, ag, dV)
	a = m.M
	an = jj
bo:
	if an != 0 {
		goto bp
	}
	O = ag
	P = 33
	Q = 0
	goto d
bn:
	jk = m.Env.PyObject_GetAttr(m, ag, dV)
	a = m.M
	an = jk
	goto bo
bp:
	dX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dX {
		goto R
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dY
	if dY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	bv = 0
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[15])))
	jn = m.Env.PyObject_RichCompare(m, an, jm, bv)
	a = m.M
	dZ = Fn2337(m, jn)
	a = m.M
	if !(bv <= dZ) {
		R = 33
		S = 0
		T = an
		U = bv
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if dZ == 0 {
		goto bq
	}
	d2 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jo
	b4 = 0
	jp = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[23])))
	ao = Fn2334(m, jp, b+32, 1, b4, b4)
	a = m.M
	if ao != 0 {
		goto br
	}
	ac = b
	ad = 34
	goto g
k:
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[18])))
	ah = Fn2336(m, jD)
	a = m.M
	if ah != 0 {
		goto bs
	}
	i = b
	j = aI
	c = 38
	goto b
T:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	goto k
bq:
	d9 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jv
	b5 = 0
	jw = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[20])))
	ap = Fn2334(m, jw, b+32, 1, b5, b5)
	a = m.M
	if ap != 0 {
		goto bt
	}
	ac = b
	ad = 36
	goto g
br:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[47])))
	aN = Fn2335(m, ao, jr)
	a = m.M
	if aN == 0 {
		R = 34
		S = b4
		T = ao
		U = 0
		goto e
	}
	d3 = 0
	d4 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	jt = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[48])))
	ju = m.Env.PyDict_SetItem(m, js, jt, aN)
	a = m.M
	if !(d3 <= ju) {
		I = aN
		J = 34
		K = d3
		L = ao
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d7 {
		goto k
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d8
	if d8 == 0 {
		eg = ao
		goto T
	}
	goto k
bt:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[47])))
	aO = Fn2335(m, ap, jy)
	a = m.M
	if aO == 0 {
		R = 36
		S = b5
		T = ap
		U = 0
		goto e
	}
	ea = 0
	eb = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	jA = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[48])))
	jB = m.Env.PyDict_SetItem(m, jz, jA, aO)
	a = m.M
	if !(ea <= jB) {
		I = aO
		J = 36
		K = ea
		L = ap
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
V:
	ee = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ee {
		goto k
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ef
	if ef != 0 {
		goto k
	}
	eg = ap
	goto T
bs:
	jE = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[46])))
	jF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if ei == 0 {
		goto bu
	}
	jG = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, ah, eh)
	a = m.M
	aq = jG
bv:
	if aq != 0 {
		goto bw
	}
	R = 38
	S = 0
	T = ah
	U = bv
	goto e
bu:
	jH = m.Env.PyObject_GetAttr(m, ah, eh)
	a = m.M
	aq = jH
	goto bv
bw:
	ej = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	b6 = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[16])))
	jK = m.Env.PyObject_RichCompare(m, aq, jJ, b6)
	a = m.M
	el = Fn2337(m, jK)
	a = m.M
	if !(b6 <= el) {
		O = aq
		P = 38
		Q = b6
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < em {
		goto X
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = en
	if en != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	if el == 0 {
		goto bx
	}
	eo = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jL
	b7 = 0
	jM = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[23])))
	ar = Fn2334(m, jM, b+32, 1, b7, b7)
	a = m.M
	if ar != 0 {
		goto by
	}
	ac = b
	ad = 39
	goto g
l:
	k = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j0
	nj = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nk
	j1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j6
	nl = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = no
	j7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kc
	np = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = np
	aR = Fn2338(m, b+32, 28)
	a = m.M
	if aR != 0 {
		goto bz
	}
	i = b
	j = aI
	c = 43
	goto b
Y:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	goto l
bx:
	ew = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jS
	b8 = 0
	jT = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[20])))
	as = Fn2334(m, jT, b+32, 1, b8, b8)
	a = m.M
	if as != 0 {
		goto bA
	}
	ac = b
	ad = 41
	goto g
by:
	ep = 39
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[49])))
	aP = Fn2335(m, ar, jO)
	a = m.M
	if aP == 0 {
		O = ar
		P = ep
		Q = b7
		goto d
	}
	eq = 0
	er = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	jQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[55])))
	jR = m.Env.PyDict_SetItem(m, jP, jQ, aP)
	a = m.M
	if jR < eq {
		I = ar
		J = ep
		K = eq
		L = aP
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < es {
		goto Z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = et
	if et != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eu {
		goto l
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ev
	if ev == 0 {
		eE = ar
		goto Y
	}
	goto l
bA:
	ex = 41
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[49])))
	aQ = Fn2335(m, as, jV)
	a = m.M
	if aQ == 0 {
		O = as
		P = ex
		Q = b8
		goto d
	}
	ey = 0
	ez = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	jX = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[55])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, aQ)
	a = m.M
	if jY < ey {
		I = as
		J = ex
		K = ey
		L = aQ
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eC {
		goto l
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eD
	if eD != 0 {
		goto l
	}
	eE = as
	goto Y
bz:
	bw = 0
	eF = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	ke = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[56])))
	kf = m.Env.PyDict_SetItem(m, kd, ke, aR)
	a = m.M
	if !(bw <= kf) {
		O = aR
		P = 43
		Q = bw
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto ab
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[55])))
	aS = Fn2336(m, kh)
	a = m.M
	if aS == 0 {
		i = b
		j = aI
		c = 75
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	eI = 75
	z = m.Env.PyTuple_FromArray(m, b+32, int32(1))
	a = m.M
	if z == 0 {
		O = aS
		P = eI
		Q = bw
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto ac
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK
	if eK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ac:
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eL {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eL + 1
bB:
	l = Fn2339(m, z)
	a = m.M
	if l == 0 {
		I = z
		J = eI
		K = bw
		L = z
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eM {
		goto ad
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	if eN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	v = Fn2340(m, l)
	a = m.M
	if v == 0 {
		R = 75
		S = 0
		T = z
		U = l
		goto e
	}
	X = 75
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[57])))
	ki = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[58])))
	o = Fn2341(m, v, l, eP, eP, ki, 0)
	a = m.M
	if o == 0 {
		d = v
		e = X
		f = 0
		g = z
		h = l
		goto a
	}
	if l == z {
		goto bC
	}
	kj = m.G1
	kk = m.Env.PyDict_SetItemString(m, o, kj+80962, z)
	a = m.M
	if kk < 0 {
		d = v
		e = X
		f = o
		g = z
		h = l
		goto a
	}
bC:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		d = v
		e = X
		f = o
		g = 0
		h = l
		goto a
	}
	eS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59])))
	km = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[60])))
	kn = m.Env.PyDict_SetItem(m, r, kl, km)
	a = m.M
	if kn < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	eT = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[61])))
	kp = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[62])))
	kq = m.Env.PyDict_SetItem(m, r, ko, kp)
	a = m.M
	if kq < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	eU = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[63])))
	ks = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	kt = m.Env.PyDict_SetItem(m, r, kr, ks)
	a = m.M
	if kt < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	eV = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[64])))
	kv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[21])))
	kw = m.Env.PyDict_SetItem(m, r, ku, kv)
	a = m.M
	if kw < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	eW = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[65])))
	ky = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[66])))
	kz = m.Env.PyDict_SetItem(m, r, kx, ky)
	a = m.M
	if kz < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	eX = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[67])))
	kB = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[68])))
	kC = m.Env.PyDict_SetItem(m, r, kA, kB)
	a = m.M
	if kC < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kE = m.G11
	kF = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[69])))
	if kD != kE {
		goto bD
	}
	kG = m.Env.PyDict_SetItem(m, o, eY, r)
	a = m.M
	eZ = kG
bE:
	if eZ < 0 {
		d = v
		e = X
		f = o
		g = r
		h = l
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[57])))
	at = Fn2342(m, v, kJ, l, o)
	a = m.M
	if at != 0 {
		goto bF
	}
	d = v
	e = X
	f = o
	g = 0
	h = l
	goto a
bD:
	kH = m.Env.PyObject_SetItem(m, o, eY, r)
	a = m.M
	eZ = kH
	goto bE
bF:
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	e2 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	kM = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[57])))
	kN = m.Env.PyDict_SetItem(m, kL, kM, at)
	a = m.M
	if kN < 0 {
		d = v
		e = X
		f = o
		g = at
		h = l
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[55])))
	aT = Fn2336(m, kP)
	a = m.M
	if aT == 0 {
		i = b
		j = 1
		c = 101
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	A = m.Env.PyTuple_FromArray(m, b+32, int32(1))
	a = m.M
	if A == 0 {
		a9 = 101
		ba = 0
		bb = aT
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fb {
		goto ak
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc
	if fc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ak:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fd + 1
bG:
	bx = 101
	s = Fn2339(m, A)
	a = m.M
	if s == 0 {
		fe = 0
		d = A
		e = bx
		f = fe
		g = fe
		h = A
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	E = Fn2340(m, s)
	a = m.M
	if E == 0 {
		O = A
		P = bx
		Q = s
		goto d
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[51])))
	kQ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[58])))
	w = Fn2341(m, E, s, fi, fi, kQ, 0)
	a = m.M
	if w == 0 {
		d = A
		e = bx
		f = s
		g = 0
		h = E
		goto a
	}
	if s == A {
		goto bH
	}
	kR = m.G1
	kS = m.Env.PyDict_SetItemString(m, w, kR+80962, A)
	a = m.M
	if kS < 0 {
		d = A
		e = bx
		f = s
		g = w
		h = E
		goto a
	}
bH:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto am
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		R = 101
		S = s
		T = w
		U = E
		goto e
	}
	a4 = 101
	fl = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[59])))
	kU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[70])))
	kV = m.Env.PyDict_SetItem(m, G, kT, kU)
	a = m.M
	if kV < 0 {
		d = G
		e = a4
		f = s
		g = w
		h = E
		goto a
	}
	fm = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[61])))
	kX = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[71])))
	kY = m.Env.PyDict_SetItem(m, G, kW, kX)
	a = m.M
	if kY < 0 {
		d = G
		e = a4
		f = s
		g = w
		h = E
		goto a
	}
	fn = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[64])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[21])))
	k1 = m.Env.PyDict_SetItem(m, G, kZ, k0)
	a = m.M
	if k1 < 0 {
		d = G
		e = a4
		f = s
		g = w
		h = E
		goto a
	}
	fo = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[65])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[66])))
	k4 = m.Env.PyDict_SetItem(m, G, k2, k3)
	a = m.M
	if k4 < 0 {
		d = G
		e = a4
		f = s
		g = w
		h = E
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k6 = m.G11
	k7 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[69])))
	if k5 != k6 {
		goto bI
	}
	k8 = m.Env.PyDict_SetItem(m, w, fp, G)
	a = m.M
	fq = k8
bJ:
	if fq < 0 {
		d = G
		e = a4
		f = s
		g = w
		h = E
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fr {
		goto an
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fs
	if fs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[51])))
	au = Fn2342(m, E, lb, s, w)
	a = m.M
	if au != 0 {
		goto bK
	}
	R = 101
	S = s
	T = w
	U = E
	goto e
bI:
	k9 = m.Env.PyObject_SetItem(m, w, fp, G)
	a = m.M
	fq = k9
	goto bJ
bK:
	lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	ft = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[1])))
	le = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[51])))
	lf = m.Env.PyDict_SetItem(m, ld, le, au)
	a = m.M
	if !(0 <= lf) {
		d = au
		e = 101
		f = s
		g = w
		h = E
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fu {
		goto ao
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fv
	if fv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fy {
		goto aq
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fz
	if fz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto ar
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	if fB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[55])))
	aU = Fn2336(m, lh)
	a = m.M
	if aU == 0 {
		i = b
		j = 1
		c = 115
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	B = m.Env.PyTuple_FromArray(m, b+32, int32(1))
	a = m.M
	if B == 0 {
		by = 115
		bz = aU
		goto bj
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		goto as
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fD
	if fD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
as:
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fE + 1
bL:
	n = Fn2339(m, B)
	a = m.M
	if n == 0 {
		a9 = 115
		ba = B
		bb = B
		goto D
	}
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	fH = 115
	x = Fn2340(m, n)
	a = m.M
	if x == 0 {
		R = fH
		S = 0
		T = n
		U = B
		goto e
	}
	b9 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	li = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[58])))
	lj = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[73])))
	p = Fn2341(m, x, n, fI, fI, li, lj)
	a = m.M
	if p == 0 {
		R = fH
		S = x
		T = n
		U = B
		goto e
	}
	if n == B {
		goto bM
	}
	lk = m.G1
	ll = m.Env.PyDict_SetItemString(m, p, lk+80962, B)
	a = m.M
	if !(0 <= ll) {
		d = p
		e = 115
		f = x
		g = n
		h = B
		goto a
	}
bM:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fJ {
		goto au
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fK
	if fK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	ab = 115
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		I = p
		J = ab
		K = x
		L = n
		goto c
	}
	fL = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[59])))
	ln = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[42])))
	lo = m.Env.PyDict_SetItem(m, t, lm, ln)
	a = m.M
	if lo < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	fM = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[74])))
	lq = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[60])))
	lr = m.Env.PyDict_SetItem(m, t, lp, lq)
	a = m.M
	if lr < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	fN = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[75])))
	lt = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[60])))
	lu = m.Env.PyDict_SetItem(m, t, ls, lt)
	a = m.M
	if lu < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	fO = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[76])))
	lw = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[68])))
	lx = m.Env.PyDict_SetItem(m, t, lv, lw)
	a = m.M
	if lx < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	fP = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[77])))
	lz = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[68])))
	lA = m.Env.PyDict_SetItem(m, t, ly, lz)
	a = m.M
	if lA < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	fQ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[78])))
	lC = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[79])))
	lD = m.Env.PyDict_SetItem(m, t, lB, lC)
	a = m.M
	if lD < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lF = m.G11
	lG = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[69])))
	if lE != lF {
		goto bN
	}
	lH = m.Env.PyDict_SetItem(m, p, fR, t)
	a = m.M
	fS = lH
bO:
	if fS < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = t
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fT {
		goto av
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fU
	if fU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[72])))
	av = Fn2342(m, x, lK, n, p)
	a = m.M
	if av == 0 {
		I = p
		J = ab
		K = x
		L = n
		goto c
	}
	lL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	fV = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	lN = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[72])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, av)
	a = m.M
	if lO < 0 {
		d = p
		e = ab
		f = x
		g = n
		h = av
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fW {
		goto aw
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fX
	if fX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	fY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fY {
		goto ax
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fZ
	if fZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	f0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f0 {
		goto ay
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f1
	if f1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f2 {
		goto az
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f3
	if f3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[55])))
	aV = Fn2336(m, lQ)
	a = m.M
	if aV != 0 {
		goto bP
	}
	i = b
	j = 1
	c = 134
	goto b
bN:
	lI = m.Env.PyObject_SetItem(m, p, fR, t)
	a = m.M
	fS = lI
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	f4 = 134
	f5 = 0
	C = m.Env.PyTuple_FromArray(m, b+32, int32(1))
	a = m.M
	if C == 0 {
		R = f4
		S = 0
		T = aV
		U = f5
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f6 {
		goto aA
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f7
	if f7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f8 + 1
bQ:
	u = Fn2339(m, C)
	a = m.M
	if u == 0 {
		R = f4
		S = C
		T = C
		U = f5
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f9 {
		goto aB
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ga
	if ga != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	Z = 134
	F = Fn2340(m, u)
	a = m.M
	if F == 0 {
		O = u
		P = Z
		Q = C
		goto d
	}
	ca = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[80])))
	lR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	lS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[81])))
	y = Fn2341(m, F, u, gb, gb, lR, lS)
	a = m.M
	if y == 0 {
		I = u
		J = Z
		K = C
		L = F
		goto c
	}
	if u == C {
		goto bR
	}
	lT = m.G1
	lU = m.Env.PyDict_SetItemString(m, y, lT+80962, C)
	a = m.M
	if lU < 0 {
		d = u
		e = Z
		f = C
		g = F
		h = y
		goto a
	}
bR:
	gc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gc {
		goto aC
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gd
	if gd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = u
		e = Z
		f = 0
		g = F
		h = y
		goto a
	}
	ge = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[82])))
	lW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[83])))
	lX = m.Env.PyDict_SetItem(m, H, lV, lW)
	a = m.M
	if lX < 0 {
		d = u
		e = Z
		f = H
		g = F
		h = y
		goto a
	}
	gf = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[84])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[83])))
	l1 = m.Env.PyDict_SetItem(m, H, lY, lZ)
	a = m.M
	if l1 < 0 {
		d = u
		e = Z
		f = H
		g = F
		h = y
		goto a
	}
	gg = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[85])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[83])))
	l4 = m.Env.PyDict_SetItem(m, H, l2, l3)
	a = m.M
	if l4 < 0 {
		d = u
		e = Z
		f = H
		g = F
		h = y
		goto a
	}
	gh = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[86])))
	l6 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[87])))
	l7 = m.Env.PyDict_SetItem(m, H, l5, l6)
	a = m.M
	if l7 < 0 {
		d = u
		e = Z
		f = H
		g = F
		h = y
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l9 = m.G11
	ma = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[69])))
	if l8 != l9 {
		goto bS
	}
	mb = m.Env.PyDict_SetItem(m, y, gi, H)
	a = m.M
	gj = mb
bT:
	if gj < 0 {
		d = u
		e = Z
		f = H
		g = F
		h = y
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gk {
		goto aD
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gl
	if gl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[80])))
	aw = Fn2342(m, F, me, u, y)
	a = m.M
	if aw != 0 {
		goto bU
	}
	d = u
	e = Z
	f = 0
	g = F
	h = y
	goto a
bS:
	mc = m.Env.PyObject_SetItem(m, y, gi, H)
	a = m.M
	gj = mc
	goto bT
bU:
	mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	gm = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	mh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[80])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, aw)
	a = m.M
	if mi < 0 {
		d = u
		e = Z
		f = aw
		g = F
		h = y
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gn {
		goto aE
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gp
	if gp != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	gq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gq {
		goto aF
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gr
	if gr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	gs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gs {
		goto aG
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gt
	if gt != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	gu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gu {
		goto aH
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gv
	if gv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	gw = 1
	gx = 149
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[22])))
	a5 = Fn2336(m, mk)
	a = m.M
	if a5 == 0 {
		i = b
		j = gw
		c = gx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mm
	aW = Fn2343(m, a5, b+36, -2147483647)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gy {
		goto aI
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gz
	if gz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aI:
	if aW == 0 {
		i = b
		j = gw
		c = gx
		goto b
	}
	gA = 0
	gB = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[1])))
	mo = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[88])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aW)
	a = m.M
	if !(gA <= mp) {
		O = aW
		P = 149
		Q = gA
		goto d
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gC {
		goto aJ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gD
	if gD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		goto j
	}
	gE = 0
	gF = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
	mr = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[89])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, aX)
	a = m.M
	if !(gE <= ms) {
		O = aX
		P = 1
		Q = gE
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gG {
		af = b
		goto i
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gH
	if gH != 0 {
		af = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	af = b
	goto i
m:
	ae = *(*int32)(unsafe.Add(a, uint32(be)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = ci
	if ae == ci {
		goto bV
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gY + 1
bW:
	aa = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if aa == 0 {
		goto aK
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gZ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gZ + 1
aK:
	g0 = m.G1
	cj = m.Env.PyCode_NewEmpty(m, g0+2732, g0+52906, c)
	a = m.M
	if cj != 0 {
		goto bX
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g3 {
		goto aM
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g4
	if g4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	if aa == 0 {
		goto h
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g5 {
		goto h
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g6
	if g6 == 0 {
		hE = aa
		goto aY
	}
	goto h
w:
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gU = 0
	gV = mH
	goto aW
aS:
	mD = m.Env.PyErr_Occurred(m)
	a = m.M
	if mD != 0 {
		af = i
		goto i
	}
	mE = m.G1
	mF = m.G3
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	m.Env.PyErr_SetString(m, mG, mE+52906)
	a = m.M
	af = i
	goto i
q:
	bD = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = ae
	if bD == 0 {
		goto r
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ha {
		goto r
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hb
	if hb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	if aZ == 0 {
		goto s
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hc {
		goto s
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hd
	if hd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	if aY == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	mL = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[2])))
	if ay != 0 {
		goto bY
	}
	bE = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if bE == 0 {
		V = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bE))) = q
	hg = m.G1
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[2]))) = bE
	*(*int64)(unsafe.Add(a, uint32(hg)+uint32(_consts[3]))) = 274877906945
	hh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hh {
		V = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hh + 1
	V = q
	goto f
bV:
	g7 = 0
	g8 = m.G1
	g9 = m.Env.PyCode_NewEmpty(m, g8+2732, g8+52906, c)
	a = m.M
	if g9 == g7 {
		goto h
	}
	aY = g7
	aZ = ci
	q = g9
	goto q
bX:
	mJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if mJ == aa {
		aY = aa
		aZ = ax
		q = cj
		goto q
	}
	mK = m.Env.PyException_SetTraceback(m, ae, aa)
	a = m.M
	aY = aa
	aZ = ax
	q = cj
	goto q
bY:
	mM = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[3])))
	if ai < 1 {
		goto aN
	}
	hi = ai + -1
	mN = *(*int32)(unsafe.Add(a, uint32(ay+hi<<3)+4))
	if mN < c {
		az = ai
		goto u
	}
	if ai == 1 {
		goto aN
	}
	bF = 0
	ck = hi
bZ:
	bh = int32(uint32(ck-bF)>>1) + bF
	cl = *(*int32)(unsafe.Add(a, uint32(ay+bh<<3)+4))
	if c < cl {
		cm = bF
		cn = bh
		goto b0
	}
	if c <= cl {
		bi = bh
		goto b1
	}
	cm = bh + 1
	cn = ck
b0:
	if cm < cn {
		bF = cm
		ck = cn
		goto bZ
	}
	hj = bh
	hk = cl
b2:
	bi = hj + base.B2i32(hk < c)
b1:
	if ai <= bi {
		az = bi
		goto u
	}
	co = ay + bi<<3
	mP = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if mP != c {
		az = bi
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = q
	hl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hl {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hl + 1
b3:
	hm = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hm {
		V = q
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hn
	if hn != 0 {
		V = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	V = q
	goto f
u:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[90])))
	if ai != mR {
		aj = ai
		bG = ay
		goto b4
	}
	ho = ai + 64
	cq = m.Env.PyMem_Realloc(m, ay, ho<<3)
	a = m.M
	if cq == 0 {
		V = q
		goto f
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90]))) = ho
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2]))) = cq
	mS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	aj = mS
	bG = cq
b4:
	if aj <= az {
		hw = aj
		goto b5
	}
	cs = (aj - az) & 3
	if cs == 0 {
		ct = aj
		goto b6
	}
	bH = aj<<3 + bG + -8
	hp = cs
b7:
	nq = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bH+8))) = nq
	hq = hp + -1
	if hq != 0 {
		bH = bH + -8
		hp = hq
		goto b7
	}
	ct = aj - cs
b6:
	if 4294967292 < uint32(az-aj) {
		goto b8
	}
	aA = ct<<3 + bG + -32
	hr = ct
b9:
	hs = aA + 24
	nr = *(*int64)(unsafe.Add(a, uint32(hs)))
	*(*int64)(unsafe.Add(a, uint32(aA+32))) = nr
	ht = aA + 16
	ns = *(*int64)(unsafe.Add(a, uint32(ht)))
	hu = aA + 8
	nt = *(*int64)(unsafe.Add(a, uint32(hu)))
	*(*int64)(unsafe.Add(a, uint32(ht))) = nt
	*(*int64)(unsafe.Add(a, uint32(hs))) = ns
	nu = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(hu))) = nu
	hv = hr + -4
	if az < hv {
		aA = aA + -32
		hr = hv
		goto b9
	}
b8:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[3])))
	hw = mU
b5:
	mV = m.G1
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[3]))) = hw + 1
	hx = bG + az<<3
	*(*int32)(unsafe.Add(a, uint32(hx))) = q
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = c
	hy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hy {
		V = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hy + 1
	V = q
	goto f
aN:
	mO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hj = 0
	hk = mO
	goto b2
aZ:
	hH = 0
	goto a0
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, kj, b, c, kk, kl, cT, ea, km, kn, ko, aP, eb, ec, kp, kq int32
	var cU, ed, ee, ef, cV, cW, eg, kr, X, ks, kt, b6, b7, eh, ei, ej int32
	var ek, el, bu, em, a8, cX, a9, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, b8, ex, ey, cY, ez, eA, ku, cZ, aQ, kv, eB, c0, eC, c1, eD int32
	var kw, P, Q, R, aR, eE, kx, ky, kz, aS, eF, eG, eH, kA, eI, eJ int32
	var aT, kB, eK, eL, eM, av, eN, kC, eO, eP, aU, eQ, eR, eS, b9, kD int32
	var eT, aV, kE, ca, cb, eU, eV, eW, eX, ba, bv, eY, eZ, c2, bb, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, kF, kG, cc, e8, e9, c3, fa, c4, c5 int32
	var c6, c7, fb, cd, bw, x, y, z, A, fc, fd, kH, c8, aW, kI, fe int32
	var c9, ff, da, fg, kJ, E, F, G, kK, kL, kM, kN, fh, bx, kO, kP int32
	var kQ, kR, bc, fi, fj, fk, fl, db, fm, kS, kT, fn, kU, kV, kW, H int32
	var fo, fp, kX, kY, kZ, by, fq, dc, fr, fs, ft, fu, fv, fw, dd, fx int32
	var k0, Y, aX, ce, fy, fz, k1, k2, k3, k4, k5, bd, be, fA, fB, de int32
	var fC, fD, aw, cf, aY, cg, fE, bf, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, df, fP, fQ, ch, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, k6, k7, dg, dh, f7, di, dj, k8, dk, f8 int32
	var dl, f9, dm, dn, do, ga, gb, gc, k9, la, aZ, a0, a1, a2, gd, ge int32
	var gf, gg, gh, gi, lb, lc, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, bz, bA, bB, bC, bD, bE, bF, gw, dp, gx, ld, Z, le, lf int32
	var ci, cj, gy, gz, gA, gB, bG, bg, gC, gD, dq, bh, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, dr, gN, gO, bH, bI, bJ, bK, bL, bM, bN, gP int32
	var gQ, gR, gS, gT, gU, ck, gV, gW, i, j, k, l, n, o, B, h int32
	var cl, gX, gY, cm, gZ, g0, cn, g1, g2, co, g3, g4, g5, lg, lh, li int32
	var cp, lj, g6, lk, ll, lm, g7, ln, lo, lp, lq, a3, g8, g9, ds, ha int32
	var hb, hc, hd, he, hf, lr, hg, ls, hh, lt, lu, S, ax, bO, ay, az int32
	var aA, aB, bi, lv, lw, lx, ly, lz, dt, hi, hj, lA, lB, lC, lD, du int32
	var aa, bj, ab, ac, ad, ae, hk, cq, hl, hm, hn, ho, hp, hq, cr, hr int32
	var hs, ht, cs, hu, hv, hw, ct, hx, hy, hz, cu, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, I, J, K, C, lE, hM, lF, hN, lG int32
	var lH, lI, hO, lJ, lK, lL, lM, a4, hP, hQ, hR, hS, hT, hU, lN, cv int32
	var hV, hW, dv, dw, cw, cx, cy, hX, d, e, f, cz, hY, hZ, h0, cA int32
	var h1, h2, h3, cB, h4, h5, aC, cC, h6, h7, h8, h9, lO, cD, a5, aD int32
	var lP, ia, lQ, lR, lS, lT, lU, dx, ib, ic, dy, lV, id, dz, ie, lW int32
	var lX, dA, cE, lY, dB, lZ, bP, ig, ih, l3, l4, l5, ii, af, l6, ij int32
	var l7, ik, l8, l9, ag, il, im, in, ma, mb, dC, dD, io, ip, iq, ir int32
	var bQ, bk, is, it, dE, mc, iu, iv, iw, ix, iy, iz, bR, cF, md, me int32
	var L, bS, ah, iA, iB, iC, mf, mg, mh, iD, mi, mj, mk, ml, mm, mn int32
	var dF, dG, iE, iF, iG, iH, bT, iI, iJ, dH, bl, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, dI, iS, iT, mo, mp, mq, mr, N, bU, ai, iU, iV, ms int32
	var mt, mu, iW, mv, mw, mx, my, mz, mA, dJ, dK, iX, iY, iZ, i0, i1 int32
	var bV, i2, dL, bm, i3, i4, i5, i6, i7, i8, i9, ja, dM, jb, jc, mB int32
	var mC, mD, jd, mE, mF, mG, dN, dO, bn, aE, bo, dP, dQ, dR, bp, je int32
	var mH, mI, cG, jf, jg, jh, ji, jj, jk, cH, dS, D, aF, g, aj, T int32
	var U, V, jl, dT, jm, mJ, ak, a6, cI, jn, jo, mK, mL, mM, mN, mO int32
	var cJ, cK, jp, jq, jr, js, bW, bq, jt, ju, jv, br, jw, jx, jy, jz int32
	var jA, jB, dU, jC, jD, jE, jF, dV, jG, jH, dW, cL, bX, bY, bZ, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, mP, cM, jQ, jR, p, q, r, s, t int32
	var u, v, w, dX, dY, dZ, d0, d1, d2, d3, d4, d5, al, W, am, an int32
	var ao, ap, aq, bs, ar, as, jS, cN, jT, jU, jV, jW, jX, jY, b0, b1 int32
	var jZ, aG, aH, aI, at, aJ, aK, aL, cO, j0, j1, bt, b2, aM, au, aN int32
	var aO, b3, cP, j2, j3, cQ, j4, j5, cR, j6, j7, j8, j9, ka, kb, kc int32
	var kd, mQ, ke, b4, cS, O, mR, kf, kg int32
	var kh, d6, d7, b5, ki, d8, d9 int64
	_ = mI
	a7 = 0
	kj = m.G0
	b = kj - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kk {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 6:
		goto bs
	case 7:
		goto bt
	case 8:
		goto bu
	case 9:
		goto bv
	default:
		kf = b
		kg = a7
	}
bw:
	m.G0 = kf + 32
	return kg
d:
	mR = *(*int32)(unsafe.Add(a, uint32(O)+28))
	kf = O
	kg = mR
	goto bw
n:
	*(*int32)(unsafe.Add(a, uint32(b4)+56)) = -1
	Fn7759(m, b4)
	a = m.M
	O = cS
	goto d
h:
	cP = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if cP == 0 {
		goto p
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j2 {
		goto p
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j3
	if j3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if cQ == 0 {
		goto q
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j4 {
		goto q
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j5
	if j5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	cR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cR == 0 {
		goto r
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j6 {
		goto r
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j7
	if j7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
r:
	if aM == 0 {
		goto s
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j8 {
		goto s
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = j9
	if j9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	if aN == 0 {
		goto t
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ka {
		goto t
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kb
	if kb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kc {
		goto u
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kd
	if kd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	mQ = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	if mQ == 0 {
		b4 = bt
		cS = au
		goto n
	}
	ke = m.G1
	Fn7955(m)
	a = m.M
	Fn7746(m, ke+39600, b3, ke+2212)
	a = m.M
	b4 = bt
	cS = au
	goto n
i:
	cO = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if cO == 0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < j0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = j1
	if j1 != 0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bt = aG
	b2 = aH
	aM = aI
	au = at
	aN = aJ
	aO = aK
	b3 = aL
	goto h
j:
	jZ = 0
	aG = l0
	aH = l1
	aI = jZ
	at = b
	aJ = jZ
	aK = b0
	aL = b1
	goto i
f:
	jS = *(*int32)(unsafe.Add(a, uint32(W)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bs
	if cN == 0 {
		goto v
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jT {
		goto v
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jU
	if jU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jV {
		goto w
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jW
	if jW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if as == 0 {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jX {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jY
	if jY != 0 {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aG = al
	aH = W
	aI = am
	at = an
	aJ = ao
	aK = ap
	aL = aq
	goto i
x:
	al = dX
	W = dY
	am = 0
	an = dZ
	ao = d0
	ap = d1
	aq = d2
	bs = d3
	ar = d4
	as = d5
	goto f
a:
	dX = p
	dY = q
	dZ = r
	d0 = 0
	d1 = s
	d2 = t
	d3 = u
	d4 = v
	d5 = w
	goto x
bx:
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = U
	cM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cM == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jQ {
		goto y
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jR
	if jR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = 7
	O = g
	goto d
ao:
	if bY == 0 {
		goto z
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jI {
		goto z
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jJ
	if jJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
z:
	if bX == 0 {
		goto A
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jK {
		goto A
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jL
	if jL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
A:
	if bZ == 0 {
		goto B
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jM {
		goto B
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jN
	if jN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL)+28)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		b4 = dW
		cS = cL
		goto n
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = jP + 1
	b4 = dW
	cS = cL
	goto n
k:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jl
	dT = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jm {
		ak = dT
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jm + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	ak = mJ
by:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	a6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	cI = 691
	if a6 == 0 {
		p = D
		q = aF
		r = g
		s = jl
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	jn = 0
	jo = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[91])))
	mL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[92])))
	mM = m.Env.PyDict_SetItem(m, a6, mK, mL)
	a = m.M
	if mM < jn {
		p = D
		q = aF
		r = g
		s = jn
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mO = m.G23
	if mN == mO {
		goto bz
	}
	bW = ak
	bq = 0
	jt = -2147483647
	ju = g + 4
bA:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	jv = 0
	br = Fn7744(m, bW, ju, jt, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = br
	if bq == jv {
		goto C
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto C
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jy {
		goto ap
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jz
	if jz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jA {
		goto aq
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jB
	if jB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dU
	if br == dU {
		p = D
		q = aF
		r = g
		s = dU
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	jC = Fn7954(m, D, br, g+28)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jD {
		goto ar
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jE
	if jE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ar:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = jF
	if jC == 1 {
		goto bx
	}
	if jC != 0 {
		p = D
		q = aF
		r = g
		s = jF
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jG {
		goto as
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jH
	if jH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	dW = D
	cL = g
	bX = T
	bY = U
	bZ = V
	goto ao
at:
	p = l0
	q = l1
	r = b
	s = aC
	t = 684
	u = d
	v = e
	w = f
	goto a
D:
	p = l0
	q = l1
	r = b
	s = 0
	t = dS
	u = d
	v = e
	w = f
	goto a
E:
	je = m.Env.PyThreadState_Get(m)
	a = m.M
	if bo == 0 {
		goto au
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if mH == aE {
		goto au
	}
	mI = m.Env.PyException_SetTraceback(m, bo, aE)
	a = m.M
au:
	cG = *(*int32)(unsafe.Add(a, uint32(je)+88))
	*(*int32)(unsafe.Add(a, uint32(je)+88)) = bo
	if cG == 0 {
		goto F
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jf {
		goto F
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jg
	if jg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
F:
	if bp == 0 {
		goto G
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jh {
		goto G
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ji
	if ji != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto H
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(bn)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = cH
	p = dN
	q = dO
	r = bn
	s = cH
	t = 689
	u = dP
	v = dQ
	w = dR
	goto a
b:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cz == 0 {
		goto I
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hY {
		goto I
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hZ
	if hZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cA == h0 {
		goto J
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < h1 {
		goto J
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = h2
	if h2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h3
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cB == h3 {
		goto K
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < h4 {
		goto K
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = h5
	if h5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cC == aC {
		goto L
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < h6 {
		goto L
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = h7
	if h7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
L:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lO = m.G65
	cD = 675
	if h9 == h8 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(lO)))
	if a5 == aD {
		goto M
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if ia&67108864 == 0 {
		goto bB
	}
	lQ = Fn8062(m, a5, aD)
	a = m.M
	dA = lQ
av:
	if dA == 0 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
M:
	cE = m.G1
	Fn7746(m, cE+39575, 675, cE+2212)
	a = m.M
	Fn7957(m, l1, b+24, b+12, b+16)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[93])))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[94])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dB, lZ)
	a = m.M
	if bP == 0 {
		goto bC
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ig {
		af = bP
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig + 1
	af = bP
aw:
	l6 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[95])))
	l7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if ik == 0 {
		goto bD
	}
	l8 = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, af, ij)
	a = m.M
	ag = l8
bE:
	il = 684
	if ag == 0 {
		dX = l0
		dY = l1
		dZ = b
		d0 = af
		d1 = aC
		d2 = il
		d3 = d
		d4 = e
		d5 = f
		goto x
	}
	im = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < im {
		goto ax
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = in
	if in != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	ma = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mb = m.G23
	if ma == mb {
		goto bF
	}
	bQ = ag
	bk = 0
	is = b + 4
	it = -2147483648
bG:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	mc = Fn7744(m, bQ, is, it, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mc
	if bk == dE {
		goto N
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto N
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ay:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if iy == 0 {
		dS = il
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iy
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(bR)))
	md = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if md == iz {
		goto bH
	}
	if 1073741823 < cF {
		L = bR
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
	me = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = me
bI:
	bS = 686
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah != 0 {
		goto bJ
	}
	iA = 0
	al = l0
	W = l1
	am = L
	an = b
	ao = iA
	ap = iA
	aq = bS
	bs = d
	ar = e
	as = f
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if 1073741823 < dw {
		D = l0
		aF = l1
		g = b
		aj = c
		T = cw
		U = cx
		V = cy
		goto k
	}
	hX = dw + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = hX
	if hX != 0 {
		D = l0
		aF = l1
		g = b
		aj = c
		T = cw
		U = cx
		V = cy
		goto k
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	D = l0
	aF = l1
	g = b
	aj = c
	T = cw
	U = cx
	V = cy
	goto k
e:
	if C == 0 {
		D = l0
		aF = l1
		g = b
		aj = c
		T = I
		U = J
		V = K
		goto k
	}
	lE = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[96])))
	lF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(lF)+64))
	if hN != 0 {
		goto bK
	}
	lG = m.Env.PyObject_Call(m, C, hM, int32(0))
	a = m.M
	a4 = lG
aA:
	hP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hP {
		goto aB
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ
	if hQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	if a4 == 0 {
		d = I
		e = J
		f = K
		goto b
	}
	hR = Fn7954(m, l0, a4, b+28)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hS {
		goto aC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hT
	if hT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	if hR == 1 {
		goto bL
	}
	if hR != 0 {
		d = I
		e = J
		f = K
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	lN = *(*int32)(unsafe.Add(a, uint32(hU)))
	dv = hU
	dw = lN
	cw = I
	cx = J
	cy = K
	goto az
aD:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	I = hI
	J = hJ
	K = hK
	C = hL
	goto e
bM:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cr == 0 {
		goto O
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto O
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hs
	if hs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
O:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ht
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cs == ht {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hw
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ct == hw {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Q:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = bO
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hA
	if cu == hA {
		goto R
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hB {
		goto R
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hC
	if hC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
R:
	if ax == 0 {
		goto S
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hD {
		goto S
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hE
	if hE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if ay == 0 {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hF {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hG
	if hG != 0 {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hH = ay
	hI = az
	hJ = aA
	hK = aB
	hL = bi
	goto aD
g:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = bj
	if cq == 0 {
		goto T
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hl {
		goto T
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hm
	if hm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	if aa == 0 {
		goto U
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hn {
		goto U
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ho
	if ho != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	if ab == 0 {
		d = ac
		e = ad
		f = ae
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hp {
		d = ac
		e = ad
		f = ae
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hq
	if hq != 0 {
		d = ac
		e = ad
		f = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	e = ad
	f = ae
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	lv = m.G9
	if S == lv {
		goto aE
	}
	lw = m.G10
	if S == lw {
		goto aE
	}
	lx = m.G5
	if S != lx {
		goto bN
	}
aE:
	ly = m.G9
	dt = base.B2i32(S == ly)
bO:
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto aF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hj
	if hj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	if dt < 0 {
		aa = ax
		bj = bO
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	if dt != 0 {
		goto bM
	}
	lA = m.Env.PyThreadState_Get(m)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7776(m, lA, lB, lC, lD)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	aa = ax
	bj = bO
	ab = ay
	ac = az
	ad = aA
	ae = aB
	goto g
c:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cl == 0 {
		goto W
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gX {
		goto W
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gY
	if gY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
W:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cm == 0 {
		goto X
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gZ {
		goto X
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g0
	if g0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cn == 0 {
		goto Y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if co == 0 {
		goto Z
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g3 {
		goto Z
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = g4
	if g4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
Z:
	g5 = m.G1
	Fn7746(m, g5+39575, B, g5+2212)
	a = m.M
	Fn7957(m, l1, b+12, b+20, b+24)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = li
	cp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	if cp == 0 {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lj)+64))
	if g6 != 0 {
		goto bP
	}
	lk = m.Env.PyObject_Call(m, h, cp, int32(0))
	a = m.M
	a3 = lk
aG:
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aI:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hc
	if a3 == hc {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	hd = Fn7954(m, l0, a3, b+28)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < he {
		goto aJ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hf
	if hf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aJ:
	if hd == 1 {
		goto bQ
	}
	if hd != 0 {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hg
	S = lr
	ax = i
	bO = j
	ay = k
	az = l
	aA = n
	aB = o
	bi = hg
	goto V
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bD
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gV {
		goto aa
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gW
	if gW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	O = b
	goto d
aK:
	if bH == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gP {
		goto ab
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gQ
	if gQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	if bI == 0 {
		goto ac
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gR {
		goto ac
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gS
	if gS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ac:
	if bJ == 0 {
		I = bK
		J = bL
		K = bM
		C = bN
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gT {
		I = bK
		J = bL
		K = bM
		C = bN
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gU
	if gU == 0 {
		hH = bJ
		hI = bK
		hJ = bL
		hK = bM
		hL = bN
		goto aD
	}
	I = bK
	J = bL
	K = bM
	C = bN
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gw
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gx {
		Z = dp
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gx + 1
	ld = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = ld
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	le = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lf = m.G23
	if le == lf {
		goto bT
	}
	bG = Z
	bg = gw
	gC = b + 4
	gD = -2147483648
bU:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = Fn7744(m, bG, gC, gD, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	if bg == dq {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aM:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gI
	gJ = 682
	if bh == gI {
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		B = gJ
		h = bF
		goto c
	}
	gK = Fn7954(m, l0, bh, b+28)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto aN
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if gK == 1 {
		goto bR
	}
	if gK != 0 {
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		B = gJ
		h = bF
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gN {
		goto aO
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gO
	if gO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	goto aK
bv:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d9
	gs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d9
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gv
	if l2 != 0 {
		dN = l0
		dO = l1
		bn = b
		aE = gq
		bo = gv
		dP = gs
		dQ = gt
		dR = gu
		bp = gr
		goto E
	}
	p = l0
	q = l1
	r = b
	s = 0
	t = 688
	u = gs
	v = gt
	w = gu
	goto a
bu:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d8
	gl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d8
	gn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gp
	if l2 != 0 {
		dN = l0
		dO = l1
		bn = b
		aE = gj
		bo = gp
		dP = gl
		dQ = gm
		dR = gn
		bp = gk
		goto E
	}
	p = l0
	q = l1
	r = b
	s = 0
	t = 686
	u = gl
	v = gm
	w = gn
	goto a
bV:
	lb = m.G4
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetObject(m, lc, eJ)
	a = m.M
	d = P
	e = Q
	f = R
	goto b
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gi
	if l2 != 0 {
		dW = l0
		cL = b
		bX = gf
		bY = gg
		bZ = gh
		goto ao
	}
	p = l0
	q = l1
	r = b
	s = gi
	t = 691
	u = gf
	v = gg
	w = gh
	goto a
l:
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		d = aZ
		e = a0
		f = a1
		goto b
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		d = aZ
		e = a0
		f = a1
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = aZ
	e = a0
	f = a1
	goto b
bW:
	k9 = m.G4
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	m.Env.PyErr_SetObject(m, la, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aZ = P
	a0 = Q
	a1 = R
	a2 = av
	goto l
bs:
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ki
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ki
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	if l2 == ga {
		d = dm
		e = dn
		f = do
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gb < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	D = l0
	aF = l1
	g = b
	aj = c
	T = dm
	U = dn
	V = do
	goto k
br:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b5
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b5
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b5
	dj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k8
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f8
	dl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = b5
	if l2 == f8 {
		aa = dj
		bj = dk
		ab = dl
		ac = dg
		ad = dh
		ae = di
		goto g
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f9 {
		S = l2
		ax = dj
		bO = dk
		ay = dl
		az = dg
		aA = dh
		aB = di
		bi = f7
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f9 + 1
	S = l2
	ax = dj
	bO = dk
	ay = dl
	az = dg
	aA = dh
	aB = di
	bi = f7
	goto V
bq:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d7
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d7
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d7
	if l2 != 0 {
		bH = f3
		bI = f6
		bJ = f5
		bK = f0
		bL = f1
		bM = f2
		bN = f4
		goto aK
	}
	i = f3
	j = f6
	k = f5
	l = f0
	n = f1
	o = f2
	B = 682
	h = f4
	goto c
bp:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d6
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d6
	fY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d6
	if l2 != 0 {
		bz = fW
		bA = fZ
		bB = fY
		bC = fT
		bD = fU
		bE = fV
		bF = fX
		goto aL
	}
	i = fW
	j = fZ
	k = fY
	l = fT
	n = fU
	o = fV
	B = 680
	h = fX
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fc {
		goto aP
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fd
	if fd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c8 = kH
bY:
	aW = *(*int32)(unsafe.Add(a, uint32(c8)))
	if aW == 0 {
		goto bZ
	}
	kI = m.G5
	if aW != kI {
		goto b0
	}
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if fe != 0 {
		c8 = fe
		goto bY
	}
	c9 = 0
	E = c9
	F = c9
	G = c9
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	kK = m.G5
	if cd == kK {
		goto aQ
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[97])))
	fh = m.Env.PySequence_Contains(m, kM, kN)
	a = m.M
	if 0 <= fh {
		goto b2
	}
	i = E
	j = F
	k = G
	l = x
	n = y
	o = z
	B = 677
	h = A
	goto c
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fa
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = kh
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c3
	if l2 == fa {
		aZ = c4
		a0 = c5
		a1 = c7
		a2 = c6
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fb {
		cd = l2
		bw = c3
		x = c4
		y = c5
		z = c7
		A = c6
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fb + 1
	cd = l2
	bw = c3
	x = c4
	y = c5
	z = c7
	A = c6
	goto ae
aR:
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cZ = ku
b3:
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aQ == 0 {
		goto b4
	}
	kv = m.G5
	if aQ != kv {
		goto b5
	}
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eB != 0 {
		cZ = eB
		goto b3
	}
	c0 = 0
	P = c0
	Q = c0
	R = c0
b6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
b7:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kx
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = m.Env.PyObject_VectorcallMethod(m, kz, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto aS
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	if aS == eH {
		d = P
		e = Q
		f = R
		goto b
	}
	kA = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[99])))
	aT = m.Env.X_PyType_Lookup(m, eI, eJ)
	a = m.M
	if aT == 0 {
		goto bV
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(kB)+136))
	if eK != 0 {
		goto b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		av = aT
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL + 1
	av = aT
aT:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eN
	kC = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[100])))
	aU = m.Env.X_PyType_Lookup(m, eO, eP)
	a = m.M
	if aU == eN {
		goto bW
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+136))
	if eR != 0 {
		goto b9
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eS {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eS + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	eT = eQ
	aV = aU
cb:
	kE = m.G23
	if eT == kE {
		goto cc
	}
	ba = 0
	bv = aV
	eY = b + 4
	eZ = -2147483648
cd:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = Fn7744(m, bv, eY, eZ, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	if ba == c2 {
		goto af
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aU:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e4
	if bb == e4 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	e5 = Fn7954(m, l0, bb, b+28)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if e5 == 1 {
		goto ce
	}
	if e5 != 0 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	kG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cd = kF
	bw = kG
	x = P
	y = Q
	z = R
	A = av
	goto ae
cf:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ez {
		goto aW
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = eA
	if eA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aR
bn:
	if l2 != 0 {
		goto aR
	}
	b0 = 0
	b1 = 673
	goto j
bm:
	kl = m.G5
	if l2 == kl {
		goto cg
	}
	cT = 0
	ea = 666
	if l2 == cT {
		b0 = cT
		b1 = ea
		goto j
	}
	km = m.G1
	kn = m.G15
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	m.Env.PyErr_SetString(m, ko, km+54604)
	a = m.M
	b0 = cT
	b1 = ea
	goto j
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb + 1
ch:
	ec = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	cU = m.Env.PyObject_VectorcallMethod(m, kq, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto aX
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	if cU == 0 {
		b0 = ef
		b1 = 672
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cU
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		X = cW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = kr
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ks = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kt = m.G23
	if ks == kt {
		goto cj
	}
	el = -2147483648
	bu = X
	em = b + 4
	a8 = cV
ck:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = Fn7744(m, bu, em, el, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	if a8 == cX {
		goto ag
	}
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto ag
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ep {
		goto aY
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eq
	if eq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aY:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er
	if a9 != 0 {
		goto cl
	}
	b0 = er
	b1 = 673
	goto j
cj:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eh + 1
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ei + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto aZ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	el = 1
	bu = b7
	em = b
	a8 = b6
	goto ck
cl:
	es = Fn7954(m, l0, a9, b+28)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto a0
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a0:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ev
	if es == 1 {
		goto co
	}
	if es == 0 {
		goto cf
	}
	ew = 0
	bt = l0
	b2 = l1
	aM = ev
	au = b
	aN = ew
	aO = ew
	b3 = 673
	goto h
co:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ex {
		goto ah
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = b
	goto d
b5:
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC + 1
cp:
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eD + 1
cq:
	kw = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	P = aQ
	Q = c1
	R = kw
	goto b6
b8:
	eM = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS, eI)
	a = m.M
	if eM == 0 {
		d = P
		e = Q
		f = R
		goto b
	}
	av = eM
	goto aT
b9:
	b9 = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, aU, aS, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	if b9 == 0 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	eT = kD
	aV = b9
	goto cb
cc:
	ca = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eU {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eU + 1
cr:
	eV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eV {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eV + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto a1
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	ba = ca
	bv = cb
	eY = b
	eZ = 1
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	O = b
	goto d
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff + 1
ct:
	da = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fg {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fg + 1
cu:
	kJ = m.Env.PyException_GetTraceback(m, aW)
	a = m.M
	E = da
	F = aW
	G = kJ
	goto b1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fx = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fx {
		Y = dd
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fx + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = k0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	ce = 680
	if aX == 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	fy = 0
	fz = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[91])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[103])))
	k3 = m.Env.PyDict_SetItem(m, aX, k1, k2)
	a = m.M
	if k3 < fy {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k5 = m.G23
	if k4 == k5 {
		goto cw
	}
	aw = fy
	cf = b + 4
	aY = Y
	cg = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	fE = 0
	bf = Fn7744(m, aY, cf, cg, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	if aw == fE {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fF {
		goto ak
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fG
	if fG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fH {
		goto a2
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fI
	if fI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	if bf == fL {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	fM = Fn7954(m, l0, bf, b+28)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if fM == 1 {
		goto cx
	}
	if fM != 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fP {
		goto a5
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = fQ
	if fQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bz = E
	bA = F
	bB = G
	bC = x
	bD = y
	bE = z
	bF = A
	goto aL
b2:
	if fh != 0 {
		goto cy
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kP
	kQ = m.G6
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	bc = Fn7744(m, kR, b+4, -2147483647, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	Fn7707(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	fi = 678
	if bc == bx {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fi
		h = A
		goto c
	}
	fj = 0
	Fn7781(m, bc, fj, fj)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fk {
		goto a6
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fl
	if fl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = E
	j = F
	k = G
	l = x
	n = y
	o = z
	B = fi
	h = A
	goto c
cy:
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kS = m.G11
	kT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[97])))
	if fm == kS {
		goto cz
	}
	kU = m.G33
	if fm != kU {
		goto cA
	}
cz:
	kV = Fn7987(m, db, fn)
	a = m.M
	H = kV
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	fo = 679
	if H == 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fo
		h = A
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fp {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fp + 1
cC:
	kX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kX
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	by = m.Env.PyObject_VectorcallMethod(m, kZ, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if fq < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
al:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fu
	if by == fu {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fo
		h = A
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fv {
		goto a7
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fw
	if fw != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto aQ
cA:
	kW = m.Env.PyObject_GetItem(m, db, fn)
	a = m.M
	H = kW
	goto cB
cD:
	dc = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fs = dc
cF:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ft
	if ft != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto al
cE:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr
	goto cF
cw:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fA + 1
cG:
	fB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fB {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fB + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	de = 2
	fC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fC {
		aw = bd
		cf = b
		aY = be
		cg = de
		goto aj
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fD
	if fD != 0 {
		aw = bd
		cf = b
		aY = be
		cg = de
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aw = bd
	cf = b
	aY = be
	cg = de
	goto aj
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	O = b
	goto d
bX:
	gc = gb + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc
	dv = l2
	dw = gc
	cw = dm
	cx = dn
	cy = do
	goto az
bT:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gy + 1
cI:
	gz = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gz {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gz + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	gA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gA {
		goto a8
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gB
	if gB != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a8:
	bG = cj
	bg = ci
	gC = b
	gD = 1
	goto bU
bP:
	ll = m.G1
	lm = m.Env.Py_EnterRecursiveCall(m, ll+10430)
	a = m.M
	if lm != 0 {
		goto a9
	}
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, h, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g7 != 0 {
		a3 = g7
		goto aG
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		goto a9
	}
	lo = m.G1
	lp = m.G19
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+41256)
	a = m.M
a9:
	a3 = 0
	goto aG
bQ:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ls
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	lt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lt
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	lu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	O = b
	goto d
bN:
	lz = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dt = lz
	goto bO
bK:
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+10430)
	a = m.M
	if lI != 0 {
		goto ba
	}
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, C, hM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hO != 0 {
		a4 = hO
		goto aA
	}
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ba
	}
	lK = m.G1
	lL = m.G19
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+41256)
	a = m.M
ba:
	a4 = 0
	goto aA
bL:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	O = b
	goto d
bB:
	lR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+84))
	if -1 < lS {
		goto o
	}
	if -1 < ia {
		goto o
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	if lT&1073741824 == 0 {
		goto o
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if lU&64 == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+172))
	if dx == 0 {
		goto cK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if ib < 1 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	ic = ib
	dy = dx + 16
cL:
	lV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if lV == aD {
		goto M
	}
	id = ic + -1
	if id == 0 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	ic = id
	dy = dy + 4
	goto cL
o:
	lX = m.Env.PyErr_GivenExceptionMatches(m, a5, aD)
	a = m.M
	dA = lX
	goto av
cK:
	dz = a5
cM:
	if dz == 0 {
		goto cN
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if ie != aD {
		dz = ie
		goto cM
	}
	goto M
cN:
	lW = m.G21
	dA = base.B2i32(aD == lW)
	goto av
bC:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto cO
	}
	l3 = m.G18
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, ih, l4)
	a = m.M
	if l5 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ii = Fn7753(m, dB)
	a = m.M
	if ii == 0 {
		goto at
	}
	af = ii
	goto aw
bD:
	l9 = m.Env.PyObject_GetAttr(m, af, ij)
	a = m.M
	ag = l9
	goto bE
bF:
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	io = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < io {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = io + 1
cP:
	ip = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ip {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = ip + 1
cQ:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto bb
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bb:
	bQ = dC
	bk = dD
	is = b
	it = 1
	goto bG
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = l0
	dO = l1
	bn = b
	aE = mE
	bo = mG
	dP = d
	dQ = e
	dR = f
	bp = mF
	goto E
bc:
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
	goto m
bH:
	if cF <= 1073741823 {
		goto cR
	}
	N = bR
cS:
	bU = 688
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai != 0 {
		goto cT
	}
	dX = l0
	dY = l1
	dZ = b
	d0 = N
	d1 = 0
	d2 = bU
	d3 = d
	d4 = e
	d5 = f
	goto x
bJ:
	iB = 0
	iC = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[91])))
	mg = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[106])))
	mh = m.Env.PyDict_SetItem(m, ah, mf, mg)
	a = m.M
	if mh < iB {
		al = l0
		W = l1
		am = L
		an = b
		ao = ah
		ap = iB
		aq = bS
		bs = d
		ar = e
		as = f
		goto f
	}
	iD = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[107])))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ml = m.Env.PyDict_SetItem(m, ah, mj, mk)
	a = m.M
	if ml < iD {
		al = l0
		W = l1
		am = L
		an = b
		ao = ah
		ap = iD
		aq = bS
		bs = d
		ar = e
		as = f
		goto f
	}
	mm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mn = m.G23
	if mm == mn {
		goto cU
	}
	bT = L
	iI = b + 4
	iJ = -2147483647
	dH = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	bl = Fn7744(m, bT, iI, iJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	Fn7707(m, dH)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto bd
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	iM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iM {
		goto be
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iN
	if iN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
be:
	if bl == 0 {
		dS = bS
		goto D
	}
	iO = Fn7954(m, l0, bl, b+28)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iP {
		goto bf
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iQ
	if iQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bf:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iR
	if iO == 1 {
		goto cW
	}
	if iO != 0 {
		p = l0
		q = l1
		r = b
		s = iR
		t = bS
		u = d
		v = e
		w = f
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto m
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto m
	}
	jd = dI
	goto bc
cU:
	dF = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iE + 1
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iF {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iF + 1
cY:
	iG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iG {
		goto bg
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iH
	if iH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bg:
	bT = dF
	iI = b
	iJ = 2
	dH = dG
	goto cV
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mo
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	mp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	O = b
	goto d
cR:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
	mr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = mr
	goto cS
cT:
	iU = 0
	iV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[91])))
	mt = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[108])))
	mu = m.Env.PyDict_SetItem(m, ai, ms, mt)
	a = m.M
	if mu < iU {
		al = l0
		W = l1
		am = iU
		an = b
		ao = N
		ap = ai
		aq = bU
		bs = d
		ar = e
		as = f
		goto f
	}
	iW = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[107])))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	my = m.Env.PyDict_SetItem(m, ai, mw, mx)
	a = m.M
	if my < iW {
		al = l0
		W = l1
		am = iW
		an = b
		ao = N
		ap = ai
		aq = bU
		bs = d
		ar = e
		as = f
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mA = m.G23
	if mz == mA {
		goto cZ
	}
	i1 = b + 4
	bV = N
	i2 = -2147483647
	dL = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	bm = Fn7744(m, bV, i1, i2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	Fn7707(m, dL)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i3 {
		goto bh
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i4
	if i4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	i5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i5 {
		goto bi
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i6
	if i6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bi:
	if bm == 0 {
		dS = bU
		goto D
	}
	i7 = Fn7954(m, l0, bm, b+28)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i8 {
		goto bj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i9
	if i9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ja
	if i7 == 1 {
		goto c1
	}
	if i7 != 0 {
		p = l0
		q = l1
		r = b
		s = ja
		t = bU
		u = d
		v = e
		w = f
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto m
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jc
	if jc == 0 {
		jd = dM
		goto bc
	}
	goto m
cZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iX {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iX + 1
c2:
	iY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iY {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iY + 1
c3:
	iZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	i1 = b
	bV = dJ
	i2 = 2
	dL = dK
	goto c0
c1:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	mC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	O = b
	goto d
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jp {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jp + 1
c4:
	jq = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jq {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jq + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cK
	jr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jr {
		goto bl
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = js
	if js != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	bW = cK
	bq = cJ
	jt = 2
	ju = g
	goto bA
}
func Fn8303(m *base.Module, l0 int32) int32 {
	a := m.M
	var ju, b, jv, dA, jw, jx, jy, dB, dC, b7, cD, dD, dE, dF, dG, dH int32
	var dI, cE, jz, jA, jB, jC, cF, dJ, cG, dK, jD, dL, cH, jE, dM, jF int32
	var dN, dO, dP, dQ, cI, dR, dS, cJ, b8, cK, cL, dT, jG, dU, dV, b9 int32
	var jH, ca, jI, dW, cM, jJ, jK, jL, dX, jM, jN, jO, cN, jP, jQ, jR int32
	var jS, cO, jT, jU, dY, jV, jW, cb, jX, jY, jZ, f, cc, dZ, d0, d1 int32
	var N, d2, aL, d3, j0, j1, j2, d4, d5, aM, d6, j3, j4, j5, d7, d8 int32
	var aN, d9, j6, j7, j8, ea, eb, aO, ec, j9, ka, kb, ed, ee, ef, eg int32
	var eh, kc, C, kd, aq, ei, ke, ej, aP, ek, kf, kg, kh, el, em, en int32
	var eo, cd, ki, kj, kk, ep, kl, n, cP, eq, er, aQ, es, aR, et, km int32
	var kn, ko, eu, ev, aS, ew, kp, kq, kr, ex, ey, aT, ez, ks, kt, ku int32
	var eA, eB, eC, eD, kv, kw, D, kx, ky, kz, kA, eE, eF, eG, eH, eI int32
	var eJ, eK, kB, kC, ar, eL, kD, eM, aU, eN, kE, kF, kG, eO, eP, eQ int32
	var eR, eS, kH, kI, as, eT, kJ, eU, aV, eV, kK, kL, kM, eW, eX, eY int32
	var eZ, e0, kN, kO, at, e1, kP, e2, aW, e3, kQ, kR, kS, e4, e5, e6 int32
	var e7, e8, kT, kU, bL, kV, kW, aX, e9, fa, bM, fb, kX, kY, kZ, fc int32
	var fd, fe, k0, k1, O, cQ, k2, k3, aY, k4, aZ, ff, fg, a0, fh, fi int32
	var fj, fk, cR, fl, k5, k6, k7, fm, fn, k8, k9, P, la, lb, a1, lc int32
	var a2, fo, fp, a3, fq, fr, fs, ft, fu, fv, fw, ld, le, lf, fx, fy int32
	var lg, lh, y, fz, J, bN, ce, li, lj, au, lk, ll, a4, a5, fA, fB int32
	var fC, fD, a6, fE, fF, fG, fH, a7, fI, fJ, fK, fL, cS, fM, lm, ln int32
	var lo, fN, fO, lp, lq, E, lr, ls, a8, Q, fP, fQ, fR, cT, lt, lu int32
	var a9, lv, ba, fS, fT, bb, fU, fV, fW, fX, bc, fY, fZ, f0, f1, F int32
	var f2, lw, lx, ly, f3, f4, f5, f6, lz, lA, o, R, lB, lC, S, lD int32
	var lE, av, lF, lG, bd, T, f7, f8, f9, ga, gb, gc, lH, lI, be, lJ int32
	var bf, gd, ge, bg, gf, gg, gh, gi, bh, gj, gk, gl, gm, cU, gn, lK int32
	var lL, lM, gp, gq, lN, lO, G, lP, lQ, bi, U, gr, gs, cV, cW, lR int32
	var lS, bj, lT, bk, gt, gu, bl, gv, gw, gx, gy, bm, gz, gA, gB, gC int32
	var cX, gD, lU, lV, lW, gE, gF, lX, lY, g, lZ, l1, bn, x, gG, gH int32
	var l2, l3, H, gI, l4, l5, V, cY, l6, l7, bo, l8, bp, gJ, gK, bq int32
	var gL, gM, gN, gO, br, gP, gQ, gR, gS, gT, bs, gU, gV, gW, gX, bt int32
	var gY, gZ, g0, g1, g2, l9, ma, mb, g3, g4, cf, mc, md, aw, me, mf int32
	var bu, W, g5, g6, g7, g8, cZ, c0, mg, mh, bv, mi, mj, bw, bx, g9 int32
	var ha, hb, hc, hd, by, he, hf, hg, hh, hi, mk, ml, mm, hj, hk, mn int32
	var mo, X, mp, mq, mr, ms, bz, mt, mu, bA, hl, hm, bB, hn, ho, hp int32
	var hq, hr, c1, hs, mv, mw, mx, ht, hu, my, mz, I, mA, mB, mC, mD int32
	var Y, hv, c2, mE, mF, bC, mG, bD, hw, hx, bE, hy, hz, hA, hB, bF int32
	var hC, hD, hE, hF, cg, hG, mH, mI, mJ, hH, hI, mK, mL, ax, hJ, mM int32
	var mN, bG, bH, hK, hL, hM, hN, hO, hP, mO, mP, mQ, hQ, hR, bI, hS int32
	var hT, mR, mS, mT, hU, hV, hW, hX, hY, hZ, h0, c3, c4, c5, c6, h1 int32
	var h2, h3, h4, h5, h6, h7, c7, c8, c9, da, db, dc, h8, h9, dd, de int32
	var df, ia, ib, ic, id, ie, ch, ci, cj, ig, ih, ii, ij, ik, ck, cl int32
	var cm, cn, co, il, im, in, io, ip, h, i, j, k, cp, cq, cr, cs int32
	var ct, iq, z, A, dg, Z, aa, ab, ac, ad, ir, ae, af, K, ag, ah int32
	var ai, aj, is, it, ay, az, aA, aB, aC, aD, iu, iv, bO, bP, bQ, bR int32
	var bS, p, q, r, s, t, iw, ix, bT, bU, bV, bW, ak, al, am, an int32
	var iy, iz, bX, bY, bZ, u, v, w, iA, iB, b0, b1, aE, aF, dh, iC int32
	var iD, iE, d, c, mU, mV, mW, mX, mY, b2, b3, mZ, cu, iF, m0, cv int32
	var di, b4, dj, dk, dl, m1, m2, m3, m4, m5, iG, iH, dm, iI, m6, cw int32
	var iJ, L, dn, aG, iK, B, iL, iM, do, iN, iO, iP, iQ, iR, iS, m7 int32
	var m8, iT, iU, iV, bJ, e, bK, cx, iW, iX, iY, iZ, i0, i1, m9, aH int32
	var cy, i2, i3, na, ao, i4, nb, cz, dp, b5, dq, dr, ds, nc, i5, i6 int32
	var b6, dt, nd, du, i7, i8, i9, aI, ne, nf, ja, dv, dw, ng, ap, cA int32
	var dx, cB, jb, jc, dy, aJ, jd, je, jf, jg, jh, nh, ni, ji, nj, jj int32
	var jk, l, nk, nl, jl, aK, nm, jm, jn, jo, jp, jq, nn, cC, no, jr int32
	var js, np, nq, jt, dz int32
	var nr, ns, nt, nu, nv, nw int64
	_, _, _ = jD, m8, nm
	ju = m.G0
	b = ju - 240
	m.G0 = b
	jv = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[109])))
	if dA == 0 {
		goto by
	}
	if dA != l0 {
		goto bz
	}
	dz = 0
F:
	m.G0 = b + 240
	return dz
by:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dB + 1
bA:
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[109]))) = l0
	b7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[110]))) = b7
	cD = 0
	if b7 != 0 {
		goto bB
	}
	d = cD
	c = 1
a:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[109])))
	if mV == 0 {
		goto bC
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[110])))
	if d^1|base.B2i32(mX == 0) != 0 {
		goto g
	}
	mY = m.G1
	b2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[111])))
	if b3 == 0 {
		goto o
	}
	mZ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[112])))
	if cu < 1 {
		goto G
	}
	iF = cu + -1
	m0 = *(*int32)(unsafe.Add(a, uint32(b3+iF<<3)+4))
	if m0 < c {
		goto o
	}
	if cu == 1 {
		goto G
	}
	cv = 0
	di = iF
bD:
	b4 = int32(uint32(di-cv)>>1) + cv
	dj = *(*int32)(unsafe.Add(a, uint32(b3+b4<<3)+4))
	if c < dj {
		dk = cv
		dl = b4
		goto bE
	}
	if c <= dj {
		dm = b4
		goto bF
	}
	dk = b4 + 1
	dl = di
bE:
	if dk < dl {
		cv = dk
		di = dl
		goto bD
	}
	iG = b4
	iH = dj
bG:
	dm = iG + base.B2i32(iH < c)
bF:
	if cu <= dm {
		goto o
	}
	iI = b3 + dm<<3
	m6 = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	if m6 != c {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iJ {
		l = cw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = iJ + 1
	l = cw
f:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[110])))
	jl = 0
	aK = m.Env.PyFrame_New(m, b2, l, nl, jl)
	a = m.M
	if aK == jl {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = c
	nm = m.Env.PyTraceBack_Here(m, aK)
	a = m.M
bH:
	jm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jm {
		goto H
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jn
	if jn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if aK == 0 {
		goto g
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jo {
		goto g
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jp
	if jp != 0 {
		goto g
	}
	jq = aK
bI:
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
g:
	nn = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[109])))
	if cC == 0 {
		goto h
	}
	no = m.G1
	*(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[109]))) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jr {
		goto h
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = js
	if js != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
h:
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[109])))
	if nq != 0 {
		goto bJ
	}
	jt = -1
bK:
	dz = jt
	goto F
bz:
	jw = m.G1
	jx = m.G6
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+96514)
	a = m.M
	dz = -1
	goto F
bB:
	dD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dD {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dD + 1
bL:
	dE = m.G1
	dF = m.Env.PyImport_AddModuleRef(m, dE+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[113]))) = dF
	if dF == 0 {
		d = cD
		c = 1
		goto a
	}
	dG = m.G1
	dH = m.Env.PyImport_AddModuleRef(m, dG+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[114]))) = dH
	if dH == 0 {
		d = cD
		c = 1
		goto a
	}
	dI = 0
	cE = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[109])))
	jA = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[113])))
	jB = m.Env.PyObject_SetAttrString(m, jz, cE+80526, jA)
	a = m.M
	if !(dI <= jB) {
		d = dI
		c = 1
		goto a
	}
	jC = m.G7
	cF = *(*int32)(unsafe.Add(a, uint32(jC)))
	if cF&-65536 == 51314688 {
		goto bM
	}
	dJ = 16
	*(*int32)(unsafe.Add(a, uint32(b+dJ))) = int32(uint32(cF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(cF)>>(uint(dJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG + 18997
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 43845
	dK = b + 32
	jD = m.Env.PyOS_snprintf(m, dK, int32(200), cG+65154, b)
	a = m.M
	dL = 1
	cH = 0
	jE = m.Env.PyErr_WarnEx(m, cH, dK, dL)
	a = m.M
	if jE < cH {
		d = cH
		c = dL
		goto a
	}
bM:
	dM = 0
	jF = m.G1
	dN = m.Env.PyTuple_New(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[115]))) = dN
	if dN == 0 {
		d = dM
		c = 1
		goto a
	}
	dO = 0
	dP = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, dP+100125, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[116]))) = dQ
	if dQ == 0 {
		d = dO
		c = 1
		goto a
	}
	cI = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+100125, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[117]))) = dS
	if dS == cI {
		d = cI
		c = 1
		goto a
	}
	cJ = 0
	b8 = cJ
	cK = cJ
	cL = cJ
bN:
	dT = m.G1
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dT+465456+b8))))
	dU = jG & 31
	dV = 0
	b9 = m.Env.PyUnicode_DecodeUTF8(m, dT+465616+cK, dU, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	if b9 == dV {
		ca = b9
		goto I
	}
	if uint32(cL) < 3 {
		ca = b9
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = jH
I:
	if ca == 0 {
		goto J
	}
	jI = m.G1
	*(*int32)(unsafe.Add(a, uint32(jI+906596+b8+24))) = ca
	dW = cL + 1
	if dW != 40 {
		b8 = b8 + 4
		cK = cK + dU
		cL = dW
		goto bN
	}
	cM = 24
bO:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ+906596+cM)))
	jL = m.Env.PyObject_Hash(m, jK)
	a = m.M
	if jL == -1 {
		goto J
	}
	dX = cM + 4
	if dX != 184 {
		cM = dX
		goto bO
	}
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto k
	}
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[118])))
	if jO == 0 {
		goto bP
	}
	cN = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[109])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[119])))
	jR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	jS = m.Env.PyObject_SetAttr(m, jP, jQ, jR)
	a = m.M
	if jS < 0 {
		goto k
	}
bP:
	cO = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cO == 0 {
		goto k
	}
	jT = m.G1
	jU = m.Env.PyDict_GetItemString(m, cO, jT+18997)
	a = m.M
	if jU != 0 {
		goto bQ
	}
	dY = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[109])))
	jW = m.Env.PyDict_SetItemString(m, cO, dY+18997, jV)
	a = m.M
	if jW < 0 {
		goto k
	}
bQ:
	cb = m.G1
	nr = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nr
	jX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[124])))
	f = Fn8304(m, jZ, b+32, 4)
	a = m.M
	if f == 0 {
		goto k
	}
	cc = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[123])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[122])))
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[125])))
	N = 1
	d2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[121])))
	aL = Fn8305(m, f, d2)
	a = m.M
	if aL == 0 {
		z = N
		A = f
		goto c
	}
	d3 = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[110])))
	j2 = m.Env.PyDict_SetItem(m, j1, d2, aL)
	a = m.M
	if j2 < d3 {
		h = N
		i = aL
		j = f
		k = d3
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	aM = Fn8305(m, f, d1)
	a = m.M
	if aM == 0 {
		z = N
		A = f
		goto c
	}
	d6 = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[110])))
	j5 = m.Env.PyDict_SetItem(m, j4, d1, aM)
	a = m.M
	if j5 < d6 {
		h = N
		i = aM
		j = f
		k = d6
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto L
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
L:
	aN = Fn8305(m, f, d0)
	a = m.M
	if aN == 0 {
		z = N
		A = f
		goto c
	}
	d9 = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[110])))
	j8 = m.Env.PyDict_SetItem(m, j7, d0, aN)
	a = m.M
	if j8 < d9 {
		h = N
		i = aN
		j = f
		k = d9
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto M
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eb
	if eb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	aO = Fn8305(m, f, dZ)
	a = m.M
	if aO == 0 {
		z = N
		A = f
		goto c
	}
	ec = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[110])))
	kb = m.Env.PyDict_SetItem(m, ka, dZ, aO)
	a = m.M
	if kb < ec {
		h = N
		i = aO
		j = f
		k = ec
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto N
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	eh = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kc
	C = 1
	kd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[127])))
	aq = Fn8304(m, kd, b+32, C)
	a = m.M
	if aq != 0 {
		goto bR
	}
	d = C
	c = 2
	goto a
J:
	d = 0
	c = 1
	goto a
k:
	iE = 1
	d = iE
	c = iE
	goto a
m:
	dh = 1
	iC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iC {
		d = dh
		c = aE
		goto a
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iD
	if iD != 0 {
		d = dh
		c = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = dh
	c = aE
	goto a
p:
	if b1 != 0 {
		aE = b0
		aF = b1
		goto m
	}
	d = 1
	c = b0
	goto a
d:
	iA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iA {
		b0 = u
		b1 = v
		goto p
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iB
	if iB != 0 {
		b0 = u
		b1 = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b0 = u
	b1 = v
	goto p
q:
	if bZ == 0 {
		b0 = bX
		b1 = bY
		goto p
	}
	u = bX
	v = bY
	w = bZ
	goto d
l:
	iy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iy {
		bX = ak
		bY = al
		bZ = am
		goto q
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iz
	if iz != 0 {
		bX = ak
		bY = al
		bZ = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bX = ak
	bY = al
	bZ = am
	goto q
r:
	if bW == 0 {
		bX = bT
		bY = bU
		bZ = bV
		goto q
	}
	ak = bT
	al = bU
	am = bV
	an = bW
	goto l
e:
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		bT = p
		bU = q
		bV = r
		bW = s
		goto r
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		bT = p
		bU = q
		bV = r
		bW = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bT = p
	bU = q
	bV = r
	bW = s
	goto r
s:
	if bS == 0 {
		bT = bO
		bU = bP
		bV = bQ
		bW = bR
		goto r
	}
	p = bO
	q = bP
	r = bQ
	s = bR
	t = bS
	goto e
n:
	iu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iu {
		bO = ay
		bP = aA
		bQ = aB
		bR = aC
		bS = aD
		goto s
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iv
	if iv != 0 {
		bO = ay
		bP = aA
		bQ = aB
		bR = aC
		bS = aD
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bO = ay
	bP = aA
	bQ = aB
	bR = aC
	bS = aD
	goto s
j:
	is = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < is {
		goto P
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = it
	if it != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	if af == 0 {
		bO = ae
		bP = ag
		bQ = ah
		bR = ai
		bS = aj
		goto s
	}
	ay = ae
	az = af
	aA = ag
	aB = ah
	aC = ai
	aD = aj
	goto n
i:
	ir = 0
	ae = Z
	af = ir
	K = aa
	ag = ab
	ah = ac
	ai = ad
	aj = ir
	goto j
c:
	dg = 0
	Z = z
	aa = A
	ab = dg
	ac = dg
	ad = dg
	goto i
t:
	iq = 0
	ae = cp
	af = cq
	K = cr
	ag = cs
	ah = ct
	ai = iq
	aj = iq
	goto j
b:
	cp = h
	cq = i
	cr = j
	cs = k
	ct = 0
	goto t
bR:
	ei = 2
	ke = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[126])))
	aP = Fn8305(m, aq, ej)
	a = m.M
	if aP == 0 {
		z = ei
		A = aq
		goto c
	}
	ek = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[110])))
	kh = m.Env.PyDict_SetItem(m, kg, ej, aP)
	a = m.M
	if kh < ek {
		h = ei
		i = aP
		j = aq
		k = ek
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		goto Q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	cd = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kk
	ep = 3
	kl = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[131])))
	n = Fn8304(m, kl, b+32, ep)
	a = m.M
	if n == 0 {
		d = C
		c = ep
		goto a
	}
	cP = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[130])))
	er = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[129])))
	aQ = 3
	es = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[128])))
	aR = Fn8305(m, n, es)
	a = m.M
	if aR == 0 {
		z = aQ
		A = n
		goto c
	}
	et = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[110])))
	ko = m.Env.PyDict_SetItem(m, kn, es, aR)
	a = m.M
	if ko < et {
		h = aQ
		i = aR
		j = n
		k = et
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eu {
		goto S
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev
	if ev != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
S:
	aS = Fn8305(m, n, er)
	a = m.M
	if aS == 0 {
		z = aQ
		A = n
		goto c
	}
	ew = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[110])))
	kr = m.Env.PyDict_SetItem(m, kq, er, aS)
	a = m.M
	if kr < ew {
		h = aQ
		i = aS
		j = n
		k = ew
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	aT = Fn8305(m, n, eq)
	a = m.M
	if aT == 0 {
		z = aQ
		A = n
		goto c
	}
	ez = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[110])))
	ku = m.Env.PyDict_SetItem(m, kt, eq, aT)
	a = m.M
	if ku < ez {
		h = aQ
		i = aT
		j = n
		k = ez
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto U
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
U:
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[128])))
	D = Fn8306(m, kw)
	a = m.M
	if D == 0 {
		d = C
		c = 5
		goto a
	}
	kx = m.G9
	if D == kx {
		goto W
	}
	ky = m.G10
	if D == ky {
		goto W
	}
	kz = m.G5
	if D != kz {
		goto bS
	}
W:
	kA = m.G9
	eH = base.B2i32(D == kA)
bT:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto X
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	if eH == 0 {
		goto u
	}
	eK = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[133])))
	ar = Fn8304(m, kC, b+32, 1)
	a = m.M
	if ar != 0 {
		goto bU
	}
	d = 1
	c = 6
	goto a
bS:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eE <= eF {
		eH = eF
		goto bT
	}
	eG = 0
	Z = 5
	aa = D
	ab = eE
	ac = eG
	ad = eG
	goto i
u:
	e8 = 10
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[130])))
	bL = Fn8306(m, kU)
	a = m.M
	if bL == 0 {
		d = C
		c = e8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kW
	aX = Fn8307(m, bL, b+36)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e9 {
		goto Y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fa
	if fa != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
Y:
	if aX == 0 {
		d = C
		c = e8
		goto a
	}
	bM = 0
	fb = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[110])))
	kY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[134])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, aX)
	a = m.M
	if bM <= kZ {
		goto bV
	}
	fc = 0
	Z = 10
	aa = aX
	ab = bM
	ac = fc
	ad = fc
	goto i
bU:
	eL = 6
	kD = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[132])))
	aU = Fn8305(m, ar, eM)
	a = m.M
	if aU == 0 {
		z = eL
		A = ar
		goto c
	}
	eN = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[110])))
	kG = m.Env.PyDict_SetItem(m, kF, eM, aU)
	a = m.M
	if kG < eN {
		h = eL
		i = aU
		j = ar
		k = eN
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eO {
		goto Z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eP
	if eP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	eS = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[136])))
	as = Fn8304(m, kI, b+32, 1)
	a = m.M
	if as == 0 {
		d = 1
		c = 7
		goto a
	}
	eT = 7
	kJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[135])))
	aV = Fn8305(m, as, eU)
	a = m.M
	if aV == 0 {
		z = eT
		A = as
		goto c
	}
	eV = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[110])))
	kM = m.Env.PyDict_SetItem(m, kL, eU, aV)
	a = m.M
	if kM < eV {
		h = eT
		i = aV
		j = as
		k = eV
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto ab
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ab:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	e0 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[138])))
	at = Fn8304(m, kO, b+32, 1)
	a = m.M
	if at == 0 {
		d = 1
		c = 8
		goto a
	}
	e1 = 8
	kP = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[137])))
	aW = Fn8305(m, at, e2)
	a = m.M
	if aW == 0 {
		z = e1
		A = at
		goto c
	}
	e3 = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[110])))
	kS = m.Env.PyDict_SetItem(m, kR, e2, aW)
	a = m.M
	if kS < e3 {
		h = e1
		i = aW
		j = at
		k = e3
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ad:
	e6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e6 {
		goto u
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e7
	if e7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto u
bV:
	fd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fd {
		goto ae
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fe
	if fe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ae:
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[123])))
	O = Fn8306(m, k1)
	a = m.M
	if O == 0 {
		d = C
		c = 12
		goto a
	}
	cQ = 12
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[129])))
	aY = Fn8306(m, k3)
	a = m.M
	if aY == 0 {
		im = cQ
		in = O
		io = bM
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	k4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k4
	aZ = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if aZ == 0 {
		ih = cQ
		ii = O
		ij = bM
		ik = aY
		goto ag
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		goto ah
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	a0 = Fn8308(m, O, aZ)
	a = m.M
	if a0 == 0 {
		h = cQ
		i = aZ
		j = O
		k = bM
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto ai
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	fj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fj {
		goto aj
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aj:
	cR = 0
	fl = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[110])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[139])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, a0)
	a = m.M
	if cR <= k7 {
		goto bW
	}
	ch = 12
	ci = cR
	cj = a0
w:
	ig = 0
	p = ch
	q = ci
	r = ig
	s = ig
	t = cj
	goto e
af:
	ip = 0
	Z = im
	aa = in
	ab = io
	ac = ip
	ad = ip
	goto i
v:
	il = 0
	ae = ck
	af = il
	K = cl
	ag = cm
	ah = cn
	ai = il
	aj = co
	goto j
ag:
	ck = ih
	cl = ii
	cm = ij
	cn = 0
	co = ik
	goto v
bW:
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto ak
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fn
	if fn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[123])))
	P = Fn8306(m, k9)
	a = m.M
	if P == 0 {
		d = C
		c = 13
		goto a
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[129])))
	a1 = Fn8306(m, lb)
	a = m.M
	if a1 == 0 {
		ch = 13
		ci = cR
		cj = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	lc = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lc
	a2 = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if a2 == 0 {
		h8 = a1
		h9 = P
		goto al
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fo {
		goto am
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fp
	if fp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	a3 = Fn8308(m, P, a2)
	a = m.M
	if a3 != 0 {
		goto bX
	}
	fq = 0
	ck = 13
	cl = a2
	cm = fq
	cn = fq
	co = P
	goto v
an:
	ie = 0
	ay = ia
	az = ib
	aA = ie
	aB = ie
	aC = ic
	aD = id
	goto n
x:
	ia = dd
	ib = de
	ic = 0
	id = df
	goto an
al:
	dd = 13
	de = h8
	df = h9
	goto x
bX:
	fr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fr {
		goto ao
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fs
	if fs != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	ft = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ft {
		goto ap
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fu
	if fu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	fv = 0
	fw = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[110])))
	le = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[140])))
	lf = m.Env.PyDict_SetItem(m, ld, le, a3)
	a = m.M
	if lf < fv {
		h8 = a3
		h9 = fv
		goto al
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aq:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[125])))
	y = Fn8306(m, lh)
	a = m.M
	if y == 0 {
		d = C
		c = 15
		goto a
	}
	fz = 0
	J = m.Env.PyList_New(m, fz)
	a = m.M
	if J == 0 {
		dd = 15
		de = y
		df = fz
		goto x
	}
	bN = 0
	ce = 15
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[121])))
	au = Fn8306(m, lj)
	a = m.M
	if au == bN {
		h = ce
		i = y
		j = J
		k = bN
		goto b
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[140])))
	a4 = Fn8306(m, ll)
	a = m.M
	if a4 == 0 {
		h3 = ce
		h4 = y
		h5 = J
		h6 = bN
		h7 = au
		goto ar
	}
	a5 = Fn8308(m, au, a4)
	a = m.M
	if a5 != 0 {
		goto bY
	}
	ae = ce
	af = y
	K = J
	ag = bN
	ah = 0
	ai = a4
	aj = au
	goto j
y:
	ae = c7
	af = c8
	K = c9
	ag = da
	ah = db
	ai = 0
	aj = dc
	goto j
ar:
	c7 = h3
	c8 = h4
	c9 = h5
	da = h6
	db = 0
	dc = h7
	goto y
bY:
	fA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	fC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	a6 = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if a6 == 0 {
		cp = ce
		cq = y
		cr = J
		cs = bN
		ct = a5
		goto t
	}
	fE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fE {
		goto au
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fF
	if fF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto av
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
av:
	a7 = Fn8308(m, y, a6)
	a = m.M
	if a7 == 0 {
		ia = 15
		ib = y
		ic = a6
		id = 0
		goto an
	}
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fI {
		goto aw
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fJ
	if fJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto ax
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ax:
	cS = 0
	fM = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[110])))
	ln = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[141])))
	lo = m.Env.PyDict_SetItem(m, lm, ln, a7)
	a = m.M
	if !(cS <= lo) {
		u = 15
		v = cS
		w = a7
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fN {
		goto ay
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fO
	if fO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ay:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[125])))
	E = Fn8306(m, lq)
	a = m.M
	if E == 0 {
		d = C
		c = 16
		goto a
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[140])))
	a8 = Fn8306(m, ls)
	a = m.M
	if a8 == 0 {
		u = 16
		v = cS
		w = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	Q = Fn8309(m, b+32, 1)
	a = m.M
	if Q == 0 {
		h2 = a8
		goto az
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fP {
		goto aA
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fQ
	if fQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aA:
	fR = 16
	cT = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[121])))
	a9 = Fn8306(m, lu)
	a = m.M
	if a9 == cT {
		c3 = fR
		c4 = Q
		c5 = E
		c6 = cT
		goto z
	}
	lv = m.G5
	ba = Fn8308(m, a9, lv)
	a = m.M
	if ba != 0 {
		goto bZ
	}
	ay = fR
	az = Q
	aA = 0
	aB = E
	aC = a9
	aD = cT
	goto n
az:
	ak = 16
	al = 0
	am = E
	an = h2
	goto l
z:
	h1 = 0
	ay = c3
	az = c4
	aA = h1
	aB = c5
	aC = h1
	aD = c6
	goto n
bZ:
	fS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fS {
		goto aB
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT
	if fT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bb = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bb == 0 {
		cp = 16
		cq = Q
		cr = ba
		cs = 0
		ct = E
		goto t
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto aC
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aC:
	fW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fW {
		goto aD
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aD:
	bc = Fn8308(m, E, bb)
	a = m.M
	if bc == 0 {
		h2 = bb
		goto az
	}
	fY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aF:
	F = 0
	f2 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[110])))
	lx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[142])))
	ly = m.Env.PyDict_SetItem(m, lw, lx, bc)
	a = m.M
	if !(F <= ly) {
		f3 = 0
		Z = 16
		aa = bc
		ab = F
		ac = f3
		ad = f3
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f4 {
		goto aG
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f5
	if f5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aG:
	f6 = 1
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[125])))
	o = Fn8306(m, lA)
	a = m.M
	if o == 0 {
		d = f6
		c = 18
		goto a
	}
	R = 18
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[139])))
	S = Fn8306(m, lC)
	a = m.M
	if S == 0 {
		im = R
		in = o
		io = F
		goto af
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[141])))
	av = Fn8306(m, lE)
	a = m.M
	if av == 0 {
		Z = R
		aa = o
		ab = F
		ac = 0
		ad = S
		goto i
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[142])))
	bd = Fn8306(m, lG)
	a = m.M
	if bd == 0 {
		Z = R
		aa = o
		ab = F
		ac = av
		ad = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = Fn8309(m, b+32, 3)
	a = m.M
	if T == 0 {
		ae = R
		af = bd
		K = o
		ag = F
		ah = av
		ai = S
		aj = 0
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f7 {
		goto aH
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f8
	if f8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	f9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f9 {
		goto aI
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ga
	if ga != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto aJ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aJ:
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[121])))
	be = Fn8306(m, lI)
	a = m.M
	if be == 0 {
		ih = R
		ii = o
		ij = F
		ik = T
		goto ag
	}
	lJ = m.G5
	bf = Fn8308(m, be, lJ)
	a = m.M
	if bf == 0 {
		h3 = R
		h4 = be
		h5 = o
		h6 = F
		h7 = T
		goto ar
	}
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gd {
		goto aK
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ge
	if ge != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	bg = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bg == 0 {
		ck = R
		cl = o
		cm = F
		cn = bf
		co = T
		goto v
	}
	gf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gf {
		goto aL
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gg
	if gg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gh {
		goto aM
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gi
	if gi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	bh = Fn8308(m, o, bg)
	a = m.M
	if bh == 0 {
		h = R
		i = bg
		j = o
		k = F
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gj {
		goto aN
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gk
	if gk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aN:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		goto aO
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aO:
	cU = 0
	gn = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[110])))
	lL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[143])))
	lM = m.Env.PyDict_SetItem(m, lK, lL, bh)
	a = m.M
	if !(cU <= lM) {
		u = 18
		v = cU
		w = bh
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto aP
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gq
	if gq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aP:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[125])))
	G = Fn8306(m, lO)
	a = m.M
	if G == 0 {
		d = f6
		c = 20
		goto a
	}
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[134])))
	bi = Fn8306(m, lQ)
	a = m.M
	if bi == 0 {
		u = 20
		v = cU
		w = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	U = Fn8309(m, b+32, 1)
	a = m.M
	if U == 0 {
		h0 = bi
		goto aQ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aR:
	cV = 0
	cW = 20
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[126])))
	bj = Fn8306(m, lS)
	a = m.M
	if bj != 0 {
		goto b0
	}
	Z = cW
	aa = U
	ab = cV
	ac = G
	ad = 0
	goto i
aQ:
	c3 = 20
	c4 = h0
	c5 = G
	c6 = 0
	goto z
b0:
	lT = m.G5
	bk = Fn8308(m, bj, lT)
	a = m.M
	if bk == 0 {
		cp = cW
		cq = bj
		cr = U
		cs = cV
		ct = G
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gt {
		goto aS
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gu
	if gu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	bl = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bl == 0 {
		ck = cW
		cl = U
		cm = cV
		cn = G
		co = bk
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gv {
		goto aT
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gw
	if gw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aT:
	gx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gx {
		goto aU
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gy
	if gy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aU:
	bm = Fn8308(m, G, bl)
	a = m.M
	if bm == 0 {
		h0 = bl
		goto aQ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		goto aV
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	gB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gB {
		goto aW
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gC
	if gC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aW:
	cX = 0
	gD = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[110])))
	lV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[144])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, bm)
	a = m.M
	if !(cX <= lW) {
		ch = 20
		ci = cX
		cj = bm
		goto w
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gE {
		goto aX
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gF
	if gF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aX:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[125])))
	g = Fn8306(m, lY)
	a = m.M
	if g == 0 {
		d = 1
		c = 21
		goto a
	}
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[134])))
	bn = Fn8306(m, l1)
	a = m.M
	if bn == 0 {
		ch = 21
		ci = cX
		cj = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	x = Fn8309(m, b+32, 1)
	a = m.M
	if x == 0 {
		dd = 21
		de = bn
		df = g
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aY:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[126])))
	H = Fn8306(m, l3)
	a = m.M
	if H == 0 {
		gI = 0
		p = 21
		q = gI
		r = x
		s = gI
		t = g
		goto e
	}
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[122])))
	V = Fn8306(m, l5)
	a = m.M
	if V == 0 {
		c3 = 21
		c4 = H
		c5 = x
		c6 = g
		goto z
	}
	cY = 21
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[129])))
	bo = Fn8306(m, l7)
	a = m.M
	if bo == 0 {
		c7 = cY
		c8 = H
		c9 = V
		da = 0
		db = x
		dc = g
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	l8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l8
	bp = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bp == 0 {
		ae = cY
		af = H
		K = V
		ag = 0
		ah = x
		ai = bo
		aj = g
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto aZ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aZ:
	bq = Fn8308(m, V, bp)
	a = m.M
	if bq == 0 {
		c7 = cY
		c8 = H
		c9 = V
		da = bp
		db = x
		dc = g
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a1:
	br = Fn8308(m, H, bq)
	a = m.M
	if br == 0 {
		ay = 21
		az = H
		aA = 0
		aB = x
		aC = bq
		aD = g
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	gR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gR {
		goto a3
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gS
	if gS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	gT = 21
	bs = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bs == 0 {
		p = gT
		q = br
		r = x
		s = 0
		t = g
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		goto a4
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a4:
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a5:
	bt = Fn8308(m, g, bs)
	a = m.M
	if bt == 0 {
		hW = gT
		hX = bs
		hY = g
		goto a6
	}
	gY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gY {
		goto a7
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gZ
	if gZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a7:
	g0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g0 {
		goto a8
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g1
	if g1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a8:
	g2 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[110])))
	ma = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[145])))
	mb = m.Env.PyDict_SetItem(m, l9, ma, bt)
	a = m.M
	if 0 <= mb {
		goto b1
	}
	aE = 21
	aF = bt
	goto m
a6:
	hZ = 0
	p = hW
	q = hZ
	r = hZ
	s = hX
	t = hY
	goto e
b1:
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a9:
	cf = 1
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[144])))
	aw = Fn8306(m, md)
	a = m.M
	if aw == 0 {
		d = cf
		c = 22
		goto a
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[134])))
	bu = Fn8306(m, mf)
	a = m.M
	if bu == 0 {
		aE = 22
		aF = aw
		goto m
	}
	W = Fn8308(m, aw, bu)
	a = m.M
	if W == 0 {
		ak = 22
		al = aw
		am = 0
		an = bu
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ba:
	g7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g7 {
		goto bb
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g8
	if g8 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bb:
	cZ = 0
	c0 = 22
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[145])))
	bv = Fn8306(m, mh)
	a = m.M
	if bv == cZ {
		hW = c0
		hX = cZ
		hY = W
		goto a6
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[134])))
	bw = Fn8306(m, mj)
	a = m.M
	if bw != 0 {
		goto b2
	}
	g9 = 0
b3:
	p = c0
	q = g9
	r = 0
	s = bv
	t = W
	goto e
b4:
	ha = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ha {
		goto bc
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hb
	if hb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bc:
	hc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hc {
		goto bd
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hd
	if hd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	by = Fn8310(m, W, bx)
	a = m.M
	if by != 0 {
		goto b5
	}
	p = c0
	q = 0
	r = bx
	s = cZ
	t = W
	goto e
b2:
	bx = Fn8308(m, bv, bw)
	a = m.M
	if bx != 0 {
		goto b4
	}
	g9 = bw
	goto b3
b5:
	he = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < he {
		goto be
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hf
	if hf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	hg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hg {
		goto bf
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hh
	if hh != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bf:
	hi = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[110])))
	ml = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[146])))
	mm = m.Env.PyDict_SetItem(m, mk, ml, by)
	a = m.M
	if !(0 <= mm) {
		aE = 22
		aF = by
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hj {
		goto bg
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hk
	if hk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bg:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[125])))
	X = Fn8306(m, mo)
	a = m.M
	if X == 0 {
		d = cf
		c = 24
		goto a
	}
	mp = m.G18
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mq
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ms
	bz = Fn8309(m, b+32, 2)
	a = m.M
	if bz == 0 {
		aE = 24
		aF = X
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mu
	bA = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bA == 0 {
		u = 24
		v = X
		w = bz
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hl {
		goto bh
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hm
	if hm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bh:
	bB = Fn8308(m, X, bA)
	a = m.M
	if bB == 0 {
		hn = 0
		p = 24
		q = X
		r = hn
		s = hn
		t = bA
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ho {
		goto bi
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hp
	if hp != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto bj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hr
	if hr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bj:
	c1 = 0
	hs = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[110])))
	mw = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[148])))
	mx = m.Env.PyDict_SetItem(m, mv, mw, bB)
	a = m.M
	if !(c1 <= mx) {
		u = 24
		v = c1
		w = bB
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ht {
		goto bk
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hu
	if hu != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bk:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[125])))
	I = Fn8306(m, mz)
	a = m.M
	if I == 0 {
		d = cf
		c = 25
		goto a
	}
	mA = m.G18
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mB
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mD
	Y = Fn8309(m, b+32, 2)
	a = m.M
	if Y == 0 {
		u = 25
		v = c1
		w = I
		goto d
	}
	hv = 0
	c2 = 25
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[121])))
	bC = Fn8306(m, mF)
	a = m.M
	if bC == 0 {
		p = c2
		q = 0
		r = I
		s = hv
		t = Y
		goto e
	}
	mG = m.G5
	bD = Fn8308(m, bC, mG)
	a = m.M
	if bD == 0 {
		p = c2
		q = bC
		r = I
		s = hv
		t = Y
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hw {
		goto bl
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hx
	if hx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	bE = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if bE == 0 {
		p = c2
		q = 0
		r = I
		s = bD
		t = Y
		goto e
	}
	hy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hy {
		goto bm
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hz
	if hz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bm:
	hA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hA {
		goto bn
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hB
	if hB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bn:
	bF = Fn8308(m, I, bE)
	a = m.M
	if bF == 0 {
		u = 25
		v = bE
		w = I
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hC {
		goto bo
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hD
	if hD != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bo:
	hE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hE {
		goto bp
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hF
	if hF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bp:
	cg = 0
	hG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[110])))
	mI = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[149])))
	mJ = m.Env.PyDict_SetItem(m, mH, mI, bF)
	a = m.M
	if !(cg <= mJ) {
		ak = 25
		al = 0
		am = cg
		an = bF
		goto l
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hH {
		goto bq
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hI
	if hI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bq:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[148])))
	ax = Fn8306(m, mL)
	a = m.M
	if ax == 0 {
		d = cf
		c = 26
		goto a
	}
	hJ = 26
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[149])))
	bG = Fn8306(m, mN)
	a = m.M
	if bG == 0 {
		ak = hJ
		al = 0
		am = cg
		an = ax
		goto l
	}
	bH = Fn8310(m, ax, bG)
	a = m.M
	if bH == 0 {
		ak = hJ
		al = bG
		am = cg
		an = ax
		goto l
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hK {
		goto br
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hL
	if hL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	hM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bs:
	hO = 0
	hP = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[110])))
	mP = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[150])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, bH)
	a = m.M
	if !(hO <= mQ) {
		u = 26
		v = hO
		w = bH
		goto d
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hQ {
		goto bt
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hR
	if hR != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bt:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		goto k
	}
	hS = 0
	hT = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[110])))
	mS = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[151])))
	mT = m.Env.PyDict_SetItem(m, mR, mS, bI)
	a = m.M
	if !(hS <= mT) {
		u = 1
		v = hS
		w = bI
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hU {
		goto h
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hV
	if hV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto h
o:
	L = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+88)) = dn
	if L == dn {
		goto b6
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iK {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = iK + 1
b7:
	B = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if B == 0 {
		goto bu
	}
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iL + 1
bu:
	iM = m.G1
	do = m.Env.PyCode_NewEmpty(m, iM+1716, iM+18992, c)
	a = m.M
	if do != 0 {
		goto b8
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iN {
		goto bv
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iO
	if iO != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bv:
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iP {
		goto bw
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iQ
	if iQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bw:
	if B == 0 {
		goto g
	}
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iR {
		goto g
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iS
	if iS == 0 {
		jq = B
		goto bI
	}
	goto g
G:
	m5 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	iG = 0
	iH = m5
	goto bG
bC:
	m1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m1 != 0 {
		goto h
	}
	m2 = m.G1
	m3 = m.G3
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m.Env.PyErr_SetString(m, m4, m2+18992)
	a = m.M
	goto h
A:
	cx = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	*(*int32)(unsafe.Add(a, uint32(b2)+88)) = L
	if cx == 0 {
		goto B
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iW {
		goto B
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iX
	if iX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
B:
	if bK == 0 {
		goto C
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iY {
		goto C
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iZ
	if iZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
C:
	if bJ == 0 {
		goto D
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i0 {
		goto D
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i1
	if i1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
D:
	m9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[111])))
	if aH != 0 {
		goto b9
	}
	cy = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if cy == 0 {
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cy))) = e
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[111]))) = cy
	*(*int64)(unsafe.Add(a, uint32(i2)+uint32(_consts[112]))) = 274877906945
	i3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i3 {
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i3 + 1
	l = e
	goto f
b6:
	iT = 0
	iU = m.G1
	iV = m.Env.PyCode_NewEmpty(m, iU+1716, iU+18992, c)
	a = m.M
	if iV == iT {
		goto g
	}
	bJ = iT
	e = iV
	bK = dn
	goto A
b8:
	m7 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if m7 == B {
		bJ = B
		e = do
		bK = aG
		goto A
	}
	m8 = m.Env.PyException_SetTraceback(m, L, B)
	a = m.M
	bJ = B
	e = do
	bK = aG
	goto A
b9:
	na = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[112])))
	if ao < 1 {
		goto bx
	}
	i4 = ao + -1
	nb = *(*int32)(unsafe.Add(a, uint32(aH+i4<<3)+4))
	if nb < c {
		aI = ao
		goto E
	}
	if ao == 1 {
		goto bx
	}
	cz = 0
	dp = i4
ca:
	b5 = int32(uint32(dp-cz)>>1) + cz
	dq = *(*int32)(unsafe.Add(a, uint32(aH+b5<<3)+4))
	if c < dq {
		dr = cz
		ds = b5
		goto cb
	}
	if c <= dq {
		b6 = b5
		goto cc
	}
	dr = b5 + 1
	ds = dp
cb:
	if dr < ds {
		cz = dr
		dp = ds
		goto ca
	}
	i5 = b5
	i6 = dq
cd:
	b6 = i5 + base.B2i32(i6 < c)
cc:
	if ao <= b6 {
		aI = b6
		goto E
	}
	dt = aH + b6<<3
	nd = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if nd != c {
		aI = b6
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = e
	i7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i7 + 1
ce:
	i8 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < i8 {
		l = e
		goto f
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = i9
	if i9 != 0 {
		l = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	l = e
	goto f
E:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[152])))
	if ao != nf {
		ap = ao
		cA = aH
		goto cf
	}
	ja = ao + 64
	dv = m.Env.PyMem_Realloc(m, aH, ja<<3)
	a = m.M
	if dv == 0 {
		l = e
		goto f
	}
	dw = m.G1
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[152]))) = ja
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[111]))) = dv
	ng = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[112])))
	ap = ng
	cA = dv
cf:
	if ap <= aI {
		ji = ap
		goto cg
	}
	dx = (ap - aI) & 3
	if dx == 0 {
		dy = ap
		goto ch
	}
	cB = ap<<3 + cA + -8
	jb = dx
ci:
	ns = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(cB+8))) = ns
	jc = jb + -1
	if jc != 0 {
		cB = cB + -8
		jb = jc
		goto ci
	}
	dy = ap - dx
ch:
	if 4294967292 < uint32(aI-ap) {
		goto cj
	}
	aJ = dy<<3 + cA + -32
	jd = dy
ck:
	je = aJ + 24
	nt = *(*int64)(unsafe.Add(a, uint32(je)))
	*(*int64)(unsafe.Add(a, uint32(aJ+32))) = nt
	jf = aJ + 16
	nu = *(*int64)(unsafe.Add(a, uint32(jf)))
	jg = aJ + 8
	nv = *(*int64)(unsafe.Add(a, uint32(jg)))
	*(*int64)(unsafe.Add(a, uint32(jf))) = nv
	*(*int64)(unsafe.Add(a, uint32(je))) = nu
	nw = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(jg))) = nw
	jh = jd + -4
	if aI < jh {
		aJ = aJ + -32
		jd = jh
		goto ck
	}
cj:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[112])))
	ji = ni
cg:
	nj = m.G1
	*(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[112]))) = ji + 1
	jj = cA + aI<<3
	*(*int32)(unsafe.Add(a, uint32(jj))) = e
	*(*int32)(unsafe.Add(a, uint32(jj)+4)) = c
	jk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jk {
		l = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jk + 1
	l = e
	goto f
bx:
	nc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	i5 = 0
	i6 = nc
	goto cd
bJ:
	jt = 0
	goto bK
}
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, h9, b, c, ia, ib, cY, bG, ic, id, ie, ig, cZ, bH, ih, c0 int32
	var ii, ij, O, c1, ik, bI, il, az, c2, c3, im, in, io, c4, bJ, c5 int32
	var c6, c7, P, ip, c8, iq, c9, ir, is, Q, da, db, dc, bK, dd, de int32
	var df, dg, dh, bL, di, it, iu, dj, iv, iw, ix, ag, dk, iy, f, iz int32
	var aA, iA, iB, bM, iC, iD, iE, iF, iG, dl, bN, iH, dm, iI, iJ, R int32
	var bO, bl, dn, iK, bP, iL, aB, do, dp, iM, iN, iO, bQ, dq, p, iP int32
	var dr, iQ, ds, iR, iS, S, dt, du, dv, dw, dx, dy, dz, dA, dB, bR int32
	var dC, iT, iU, dD, iV, iW, iX, T, dE, dF, iY, k, iZ, aC, i0, i1 int32
	var bS, i2, i3, i4, i5, i6, dG, bT, i7, dH, i8, i9, U, dI, bU, dJ int32
	var ja, bV, jb, aD, dK, dL, jc, jd, je, dM, bW, V, jf, dN, jg, dO int32
	var jh, ji, W, bX, dP, dQ, bY, dR, dS, dT, dU, dV, dW, dX, bZ, dY int32
	var jj, jk, dZ, jl, jm, jn, n, jo, aE, jp, jq, b0, jr, js, jt, ju int32
	var jv, jw, q, aF, jx, jy, bm, b1, d0, d1, d2, d3, b2, aG, d4, d5 int32
	var jz, jA, ah, d6, d7, b3, aH, d8, d9, ea, r, jB, jC, jD, jE, jF int32
	var b4, eb, ec, bn, ed, ee, jG, jH, aI, ef, jI, jJ, jK, b5, aJ, aK int32
	var jL, jM, aL, eg, eh, aM, jN, jO, ai, ei, ej, aN, ek, el, aO, aj int32
	var jP, em, b6, jQ, en, jR, jS, s, ak, b7, jT, eo, jU, ep, jV, jW int32
	var b8, eq, jX, jY, jZ, j0, b9, er, o, es, et, j1, j2, j3, j4, eu int32
	var ev, ew, ex, ey, ca, ez, j5, j6, C, eA, j7, eB, j8, eC, j9, ka int32
	var D, eD, eE, kb, eF, cb, kc, eG, kd, ke, eH, bo, eI, eJ, al, eK int32
	var kf, kg, kh, eL, am, eM, eN, eO, eP, eQ, eR, eS, eT, cc, eU, eV int32
	var eW, t, ki, kj, kk, kl, km, cd, eX, eY, bp, eZ, kn, aP, ko, kp int32
	var ce, kq, kr, ks, kt, e0, u, ku, kv, kw, kx, ky, cf, e1, e2, bq int32
	var aQ, e3, e4, aR, e5, e6, kz, cg, br, kA, kB, kC, e7, an, kD, kE int32
	var ao, e8, e9, bs, kF, kG, ap, fa, fb, ch, fc, fd, fe, ff, fg, kH int32
	var X, kI, aS, kJ, kK, ci, kL, kM, kN, kO, fh, v, kP, kQ, kR, kS int32
	var kT, cj, fi, fj, bt, fk, fl, kU, ck, kV, aT, fm, fn, kW, kX, kY int32
	var fo, cl, fp, Y, kZ, fq, k0, fr, k1, k2, E, fs, ft, fu, fv, k3 int32
	var fw, cm, k4, fx, k5, k6, fy, bu, fz, fA, k7, cn, Z, k8, fB, co int32
	var fC, cp, fD, k9, aU, aV, aW, aa, fE, la, lb, lc, aX, fF, fG, fH int32
	var fI, fJ, fK, cq, fL, fM, aY, aZ, a0, fN, fO, fP, fQ, fR, fS, bv int32
	var fT, fU, cr, cs, ct, F, ld, le, lf, lg, cu, cv, lh, G, li, fV int32
	var lj, fW, lk, ll, H, fX, fY, lm, fZ, cw, ln, f0, lo, lp, f1, f2 int32
	var f3, f4, a1, lq, lr, I, ls, lt, cx, cy, f5, f6, f7, f8, f9, bw int32
	var ga, aq, gb, lu, ab, gc, a2, gd, ge, gf, gg, gh, gi, gj, a3, gk int32
	var gl, ar, as, gm, gn, gp, cz, cA, cB, cC, gq, w, lv, lw, lx, ly int32
	var lz, cD, gr, gs, gt, gu, lA, a4, lB, lC, cE, lD, lE, lF, lG, gv int32
	var x, lH, lI, lJ, lK, lL, cF, gw, gx, gy, gz, lM, a5, lN, lO, cG int32
	var lP, lQ, lR, gA, y, lS, lT, lU, lV, lW, cH, gB, gC, gD, lX, a6 int32
	var gE, gF, gG, lY, lZ, a7, l3, l4, l5, cI, a8, l6, l7, at, gH, gI int32
	var a9, l8, l9, ba, gJ, gK, gL, bx, bb, gM, gN, gO, gP, ma, bc, mb int32
	var au, mc, cJ, md, me, mf, mg, gQ, z, mh, mi, mj, mk, ml, cK, gR int32
	var gS, by, gT, gU, mm, cL, mn, bd, gV, gW, mo, mp, mq, gX, A, mr int32
	var gY, ms, gZ, mt, mu, J, g0, g1, g2, mv, g3, cM, mw, g4, mx, my int32
	var g5, bz, g6, g7, mz, be, mA, av, mB, cN, mC, mD, mE, mF, g8, B int32
	var mG, mH, mI, mJ, mK, cO, g9, ha, bA, hb, hc, mL, cP, mM, bf, hd int32
	var he, mN, mO, mP, hf, cQ, cR, mQ, mR, K, mS, hg, mT, hh, mU, mV int32
	var L, hi, hj, mW, hk, cS, mX, hl, mY, mZ, hm, bB, hn, ho, ac, m0 int32
	var hp, m1, hq, m2, m3, N, hr, hs, ht, hu, m4, hv, cT, m5, hw, m6 int32
	var m7, hx, hy, hz, hA, cU, aw, hB, m8, m9, na, hC, ax, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, cV, hL, hM, cW, bC, hN, hO, hP, hQ, nb, bg int32
	var bh, hR, l, cX, hS, ad, ae, af, d, e, hT, g, h, i, j, bD int32
	var hU, hV, bi, hW, bj, bk, bE, hX, hY, hZ, h0, bF, h1, h2, h3, h4 int32
	var h5, h6, nc, h7, nd, h8 int32
	ay = 0
	h9 = m.G0
	b = h9 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ia {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	default:
		h8 = ay
	}
bo:
	m.G0 = b + 32
	return h8
k:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h8 = nd
	goto bo
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8365(m, l0)
	a = m.M
	goto k
S:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bE == 0 {
		goto A
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hX {
		goto A
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hY
	if hY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bF == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
C:
	if bj == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
D:
	if bk == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if nc == 0 {
		goto l
	}
	Fn8559(m, 0)
	a = m.M
	h7 = m.G1
	Fn8351(m, h7+62088, hW, h7+1011)
	a = m.M
	goto l
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hU {
		goto F
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hV
	if hV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	bi = g
	hW = h
	bj = i
	bk = j
	goto S
a:
	hT = 0
	g = hT
	h = d
	i = e
	j = hT
	goto b
f:
	bi = ad
	hW = ae
	bj = 0
	bk = af
	goto S
G:
	hS = 0
	ad = hS
	ae = cX
	af = hS
	goto f
c:
	d = l
	e = 0
	goto a
h:
	hR = 0
	g = bg
	h = bh
	i = hR
	j = hR
	goto b
T:
	d = 77
	e = 0
	goto a
d:
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < hQ {
		goto l
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = hQ + 1
	goto l
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hN {
		goto H
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO
	if hO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
I:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto d
m:
	ma = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[153])))
	mb = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bc != mb {
		goto bq
	}
	mc = m.G5
	if au != mc {
		goto n
	}
J:
	gU = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[154])))
	cL = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[155])))
	mn = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cL, mn)
	a = m.M
	if bd == 0 {
		goto br
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gV {
		A = bd
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV + 1
	A = bd
U:
	mr = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[156])))
	ms = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gZ == 0 {
		goto bs
	}
	mt = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, A, gY)
	a = m.M
	J = mt
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	g0 = 77
	if J == 0 {
		bg = A
		bh = g0
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g1 {
		goto V
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g2
	if g2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	mv = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[157])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if g4 == 0 {
		goto bu
	}
	mx = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, cM, g3, J)
	a = m.M
	g5 = mx
bv:
	bz = 0
	if g5 < bz {
		g = bz
		h = g0
		i = bz
		j = bz
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g6 {
		goto g
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g7
	if g7 == 0 {
		cU = J
		goto K
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hB + 1
bw:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = m8
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	hC = 0
	ax = m.Env.PyObject_VectorcallMethod(m, na, b+8, int32(-2147483646), hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto W
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	hF = 82
	if ax == 0 {
		d = hF
		e = hC
		goto a
	}
	hG = Fn8557(m, l0, ax, b+28)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hH {
		goto X
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hI
	if hI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hJ
	if hG == 1 {
		goto bp
	}
	hK = 0
	if hG != 0 {
		g = hK
		h = hF
		i = hJ
		j = hK
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hL {
		goto d
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hM
	if hM != 0 {
		goto d
	}
	cW = cV
	goto I
e:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto m
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto m
Y:
	if gu == 0 {
		goto e
	}
	lA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[153])))
	lB = m.G5
	if a4 != lB {
		goto bx
	}
	lC = m.G5
	if f == lC {
		goto e
	}
L:
	gv = 71
	x = m.Env.PyObject_RichCompare(m, f, a4, int32(3))
	a = m.M
	if x == 0 {
		bg = f
		bh = gv
		goto h
	}
	lH = m.G9
	if x == lH {
		goto Z
	}
	lI = m.G10
	if x == lI {
		goto Z
	}
	lJ = m.G5
	if x != lJ {
		goto by
	}
Z:
	lK = m.G9
	cF = base.B2i32(x == lK)
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gw {
		goto aa
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gx
	if gx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	gy = 0
	if gy <= cF {
		gz = cF
		goto ab
	}
	g = f
	h = gv
	i = gy
	j = 0
	goto b
o:
	gq = 71
	w = m.Env.PyObject_RichCompare(m, f, aA, int32(3))
	a = m.M
	if w == 0 {
		bg = f
		bh = gq
		goto h
	}
	lv = m.G9
	if w == lv {
		goto ac
	}
	lw = m.G10
	if w == lw {
		goto ac
	}
	lx = m.G5
	if w != lx {
		goto bA
	}
ac:
	ly = m.G9
	cD = base.B2i32(w == ly)
bB:
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto ad
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	gt = 0
	if gt <= cD {
		gu = cD
		goto Y
	}
	g = f
	h = gq
	i = gt
	j = 0
	goto b
M:
	F = 0
	Fn8319(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Fn8319(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ld = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8319(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	le = m.G54
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = Fn8568(m, l1, lf)
	a = m.M
	if lg != 0 {
		goto bC
	}
	ar = 92
	as = F
i:
	gm = ar
	gn = as
	gp = 0
bD:
	cz = 0
	cA = gm
	cB = gn
	cC = gp
ae:
	Fn8569(m, l1, cs, cr, ct)
	a = m.M
	g = cz
	h = cA
	i = cB
	j = cC
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fT {
		goto N
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fU
	if fU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
af:
	if aZ == 0 {
		goto O
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto O
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	if aY == 0 {
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fP {
		goto P
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fQ
	if fQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if a0 == 0 {
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fR {
		goto d
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fS
	if fS == 0 {
		cW = a0
		goto I
	}
	goto d
ag:
	ip = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[159])))
	iq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if c9 == 0 {
		goto bF
	}
	ir = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, P, c8)
	a = m.M
	Q = ir
bG:
	da = 69
	if Q == 0 {
		l = da
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		goto ah
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK
	dd = Fn8556(m, O, Q)
	a = m.M
	if bK <= dd {
		goto bH
	}
	g = Q
	h = da
	i = bK
	j = 0
	goto b
bn:
	if l2 != 0 {
		goto d
	}
	d = 102
	e = 0
	goto a
bm:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		aY = c5
		aZ = c6
		a0 = c7
		goto af
	}
	cr = c5
	cs = c6
	ct = c7
	goto M
bl:
	if l2 != 0 {
		goto d
	}
	d = 82
	e = 0
	goto a
bk:
	ib = m.G5
	if l2 == ib {
		goto bI
	}
	cY = 65
	bG = 0
	if l2 == bG {
		d = cY
		e = bG
		goto a
	}
	ic = m.G1
	id = m.G15
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetString(m, ie, ic+54604)
	a = m.M
	d = cY
	e = bG
	goto a
bI:
	ig = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[157])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if c0 == 0 {
		goto bJ
	}
	ii = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, bH, cZ)
	a = m.M
	O = ii
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	if O != 0 {
		goto bL
	}
	cX = 69
	goto G
bJ:
	ij = m.Env.PyObject_GetAttr(m, bH, cZ)
	a = m.M
	O = ij
	goto bK
bL:
	c1 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[154])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[155])))
	il = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bI, il)
	a = m.M
	if az == 0 {
		goto bM
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c2 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	P = az
	goto ag
bM:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	im = m.G18
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, c3, in)
	a = m.M
	if io != 0 {
		goto bO
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	d = 69
	e = c4
	goto a
ai:
	bJ = Fn8354(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	if bJ != 0 {
		P = bJ
		goto ag
	}
	d = 69
	e = 0
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bF:
	is = m.Env.PyObject_GetAttr(m, P, c8)
	a = m.M
	Q = is
	goto bG
bH:
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if dd == 0 {
		goto bP
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	it = m.G11
	iu = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[160])))
	if di == it {
		goto bQ
	}
	iv = m.G33
	if di != iv {
		goto bR
	}
bQ:
	iw = Fn8551(m, bL, dj)
	a = m.M
	ag = iw
bS:
	if ag != 0 {
		goto bT
	}
	d = 70
	e = 0
	goto a
bP:
	iG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[157])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dm == 0 {
		goto bU
	}
	iI = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bN, dl)
	a = m.M
	R = iI
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bO = 83
	bl = 0
	if R == bl {
		d = bO
		e = bl
		goto a
	}
	dn = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[154])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[155])))
	iL = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bP, iL)
	a = m.M
	if aB == 0 {
		goto bW
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		p = aB
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	p = aB
al:
	iP = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[161])))
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ds == 0 {
		goto bX
	}
	iR = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, p, dr)
	a = m.M
	S = iR
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	if S != 0 {
		goto bZ
	}
	ad = p
	ae = 83
	af = 0
	goto f
bR:
	ix = m.Env.PyObject_GetItem(m, bL, dj)
	a = m.M
	ag = ix
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		f = ag
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = iy
b0:
	iz = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[162])))
	iA = m.G5
	if aA != iA {
		goto b1
	}
	iB = m.G5
	if f != iB {
		goto o
	}
	goto e
b1:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G34
	if bM == iC {
		goto o
	}
	iD = m.G12
	if bM != iD {
		goto b2
	}
	if f == aA {
		goto e
	}
	goto o
b2:
	iE = m.G14
	if bM != iE {
		goto o
	}
	if f == aA {
		goto e
	}
	iF = m.Env.PyUnicode_Equal(m, f, aA)
	a = m.M
	gu = base.B2i32(iF == 0)
	goto Y
bU:
	iJ = m.Env.PyObject_GetAttr(m, bN, dl)
	a = m.M
	R = iJ
	goto bV
bW:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b3
	}
	iM = m.G18
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, dp, iN)
	a = m.M
	if iO == 0 {
		d = bO
		e = bl
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	bQ = 0
	dq = Fn8354(m, bP)
	a = m.M
	if dq == bQ {
		g = bQ
		h = bO
		i = bl
		j = bQ
		goto b
	}
	p = dq
	goto al
bX:
	iS = m.Env.PyObject_GetAttr(m, p, dr)
	a = m.M
	S = iS
	goto bY
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dv = 0
	dw = Fn8556(m, R, S)
	a = m.M
	if !(dv <= dw) {
		d = 83
		e = dv
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto ao
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	if dw == dB {
		goto b4
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	iT = m.G11
	iU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[160])))
	if dC == iT {
		goto b5
	}
	iV = m.G33
	if dC != iV {
		goto b6
	}
b5:
	iW = Fn8551(m, bR, dD)
	a = m.M
	T = iW
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	dE = 0
	if T != 0 {
		goto b8
	}
	ad = dE
	ae = 84
	af = 0
	goto f
ap:
	kI = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[153])))
	kJ = m.G5
	if aS != kJ {
		goto b9
	}
	kK = m.G5
	if X != kK {
		goto p
	}
Q:
	fl = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[154])))
	ck = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[155])))
	kV = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kU, ck, kV)
	a = m.M
	if aT == 0 {
		goto ca
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	Y = aT
cc:
	kZ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[156])))
	k0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fr == 0 {
		goto cd
	}
	k1 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, Y, fq)
	a = m.M
	E = k1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	fs = 90
	if E == 0 {
		l = fs
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ft {
		goto aq
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fu
	if fu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	k3 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[157])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(k4)+76))
	if fx == fv {
		goto cf
	}
	k5 = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, cm, fw, E)
	a = m.M
	fy = k5
cg:
	bu = 0
	if fy < bu {
		g = bu
		h = fs
		i = bu
		j = bu
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fz {
		goto ar
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
ch:
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cn = k7
ci:
	Z = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Z == 0 {
		goto cj
	}
	k8 = m.G5
	if Z != k8 {
		goto ck
	}
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fB != 0 {
		cn = fB
		goto ci
	}
	co = 0
	aU = co
	aV = co
	aW = co
cl:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	fE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fE + 1
cm:
	la = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = la
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aX = m.Env.PyObject_VectorcallMethod(m, lc, b+8, int32(-2147483646), int32(0))
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto as
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH
	if aX == fH {
		cr = aU
		cs = aV
		ct = aW
		goto M
	}
	fI = Fn8557(m, l0, aX, b+28)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fJ {
		goto at
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fK
	if fK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if fI == 1 {
		goto bE
	}
	if fI != 0 {
		cr = aU
		cs = aV
		ct = aW
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fL {
		goto au
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fM
	if fM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aY = aU
	aZ = aV
	a0 = aW
	goto af
q:
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = kH
	goto ap
aw:
	if eZ == 0 {
		goto q
	}
	kn = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[153])))
	ko = m.G5
	if aP != ko {
		goto cn
	}
	kp = m.G5
	if k != kp {
		goto r
	}
	aQ = 0
s:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto ax
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aQ == aR {
		X = e5
		goto ap
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e6
	kz = m.G1
	cg = 87
	br = m.Env.PyObject_Repr(m, e5)
	a = m.M
	if br == e6 {
		d = cg
		e = aR
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[163])))
	kB = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kC = m.G14
	if kB == kC {
		an = br
		goto co
	}
	e7 = Fn8558(m, br, kA)
	a = m.M
	if e7 == 0 {
		d = cg
		e = aR
		goto a
	}
	an = e7
co:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[164])))
	ao = m.Env.PyUnicode_Concat(m, kE, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	if ao != 0 {
		goto cp
	}
	g = an
	h = cg
	i = aR
	j = 0
	goto b
t:
	eW = 85
	t = m.Env.PyObject_RichCompare(m, k, aC, int32(3))
	a = m.M
	if t == 0 {
		l = eW
		goto c
	}
	ki = m.G9
	if t == ki {
		goto ay
	}
	kj = m.G10
	if t == kj {
		goto ay
	}
	kk = m.G5
	if t != kk {
		goto cq
	}
ay:
	kl = m.G9
	cd = base.B2i32(t == kl)
cr:
	eX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	bp = 0
	if cd < bp {
		g = bp
		h = eW
		i = bp
		j = bp
		goto b
	}
	eZ = cd
	goto aw
b4:
	i6 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[157])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dH == 0 {
		goto cs
	}
	i8 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bT, dG)
	a = m.M
	U = i8
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	dI = 96
	bU = 0
	if U == bU {
		d = dI
		e = bU
		goto a
	}
	dJ = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[154])))
	bV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[155])))
	jb = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ja, bV, jb)
	a = m.M
	if aD == 0 {
		goto cu
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	V = aD
cw:
	jf = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[165])))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if dO == 0 {
		goto cx
	}
	jh = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, V, dN)
	a = m.M
	W = jh
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	bX = 0
	if W == bX {
		g = bX
		h = dI
		i = bU
		j = bX
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	dR = Fn8556(m, U, W)
	a = m.M
	if bY <= dR {
		goto cz
	}
	dS = bY
cA:
	ad = dS
	ae = 96
	af = 0
	goto f
b6:
	iX = m.Env.PyObject_GetItem(m, bR, dD)
	a = m.M
	T = iX
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		k = T
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
	iY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = iY
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	iZ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[166])))
	i0 = m.G5
	if aC != i0 {
		goto cC
	}
	i1 = m.G5
	if k != i1 {
		goto t
	}
	goto q
cC:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i2 = m.G34
	if bS == i2 {
		goto t
	}
	i3 = m.G12
	if bS != i3 {
		goto cD
	}
	if k == aC {
		goto q
	}
	goto t
cD:
	i4 = m.G14
	if bS != i4 {
		goto t
	}
	if k == aC {
		goto q
	}
	i5 = m.Env.PyUnicode_Equal(m, k, aC)
	a = m.M
	eZ = base.B2i32(i5 == 0)
	goto aw
cs:
	i9 = m.Env.PyObject_GetAttr(m, bT, dG)
	a = m.M
	U = i9
	goto ct
cz:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto aB
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	if dR == dX {
		goto cE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jj = m.G11
	jk = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[160])))
	if dY == jj {
		goto cF
	}
	jl = m.G33
	if dY != jl {
		goto cG
	}
cF:
	jm = Fn8551(m, bZ, dZ)
	a = m.M
	n = jm
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		goto cI
	}
	d = 97
	e = 0
	goto a
cu:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aD
	}
	jc = m.G18
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dL, jd)
	a = m.M
	if je != 0 {
		goto cJ
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dS = dM
	goto cA
aD:
	bW = Fn8354(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	if bW != 0 {
		V = bW
		goto cw
	}
	cX = 96
	goto G
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cx:
	ji = m.Env.PyObject_GetAttr(m, V, dN)
	a = m.M
	W = ji
	goto cy
u:
	jP = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[167])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if en == 0 {
		goto cK
	}
	jR = m.T0[en].(func(*base.Module, int32, int32) int32)(m, b6, em)
	a = m.M
	s = jR
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	ak = 100
	b7 = 0
	if s == b7 {
		d = ak
		e = b7
		goto a
	}
	jT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[168])))
	jU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jU)+64))
	if ep == 0 {
		goto cM
	}
	jV = m.G1
	jW = m.Env.Py_EnterRecursiveCall(m, jV+10430)
	a = m.M
	if jW != 0 {
		d = ak
		e = b7
		goto a
	}
	b8 = 0
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, s, eo, b8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eq != 0 {
		o = eq
		goto aE
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX != 0 {
		d = ak
		e = b8
		goto a
	}
	jY = m.G1
	jZ = m.G19
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+41256)
	a = m.M
	d = ak
	e = b8
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	d = aO
	e = aj
	goto a
aF:
	if ed == 0 {
		goto u
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = m.Env.PyObject_Repr(m, jH)
	a = m.M
	if aI != 0 {
		goto cN
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ef
	ad = ee
	ae = 99
	af = ef
	goto f
v:
	ea = 98
	r = m.Env.PyObject_RichCompare(m, n, aE, int32(3))
	a = m.M
	if r == 0 {
		l = ea
		goto c
	}
	jB = m.G9
	if r == jB {
		goto aG
	}
	jC = m.G10
	if r == jC {
		goto aG
	}
	jD = m.G5
	if r != jD {
		goto cO
	}
aG:
	jE = m.G9
	b4 = base.B2i32(r == jE)
cP:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto aH
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	bn = 0
	if b4 < bn {
		g = bn
		h = ea
		i = bn
		j = bn
		goto b
	}
	ed = b4
	goto aF
cE:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[169])))
	q = Fn8343(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aF = 104
	if q == 0 {
		l = aF
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jy = m.G23
	if jx == jy {
		goto cQ
	}
	b2 = 0
	aG = q
	d4 = b + 12
	d5 = -2147483647
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jA
	ah = Fn8355(m, aG, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	Fn8319(m, b2)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto aI
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if ah == b3 {
		d = aF
		e = b3
		goto a
	}
	aH = 0
	Fn8388(m, ah, aH, aH)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		aO = aF
		aj = aH
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9
	if d9 != 0 {
		aO = aF
		aj = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = aF
	e = aH
	goto a
cG:
	jn = m.Env.PyObject_GetItem(m, bZ, dZ)
	a = m.M
	n = jn
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	jo = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[171])))
	jp = m.G5
	if aE != jp {
		goto cS
	}
	jq = m.G5
	if n != jq {
		goto v
	}
	goto u
cS:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jr = m.G34
	if b0 == jr {
		goto v
	}
	js = m.G12
	if b0 != js {
		goto cT
	}
	if n == aE {
		goto u
	}
	goto v
cT:
	jt = m.G14
	if b0 != jt {
		goto v
	}
	if n == aE {
		goto u
	}
	ju = m.Env.PyUnicode_Equal(m, n, aE)
	a = m.M
	ed = base.B2i32(ju == 0)
	goto aF
cQ:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
cU:
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = d1 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d2 {
		goto aJ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	if d3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	b2 = b1
	aG = bm
	d4 = b + 8
	d5 = 2
	goto cR
cO:
	jF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	b4 = jF
	goto cP
cN:
	jI = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[163])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = m.G14
	if jJ != jK {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = aI
cX:
	aK = 99
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[172])))
	aL = m.Env.PyUnicode_Concat(m, jM, aJ)
	a = m.M
	if aL == 0 {
		l = aK
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	jN = m.G6
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	ai = Fn8355(m, jO, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	Fn8319(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	ei = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ei {
		goto aL
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ej
	if ej != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	if ai == 0 {
		d = aK
		e = aM
		goto a
	}
	aN = 0
	Fn8388(m, ai, aN, aN)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		aO = aK
		aj = aN
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		aO = aK
		aj = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aO = aK
	aj = aN
	goto j
cW:
	b5 = Fn8558(m, aI, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	if b5 != 0 {
		aJ = b5
		goto cX
	}
	cX = 99
	goto G
cK:
	jS = m.Env.PyObject_GetAttr(m, b6, em)
	a = m.M
	s = jS
	goto cL
aE:
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto aM
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	if et != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j1 = m.G9
	if o == j1 {
		goto aN
	}
	j2 = m.G10
	if o == j2 {
		goto aN
	}
	j3 = m.G5
	if o != j3 {
		goto cY
	}
aN:
	j4 = m.G9
	ew = base.B2i32(o == j4)
cZ:
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	if ew != 0 {
		goto w
	}
	ca = 101
	ez = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[155])))
	C = Fn8343(m, j6)
	a = m.M
	if C != 0 {
		goto c0
	}
	eA = 0
	g = eA
	h = ca
	i = eA
	j = ez
	goto b
cM:
	b9 = 0
	er = m.Env.PyObject_Call(m, s, eo, b9)
	a = m.M
	if er == b9 {
		d = ak
		e = b9
		goto a
	}
	o = er
	goto aE
cY:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cZ
	}
	g = 0
	h = ak
	i = o
	j = eu
	goto b
w:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eK {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eK + 1
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kf
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	eL = 0
	am = m.Env.PyObject_VectorcallMethod(m, kh, b+8, int32(-2147483646), eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	eO = 102
	if am == 0 {
		d = eO
		e = eL
		goto a
	}
	eP = Fn8557(m, l0, am, b+28)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto aQ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	if eP == 1 {
		goto c2
	}
	eT = 0
	if eP != 0 {
		g = eT
		h = eO
		i = eS
		j = eT
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eV
	if eV == 0 {
		cW = cc
		goto I
	}
	goto d
c0:
	j7 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[156])))
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if eC == 0 {
		goto c3
	}
	j9 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, C, eB)
	a = m.M
	D = j9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D != 0 {
		goto c5
	}
	g = 0
	h = ca
	i = C
	j = ez
	goto b
c3:
	ka = m.Env.PyObject_GetAttr(m, C, eB)
	a = m.M
	D = ka
	goto c4
c5:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto aR
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	kb = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[157])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if eG == 0 {
		goto c6
	}
	kd = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, cb, eF, D)
	a = m.M
	eH = kd
c7:
	bo = 0
	if eH < bo {
		g = bo
		h = ca
		i = bo
		j = bo
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto w
c6:
	ke = m.Env.PyObject_SetAttr(m, cb, eF, D)
	a = m.M
	eH = ke
	goto c7
c2:
	Fn8376(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto k
cq:
	km = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cd = km
	goto cr
r:
	e0 = 85
	u = m.Env.PyObject_RichCompare(m, k, aP, int32(3))
	a = m.M
	if u == 0 {
		l = e0
		goto c
	}
	ku = m.G9
	if u == ku {
		goto aS
	}
	kv = m.G10
	if u == kv {
		goto aS
	}
	kw = m.G5
	if u != kw {
		goto c8
	}
aS:
	kx = m.G9
	cf = base.B2i32(u == kx)
c9:
	e1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e1 {
		goto aT
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e2
	if e2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	bq = 0
	if cf < bq {
		g = bq
		h = e0
		i = bq
		j = bq
		goto b
	}
	aQ = cf
	goto s
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kq = m.G34
	if ce == kq {
		goto r
	}
	kr = m.G12
	if ce != kr {
		goto da
	}
	if k != aP {
		goto r
	}
	aQ = 0
	goto s
da:
	ks = m.G14
	if ce != ks {
		goto r
	}
	if k == aP {
		aQ = 0
		goto s
	}
	kt = m.Env.PyUnicode_Equal(m, k, aP)
	a = m.M
	aQ = base.B2i32(kt == 0)
	goto s
c8:
	ky = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cf = ky
	goto c9
cp:
	e8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e8 {
		goto aU
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e9
	if e9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aU:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	ap = Fn8355(m, kG, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn8319(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	fa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fa {
		goto aV
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fb
	if fb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ap == 0 {
		d = 86
		e = bs
		goto a
	}
	ch = 0
	Fn8388(m, ap, ch, ch)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fc {
		goto aW
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd
	if fd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aW:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	ad = ch
	ae = 86
	af = fe
	goto f
aX:
	if fk == 0 {
		goto ch
	}
	goto Q
p:
	fh = 89
	v = m.Env.PyObject_RichCompare(m, X, aS, int32(2))
	a = m.M
	if v == 0 {
		l = fh
		goto c
	}
	kP = m.G9
	if v == kP {
		goto aY
	}
	kQ = m.G10
	if v == kQ {
		goto aY
	}
	kR = m.G5
	if v != kR {
		goto db
	}
aY:
	kS = m.G9
	cj = base.B2i32(v == kS)
dc:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto aZ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aZ:
	bt = 0
	if cj < bt {
		g = bt
		h = fh
		i = bt
		j = bt
		goto b
	}
	fk = cj
	goto aX
b9:
	ci = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G34
	if ci == kL {
		goto p
	}
	kM = m.G12
	if ci != kM {
		goto dd
	}
	if X == aS {
		goto Q
	}
	goto p
dd:
	kN = m.G14
	if ci != kN {
		goto p
	}
	if X == aS {
		goto Q
	}
	kO = m.Env.PyUnicode_Equal(m, X, aS)
	a = m.M
	fk = base.B2i32(kO != 0)
	goto aX
db:
	kT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cj = kT
	goto dc
ca:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto a0
	}
	kW = m.G18
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, fn, kX)
	a = m.M
	if kY != 0 {
		goto de
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = fo
df:
	ad = fp
	ae = 90
	af = 0
	goto f
a0:
	cl = Fn8354(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	if cl != 0 {
		Y = cl
		goto cc
	}
	fp = dE
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cd:
	k2 = m.Env.PyObject_GetAttr(m, Y, fq)
	a = m.M
	E = k2
	goto ce
cf:
	k6 = m.Env.PyObject_SetAttr(m, cm, fw, E)
	a = m.M
	fy = k6
	goto cg
ck:
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fC + 1
dg:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fD {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fD + 1
dh:
	k9 = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aU = Z
	aV = cp
	aW = k9
	goto cl
bC:
	cu = m.G1
	Fn8351(m, cu+61914, 92, cu+1011)
	a = m.M
	Fn8565(m, l1, b+20, b+24, b+16)
	a = m.M
	cv = 94
	lh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[155])))
	G = Fn8343(m, lh)
	a = m.M
	if G == 0 {
		ar = cv
		as = F
		goto i
	}
	li = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[156])))
	lj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if fW == 0 {
		goto di
	}
	lk = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, G, fV)
	a = m.M
	H = lk
dj:
	if H != 0 {
		goto dk
	}
	cz = G
	cA = cv
	cB = F
	cC = 0
	goto ae
di:
	ll = m.Env.PyObject_GetAttr(m, G, fV)
	a = m.M
	H = ll
	goto dj
dk:
	fX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fX {
		goto a1
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fY
	if fY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a1:
	lm = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[157])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if f0 == 0 {
		goto dl
	}
	lo = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, cw, fZ, H)
	a = m.M
	f1 = lo
dm:
	f2 = 0
	if f2 <= f1 {
		goto dn
	}
	gm = cv
	gn = H
	gp = f2
	goto bD
dl:
	lp = m.Env.PyObject_SetAttr(m, cw, fZ, H)
	a = m.M
	f1 = lp
	goto dm
dn:
	f3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f3 {
		goto a2
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f4
	if f4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	a1 = 95
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[173])))
	I = Fn8343(m, lr)
	a = m.M
	if I == 0 {
		ar = a1
		as = 0
		goto i
	}
	ls = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lt = m.G23
	if ls == lt {
		goto do
	}
	f9 = b + 12
	bw = 0
	ga = -2147483648
	aq = I
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	gb = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lu
	ab = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[175])))
	if ab == 0 {
		gi = bw
		gj = aq
		goto dq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gc {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc + 1
dr:
	a2 = m.Env.PyObject_Vectorcall(m, aq, f9, ga, ab)
	a = m.M
	Fn8319(m, bw)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gd {
		goto a3
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge
	if ge != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gf {
		goto a4
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gg
	if gg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a4:
	if a2 != 0 {
		goto ds
	}
	gh = 0
	gi = gh
	gj = gh
dq:
	cz = gi
	cA = a1
	cB = 0
	cC = gj
	goto ae
do:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f5 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = f5 + 1
dt:
	f6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f6 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f6 + 1
du:
	f7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f7 {
		goto a5
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f8
	if f8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	f9 = b + 8
	bw = cy
	ga = 1
	aq = cx
	goto dp
ds:
	a3 = 0
	Fn8388(m, a2, a3, a3)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gk {
		ar = a1
		as = a3
		goto i
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gl
	if gl != 0 {
		ar = a1
		as = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ar = a1
	as = a3
	goto i
bA:
	lz = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cD = lz
	goto bB
ab:
	if gz == 0 {
		goto e
	}
	lM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[176])))
	lN = m.G5
	if a5 != lN {
		goto dv
	}
	lO = m.G5
	if f != lO {
		goto x
	}
	a6 = 0
y:
	gE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	if a6 == 0 {
		goto m
	}
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = m.Env.PyObject_Repr(m, lZ)
	a = m.M
	if a7 != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 74
	e = gG
	goto a
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lD = m.G34
	if cE == lD {
		goto L
	}
	lE = m.G12
	if cE != lE {
		goto dx
	}
	if f == a4 {
		goto e
	}
	goto L
dx:
	lF = m.G14
	if cE != lF {
		goto L
	}
	if f == a4 {
		goto e
	}
	lG = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gz = base.B2i32(lG == 0)
	goto ab
by:
	lL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	cF = lL
	goto bz
dy:
	lX = m.Env.PyUnicode_Equal(m, f, a5)
	a = m.M
	a6 = base.B2i32(lX == 0)
	goto y
x:
	gA = 71
	y = m.Env.PyObject_RichCompare(m, f, a5, int32(3))
	a = m.M
	if y == 0 {
		bg = f
		bh = gA
		goto h
	}
	lS = m.G9
	if y == lS {
		goto a7
	}
	lT = m.G10
	if y == lT {
		goto a7
	}
	lU = m.G5
	if y != lU {
		goto dz
	}
a7:
	lV = m.G9
	cH = base.B2i32(y == lV)
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	gD = 0
	if gD <= cH {
		a6 = cH
		goto y
	}
	g = f
	h = gA
	i = gD
	j = 0
	goto b
dv:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lP = m.G34
	if cG == lP {
		goto x
	}
	lQ = m.G12
	if cG != lQ {
		goto dB
	}
	if f != a5 {
		goto x
	}
	a6 = 0
	goto y
dB:
	lR = m.G14
	if cG != lR {
		goto x
	}
	if f != a5 {
		goto dy
	}
	a6 = 0
	goto y
dz:
	lW = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	cH = lW
	goto dA
dw:
	l3 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[163])))
	l4 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l5 = m.G14
	if l4 != l5 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	a8 = a7
dD:
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[177])))
	at = m.Env.PyUnicode_Concat(m, l7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	if at != 0 {
		goto dE
	}
	d = 73
	e = 0
	goto a
dC:
	cI = Fn8558(m, a7, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI
	if cI != 0 {
		a8 = cI
		goto dD
	}
	d = 74
	e = 0
	goto a
dE:
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a9
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a9:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	l8 = m.G6
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ba = Fn8355(m, l9, b+12, -2147483647)
	a = m.M
	Fn8319(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto ba
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gK
	if gK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gL
	bx = 72
	if ba == gL {
		d = bx
		e = a9
		goto a
	}
	bb = 0
	Fn8388(m, ba, bb, bb)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gM {
		d = bx
		e = bb
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gN
	if gN != 0 {
		d = bx
		e = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bx
	e = bb
	goto a
K:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	goto g
dF:
	mz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[176])))
	mA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if be != mA {
		goto dG
	}
	mB = m.G5
	if av != mB {
		goto z
	}
R:
	hc = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[154])))
	cP = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[155])))
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cP, mM)
	a = m.M
	if bf == 0 {
		goto dH
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hd {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hd + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	ac = bf
dJ:
	m0 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[165])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if hq == 0 {
		goto dK
	}
	m2 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, ac, hp)
	a = m.M
	N = m2
dL:
	hr = 79
	if N == 0 {
		l = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bb:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hu
	m4 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[157])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(m5)+76))
	if hw == hu {
		goto dM
	}
	m6 = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, cT, hv, N)
	a = m.M
	hx = m6
dN:
	hy = 0
	if hy <= hx {
		goto dO
	}
	g = N
	h = hr
	i = hy
	j = 0
	goto b
bc:
	if gT == 0 {
		goto dF
	}
	goto J
n:
	gQ = 76
	z = m.Env.PyObject_RichCompare(m, au, bc, int32(2))
	a = m.M
	if z == 0 {
		l = gQ
		goto c
	}
	mh = m.G9
	if z == mh {
		goto bd
	}
	mi = m.G10
	if z == mi {
		goto bd
	}
	mj = m.G5
	if z != mj {
		goto dP
	}
bd:
	mk = m.G9
	cK = base.B2i32(z == mk)
dQ:
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto be
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	by = 0
	if cK < by {
		g = by
		h = gQ
		i = by
		j = by
		goto b
	}
	gT = cK
	goto bc
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	md = m.G34
	if cJ == md {
		goto n
	}
	me = m.G12
	if cJ != me {
		goto dR
	}
	if au == bc {
		goto J
	}
	goto n
dR:
	mf = m.G14
	if cJ != mf {
		goto n
	}
	if au == bc {
		goto J
	}
	mg = m.Env.PyUnicode_Equal(m, au, bc)
	a = m.M
	gT = base.B2i32(mg != 0)
	goto bc
dP:
	ml = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cK = ml
	goto dQ
br:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW == 0 {
		goto dS
	}
	mo = m.G18
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, gW, mp)
	a = m.M
	if mq == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gX = Fn8354(m, cL)
	a = m.M
	if gX == 0 {
		goto T
	}
	A = gX
	goto U
bs:
	mu = m.Env.PyObject_GetAttr(m, A, gY)
	a = m.M
	J = mu
	goto bt
bu:
	my = m.Env.PyObject_SetAttr(m, cM, g3, J)
	a = m.M
	g5 = my
	goto bv
dT:
	cR = 81
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[155])))
	K = Fn8343(m, mR)
	a = m.M
	if K == 0 {
		l = cR
		goto c
	}
	mS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[161])))
	mT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if hh == 0 {
		goto dU
	}
	mU = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, K, hg)
	a = m.M
	L = mU
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if L == 0 {
		bg = K
		bh = cR
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bf:
	mW = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[157])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mX)+76))
	if hl == 0 {
		goto dW
	}
	mY = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, cS, hk, L)
	a = m.M
	hm = mY
dX:
	bB = 0
	if hm < bB {
		g = bB
		h = cR
		i = bB
		j = bB
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto g
	}
	cU = L
	goto K
bg:
	if hb == 0 {
		goto dT
	}
	goto R
z:
	g8 = 78
	B = m.Env.PyObject_RichCompare(m, av, be, int32(2))
	a = m.M
	if B == 0 {
		l = g8
		goto c
	}
	mG = m.G9
	if B == mG {
		goto bh
	}
	mH = m.G10
	if B == mH {
		goto bh
	}
	mI = m.G5
	if B != mI {
		goto dY
	}
bh:
	mJ = m.G9
	cO = base.B2i32(B == mJ)
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g9 {
		goto bi
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ha
	if ha != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	bA = 0
	if cO < bA {
		g = bA
		h = g8
		i = bA
		j = bA
		goto b
	}
	hb = cO
	goto bg
dG:
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mC = m.G34
	if cN == mC {
		goto z
	}
	mD = m.G12
	if cN != mD {
		goto d0
	}
	if av == be {
		goto R
	}
	goto z
d0:
	mE = m.G14
	if cN != mE {
		goto z
	}
	if av == be {
		goto R
	}
	mF = m.Env.PyUnicode_Equal(m, av, be)
	a = m.M
	hb = base.B2i32(mF != 0)
	goto bg
dY:
	mK = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cO = mK
	goto dZ
dH:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto bj
	}
	mN = m.G18
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, he, mO)
	a = m.M
	if mP != 0 {
		goto d1
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	d = 79
	e = hf
	goto a
bj:
	cQ = Fn8354(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	if cQ != 0 {
		ac = cQ
		goto dJ
	}
	d = 79
	e = 0
	goto a
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dU:
	mV = m.Env.PyObject_GetAttr(m, K, hg)
	a = m.M
	L = mV
	goto dV
dW:
	mZ = m.Env.PyObject_SetAttr(m, cS, hk, L)
	a = m.M
	hm = mZ
	goto dX
dK:
	m3 = m.Env.PyObject_GetAttr(m, ac, hp)
	a = m.M
	N = m3
	goto dL
dM:
	m7 = m.Env.PyObject_SetAttr(m, cT, hv, N)
	a = m.M
	hx = m7
	goto dN
dO:
	hz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hz {
		goto g
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hA
	if hA != 0 {
		goto g
	}
	cU = N
	goto K
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jN, b, au, jO, ci, cj, dA, ck, dB, cl, dC, cm, dD, cn, dE, co int32
	var dF, cp, dG, jP, jQ, av, jR, cq, dH, dI, jS, a3, dJ, a4, dK, jT int32
	var dL, jU, dM, a5, dN, jV, dO, jW, dP, a6, dQ, jX, dR, jY, dS, a7 int32
	var dT, jZ, dU, j0, dV, a8, dW, j1, dX, j2, dY, a9, dZ, j3, d0, j4 int32
	var cr, d1, cs, d2, ct, d3, cu, d4, cv, d5, cw, d6, cx, d7, j5, cy int32
	var d8, d9, cz, cA, ea, j6, ba, eb, bb, ec, j7, ed, j8, ee, bc, ef int32
	var j9, eg, ka, eh, bd, ei, kb, ej, kc, ek, be, el, kd, em, ke, en int32
	var bf, eo, kf, ep, kg, eq, bg, er, kh, es, ki, aw, kj, et, eu, kk int32
	var kl, km, ev, ew, bh, ex, ey, bi, ez, eA, bj, eB, eC, bk, eD, eE int32
	var bl, eF, eG, bm, eH, eI, bn, eJ, eK, eL, bo, bp, bq, br, bs, bt int32
	var eM, ax, p, ay, az, bu, bv, bw, cB, cC, eN, bx, eO, kn, eP, eQ int32
	var S, ko, kp, eR, eS, eT, eU, eV, eW, c, eX, eY, eZ, e0, by, kq int32
	var kr, e1, e2, ks, cD, kt, aA, e3, e4, ku, kv, kw, e5, cE, T, kx int32
	var e6, ky, e7, kz, kA, q, e8, e9, fa, fb, kB, kC, bz, cF, fc, fd int32
	var fe, ff, ak, fg, fh, fi, cG, fj, fk, cH, fl, fm, fn, fo, fp, j int32
	var fq, fr, kD, cI, kE, aB, fs, ft, kF, kG, kH, fu, x, kI, kJ, bA int32
	var cJ, fv, fw, fx, fy, fz, aC, fA, fB, kK, d, bB, fC, fD, bC, fE int32
	var fF, al, fG, kL, kM, fH, fI, bD, fJ, kN, cK, aD, fK, kO, cL, aE int32
	var fL, kP, fM, cM, fN, fO, aF, kQ, kR, kS, kT, cN, fP, fQ, kU, kV int32
	var kW, bE, fR, aG, fS, aH, fT, cO, fU, fV, fW, cP, fX, fY, cQ, cR int32
	var cS, cT, fZ, f0, g, f1, f2, f3, kX, kY, aI, U, kZ, aJ, k0, aK int32
	var k1, aL, f4, k2, k3, f5, f6, bF, bG, bH, bI, cU, f7, f8, cV, f9 int32
	var ga, cW, gb, gc, gd, ge, k4, cX, k5, aM, gf, gg, k6, k7, k8, cY int32
	var cZ, gh, c0, gi, k9, c1, la, aN, gj, gk, lb, lc, ld, gl, c2, gm int32
	var y, le, lf, lg, lh, gn, gp, gq, gr, gs, gt, aO, li, gu, lj, lk int32
	var gv, aP, ll, lm, ln, lo, V, r, lp, c3, W, lq, gw, c4, gx, c5 int32
	var gy, lr, bJ, h, i, gz, ls, c6, lt, aQ, gA, gB, lu, lv, lw, c7 int32
	var X, lx, gC, ly, gD, lz, lA, s, gE, gF, lB, lC, bK, c8, gG, gH int32
	var gI, gJ, gK, Y, gL, gM, lD, lE, aR, gN, e, gO, gP, c9, gQ, gR int32
	var gS, da, gT, gU, db, gV, lF, lG, lH, gW, gX, gY, bL, z, lI, lJ int32
	var lK, gZ, g0, Z, g1, g2, g3, lL, g4, g5, lM, g6, lN, lO, g7, g8 int32
	var g9, ha, bM, hb, hc, hd, he, hf, hg, bN, hh, hi, aa, ab, ac, ad int32
	var hj, bO, hk, hl, am, C, an, D, hm, bP, hn, ho, hp, hq, hr, bQ int32
	var lP, ae, E, lQ, hs, lR, lS, lT, lU, lV, dc, ht, dd, hu, lW, hv int32
	var de, hw, lX, lY, df, lZ, dg, dh, l4, F, t, l5, hx, l6, l7, l8 int32
	var l9, ma, hy, di, hz, dj, dk, hA, hB, dl, hC, mb, aS, hD, mc, dm int32
	var hE, hF, bR, hG, hH, bS, md, me, mf, mg, bT, hI, bU, hJ, hK, hL int32
	var hM, bV, hN, hO, hP, bW, hQ, hR, hS, bX, hT, hU, hV, bY, hW, hX int32
	var hY, hZ, h0, h1, G, ao, af, mh, h2, mi, bZ, mj, h3, h4, h5, aT int32
	var mk, ml, mm, mn, ag, h6, h7, h8, h9, ia, dn, ib, mo, do, mp, aU int32
	var ic, id, mq, mr, ms, dp, dq, ah, mt, ie, mu, ig, mv, mw, A, ih int32
	var ii, ij, ik, il, mx, my, b0, dr, im, in, io, ip, iq, ir, ap, is int32
	var mz, mA, H, it, mB, b1, iu, iv, iw, ix, iy, iz, k, iA, ds, dt int32
	var du, iB, iC, mC, mD, mE, iD, dv, B, iE, iF, mF, mG, mH, iG, dw int32
	var dx, aq, iH, iI, iJ, mI, iK, iL, mJ, iM, mK, mL, iN, iO, iP, iQ int32
	var iR, iS, iT, iU, b2, b3, iV, iW, iX, mM, mN, mO, mP, mQ, dy, iY int32
	var l, n, o, iZ, i0, i1, i2, i3, i4, i5, ar, as, at, i6, i7, i8 int32
	var i9, b4, I, u, J, v, K, L, ai, N, w, b5, ja, jb, jc, jd int32
	var b6, je, jf, b7, jg, jh, ji, jj, jk, jl, jm, dz, aV, aW, aX, aY int32
	var aZ, a0, jn, jo, O, P, f, aj, Q, R, jp, jq, jr, js, jt, ju int32
	var jv, jw, b8, jx, jy, b9, jz, jA, ca, jB, jC, cb, jD, jE, cc, jF int32
	var jG, cd, jH, jI, ce, jJ, jK, cf, jL, jM, a1, a2 int32
	var cg, mR, mS, mT, mU, ch, mV int64
	_, _, _, _, _, _ = kj, km, ko, kT, kW, mQ
	jN = m.G0
	b = jN - 176
	m.G0 = b
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	au = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jO
	mR = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mU
	if l3 == 0 {
		goto ao
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci <= -1 {
		goto c
	}
	if ci == 0 {
		goto ao
	}
	switch l2 {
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
		goto au
	case 6:
		goto av
	case 7:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 57500
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 20997
	kj = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bo
	}
	et = aw + 4790
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	if l2 < 0 {
		goto bq
	}
	eu = 7
br:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, aw+99579, b)
	a = m.M
c:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ez {
		goto r
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eA
	if eA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
s:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bk == 0 {
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eD {
		goto t
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eE
	if eE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
t:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bl == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
u:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bm == 0 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eH {
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eI
	if eI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
v:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
w:
	eL = m.G1
	Fn8917(m, eL+57491, 685, eL+2374)
	a = m.M
	a1 = 0
	a2 = b
f:
	m.G0 = a2 + 176
	return a1
x:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	eN = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[183])))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[184])))
	if eO < 1 {
		goto aw
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if kn != 32 {
		goto aw
	}
	eP = m.G1
	eQ = eO + -1
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[184]))) = eQ
	S = *(*int32)(unsafe.Add(a, uint32(eP+912356+eQ<<2)+2456))
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ch
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(S))) = ch
	ko = m.Env.PyObject_Init(m, S, bx)
	a = m.M
	m.Env.PyObject_GC_Track(m, S)
	a = m.M
	c = S
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	eX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	eY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eY + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	eZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eZ + 1
bv:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e0 + 1
bw:
	by = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[185])))
	e1 = m.Env.PySequence_Contains(m, cB, kr)
	a = m.M
	if by <= e1 {
		goto bx
	}
	ar = by
	as = c
	at = 703
d:
	i6 = ar
	i7 = as
	i8 = 0
	i9 = at
by:
	b4 = 0
	I = b4
	u = i6
	J = i7
	v = i8
	K = b4
	L = b4
	ai = i9
	N = p
	w = b4
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b5 == 0 {
		goto y
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ja {
		goto y
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jb
	if jb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jc {
		goto z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jd
	if jd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b6 == 0 {
		goto A
	}
	je = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < je {
		goto A
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jf
	if jf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b7 == 0 {
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jg {
		goto B
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jh
	if jh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ji {
		goto C
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jj
	if jj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	jk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jk {
		goto D
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jl
	if jl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	jm = m.G1
	Fn8917(m, jm+57491, ai, jm+2374)
	a = m.M
	dz = 0
	if K == dz {
		O = I
		P = dz
		f = b
		aj = J
		Q = L
		R = N
		goto g
	}
	aV = I
	aW = dz
	aX = J
	aY = K
	aZ = L
	a0 = N
ax:
	jn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jn {
		O = aV
		P = aW
		f = b
		aj = aX
		Q = aZ
		R = a0
		goto g
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jo
	if jo != 0 {
		O = aV
		P = aW
		f = b
		aj = aX
		Q = aZ
		R = a0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	O = aV
	P = aW
	f = b
	aj = aX
	Q = aZ
	R = a0
g:
	if Q == 0 {
		goto E
	}
	jp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jp {
		goto E
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jq
	if jq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	jr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jr {
		goto F
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = js
	if js != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if R == 0 {
		goto G
	}
	jt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jt {
		goto G
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ju
	if ju != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	jv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jv {
		goto ay
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jw
	if jw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ay:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if b8 == 0 {
		goto H
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jx {
		goto H
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jy
	if jy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if b9 == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
I:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if ca == 0 {
		goto J
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jB {
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jC
	if jC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
J:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if cb == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
K:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if cc == 0 {
		goto L
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jF {
		goto L
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jG
	if jG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if cd == 0 {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jH {
		goto M
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jI
	if jI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
M:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if ce == 0 {
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jJ {
		goto N
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jK
	if jK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if cf == 0 {
		a1 = P
		a2 = f
		goto f
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jL {
		a1 = P
		a2 = f
		goto f
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jM
	if jM != 0 {
		a1 = P
		a2 = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	a1 = P
	a2 = f
	goto f
h:
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	ax = bo
	p = bp
	ay = bq
	az = br
	bu = bs
	bv = bt
	bw = eM
	goto x
bz:
	if av == 0 {
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto c
ao:
	switch l2 {
	case 0:
		goto bA
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	case 6:
		goto aE
	case 7:
		goto bB
	default:
		goto bn
	}
ap:
	jP = m.G1
	jQ = Fn9042(m, l3, l1+l2<<2, b+80, b+128, l2, ci, jP+57500)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if jQ < 0 {
		goto bz
	}
	if av != 0 {
		goto bC
	}
	jR = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[186])))
	dH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dH + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
bC:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dI != 0 {
		a4 = dI
		goto bE
	}
	jS = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[187])))
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	a4 = a3
bE:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dK != 0 {
		a5 = dK
		goto bG
	}
	jT = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < dL {
		goto bH
	}
	jU = m.G5
	*(*int32)(unsafe.Add(a, uint32(jU))) = dL + 1
bH:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dM
	a5 = dM
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dN != 0 {
		a6 = dN
		goto bI
	}
	jV = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < dO {
		goto bJ
	}
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(jW))) = dO + 1
bJ:
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	a6 = dP
bI:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dQ != 0 {
		a7 = dQ
		goto bK
	}
	jX = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < dR {
		goto bL
	}
	jY = m.G5
	*(*int32)(unsafe.Add(a, uint32(jY))) = dR + 1
bL:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dS
	a7 = dS
bK:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		a8 = dT
		goto bM
	}
	jZ = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < dU {
		goto bN
	}
	j0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j0))) = dU + 1
bN:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	a8 = dV
bM:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dW != 0 {
		a9 = dW
		goto bO
	}
	j1 = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < dX {
		goto bP
	}
	j2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j2))) = dX + 1
bP:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dY
	a9 = dY
bO:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dZ != 0 {
		ax = a7
		p = a5
		ay = a8
		az = a9
		bu = a4
		bv = a6
		bw = dZ
		goto x
	}
	j3 = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < d0 {
		bo = a7
		bp = a5
		bq = a8
		br = a9
		bs = a4
		bt = a6
		goto h
	}
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j4))) = d0 + 1
	bo = a7
	bp = a5
	bq = a8
	br = a9
	bs = a4
	bt = a6
	goto h
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dG {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dG + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cp
	goto ap
ar:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dF {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dF + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	goto aq
as:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dE + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	goto ar
at:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dD {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dD + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cm
	goto as
au:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dC + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cl
	goto at
av:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dB + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	goto au
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dA {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	goto av
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cA
	ea = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ea != 0 {
		bb = ea
		goto bX
	}
	j6 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[187])))
	eb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eb {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eb + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = ba
bX:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ec != 0 {
		bc = ec
		goto bZ
	}
	j7 = m.G5
	ed = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < ed {
		goto b0
	}
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j8))) = ed + 1
b0:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	bc = ee
bZ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ef != 0 {
		bd = ef
		goto b1
	}
	j9 = m.G5
	eg = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < eg {
		goto b2
	}
	ka = m.G5
	*(*int32)(unsafe.Add(a, uint32(ka))) = eg + 1
b2:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	bd = eh
b1:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ei != 0 {
		be = ei
		goto b3
	}
	kb = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < ej {
		goto b4
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = ej + 1
b4:
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ek
	be = ek
b3:
	el = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if el != 0 {
		bf = el
		goto b5
	}
	kd = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < em {
		goto b6
	}
	ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(ke))) = em + 1
b6:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = en
	bf = en
b5:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eo != 0 {
		bg = eo
		goto b7
	}
	kf = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < ep {
		goto b8
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = ep + 1
b8:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eq
	bg = eq
b7:
	er = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if er != 0 {
		ax = be
		p = bc
		ay = bf
		az = bg
		bu = bb
		bv = bd
		bw = er
		goto x
	}
	kh = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < es {
		bo = be
		bp = bc
		bq = bf
		br = bg
		bs = bb
		bt = bd
		goto h
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = es + 1
	bo = be
	bp = bc
	bq = bf
	br = bg
	bs = bb
	bt = bd
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(cz))) = d9 + 1
	cA = cz
	goto O
bA:
	j5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[186])))
	d8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d8 {
		cA = cy
		goto O
	}
	d9 = d8
	cz = cy
	goto aF
az:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if d7 < 1073741824 {
		d9 = d7
		cz = cx
		goto aF
	}
	cA = cx
	goto O
aA:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < d6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = d6 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	goto az
aB:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d5 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d5 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
	goto aA
aC:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d4 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d4 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	goto aB
aD:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = d3 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	goto aC
aE:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	goto aD
bB:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d1 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto aE
bo:
	et = aw + 5543
	goto bp
bq:
	eu = 0
	goto br
aw:
	kp = *(*int32)(unsafe.Add(a, uint32(bx)+152))
	eR = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, bx, 0)
	a = m.M
	if eR != 0 {
		c = eR
		goto bs
	}
	eS = 685
	eT = 0
	eU = m.G5
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < eV {
		ar = eT
		as = eU
		at = eS
		goto d
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = eV + 1
	ar = eT
	as = eW
	at = eS
	goto d
bx:
	if e1 == 0 {
		goto cf
	}
	j = p
cg:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fq
	fr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[188])))
	cI = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[189])))
	kE = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cI, kE)
	a = m.M
	if aB == fq {
		goto ch
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fs {
		x = aB
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs + 1
	x = aB
aG:
	kI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kJ = m.G23
	if kI == kJ {
		goto ci
	}
	fz = 0
	aC = x
	fA = b + 80 | 4
	fB = -2147483645
cj:
	mV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = mV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fz
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kK
	d = Fn8911(m, aC, fA, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	bB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bB == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto aH
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	al = 706
	if d == 0 {
		dy = bC
		goto Q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kL = m.G32
	if fG == kL {
		goto ck
	}
	kM = m.G31
	if fG != kM {
		goto cl
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fH != 4 {
		aF = fH
		goto aI
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fJ {
		cK = fI
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fJ + 1
	kN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = kN
cm:
	aD = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fK {
		cL = cK
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fK + 1
	kO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = kO
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fL {
		fM = cL
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL + 1
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fM = kP
co:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	cM = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if fN <= 1073741823 {
		fV = aD
		fW = bD
		cP = cM
		fX = aE
		fY = fN
		goto aJ
	}
	cQ = aD
	cR = bD
	cS = cM
	cT = aE
aK:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto aL
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	if f0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bF = cQ
	bG = cR
	bH = cS
	bI = cT
R:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	f7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	f9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f9 {
		goto aN
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ga
	if ga != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aN:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gb {
		goto aO
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = gc
	if gc != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gd
	ge = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[188])))
	cX = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[190])))
	k5 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, k4, cX, k5)
	a = m.M
	if aM == gd {
		goto cp
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gf {
		c0 = aM
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf + 1
	c0 = aM
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c0
	gi = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[188])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[191])))
	la = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, k9, c1, la)
	a = m.M
	if aN == 0 {
		goto cq
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	y = aN
cs:
	le = m.G9
	if y == le {
		goto aQ
	}
	lf = m.G10
	if y == lf {
		goto aQ
	}
	lg = m.G5
	if y != lg {
		goto ct
	}
aQ:
	lh = m.G9
	gr = base.B2i32(y == lh)
cu:
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto aR
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gt
	if gt != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	if gr == aO {
		G = aO
		ao = aO
		af = aO
		goto aS
	}
	li = m.G5
	gu = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < gu {
		goto cv
	}
	lj = m.G5
	*(*int32)(unsafe.Add(a, uint32(lj))) = gu + 1
cv:
	lk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = lk
	gv = 0
	aP = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	lm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[193])))
	ln = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[188])))
	lo = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[194])))
	V = Fn8912(m, aP+793732, gv, ll, c, lm, ln, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	if V != 0 {
		goto cw
	}
	l = gv
	n = 0
	o = 711
a:
	iZ = 0
	i0 = iZ
	i1 = l
	i2 = n
	i3 = o
	i4 = iZ
cx:
	i5 = 0
	I = i0
	u = i1
	J = c
	v = i2
	K = i5
	L = i5
	ai = i3
	N = j
	w = i4
	goto b
cf:
	e2 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[188])))
	cD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[195])))
	kt = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ks, cD, kt)
	a = m.M
	if aA == 0 {
		goto cy
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = e3 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	T = aA
cA:
	kx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[196])))
	ky = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if e7 == 0 {
		goto cB
	}
	kz = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, T, e6)
	a = m.M
	q = kz
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	e8 = 704
	if q == 0 {
		ar = by
		as = c
		at = e8
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e9 {
		goto aT
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fa
	if fa != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aT:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fb
	kB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kC = m.G23
	if kB == kC {
		goto cD
	}
	ak = fb
	fg = b + 84
	fh = q
	fi = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	cG = Fn8911(m, fh, fg, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	if ak == 0 {
		goto S
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fj {
		goto S
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fk
	if fk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
S:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fl = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aU:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fn
	if cG != 0 {
		goto cF
	}
	i6 = 0
	i7 = c
	i8 = fn
	i9 = e8
	goto by
cy:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aV
	}
	ku = m.G18
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, e4, kv)
	a = m.M
	if kw != 0 {
		goto cG
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e5
	ar = e5
	as = c
	at = 704
	goto d
aV:
	cE = Fn8930(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	if cE != 0 {
		T = cE
		goto cA
	}
	ar = by
	as = c
	at = 704
	goto d
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cB:
	kA = m.Env.PyObject_GetAttr(m, T, e6)
	a = m.M
	q = kA
	goto cC
cD:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fd {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fd + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aW:
	ak = cF
	fg = b + 80
	fh = bz
	fi = 2
	goto cE
cF:
	fo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fo {
		goto aX
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fp
	if fp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j = cG
	goto cg
aY:
	iY = 0
	l = iY
	n = iY
	o = 706
	goto a
ch:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cJ
	}
	kF = m.G18
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ft, kG)
	a = m.M
	if kH == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fu = Fn8930(m, cI)
	a = m.M
	if fu == 0 {
		goto aY
	}
	x = fu
	goto aG
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fv {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fv + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fw {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fw + 1
cL:
	fx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fx {
		goto aZ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fy
	if fy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aZ:
	fz = bA
	aC = cJ
	fA = b + 80
	fB = 4
	goto cj
Q:
	l = dy
	n = 0
	o = al
	goto a
i:
	iV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iV {
		goto a0
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iW
	if iW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	iX = 0
	mM = Fn9084(m)
	a = m.M
	if mM != 0 {
		l = U
		n = iX
		o = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	mN = m.G1
	mO = m.G26
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, mN+42843, b+64)
	a = m.M
	l = U
	n = iX
	o = al
	goto a
cl:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g == 0 {
		dy = bC
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	U = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if U != 0 {
		goto cM
	}
	b2 = f3
	b3 = kX + 20997
	goto i
aJ:
	*(*int32)(unsafe.Add(a, uint32(cP))) = fY + 1
	cQ = fV
	cR = fW
	cS = cP
	cT = fX
	goto aK
cN:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fR {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fR + 1
cO:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	fS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fS {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fS + 1
cP:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	fT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fT {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fT + 1
cQ:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741824 <= fU {
		cQ = aG
		cR = bE
		cS = cO
		cT = aH
		goto aK
	}
	fV = aG
	fW = bE
	cP = cO
	fX = aH
	fY = fU
	goto aJ
aI:
	if aF < 5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	kQ = m.G1
	kR = m.G26
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+99663, b+32)
	a = m.M
	l = bC
	n = 0
	o = al
	goto a
ck:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fO == 4 {
		goto cN
	}
	aF = fO
	goto aI
cR:
	cN = 0
	if aF < cN {
		dy = cN
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	fP = m.G1
	if aF == 1 {
		goto cS
	}
	fQ = 20997
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP + fQ
	kU = m.G26
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, fP+42843, b+48)
	a = m.M
	l = cN
	n = 0
	o = al
	goto a
cS:
	fQ = 100125
	goto cT
cM:
	kZ = m.G1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aJ == 0 {
		b2 = 1
		b3 = kZ + 100125
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	k0 = m.G1
	aK = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aK == 0 {
		b2 = 2
		b3 = k0 + 20997
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	k1 = m.G1
	aL = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aL == 0 {
		b2 = 3
		b3 = k1 + 20997
		goto i
	}
	f4 = 0
	k2 = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	k3 = Fn9083(m, k2, 4)
	a = m.M
	if k3 < f4 {
		i0 = f4
		i1 = U
		i2 = aL
		i3 = al
		i4 = g
		goto cx
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f5 {
		bF = aJ
		bG = U
		bH = aL
		bI = aK
		goto R
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f6
	if f6 != 0 {
		bF = aJ
		bG = U
		bH = aL
		bI = aK
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bF = aJ
	bG = U
	bH = aL
	bI = aK
	goto R
cp:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto a2
	}
	k6 = m.G18
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, gg, k7)
	a = m.M
	if k8 != 0 {
		goto cU
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cY
	l = cY
	n = cY
	o = 708
	goto a
a2:
	cZ = Fn8930(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	if cZ != 0 {
		c0 = cZ
		goto aP
	}
	gh = 0
	l = gh
	n = gh
	o = 708
	goto a
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
a3:
	l = gq
	n = 0
	o = 709
	goto a
cq:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto a4
	}
	lb = m.G18
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, gk, lc)
	a = m.M
	if ld != 0 {
		goto cV
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	gq = gl
	goto a3
a4:
	c2 = Fn8930(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
	if c2 != 0 {
		y = c2
		goto cs
	}
	gm = 0
	l = gm
	n = gm
	o = 709
	goto a
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
ct:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if gn <= gp {
		gr = gp
		goto cu
	}
	gq = gn
	goto a3
j:
	iU = 0
	I = an
	u = 0
	J = c
	v = iU
	K = V
	L = am
	ai = bT
	N = j
	w = iU
	goto b
cW:
	if ao == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h9 {
		goto T
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ia
	if ia != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	ib = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[188])))
	do = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[195])))
	mp = *(*int32)(unsafe.Add(a, uint32(do)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, mo, do, mp)
	a = m.M
	if aU == dn {
		goto cX
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ic {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ic + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	ah = aU
cZ:
	mt = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[197])))
	mu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if ig == 0 {
		goto c0
	}
	mv = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ah, ie)
	a = m.M
	A = mv
c1:
	ih = 752
	if A != 0 {
		goto c2
	}
	ii = ih
c3:
	ij = 0
	ds = ij
	dt = ij
	du = ii
a5:
	I = G
	u = ds
	J = c
	v = dt
	K = ag
	L = af
	ai = du
	N = j
	w = 0
	goto b
c4:
	h7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h7 {
		goto j
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h8
	if h8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto j
aS:
	mh = m.G5
	h2 = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < h2 {
		goto c5
	}
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(mi))) = h2 + 1
c5:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mj = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mj
	if bZ == 0 {
		goto U
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < h3 {
		goto U
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = h4
	if h4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
U:
	h5 = 0
	aT = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[192])))
	ml = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[193])))
	mm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[188])))
	mn = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[198])))
	ag = Fn8912(m, aT+793748, h5, mk, c, ml, mm, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	if ag != 0 {
		goto cW
	}
	h6 = 0
	I = G
	u = h5
	J = c
	v = h6
	K = ao
	L = af
	ai = 743
	N = j
	w = h6
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(r)+92))
	c3 = lp
c6:
	W = *(*int32)(unsafe.Add(a, uint32(c3)))
	if W == 0 {
		goto c7
	}
	lq = m.G5
	if W != lq {
		goto c8
	}
c7:
	gw = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if gw != 0 {
		c3 = gw
		goto c6
	}
	c4 = 0
	bJ = c4
	h = c4
	i = c4
c9:
	gz = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[188])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[195])))
	lt = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ls, c6, lt)
	a = m.M
	if aQ == 0 {
		goto da
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gA {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gA + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	X = aQ
dc:
	lx = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[197])))
	ly = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if gD == 0 {
		goto dd
	}
	lz = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, X, gC)
	a = m.M
	s = lz
de:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	if s != 0 {
		goto df
	}
	db = 0
a6:
	gV = 0
	aa = gV
	ab = db
	ac = gV
	ad = 717
V:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hj
	bO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bO == hj {
		am = aa
		C = ab
		an = ac
		D = ad
		goto k
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hk {
		am = aa
		C = ab
		an = ac
		D = ad
		goto k
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hl
	if hl != 0 {
		am = aa
		C = ab
		an = ac
		D = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	am = aa
	C = ab
	an = ac
	D = ad
k:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hm
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == hm {
		goto W
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto W
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
W:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hp
	if C == hp {
		goto X
	}
	hq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hq {
		goto X
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hr
	if hr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	lP = m.G61
	if bQ == 0 {
		bT = D
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	E = *(*int32)(unsafe.Add(a, uint32(lP)))
	if ae == E {
		goto m
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lQ)+84))
	if hs&67108864 == 0 {
		goto dg
	}
	lR = Fn8935(m, ae, E)
	a = m.M
	df = lR
a7:
	if df != 0 {
		goto m
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dg = lZ
dh:
	if dg == 0 {
		bT = D
		goto l
	}
	dh = dg
di:
	l4 = m.G54
	F = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F != t {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = 0
	bR = dh
dk:
	hG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hG {
		goto n
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hH
	if hH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
n:
	hV = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = bJ
	if bY == 0 {
		goto Y
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hW {
		goto Y
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hX
	if hX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if h == 0 {
		goto Z
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hY {
		goto Z
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hZ
	if hZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h0 {
		goto aa
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h1
	if h1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	G = an
	ao = V
	af = am
	goto aS
c8:
	gx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gx {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gx + 1
dl:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gy {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = gy + 1
dm:
	lr = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	bJ = W
	h = c5
	i = lr
	goto c9
a8:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[199])))
	lK = m.Env.PyObject_GetOptionalAttr(m, z, lJ, b+80)
	a = m.M
	if lK != 0 {
		goto dn
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gZ + 1
do:
	Z = z
dp:
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a9:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g3
	lL = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[200])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lM)+76))
	if g6 == g3 {
		goto dq
	}
	lN = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, Z, g4, g5)
	a = m.M
	g7 = lN
dr:
	g8 = 0
	if g7 < g8 {
		goto ds
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g9 + 1
dt:
	ha = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bJ
	if bM == 0 {
		goto ab
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hb {
		goto ab
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hc
	if hc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ab:
	if h == 0 {
		goto ac
	}
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		goto ac
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if i == 0 {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hf {
		goto ad
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hg
	if hg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	if V != 0 {
		aV = Z
		aW = e
		aX = c
		aY = V
		aZ = e
		a0 = j
		goto ax
	}
	O = Z
	P = e
	f = b
	aj = c
	Q = e
	R = j
	goto g
ba:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	am = bL
	C = bL
	an = bL
	D = 717
	goto k
da:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto du
	}
	lu = m.G18
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_GivenExceptionMatches(m, gB, lv)
	a = m.M
	if lw == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	c7 = Fn8930(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	if c7 == 0 {
		goto ba
	}
	X = c7
	goto dc
dd:
	lA = m.Env.PyObject_GetAttr(m, X, gC)
	a = m.M
	s = lA
	goto de
dv:
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[201])))
	lH = m.Env.PyObject_GetOptionalAttr(m, e, lG, b+80)
	a = m.M
	if lH != 0 {
		goto dw
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	z = e
	goto a8
df:
	gE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bb:
	lB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lC = m.G23
	if lB == lC {
		goto dy
	}
	gK = s
	Y = 0
	gL = b + 80 | 4
	gM = -2147483646
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	lD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lD
	lE = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	if aR == 0 {
		db = Y
		goto a6
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gN {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gN + 1
dA:
	e = m.Env.PyObject_Vectorcall(m, gK, gL, gM, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if Y == 0 {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gQ {
		goto bc
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = gR
	if gR != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bc:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gS
	da = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gT = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gT {
		goto bd
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = gU
	if gU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if e != 0 {
		goto dv
	}
	db = gS
	goto a6
dy:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gG {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gG + 1
dB:
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gH + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	gI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	gK = bK
	Y = c8
	gL = b + 80
	gM = 3
	goto dz
dw:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gX != 0 {
		z = gX
		goto a8
	}
	gY = 0
	aa = e
	ab = gY
	ac = gY
	ad = 720
	goto V
dn:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g0 != 0 {
		Z = g0
		goto dp
	}
	aa = e
	ab = 0
	ac = z
	ad = 721
	goto V
dq:
	lO = m.Env.PyObject_SetAttr(m, Z, g4, g5)
	a = m.M
	g7 = lO
	goto dr
ds:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bN == 0 {
		goto af
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hh {
		goto af
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hi
	if hi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
af:
	aa = e
	ab = g8
	ac = Z
	ad = 722
	goto V
dD:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bV == 0 {
		goto ag
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hN {
		goto ag
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hO
	if hO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ag:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hP
	bW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bW == hP {
		goto ah
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hQ {
		goto ah
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hR
	if hR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ah:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS
	bX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bX == hS {
		goto ai
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hT {
		goto ai
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hU
	if hU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto n
l:
	hI = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = bJ
	if bU == 0 {
		goto aj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hJ {
		goto aj
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hK
	if hK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aj:
	if h == 0 {
		goto ak
	}
	hL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hL {
		goto ak
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hM
	if hM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	if i != 0 {
		goto c4
	}
	goto j
m:
	bS = m.G1
	Fn8917(m, bS+57491, D, bS+2374)
	a = m.M
	Fn8918(m, r, b+172, b+164, b+168)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[188])))
	me = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[191])))
	mf = m.G10
	mg = m.Env.PyDict_SetItem(m, md, me, mf)
	a = m.M
	if 0 <= mg {
		goto dD
	}
	bT = 730
	goto l
dg:
	lS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < lT {
		goto o
	}
	if -1 < hs {
		goto o
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if lU&1073741824 == 0 {
		goto o
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if lV&64 == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if dc == 0 {
		goto dE
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if ht < 1 {
		dh = bQ
		goto di
	}
	dd = dc + 16
	hu = ht
dF:
	lW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if lW == E {
		goto m
	}
	hv = hu + -1
	if hv == 0 {
		dg = bQ
		goto dh
	}
	dd = dd + 4
	hu = hv
	goto dF
o:
	lY = m.Env.PyErr_GivenExceptionMatches(m, ae, E)
	a = m.M
	df = lY
	goto a7
dE:
	de = ae
dG:
	if de == 0 {
		goto dH
	}
	hw = *(*int32)(unsafe.Add(a, uint32(de)+128))
	if hw == E {
		goto m
	}
	de = hw
	goto dG
dH:
	lX = m.G21
	df = base.B2i32(E == lX)
	goto a7
dj:
	l5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if hx&67108864 == 0 {
		goto dI
	}
	l6 = Fn8935(m, F, t)
	a = m.M
	dm = l6
bf:
	if dm == 0 {
		bT = D
		goto l
	}
	hE = *(*int32)(unsafe.Add(a, uint32(r)+88))
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = hF
	if hE == hF {
		goto n
	}
	bR = hE
	goto dk
dI:
	l7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+84))
	if -1 < l8 {
		goto p
	}
	if -1 < hx {
		goto p
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if l9&1073741824 == 0 {
		goto p
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ma&64 == 0 {
		goto p
	}
	hy = 1
	if F == t {
		aS = hy
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if di == 0 {
		goto dJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if 1 <= hz {
		goto dK
	}
	hD = 0
dL:
	dm = hD
	goto bf
p:
	mc = m.Env.PyErr_GivenExceptionMatches(m, F, t)
	a = m.M
	dm = mc
	goto bf
e:
	hD = aS
	goto dL
dJ:
	dl = F
dM:
	if dl == 0 {
		goto dN
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dl)+128))
	if hC != t {
		dl = hC
		goto dM
	}
	aS = hy
	goto e
dK:
	dj = di + 16
	dk = hz + -1
dO:
	hA = *(*int32)(unsafe.Add(a, uint32(dj)))
	hB = base.B2i32(hA == t)
	if hA == t {
		aS = hB
		goto e
	}
	if dk != 0 {
		dj = dj + 4
		dk = dk + -1
		goto dO
	}
	aS = hB
	goto e
dN:
	mb = m.G21
	aS = base.B2i32(t == mb)
	goto e
dP:
	if af == 0 {
		goto al
	}
	iB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iB {
		goto al
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iC
	if iC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[201])))
	mE = m.Env.PyObject_GetOptionalAttr(m, k, mD, b+80)
	a = m.M
	if mE != 0 {
		goto dQ
	}
	iD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iD {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iD + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	B = k
dS:
	if G == 0 {
		goto am
	}
	iE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iE {
		goto am
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iF
	if iF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[199])))
	mH = m.Env.PyObject_GetOptionalAttr(m, B, mG, b+80)
	a = m.M
	if mH != 0 {
		goto dT
	}
	iG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iG {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iG + 1
dU:
	aq = B
dV:
	iH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iH {
		goto bg
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iI
	if iI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iJ
	mI = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[200])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(mJ)+76))
	if iM == iJ {
		goto dW
	}
	mK = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, aq, iK, iL)
	a = m.M
	iN = mK
dX:
	iO = 0
	if iO <= iN {
		goto dY
	}
	iP = aq
	iQ = iO
	iR = 757
dZ:
	iS = 0
	I = iP
	u = iQ
	J = c
	v = iS
	K = ag
	L = k
	ai = iR
	N = j
	w = iS
	goto b
c2:
	ik = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ik {
		goto bh
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = il
	if il != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	mx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	my = m.G23
	if mx == my {
		goto d0
	}
	iq = b + 80 | 4
	ir = 0
	ap = A
	is = -2147483646
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ir
	mz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mz
	mA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H == 0 {
		iA = ap
		goto d2
	}
	it = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < it {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = it + 1
d3:
	mB = m.Env.PyObject_Vectorcall(m, ap, iq, is, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mB
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b1 == 0 {
		goto an
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iu {
		goto an
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iv
	if iv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto bi
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iy {
		goto bj
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iz
	if iz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	k = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if k != 0 {
		goto dP
	}
	iA = 0
d2:
	ds = 0
	dt = iA
	du = ih
	goto a5
cX:
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto bk
	}
	mq = m.G18
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_GivenExceptionMatches(m, id, mr)
	a = m.M
	if ms != 0 {
		goto d4
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	ds = dp
	dt = dp
	du = 752
	goto a5
bk:
	dq = Fn8930(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	if dq != 0 {
		ah = dq
		goto cZ
	}
	ii = 752
	goto c3
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
c0:
	mw = m.Env.PyObject_GetAttr(m, ah, ie)
	a = m.M
	A = mw
	goto c1
d0:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	im = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < im {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = im + 1
d5:
	in = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < in {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = in + 1
d6:
	io = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	iq = b + 80
	ir = b0
	ap = dr
	is = 3
	goto d1
dY:
	iT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iT {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iT + 1
d7:
	aV = aq
	aW = k
	aX = c
	aY = ag
	aZ = k
	a0 = j
	goto ax
dQ:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	if dv != 0 {
		B = dv
		goto dS
	}
	iP = G
	iQ = 0
	iR = 755
	goto dZ
dT:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	if dw != 0 {
		aq = dw
		goto dV
	}
	dx = 0
	I = B
	u = dx
	J = c
	v = dx
	K = ag
	L = k
	ai = 756
	N = j
	w = dx
	goto b
dW:
	mL = m.Env.PyObject_SetAttr(m, aq, iK, iL)
	a = m.M
	iN = mL
	goto dX
}
func Fn10202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, fx, b, fy, bs, bt, ch, bu, fz, fA, X, aO, fB, fC, fD, aP int32
	var ci, d, bv, cj, fE, fF, fG, fH, aQ, fI, fJ, fK, ck, cl, cm, cn int32
	var co, cp, fL, cq, fM, cr, fN, fO, am, cs, ct, fP, bw, cu, fQ, fR int32
	var fS, fT, cv, cw, fU, fV, cx, bx, cy, cz, cA, cB, e, cC, cD, fW int32
	var fX, cE, f, cF, cG, Y, fY, cH, aR, ar, D, fZ, c, cI, cJ, f0 int32
	var cK, f1, cL, f2, f3, o, aS, cM, f4, by, f5, as, cN, f6, cO, cP int32
	var f7, f8, f9, bz, aT, ga, bA, at, cQ, gb, gc, cR, cS, gd, bB, ge int32
	var au, cT, cU, gf, gg, gh, cV, p, cW, gi, gj, cX, cY, cZ, c0, aU int32
	var gk, c1, gl, bC, aV, aW, aX, c2, j, aY, av, c3, Z, H, K, gm int32
	var gn, c4, gp, bD, c5, bE, c6, c7, bF, bG, c8, c9, gq, gr, gs, da int32
	var db, dc, dd, gt, gu, aZ, gv, de, aw, df, dg, dh, y, di, dj, dk int32
	var gw, bH, gx, ax, dl, dm, gy, gz, gA, dn, n, do, gB, gC, dp, dq int32
	var dr, a0, ds, dt, gD, du, gE, a1, bI, a2, a3, dv, a4, a5, ay, I int32
	var aa, ab, gF, gG, dw, gH, bJ, dx, bK, dy, dz, bL, bM, dA, dB, gI int32
	var gJ, gK, dC, dD, L, dE, dF, dG, z, a6, dH, dI, dJ, gL, gM, ac int32
	var dK, bN, dL, dM, dN, bO, gN, dO, gO, gP, az, gQ, gR, dP, an, dQ int32
	var gS, dR, gT, dS, dT, gU, gV, dU, dV, dW, dX, gW, dY, dZ, d0, gX int32
	var gY, gZ, g0, g1, bP, g2, g3, A, bQ, d1, g4, g5, d2, d3, d4, a7 int32
	var g6, d5, d6, g7, bR, a8, a9, ba, d7, q, aA, bb, d8, B, C, g8 int32
	var g9, d9, ha, bS, ea, bT, eb, ec, bU, bc, bV, ed, hb, hc, hd, ee int32
	var ef, eg, eh, k, ao, ei, ej, aB, he, bW, ad, hf, ek, bX, el, bY int32
	var em, hg, ae, af, ag, en, hh, bZ, hi, aC, eo, ep, hj, hk, hl, b0 int32
	var N, eq, er, es, hm, hn, ho, hp, hq, hr, hs, O, ap, et, eu, ev int32
	var ew, ht, hu, hv, hw, x, ex, ey, ez, eA, hx, hy, hz, hA, hB, hC int32
	var hD, aD, b1, hE, b2, hF, eB, hG, hH, hI, eC, bd, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, hJ, hK, hL, hM, hN, hO, hP, E, aE, hQ, hR, hS int32
	var hT, hU, hV, hW, aF, b3, hX, b4, hY, eL, hZ, h0, h1, eM, be, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, l, h2, b5, h3, h4, h5 int32
	var h6, h7, b6, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, eY, b7, eZ int32
	var ij, b8, ik, il, b9, e0, P, Q, R, F, S, e1, e2, aG, aH, aI int32
	var aJ, aK, e3, e4, T, U, V, e5, e6, aL, e7, bf, bg, bh, aq, r int32
	var g, s, h, t, u, v, i, w, bi, e8, e9, fa, fb, fc, fd, bj int32
	var fe, ff, fg, fh, bk, fi, fj, fk, ca, cb, cc, cd, ce, cf, bl, bm int32
	var bn, bo, bp, bq, fl, fm, ah, ai, aj, ak, al, fn, fo, fp, fq, fr int32
	var fs, W, J, G, ft, fu, br, fv, fw, aM, aN int32
	var im int64
	_, _, _, _, _ = fD, fK, g1, hq, hN
	cg = 0
	fx = m.G0
	b = fx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg
	fy = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = im
	if l3 == cg {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto e
	}
	if bs == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 40672
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 100125
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aQ+99579, b+48)
	a = m.M
e:
	co = m.G1
	Fn9973(m, co+40659, 795, co+2323)
	a = m.M
	aM = 0
	aN = b
k:
	m.G0 = aN + 128
	return aM
f:
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto M
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	br = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if br == 0 {
		aM = J
		aN = G
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fv {
		aM = J
		aN = G
		goto k
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fw
	if fw != 0 {
		aM = J
		aN = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = J
	aN = G
	goto k
l:
	if ak == 0 {
		goto q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fn {
		goto q
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fo
	if fo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	fp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fp {
		goto r
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fq
	if fq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if aj == 0 {
		W = ah
		J = ai
		G = b
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		W = ah
		J = ai
		G = b
		goto f
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		W = ah
		J = ai
		G = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = ah
	J = ai
	G = b
	goto f
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		ah = bl
		ai = bm
		aj = bn
		ak = bo
		al = bq
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fm
	if fm != 0 {
		ah = bl
		ai = bm
		aj = bn
		ak = bo
		al = bq
		goto l
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ah = bl
	ai = bm
	aj = bn
	ak = bo
	al = bq
	goto l
O:
	if ce == 0 {
		ah = ca
		ai = cb
		aj = cc
		ak = cd
		al = cf
		goto l
	}
	bl = ca
	bm = cb
	bn = cc
	bo = cd
	bp = ce
	bq = cf
	goto N
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto s
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e8 {
		goto s
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e9
	if e9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto u
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bj == 0 {
		goto v
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		goto v
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	if ff != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk == 0 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fi {
		goto x
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj
	if fj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
x:
	fk = m.G1
	Fn9973(m, fk+40659, u, fk+2323)
	a = m.M
	ca = r
	cb = 0
	cc = s
	cd = t
	ce = v
	cf = w
	goto O
m:
	aq = 0
	r = bf
	g = aq
	s = aq
	h = bg
	t = aq
	u = bh
	v = aq
	i = aq
	w = aq
	goto a
P:
	if cp != 0 {
		goto aJ
	}
	fL = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[204])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cr == 0 {
		goto aK
	}
	fN = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, d, cq)
	a = m.M
	am = fN
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	if am != 0 {
		goto aM
	}
	bf = d
	bg = 0
	bh = 800
	goto m
aN:
	cm = 0
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cm <= cn {
		cp = cn
		goto P
	}
	bf = d
	bg = cm
	bh = 798
	goto m
aO:
	if X == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aP:
	fE = m.G9
	if d == fE {
		goto Q
	}
	fF = m.G10
	if d == fF {
		goto Q
	}
	fG = m.G5
	if d != fG {
		goto aN
	}
Q:
	fH = m.G9
	cp = base.B2i32(d == fH)
	goto P
K:
	if l2 != 1 {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	d = aP
	goto y
L:
	bu = 0
	fz = m.G1
	fA = Fn10103(m, l3, l1+l2<<2, b+120, bu, b+100, l2, bs, fz+40672, bu)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fA < bu {
		goto aO
	}
	if l2 != 0 {
		d = X
		goto y
	}
	if X != 0 {
		d = X
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO + 40672
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO + 100125
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aO+99579, b+80)
	a = m.M
	goto e
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ch + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	goto L
aJ:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+87)))
	if fT&16 == 0 {
		e = d
		goto R
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cv + 1
aS:
	cw = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	cx = 0
	bx = m.Env.PyObject_VectorcallMethod(m, fV, b+120, int32(-2147483646), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if bx != 0 {
		goto aT
	}
	bf = d
	bg = cx
	bh = 803
	goto m
aK:
	fO = m.Env.PyObject_GetAttr(m, d, cq)
	a = m.M
	am = fO
	goto aL
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ct
	if ct != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[207])))
	cu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cu {
		W = d
		J = bw
		G = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cu + 1
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[207])))
	W = d
	J = fR
	G = b
	goto f
R:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
aU:
	cD = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cE = 0
	f = m.Env.PyObject_VectorcallMethod(m, fX, b+120, int32(-2147483646), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f != 0 {
		goto aV
	}
	bf = e
	bg = cE
	bh = 804
	goto m
aT:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	e = bx
	goto R
aV:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	fY = m.Env.PyObject_Size(m, f)
	a = m.M
	switch fY + 1 {
	case 0:
		r = e
		g = Y
		s = Y
		h = Y
		t = Y
		u = 805
		v = f
		i = Y
		w = Y
		goto a
	default:
	case 2:
		goto aW
	}
	aR = 0
	ar = Fn10127(m, f, aR, aR)
	a = m.M
	if ar == aR {
		e6 = aR
		goto W
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	fZ = m.G36
	c = Fn9963(m, fZ, b+124, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if c == 0 {
		e6 = D
		goto W
	}
	f0 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[209])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cL == 0 {
		goto aX
	}
	f2 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	o = f2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	if o != 0 {
		goto aZ
	}
	aS = 0
	r = e
	g = aS
	s = aS
	h = D
	t = c
	u = 808
	v = f
	i = aS
	w = aS
	goto a
Y:
	e7 = 0
	bl = e
	bm = e
	bn = e7
	bo = 0
	bp = f
	bq = e7
	goto N
aW:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cH + 1
	goto Y
W:
	aL = 0
	r = e
	g = aL
	s = aL
	h = e6
	t = aL
	u = 807
	v = f
	i = aL
	w = aL
	goto a
aX:
	f3 = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	o = f3
	goto aY
aZ:
	cM = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[210])))
	by = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[211])))
	f5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f4, by, f5)
	a = m.M
	if as == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if cN < 1073741824 {
		goto a1
	}
	f6 = m.G5
	if as == f6 {
		goto z
	}
i:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if dZ == 0 {
		goto a2
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 != 0 {
		goto a3
	}
a2:
	gX = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	gY = m.G1
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+58385, b)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	T = bP
	U = bP
	V = 815
d:
	e5 = 0
	r = e
	g = T
	s = e5
	h = U
	t = c
	u = V
	v = f
	i = e5
	w = o
	goto a
Z:
	T = 0
	U = D
	V = 814
	goto d
aa:
	aK = 0
	if aJ == aK {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		r = e
		g = aG
		s = aK
		h = aH
		t = c
		u = aI
		v = f
		i = j
		w = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	r = e
	g = aG
	s = aK
	h = aH
	t = c
	u = aI
	v = f
	i = j
	w = o
	goto a
c:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto ab
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	aG = P
	aH = S
	aI = Q
	aJ = R
	goto aa
A:
	e0 = 0
	P = e0
	Q = 814
	R = b9
	F = y
	S = e0
	goto c
ac:
	P = ac
	Q = a6
	R = L
	F = y
	S = bO
	goto c
z:
	cR = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if cR != 0 {
		goto a4
	}
	T = 0
	U = D
	V = 813
	goto d
ad:
	if 1073741823 < bA {
		goto ae
	}
	cQ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	gb = m.G5
	if at == gb {
		goto z
	}
	goto i
a0:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto af
	}
	f7 = m.G18
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cP, f8)
	a = m.M
	if f9 != 0 {
		goto a5
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	T = bz
	U = bz
	V = 812
	goto d
a1:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	bA = cO
	at = as
	goto ad
af:
	aT = Fn9980(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	if aT != 0 {
		goto a6
	}
	T = 0
	U = D
	V = 812
	goto d
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a6:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)))
	bA = ga
	at = aT
	goto ad
ae:
	gc = m.G5
	if at != gc {
		goto i
	}
	goto z
a4:
	cS = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[210])))
	bB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[212])))
	ge = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bB, ge)
	a = m.M
	if au == 0 {
		goto a7
	}
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cT {
		p = au
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cT + 1
	p = au
ag:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gi = m.G31
	if cW == gi {
		goto a8
	}
	gj = m.G32
	if cW != gj {
		goto a9
	}
a8:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX <= 1073741823 {
		goto ba
	}
	j = p
	aY = 0
	av = 0
B:
	c3 = 0
	Z = aY
	H = c3
	K = c3
bb:
	if av != 0 {
		goto bc
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gn = m.G31
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gm != gn {
		goto bd
	}
	if c4 <= Z {
		goto n
	}
	gp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(gp+Z<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c5 < 1073741824 {
		c7 = c5
		bF = bD
		goto ah
	}
	bG = bD
ai:
	dh = Z + 1
	y = bG
be:
	if K == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	dk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[210])))
	bH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[212])))
	gx = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bH, gx)
	a = m.M
	if ax == 0 {
		goto bf
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dl {
		n = ax
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl + 1
	n = ax
aj:
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gB = m.G31
	if do == gB {
		goto bg
	}
	gC = m.G32
	if do != gC {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if dp <= 1073741823 {
		goto bi
	}
	a4 = n
	a5 = 0
	ay = 0
D:
	I = a4
	aa = H
	ab = a5
bj:
	if ay != 0 {
		goto bk
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gG = m.G31
	dw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gF != gG {
		goto bl
	}
	if dw <= ab {
		goto o
	}
	gH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gH+ab<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dx < 1073741824 {
		dz = dx
		bL = bJ
		goto ak
	}
	bM = bJ
al:
	L = bM
	dE = ab + 1
bm:
	if aa == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dF {
		goto E
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	if dG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	z = Fn10134(m, y, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	a6 = 813
	if z != 0 {
		goto bn
	}
	dH = 0
	P = dH
	Q = a6
	R = L
	F = y
	S = dH
	goto c
a7:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bo
	}
	gf = m.G18
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cU, gg)
	a = m.M
	if gh == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cV = Fn9980(m, bB)
	a = m.M
	if cV == 0 {
		goto Z
	}
	p = cV
	goto ag
am:
	if 1073741823 < bC {
		j = aV
		aY = aW
		av = aX
		goto B
	}
	c2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		j = aV
		aY = aW
		av = aX
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = aV
	aY = aW
	av = aX
	goto B
a9:
	c0 = 814
	aU = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aU == 0 {
		T = p
		U = D
		V = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	if c1 != 0 {
		goto bp
	}
	r = e
	g = p
	s = 0
	h = D
	t = c
	u = c0
	v = f
	i = aU
	w = o
	goto a
ba:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cY
	cZ = 0
	bC = cY
	aV = p
	aW = cZ
	aX = cZ
	goto am
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = gl
	aV = aU
	aW = -1
	aX = c1
	goto am
bq:
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto i
br:
	de = 814
	aw = 0
	if K == aw {
		aG = aw
		aH = aw
		aI = de
		aJ = H
		goto aa
	}
	P = aw
	Q = de
	R = H
	F = K
	S = aw
	goto c
n:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	Fn9935(m, K)
	a = m.M
	Fn9935(m, H)
	a = m.M
	dc = 0
	dd = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[210])))
	gu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[211])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gv = m.Env.PyDict_SetItem(m, gt, gu, aZ)
	a = m.M
	if dc <= gv {
		goto bq
	}
	T = dc
	U = 0
	V = 813
	goto d
bc:
	c8 = m.T0[av].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if c8 != 0 {
		dh = Z
		y = c8
		goto be
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto n
	}
	gq = m.G27
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn9995(m, c9, gr)
	a = m.M
	if gs == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(bF))) = c7 + 1
	bG = bF
	goto ai
bd:
	if c4 <= Z {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c6 {
		bG = bE
		goto ai
	}
	c7 = c6
	bF = bE
	goto ah
bf:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bs
	}
	gy = m.G18
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dm, gz)
	a = m.M
	if gA == 0 {
		b9 = H
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dn = Fn9980(m, bH)
	a = m.M
	if dn == 0 {
		b9 = H
		goto A
	}
	n = dn
	goto aj
ao:
	if 1073741823 < bI {
		a4 = a1
		a5 = a2
		ay = a3
		goto D
	}
	dv = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dv
	if dv != 0 {
		a4 = a1
		a5 = a2
		ay = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a4 = a1
	a5 = a2
	ay = a3
	goto D
bh:
	a0 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	ds = 814
	dt = 0
	if a0 != 0 {
		goto bt
	}
	P = n
	Q = ds
	R = H
	F = y
	S = dt
	goto c
bi:
	dq = dp + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	dr = 0
	a1 = n
	bI = dq
	a2 = dr
	a3 = dr
	goto ao
bt:
	gD = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if du == 0 {
		P = n
		Q = ds
		R = H
		F = y
		S = dt
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = a0
	bI = gE
	a2 = -1
	a3 = du
	goto ao
o:
	dC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Z = dh
	H = aa
	K = y
	goto bb
bk:
	dA = m.T0[ay].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if dA != 0 {
		L = dA
		dE = ab
		goto bm
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto o
	}
	gI = m.G27
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn9995(m, dB, gJ)
	a = m.M
	if gK == 0 {
		b9 = aa
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ak:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dz + 1
	bM = bL
	goto al
bl:
	if dw <= ab {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I+ab<<2+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dy {
		bM = bK
		goto al
	}
	dz = dy
	bL = bK
	goto ak
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bu:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	ac = m.Env.PyObject_VectorcallMethod(m, gM, b+120, int32(-2147483647), dJ)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto F
	}
	bN = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		dM = bN
		goto bv
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL
bv:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if ac == 0 {
		P = 0
		Q = a6
		R = L
		F = y
		S = bO
		goto c
	}
	gN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < dO {
		goto bw
	}
	gO = m.G13
	*(*int32)(unsafe.Add(a, uint32(gO))) = dO + 1
bw:
	gP = m.G13
	az = Fn10134(m, y, L)
	a = m.M
	if az == 0 {
		P = ac
		Q = a6
		R = L
		F = y
		S = gP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[213])))
	dP = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dP
	an = m.Env.PyObject_VectorcallMethod(m, gR, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		goto aq
	}
	gS = m.G13
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = dR
	if dR != 0 {
		goto aq
	}
	gT = m.G13
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
aq:
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ar:
	if an == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gV = m.Env.PyDict_SetItem(m, gU, ac, an)
	a = m.M
	if gV != 0 {
		goto ac
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		goto as
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dV
	if dV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = gW
	aa = L
	ab = dE
	goto bj
a3:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[214])))
	A = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, f, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	bQ = 815
	if A == 0 {
		goto au
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g4 = m.G31
	if d1 == g4 {
		goto bx
	}
	g5 = m.G32
	if d1 != g5 {
		goto by
	}
bx:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d2 <= 1073741823 {
		goto bz
	}
	q = A
	aA = 0
	bb = 0
G:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d8
	B = d8
	C = bb
j:
	if aA != 0 {
		goto bA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G31
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if g8 != g9 {
		goto bB
	}
	if d9 <= C {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ha+C<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ea < 1073741824 {
		ec = ea
		bU = bS
		goto av
	}
	bc = bS
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	k = bc
	ao = C + 1
bC:
	if B == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bW = he
bD:
	ad = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ad == 0 {
		goto bE
	}
	hf = m.G5
	if ad != hf {
		goto bF
	}
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if ek != 0 {
		bW = ek
		goto bD
	}
	bX = 0
	ae = bX
	af = bX
	ag = bX
bG:
	en = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[210])))
	bZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[211])))
	hi = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bZ, hi)
	a = m.M
	if aC == 0 {
		goto bH
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eo + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	N = aC
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if er == 0 {
		goto bK
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es != 0 {
		goto bL
	}
bK:
	hm = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hm
	hn = m.G1
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+58385, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
bM:
	l = 817
b:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9935(m, h2)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9935(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9935(m, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	h5 = m.G38
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = Fn10122(m, aB, h6)
	a = m.M
	if h7 != 0 {
		goto bN
	}
	b7 = l
ax:
	Fn10123(m, aB, af, ae, ag)
	a = m.M
	eZ = 0
	r = e
	g = eZ
	s = k
	h = eZ
	t = c
	u = b7
	v = f
	i = q
	w = o
	goto a
au:
	T = 0
	U = D
	V = bQ
	goto d
ay:
	if 1073741823 < bR {
		q = a8
		aA = a9
		bb = ba
		goto G
	}
	d7 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		q = a8
		aA = a9
		bb = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = a8
	aA = a9
	bb = ba
	goto G
by:
	a7 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if a7 == 0 {
		goto au
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	if d5 != 0 {
		goto bO
	}
	d6 = 0
	r = e
	g = d6
	s = d6
	h = D
	t = c
	u = bQ
	v = f
	i = a7
	w = o
	goto a
bz:
	d3 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	d4 = 0
	bR = d3
	a8 = A
	a9 = d4
	ba = d4
	goto ay
bO:
	g7 = *(*int32)(unsafe.Add(a, uint32(A)))
	bR = g7
	a8 = a7
	a9 = d5
	ba = -1
	goto ay
p:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
bP:
	ca = e
	cb = c
	cc = B
	cd = c
	ce = f
	cf = o
	goto O
bA:
	bV = m.T0[aA].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	if bV != 0 {
		k = bV
		ao = C
		goto bC
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto p
	}
	hb = m.G27
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn9995(m, ed, hc)
	a = m.M
	if hd != 0 {
		goto bQ
	}
	ee = 0
	r = e
	g = ee
	s = B
	h = ee
	t = c
	u = bQ
	v = f
	i = q
	w = o
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(bU))) = ec + 1
	bc = bU
	goto aw
bB:
	if d9 <= C {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+16+C<<2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eb {
		bc = bT
		goto aw
	}
	ec = eb
	bU = bT
	goto av
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bF:
	el = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < el {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = el + 1
bR:
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < em {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = em + 1
bS:
	hg = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	ae = ad
	af = bY
	ag = hg
	goto bG
bH:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aA
	}
	hj = m.G18
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ep, hk)
	a = m.M
	if hl != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto bM
aA:
	b0 = Fn9980(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	if b0 == 0 {
		l = 817
		goto b
	}
	N = b0
	goto bJ
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bL:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[215])))
	O = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	ap = 817
	if O == 0 {
		l = ap
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+52))
	ev = *(*int32)(unsafe.Add(a, uint32(et)+56))
	if ev == 0 {
		goto aB
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if ew == 0 {
		goto aB
	}
	ht = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	x = ht
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		l = ap
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hx = m.G5
	if x != hx {
		goto bU
	}
	hy = m.G1
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+53934)
	a = m.M
	l = ap
	goto b
aB:
	if eu == 0 {
		goto bV
	}
	hu = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	if hu != 0 {
		hv = Fn10203(m, N, O)
		a = m.M
		x = hv
		goto aC
	}
bV:
	hw = Fn10204(m, N, O)
	a = m.M
	x = hw
	goto aC
bU:
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G13
	if hB != hC {
		goto bW
	}
	hD = m.Env.PyBytes_AsStringAndSize(m, x, b+120, b+116)
	a = m.M
	if hD == -1 {
		l = ap
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD^2147483647 <= b1 {
		goto bX
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b2 = m.Env.PyByteArray_Resize(m, c, b1+aD)
	a = m.M
	if b2 == 0 {
		goto bY
	}
	if b2 != 1 {
		eB = b2
		goto bZ
	}
bX:
	hF = Fn10205(m, c, x)
	a = m.M
	eB = hF
bZ:
	if eB == -1 {
		l = ap
		goto b
	}
g:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aF
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eJ == eH {
		goto b0
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK != 0 {
		goto b1
	}
b0:
	hJ = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = m.G1
	hL = m.G15
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, hK+58385, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = 818
	goto b
bW:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eC = 0
	bd = m.Env.PyObject_VectorcallMethod(m, hI, b+120, int32(-2147483646), eC)
	a = m.M
	if bd == eC {
		l = ap
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto g
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eE
	if eE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto g
bY:
	if aD == 0 {
		goto g
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hG+b1, hE, aD)
	goto g
b1:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[216])))
	E = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, k, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	aE = 818
	if E == 0 {
		l = aE
		goto b
	}
	hQ = m.G5
	if E == hQ {
		hR = m.G1
		hS = m.G15
		hT = *(*int32)(unsafe.Add(a, uint32(hS)))
		m.Env.PyErr_SetString(m, hT, hR+53934)
		a = m.M
		l = aE
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hV = m.G13
	if hU != hV {
		goto b2
	}
	hW = m.Env.PyBytes_AsStringAndSize(m, E, b+120, b+116)
	a = m.M
	if hW == -1 {
		l = aE
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF^2147483647 <= b3 {
		goto b3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b4 = m.Env.PyByteArray_Resize(m, c, b3+aF)
	a = m.M
	if b4 == 0 {
		goto b4
	}
	if b4 != 1 {
		eL = b4
		goto b5
	}
b3:
	hY = Fn10205(m, c, E)
	a = m.M
	eL = hY
b5:
	if eL == -1 {
		l = aE
		goto b
	}
h:
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto aG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eQ
	if eQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eR
	if af == eR {
		goto I
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eS {
		goto I
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eT
	if eT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto J
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if ag == 0 {
		B = k
		C = ao
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eW {
		B = k
		C = ao
		goto j
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX
	if eX != 0 {
		B = k
		C = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	B = k
	C = ao
	goto j
b2:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eM = 0
	be = m.Env.PyObject_VectorcallMethod(m, h1, b+120, int32(-2147483646), eM)
	a = m.M
	if be == eM {
		l = aE
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
b4:
	if aF == 0 {
		goto h
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hZ+b3, hX, aF)
	goto h
b6:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9935(m, ij)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	ik = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9935(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	il = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9935(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	Fn10123(m, aB, af, ae, ag)
	a = m.M
	B = k
	C = ao
	goto j
bN:
	b6 = m.G1
	Fn9973(m, b6+40659, l, b6+2323)
	a = m.M
	Fn10114(m, aB, b+104, b+108, b+112)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[208])))
	h9 = Fn10206(m, c, h8)
	a = m.M
	if h9 == -1 {
		b7 = 820
		goto ax
	}
	ia = m.G5
	if k != ia {
		goto b7
	}
	ib = m.G1
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	m.Env.PyErr_SetString(m, id, ib+53934)
	a = m.M
b8:
	b7 = 821
	goto ax
b7:
	ie = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ig = m.G13
	if ie != ig {
		goto b9
	}
	ih = Fn10206(m, c, k)
	a = m.M
	eY = ih
ca:
	if eY != -1 {
		goto b6
	}
	goto b8
b9:
	ii = Fn10205(m, c, k)
	a = m.M
	eY = ii
	goto ca
}
