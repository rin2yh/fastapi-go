//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p48"
	"unsafe"
)

func Fn234(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+671568)
	return b
}
func Fn2700(m *base.Module, l0 int32) int32 {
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
	m.Env.PyErr_SetString(m, hM, hK+101500)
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
	cB = m.Env.PyImport_AddModuleRef(m, cA+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4]))) = cB
	if cB == 0 {
		i = b
		j = bJ
		c = 1
		goto b
	}
	cC = m.G1
	cD = m.Env.PyImport_AddModuleRef(m, cC+56488)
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
	hP = m.Env.PyObject_SetAttrString(m, hN, bK+82552, hO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM + 54463
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM + 45249
	cG = b + 32
	hR = m.Env.PyOS_snprintf(m, cG, int32(200), bM+66868, b)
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
	cM = m.Env.PyBytes_FromStringAndSize(m, cL+102944, cK)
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
	cP = m.Env.PyUnicode_FromStringAndSize(m, cO+102944, cN)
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
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+195040+bP))))
	aC = cR
	bl = hV | 65280
	ak = bP + 1
a4:
	if bl&1 == 0 {
		goto a5
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+195040+ak))))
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
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+194672+bp))))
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
	cU = hY + 195040 + ak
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
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+195040+ak+2))))
	bR = ak + 3
	bm = h0
	bS = a0<<7&16256 + bQ
	goto A
a8:
	mt = m.G1
	mu = m.G6
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+66037)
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+883444+bX)))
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
	ij = m.Env.PyDict_GetItemString(m, bZ, ii+54463)
	a = m.M
	if ij != 0 {
		goto bg
	}
	c7 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[0])))
	il = m.Env.PyDict_SetItemString(m, bZ, c7+54463, ik)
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
	aD = Fn2701(m, ip, a1, a1, a1, a1)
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
	*(*int32)(unsafe.Add(a, uint32(h4+883444+bp+32))) = br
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
	al = Fn2701(m, iu, b+32, df, b1, b1)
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
	aE = Fn2702(m, al, iw)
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
	am = Fn2701(m, iB, b+32, do, b2, b2)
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
	aF = Fn2702(m, am, dq)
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
	aG = Fn2701(m, iN, b+32, 21, iO, dw)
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
	aH = Fn2702(m, aG, dx)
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
	W = Fn2701(m, i1, b+32, 4, i2, aI)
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
	aJ = Fn2702(m, W, dG)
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
	aK = Fn2702(m, W, dF)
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
	aL = Fn2702(m, W, dE)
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
	aM = Fn2702(m, W, dD)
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
	ag = Fn2703(m, jg)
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
	dZ = Fn2704(m, jn)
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
	ao = Fn2701(m, jp, b+32, 1, b4, b4)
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
	ah = Fn2703(m, jD)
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
	ap = Fn2701(m, jw, b+32, 1, b5, b5)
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
	aN = Fn2702(m, ao, jr)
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
	aO = Fn2702(m, ap, jy)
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
	el = Fn2704(m, jK)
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
	ar = Fn2701(m, jM, b+32, 1, b7, b7)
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
	aR = Fn2705(m, b+32, 28)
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
	as = Fn2701(m, jT, b+32, 1, b8, b8)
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
	aP = Fn2702(m, ar, jO)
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
	aQ = Fn2702(m, as, jV)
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
	aS = Fn2703(m, kh)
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
	l = Fn2706(m, z)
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
	v = Fn2707(m, l)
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
	o = Fn2708(m, v, l, eP, eP, ki, 0)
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
	kk = m.Env.PyDict_SetItemString(m, o, kj+83084, z)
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
	kE = m.G9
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
	at = Fn2709(m, v, kJ, l, o)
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
	aT = Fn2703(m, kP)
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
	s = Fn2706(m, A)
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
	E = Fn2707(m, s)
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
	w = Fn2708(m, E, s, fi, fi, kQ, 0)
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
	kS = m.Env.PyDict_SetItemString(m, w, kR+83084, A)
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
	k6 = m.G9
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
	au = Fn2709(m, E, lb, s, w)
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
	aU = Fn2703(m, lh)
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
	n = Fn2706(m, B)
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
	x = Fn2707(m, n)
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
	p = Fn2708(m, x, n, fI, fI, li, lj)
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
	ll = m.Env.PyDict_SetItemString(m, p, lk+83084, B)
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
	lF = m.G9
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
	av = Fn2709(m, x, lK, n, p)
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
	aV = Fn2703(m, lQ)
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
	u = Fn2706(m, C)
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
	F = Fn2707(m, u)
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
	y = Fn2708(m, F, u, gb, gb, lR, lS)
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
	lU = m.Env.PyDict_SetItemString(m, y, lT+83084, C)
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
	l9 = m.G9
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
	aw = Fn2709(m, F, me, u, y)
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
	a5 = Fn2703(m, mk)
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
	aW = Fn2710(m, a5, b+36, -2147483647)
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
	cj = m.Env.PyCode_NewEmpty(m, g0+2818, g0+54458, c)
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
	m.Env.PyErr_SetString(m, mG, mE+54458)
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
	g9 = m.Env.PyCode_NewEmpty(m, g8+2818, g8+54458, c)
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
func Fn8389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ge, b, ck, gf, be, cl, bI, cm, bJ, cn, bK, gg, gh, bL, co, bM int32
	var cp, bf, gi, gj, gk, bN, gl, gm, cq, bO, bP, cr, gn, cs, ct, bQ int32
	var ax, ay, gp, gq, gr, gs, cu, z, f, cv, gt, gu, cw, gv, gw, gx int32
	var e, aN, gy, aO, gz, gA, bR, gB, gC, gD, gE, A, gF, gG, gH, gI int32
	var gJ, bS, cx, cy, cz, cA, gK, aP, gL, gM, bT, gN, gO, gP, gQ, B int32
	var gR, gS, gT, gU, gV, bU, cB, cC, j, aQ, cD, cE, aR, cF, cG, gW int32
	var cH, gX, cI, gY, gZ, C, aS, g0, cJ, g1, cK, g2, g3, bV, cL, g4 int32
	var g5, g6, g7, h, cM, g, cN, cO, cP, cQ, g8, bW, g9, aT, cR, cS int32
	var ha, hb, hc, cT, bX, D, hd, he, bg, bh, cU, cV, cW, cX, az, cY int32
	var aU, cZ, c0, i, c1, c2, bY, c3, c4, c5, c6, c7, t, hf, c8, hg int32
	var c9, hh, hi, n, bZ, da, hj, hk, d, db, b0, dc, dd, de, df, b1 int32
	var hl, hm, hn, ho, dg, dh, di, dj, b2, hp, hq, c, dk, dl, dm, hr int32
	var dn, hs, ht, hu, hv, do, hw, hx, dp, hy, dq, dr, ds, dt, aa, du int32
	var dv, dw, dx, hz, hA, b3, b4, dy, dz, hB, bi, bj, b5, aV, b6, aA int32
	var aB, aC, dA, hC, b7, hD, aW, dB, dC, hE, hF, hG, dD, b8, ab, hH int32
	var dE, hI, dF, hJ, hK, bk, dG, dH, dI, b9, bl, ac, aD, dJ, ad, dK int32
	var aE, p, q, aX, hL, aF, dL, dM, dN, ca, dO, dP, dQ, hM, dR, hN int32
	var dS, hO, hP, u, dT, dU, dV, dW, hQ, hR, hS, hT, o, dX, dY, dZ int32
	var d0, hU, hV, aG, d1, cb, d2, d3, d4, d5, hW, d6, d7, d8, d9, ea int32
	var eb, hX, hY, cc, aH, ec, ed, ee, ef, hZ, h0, r, eg, eh, ei, ej int32
	var ek, el, aI, v, em, en, cd, aY, eo, h1, h2, aZ, ep, eq, er, es int32
	var et, eu, ce, h3, k, ev, ew, ex, h4, h5, cf, a0, ey, ez, eA, eB int32
	var l, eC, eD, h6, h7, h8, eE, eF, h9, ia, eG, aJ, eH, eI, eJ, ib int32
	var ic, id, eK, eL, eM, aK, eN, ie, ig, ih, eO, eP, ii, eQ, ij, eR int32
	var ik, il, ae, eS, eT, im, in, io, eU, eV, ip, iq, E, cg, bm, ir int32
	var eW, is, eX, it, iu, bn, eY, eZ, a1, e0, ch, ci, e1, e2, af, ag int32
	var ah, e3, a2, a3, a4, a5, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, ai, a6, a7, a8, a9, ba, aL, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aM, bb, bo int32
	var bp, s, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, F int32
	var G, H, I, aw, J, K, w, L, x, y, N, O, P, bq, fA, fB int32
	var fC, fD, br, fE, fF, fG, fH, fI, fJ, fK, cj, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, fL, fM, Q, R, S, T, U, V, W, X int32
	var Y, Z, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, bD, f5, f6, bE, f7, f8, bc, bF, iv, iw, ix, bG int32
	var f9, ga, bH, gb, gc, gd, bd int32
	var iy int64
	_, _, _ = gk, hu, ix
	ge = m.G0
	b = ge - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ck = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gf
	iy = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iy
	if l3 == 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto g
	}
	if be == 0 {
		goto Q
	}
	cl = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto R
	case 2:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf + 20280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 21592
	gi = m.G15
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bf+102398, b+16)
	a = m.M
h:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bH == 0 {
		goto q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gb {
		goto q
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gc
	if gc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	gd = m.G1
	Fn8113(m, gd+20147, 417, gd+2298)
	a = m.M
	bd = 0
i:
	m.G0 = b + 112
	return bd
g:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bG == 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f9 {
		goto h
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ga
	if ga != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF + 20280
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF + 21592
	iv = m.G15
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, bF+102398, b+48)
	a = m.M
	goto g
aM:
	bc = ax + 2
	goto d
aN:
	bc = ax + 3
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gt = m.G9
	gu = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[93])))
	if cv == gt {
		goto aO
	}
	gv = m.G33
	if cv != gv {
		goto aP
	}
aO:
	gw = Fn8354(m, f, cw)
	a = m.M
	e = gw
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	aN = 419
	if e == 0 {
		bb = aN
		goto e
	}
	gy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[94])))
	gz = m.G5
	if aO != gz {
		goto aR
	}
	gA = m.G5
	if e != gA {
		goto k
	}
r:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	gW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[95])))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cI == 0 {
		goto aS
	}
	gY = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, f, cH)
	a = m.M
	C = gY
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	aS = 420
	if C == 0 {
		bb = aS
		goto e
	}
	g0 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[96])))
	g1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if cK == 0 {
		goto aU
	}
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+10679)
	a = m.M
	if g3 != 0 {
		bb = aS
		goto e
	}
	bV = 0
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, C, cJ, bV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cL != 0 {
		g = cL
		goto S
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		bo = bV
		bp = aS
		goto t
	}
	g5 = m.G1
	g6 = m.G16
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+42561)
	a = m.M
	bo = bV
	bp = aS
t:
	s = 0
	aj = s
	ak = bo
	al = s
	am = s
	an = bp
	ao = s
	ap = s
	aq = s
	ar = s
	as = s
	at = s
	au = s
	av = s
a:
	F = aj
	G = ak
	H = al
	I = am
	aw = an
	J = ao
	K = ap
	w = aq
	L = ar
	x = as
	y = at
	N = au
	O = av
	P = 0
b:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq == 0 {
		goto u
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto u
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fC {
		goto v
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fD
	if fD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if br == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if y == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	fK = m.G1
	Fn8113(m, fK+20147, aw, fK+2298)
	a = m.M
	cj = 0
	if P == cj {
		Q = F
		R = G
		S = cj
		T = H
		U = I
		V = J
		W = K
		X = L
		Y = N
		Z = O
		goto l
	}
	bs = F
	bt = G
	bu = cj
	bv = H
	bw = I
	bx = J
	by = K
	bz = L
	bA = N
	bB = O
	bC = P
aV:
	fL = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fL {
		Q = bs
		R = bt
		S = bu
		T = bv
		U = bw
		V = bx
		W = by
		X = bz
		Y = bA
		Z = bB
		goto l
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fM
	if fM != 0 {
		Q = bs
		R = bt
		S = bu
		T = bv
		U = bw
		V = bx
		W = by
		X = bz
		Y = bA
		Z = bB
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	Q = bs
	R = bt
	S = bu
	T = bv
	U = bw
	V = bx
	W = by
	X = bz
	Y = bA
	Z = bB
l:
	if Z == 0 {
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		goto z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fO
	if fO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto A
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fQ
	if fQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if Q == 0 {
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fR {
		goto B
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fS
	if fS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if U == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto C
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if Y == 0 {
		goto D
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto D
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if X == 0 {
		goto E
	}
	fX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fX {
		goto E
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fY
	if fY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	if R == 0 {
		goto F
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fZ {
		goto F
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f0
	if f0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
F:
	if V == 0 {
		goto G
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	if W == 0 {
		goto H
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f3 {
		goto H
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f4
	if f4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bD == 0 {
		goto I
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f5 {
		goto I
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f6
	if f6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		bd = S
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f7 {
		bd = S
		goto i
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f8
	if f8 != 0 {
		bd = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bd = S
	goto i
T:
	cq = (2 - l2) & 3
	if cq == 0 {
		bQ = l2
		goto aW
	}
	bO = l2
	bP = b + 80 + l2<<2
	cr = cq
aX:
	gn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if gn == 0 {
		bc = bO
		goto d
	}
	cs = bO + 1
	ct = cr + -1
	if ct != 0 {
		bO = cs
		bP = bP + 4
		cr = ct
		goto aX
	}
	bQ = cs
aW:
	if uint32(l2+1) < 3 {
		goto j
	}
	ax = bQ
	ay = b + 80 + bQ<<2
aY:
	gp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gp == 0 {
		bc = ax
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if gq != 0 {
		goto aZ
	}
	bc = ax + 1
	goto d
aJ:
	bN = 0
	gl = m.G1
	gm = Fn8310(m, l3, cl, b+88, bN, b+80, l2, be, gl+20280, bN)
	a = m.M
	if gm < bN {
		goto g
	}
	goto T
Q:
	if l2 != 2 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < co {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = co + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	goto j
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = 0
	gg = m.G1
	gh = Fn8310(m, l3, cl, b+88, bK, b+80, l2, be, gg+20280, bK)
	a = m.M
	if gh < bK {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto T
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cm + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	goto R
aZ:
	gr = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if gr == 0 {
		goto aM
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if gs == 0 {
		goto aN
	}
	cu = ax + 4
	if cu != 2 {
		ax = cu
		ay = ay + 16
		goto aY
	}
	goto j
aP:
	gx = m.Env.PyObject_GetItem(m, f, cw)
	a = m.M
	e = gx
	goto aQ
e:
	bo = 0
	bp = bb
	goto t
U:
	aM = 0
	aj = aM
	ak = fw
	al = i
	am = aM
	an = 422
	ao = fx
	ap = fy
	aq = fz
	ar = aM
	as = aM
	at = aM
	au = aM
	av = g
	goto a
V:
	fv = 0
	aj = fk
	ak = fl
	al = fm
	am = fv
	an = fn
	ao = fo
	ap = fp
	aq = fq
	ar = fr
	as = fs
	at = ft
	au = fv
	av = fu
	goto a
f:
	aL = 0
	fk = a6
	fl = a7
	fm = a8
	fn = a9
	fo = aL
	fp = aL
	fq = aL
	fr = aL
	fs = aL
	ft = aL
	fu = ba
	goto V
W:
	ai = 0
	aj = d
	ak = fh
	al = i
	am = fi
	an = fj
	ao = ai
	ap = ai
	aq = ai
	ar = ai
	as = ai
	at = ai
	au = ai
	av = g
	goto a
X:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	p = aE
	q = aE
a4:
	aX = 0
	hL = Fn8357(m, ad, dK, b+100, b+108, b+104, dJ)
	a = m.M
	switch hL + 1 {
	case 0:
		F = d
		G = aE
		H = i
		I = c
		aw = 425
		J = aX
		K = aX
		w = ad
		L = p
		x = aX
		y = aX
		N = q
		O = g
		P = aX
		goto b
	case 1:
		goto a5
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == dN {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	hM = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[97])))
	hN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dS == dQ {
		goto a6
	}
	hO = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, z, dR)
	a = m.M
	u = hO
a7:
	if u == 0 {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+56))
	if dV == 0 {
		goto Z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto Z
	}
	hQ = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, u, aF)
	a = m.M
	o = hQ
aa:
	if o != 0 {
		goto a8
	}
	dX = 0
	fd = aE
	fe = dX
	ff = dX
	fg = u
a9:
	aj = d
	ak = fd
	al = i
	am = c
	an = 426
	ao = fe
	ap = ff
	aq = ad
	ar = ca
	as = fg
	at = 0
	au = aF
	av = g
	goto a
ab:
	dJ = dt
	ad = aa
	dK = 0
	goto X
ac:
	dA = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[98])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[99])))
	hD = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hC, b7, hD)
	a = m.M
	if aW == 0 {
		goto ba
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	ab = aW
bc:
	hH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[100])))
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dF == 0 {
		goto bd
	}
	hJ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, ab, dE)
	a = m.M
	bk = hJ
be:
	dG = 448
	if bk != 0 {
		goto bf
	}
	a6 = aA
	a7 = 0
	a8 = aB
	a9 = dG
	ba = aC
	goto f
ad:
	if cA != 0 {
		goto r
	}
	gK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[101])))
	gL = m.G5
	if aP != gL {
		goto bg
	}
	gM = m.G5
	if e != gM {
		goto m
	}
	aQ = 1
n:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto ae
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	if aQ == aR {
		aA = aR
		aB = aR
		aC = aR
		goto ac
	}
	goto s
k:
	A = m.Env.PyObject_RichCompare(m, e, aO, int32(2))
	a = m.M
	if A == 0 {
		bb = aN
		goto e
	}
	gF = m.G23
	if A == gF {
		goto af
	}
	gG = m.G24
	if A == gG {
		goto af
	}
	gH = m.G5
	if A != gH {
		goto bh
	}
af:
	gI = m.G23
	bS = base.B2i32(A == gI)
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto ag
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cz = 0
	if bS < cz {
		bo = cz
		bp = aN
		goto t
	}
	cA = bS
	goto ad
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = m.G22
	if bR == gB {
		goto k
	}
	gC = m.G25
	if bR != gC {
		goto bj
	}
	if e == aO {
		goto r
	}
	goto k
bj:
	gD = m.G11
	if bR != gD {
		goto k
	}
	if e == aO {
		goto r
	}
	gE = m.Env.PyUnicode_Equal(m, e, aO)
	a = m.M
	cA = base.B2i32(gE != 0)
	goto ad
bh:
	gJ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bS = gJ
	goto bi
m:
	B = m.Env.PyObject_RichCompare(m, e, aP, int32(2))
	a = m.M
	if B == 0 {
		bb = aN
		goto e
	}
	gR = m.G23
	if B == gR {
		goto ah
	}
	gS = m.G24
	if B == gS {
		goto ah
	}
	gT = m.G5
	if B != gT {
		goto bk
	}
ah:
	gU = m.G23
	bU = base.B2i32(B == gU)
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto ai
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	j = 0
	if bU < j {
		F = j
		G = j
		H = j
		I = j
		aw = aN
		J = j
		K = j
		w = j
		L = j
		x = j
		y = j
		N = j
		O = j
		P = j
		goto b
	}
	aQ = bU
	goto n
bg:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gN = m.G22
	if bT == gN {
		goto m
	}
	gO = m.G25
	if bT != gO {
		goto bm
	}
	if e != aP {
		goto m
	}
	aQ = 1
	goto n
bm:
	gP = m.G11
	if bT != gP {
		goto m
	}
	if e == aP {
		aQ = 1
		goto n
	}
	gQ = m.Env.PyUnicode_Equal(m, e, aP)
	a = m.M
	aQ = base.B2i32(gQ != 0)
	goto n
bk:
	gV = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bU = gV
	goto bl
aS:
	gZ = m.Env.PyObject_GetAttr(m, f, cH)
	a = m.M
	C = gZ
	goto aT
S:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cP
	cQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[98])))
	bW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[102])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bW, g9)
	a = m.M
	if aT == cP {
		goto bn
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	D = aT
bp:
	hd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	he = m.G28
	if hd == he {
		goto bq
	}
	az = 0
	cY = b + 92
	aU = D
	cZ = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	c0 = 0
	i = Fn8111(m, aU, cY, cZ, c0)
	a = m.M
	if az == c0 {
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if i != 0 {
		goto bs
	}
	c5 = bY
bt:
	c6 = c5
	c7 = 421
bu:
	t = 0
	aj = t
	ak = c6
	al = t
	am = t
	an = c7
	ao = t
	ap = t
	aq = t
	ar = t
	as = t
	at = t
	au = t
	av = g
	goto a
aU:
	h = 0
	cM = m.Env.PyObject_Call(m, C, cJ, h)
	a = m.M
	if cM == h {
		F = h
		G = h
		H = h
		I = h
		aw = aS
		J = h
		K = h
		w = h
		L = h
		x = h
		y = h
		N = h
		O = h
		P = h
		goto b
	}
	g = cM
	goto S
bs:
	hf = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[103])))
	hg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c9 == 0 {
		goto bv
	}
	hh = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, z, c8)
	a = m.M
	n = hh
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		goto bx
	}
	bZ = 0
	fw = bY
	fx = bZ
	fy = bZ
	fz = bZ
	goto U
bn:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto al
	}
	ha = m.G17
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, cS, hb)
	a = m.M
	if hc != 0 {
		goto by
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	c5 = cT
	goto bt
al:
	bX = Fn8120(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	if bX != 0 {
		D = bX
		goto bp
	}
	c6 = 0
	c7 = 421
	goto bu
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bq:
	bg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cU {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cU + 1
bz:
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	az = bg
	cY = b + 88
	aU = bh
	cZ = 2
	goto br
bv:
	hi = m.Env.PyObject_GetAttr(m, z, c8)
	a = m.M
	n = hi
	goto bw
bx:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	d = m.Env.PyObject_VectorcallMethod(m, hk, b+88, int32(-2147483646), int32(0))
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if db < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
M:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	if d != 0 {
		goto bD
	}
	b1 = 0
	fw = b1
	fx = b1
	fy = b1
	fz = df
	goto U
bC:
	b0 = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dd = b0
bF:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto M
bE:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc
	goto bF
bD:
	hl = m.G23
	if d == hl {
		goto an
	}
	hm = m.G24
	if d == hm {
		goto an
	}
	hn = m.G5
	if d != hn {
		goto bG
	}
an:
	ho = m.G23
	di = base.B2i32(d == ho)
bH:
	if di == 0 {
		aA = d
		aB = i
		aC = g
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bI:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	c = m.Env.PyObject_VectorcallMethod(m, hq, b+88, int32(-2147483647), b2)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if c != 0 {
		goto bJ
	}
	a6 = d
	a7 = b2
	a8 = i
	a9 = 424
	ba = g
	goto f
bG:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dg <= dh {
		di = dh
		goto bH
	}
	a6 = d
	a7 = dg
	a8 = i
	a9 = 423
	ba = g
	goto f
bJ:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	hr = m.G5
	if c != hr {
		goto bK
	}
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dn + 16104
	hs = m.G4
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, dn+102649, b)
	a = m.M
	hv = m.G5
	dv = dm
	dw = hv
bL:
	fh = dv
	fi = dw
	fj = 425
	goto W
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	if aV != 0 {
		dJ = b5
		ad = aV
		dK = b6
		goto X
	}
	fh = 0
	fi = c
	fj = 425
	goto W
o:
	b5 = 0
	aV = bi
	b6 = bj
	goto N
bM:
	hB = m.Env.PyObject_GetIter(m, c)
	a = m.M
	bi = hB
	bj = 0
	goto o
bN:
	dx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = m.G29
	if dx == hz {
		goto ab
	}
	hA = m.G12
	if dx == hA {
		goto ab
	}
	b3 = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	b4 = 0
	dy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dy {
		bi = b3
		bj = b4
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz
	if dz != 0 {
		bi = b3
		bj = b4
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bi = b3
	bj = b4
	goto o
bK:
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = m.G9
	hx = m.G1
	if do == hw {
		goto bO
	}
	dp = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[106])))
	hy = m.G33
	if do != hy {
		goto bP
	}
bO:
	dq = m.Env.PyDict_Size(m, c)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if dr <= 1073741823 {
		goto bQ
	}
	b5 = 1
	aV = c
	b6 = dq
	goto N
bP:
	if dp == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dt = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dp, b+88, int32(-2147483647), dt)
	a = m.M
	if aa != 0 {
		goto bN
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	dv = du
	dw = c
	goto bL
bQ:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + ds
	b5 = ds
	aV = c
	b6 = dq
	goto N
ba:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ap
	}
	hE = m.G17
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dC, hF)
	a = m.M
	if hG != 0 {
		goto bR
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	a6 = aA
	a7 = dD
	a8 = aB
	a9 = 448
	ba = aC
	goto f
ap:
	b8 = Fn8120(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if b8 != 0 {
		ab = b8
		goto bc
	}
	a6 = aA
	a7 = 0
	a8 = aB
	a9 = 448
	ba = aC
	goto f
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bd:
	hK = m.Env.PyObject_GetAttr(m, ab, dE)
	a = m.M
	bk = hK
	goto be
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if b9 == 0 {
		goto bS
	}
	bl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bl != 0 {
		*(*int32)(unsafe.Add(a, uint32(bl)+20)) = b9
		*(*int32)(unsafe.Add(a, uint32(bl)+16)) = bk
		ac = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
		Q = aA
		R = ac
		S = bl
		T = aB
		U = ac
		V = ac
		W = ac
		X = ac
		Y = ac
		Z = aC
		goto l
	}
bS:
	aD = 0
	fk = aA
	fl = aD
	fm = aB
	fn = dG
	fo = aD
	fp = aD
	fq = aD
	fr = aD
	fs = aD
	ft = bk
	fu = aC
	goto V
ar:
	fc = 0
	fd = fa
	fe = fb
	ff = fc
	fg = fc
	goto a9
Y:
	fa = aE
	fb = 0
	goto ar
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
as:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bT:
	eb = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cc = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hY, b+88, int32(-2147483646), cc)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ee = 427
	if aH != 0 {
		goto bU
	}
	ef = 0
	a2 = ef
	a3 = ee
	a4 = cc
	a5 = ef
p:
	e4 = a2
	e5 = a3
	e6 = a4
	e7 = a5
	e8 = 0
bV:
	e9 = 0
	aj = d
	ak = e4
	al = i
	am = c
	an = e5
	ao = e6
	ap = e7
	aq = e8
	ar = p
	as = e9
	at = e9
	au = q
	av = g
	goto a
a6:
	hP = m.Env.PyObject_GetAttr(m, z, dR)
	a = m.M
	u = hP
	goto a7
Z:
	if dU == 0 {
		goto bW
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if hR != 0 {
		hS = Fn8121(m, u, aF)
		a = m.M
		o = hS
		goto aa
	}
bW:
	hT = Fn8122(m, u, aF)
	a = m.M
	o = hT
	goto aa
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto au
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d0 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	aG = m.Env.PyObject_VectorcallMethod(m, hV, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d1 < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
O:
	if aG == 0 {
		goto Y
	}
	d5 = 0
	hW = m.Env.PyObject_SetItem(m, c, aF, aG)
	a = m.M
	if d5 <= hW {
		goto bZ
	}
	fa = 0
	fb = d5
	goto ar
bY:
	cb = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d3 = cb
b1:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto O
b0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto O
	}
	d3 = d2
	goto b1
bZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	p = ca
	q = aF
	goto a4
bU:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[110])))
	r = m.Env.PyNumber_Add(m, h0, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r == 0 {
		eg = 0
		e4 = eg
		e5 = ee
		e6 = cc
		e7 = eg
		e8 = aH
		goto bV
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	ek = 428
	el = m.Env.PyObject_Size(m, r)
	a = m.M
	if el == -1 {
		et = ek
		eu = ej
		goto ax
	}
	aI = 0
	v = Fn8345(m, i, aI, aI-el, aI, aI, aI, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	if v != 0 {
		goto b2
	}
	a2 = r
	a3 = ek
	a4 = 0
	a5 = aI
	goto p
b3:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	h3 = m.G9
	k = Fn8111(m, h3, b+92, -2147483647, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto ay
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ew
	if ew != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ay:
	if k == 0 {
		a2 = r
		a3 = cd
		a4 = v
		a5 = ce
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ex + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	cf = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, h5, b+88, int32(-2147483646), cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if a0 != 0 {
		goto b5
	}
	af = 430
	ag = 0
	ah = cf
c:
	e3 = 0
	F = d
	G = r
	H = i
	I = c
	aw = af
	J = v
	K = ag
	w = ah
	L = p
	x = e3
	y = e3
	N = q
	O = g
	P = k
	goto b
ax:
	a2 = r
	a3 = et
	a4 = eu
	a5 = 0
	goto p
b2:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = en + 1
b6:
	cd = 429
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		a2 = r
		a3 = cd
		a4 = v
		a5 = em
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	eo = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aZ = m.Env.PyObject_VectorcallMethod(m, h2, b+88, int32(-2147483645), int32(0))
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		goto aA
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < er {
		goto aB
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = es
	if es != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aB:
	if aZ != 0 {
		goto b3
	}
	et = cd
	eu = v
	goto ax
b5:
	eA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	eC = 432
	if l == 0 {
		e2 = cf
		goto aD
	}
	eD = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[112])))
	h8 = m.Env.PyDict_SetItem(m, l, h7, k)
	a = m.M
	if h8 < eD {
		e2 = eD
		goto aD
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eE + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	eF = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	eG = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, ia, b+88, int32(-2147483645), eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	if aJ != 0 {
		goto b8
	}
	af = 443
	ag = 0
	ah = eG
	goto c
aD:
	af = eC
	ag = 0
	ah = e2
	goto c
b8:
	eJ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[113])))
	id = m.Env.PyDict_SetItem(m, l, ic, aJ)
	a = m.M
	if id < eJ {
		ch = eJ
		ci = aJ
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eK {
		goto aF
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eL
	if eL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aF:
	eM = 0
	aK = Fn8342(m, g, v, eM)
	a = m.M
	if aK != 0 {
		goto b9
	}
	af = 444
	ag = 0
	ah = eM
	goto c
P:
	e1 = 0
	F = d
	G = r
	H = i
	I = c
	aw = eC
	J = v
	K = e1
	w = ch
	L = p
	x = e1
	y = ci
	N = q
	O = g
	P = k
	goto b
b9:
	eN = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[114])))
	ih = m.Env.PyDict_SetItem(m, l, ig, aK)
	a = m.M
	if ih < eN {
		ch = eN
		ci = aK
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		goto aG
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	ii = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[115])))
	ij = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eR == 0 {
		goto ca
	}
	ik = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, z, eQ)
	a = m.M
	ae = ik
cb:
	if ae != 0 {
		goto cc
	}
	eS = 0
	af = 445
	ag = eS
	ah = eS
	goto c
ca:
	il = m.Env.PyObject_GetAttr(m, z, eQ)
	a = m.M
	ae = il
	goto cb
cc:
	eT = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[116])))
	io = m.Env.PyDict_SetItem(m, l, in, ae)
	a = m.M
	if io < eT {
		ch = eT
		ci = ae
		goto P
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aH:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[99])))
	E = Fn8110(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	cg = 447
	bm = 0
	if E == bm {
		af = cg
		ag = l
		ah = bm
		goto c
	}
	ir = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[117])))
	is = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eX == 0 {
		goto cd
	}
	it = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, E, eW)
	a = m.M
	bn = it
ce:
	if bn == 0 {
		af = cg
		ag = l
		ah = bm
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	a1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	if a1 != 0 {
		goto cf
	}
	F = d
	G = r
	H = i
	I = c
	aw = cg
	J = v
	K = l
	w = bm
	L = p
	x = 0
	y = bn
	N = q
	O = g
	P = k
	goto b
cd:
	iu = m.Env.PyObject_GetAttr(m, E, eW)
	a = m.M
	bn = iu
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = bn
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e0 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bs = d
	bt = r
	bu = a1
	bv = i
	bw = c
	bx = v
	by = l
	bz = p
	bA = q
	bB = g
	bC = k
	goto aV
}
func Fn8428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8126(m, b4)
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
	Fn8322(m)
	a = m.M
	Fn8113(m, ke+40869, b3, ke+2298)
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
	mK = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[93])))
	mL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[118])))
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
	mO = m.G28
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
	br = Fn8111(m, bW, ju, jt, jv)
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
	jC = Fn8321(m, D, br, g+28)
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
	lO = m.G66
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
	lQ = Fn8429(m, a5, aD)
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
	Fn8113(m, cE+40844, 675, cE+2298)
	a = m.M
	Fn8324(m, l1, b+24, b+12, b+16)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[98])))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[119])))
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
	ij = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[120])))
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
	mb = m.G28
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
	mc = Fn8111(m, bQ, is, it, dE)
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
	hM = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[121])))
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
	hR = Fn8321(m, l0, a4, b+28)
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
	lv = m.G23
	if S == lv {
		goto aE
	}
	lw = m.G24
	if S == lw {
		goto aE
	}
	lx = m.G5
	if S != lx {
		goto bN
	}
aE:
	ly = m.G23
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
	Fn8143(m, lA, lB, lC, lD)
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
	Fn8113(m, g5+40844, B, g5+2298)
	a = m.M
	Fn8324(m, l1, b+12, b+20, b+24)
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
	hd = Fn8321(m, l0, a3, b+28)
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
	lf = m.G28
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
	bh = Fn8111(m, bG, gC, gD, dq)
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
	gK = Fn8321(m, l0, bh, b+28)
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
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[122])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[123])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[124])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[125])))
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
	kE = m.G28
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
	bb = Fn8111(m, bv, eY, eZ, c2)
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
	e5 = Fn8321(m, l0, bb, b+28)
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
	m.Env.PyErr_SetString(m, ko, km+56199)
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
	kp = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[95])))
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
	kt = m.G28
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
	a9 = Fn8111(m, bu, em, el, cX)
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
	es = Fn8321(m, l0, a9, b+28)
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
	k1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[93])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[126])))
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
	k5 = m.G28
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
	bf = Fn8111(m, aY, cf, cg, fE)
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
	fM = Fn8321(m, l0, bf, b+28)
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kP
	kQ = m.G6
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	bc = Fn8111(m, kR, b+4, -2147483647, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	Fn8074(m, bx)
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
	Fn8148(m, bc, fj, fj)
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
	kS = m.G9
	kT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[122])))
	if fm == kS {
		goto cz
	}
	kU = m.G33
	if fm != kU {
		goto cA
	}
cz:
	kV = Fn8354(m, db, fn)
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[111])))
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
	lm = m.Env.Py_EnterRecursiveCall(m, ll+10679)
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
	lp = m.G16
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+42561)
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
	lI = m.Env.Py_EnterRecursiveCall(m, lH+10679)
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
	lL = m.G16
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+42561)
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
	lW = m.G20
	dA = base.B2i32(aD == lW)
	goto av
bC:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto cO
	}
	l3 = m.G17
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, ih, l4)
	a = m.M
	if l5 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ii = Fn8120(m, dB)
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
	mf = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[93])))
	mg = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[128])))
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[129])))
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
	mn = m.G28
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
	bl = Fn8111(m, bT, iI, iJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	Fn8074(m, dH)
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
	iO = Fn8321(m, l0, bl, b+28)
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
	ms = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[93])))
	mt = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[130])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[129])))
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
	mA = m.G28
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
	bm = Fn8111(m, bV, i1, i2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	Fn8074(m, dL)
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
	i7 = Fn8321(m, l0, bm, b+28)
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
func Fn8670(m *base.Module, l0 int32) int32 {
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
	dA = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[131]))) = l0
	b7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[132]))) = b7
	cD = 0
	if b7 != 0 {
		goto bB
	}
	d = cD
	c = 1
a:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[131])))
	if mV == 0 {
		goto bC
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[132])))
	if d^1|base.B2i32(mX == 0) != 0 {
		goto g
	}
	mY = m.G1
	b2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[133])))
	if b3 == 0 {
		goto o
	}
	mZ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[134])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[132])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[131])))
	if cC == 0 {
		goto h
	}
	no = m.G1
	*(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[131]))) = 0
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
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[131])))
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
	m.Env.PyErr_SetString(m, jy, jw+99179)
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
	dF = m.Env.PyImport_AddModuleRef(m, dE+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[135]))) = dF
	if dF == 0 {
		d = cD
		c = 1
		goto a
	}
	dG = m.G1
	dH = m.Env.PyImport_AddModuleRef(m, dG+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[136]))) = dH
	if dH == 0 {
		d = cD
		c = 1
		goto a
	}
	dI = 0
	cE = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[131])))
	jA = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[135])))
	jB = m.Env.PyObject_SetAttrString(m, jz, cE+82552, jA)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG + 19592
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 45249
	dK = b + 32
	jD = m.Env.PyOS_snprintf(m, dK, int32(200), cG+66868, b)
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
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[137]))) = dN
	if dN == 0 {
		d = dM
		c = 1
		goto a
	}
	dO = 0
	dP = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, dP+102944, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[138]))) = dQ
	if dQ == 0 {
		d = dO
		c = 1
		goto a
	}
	cI = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+102944, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[139]))) = dS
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
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dT+485488+b8))))
	dU = jG & 31
	dV = 0
	b9 = m.Env.PyUnicode_DecodeUTF8(m, dT+485648+cK, dU, dV)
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
	*(*int32)(unsafe.Add(a, uint32(jI+936212+b8+24))) = ca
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ+936212+cM)))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[140])))
	if jO == 0 {
		goto bP
	}
	cN = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[131])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[141])))
	jR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[142])))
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
	jU = m.Env.PyDict_GetItemString(m, cO, jT+19592)
	a = m.M
	if jU != 0 {
		goto bQ
	}
	dY = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[131])))
	jW = m.Env.PyDict_SetItemString(m, cO, dY+19592, jV)
	a = m.M
	if jW < 0 {
		goto k
	}
bQ:
	cb = m.G1
	nr = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nr
	jX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[146])))
	f = Fn8671(m, jZ, b+32, 4)
	a = m.M
	if f == 0 {
		goto k
	}
	cc = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[145])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[144])))
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[147])))
	N = 1
	d2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[143])))
	aL = Fn8672(m, f, d2)
	a = m.M
	if aL == 0 {
		z = N
		A = f
		goto c
	}
	d3 = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[132])))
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
	aM = Fn8672(m, f, d1)
	a = m.M
	if aM == 0 {
		z = N
		A = f
		goto c
	}
	d6 = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[132])))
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
	aN = Fn8672(m, f, d0)
	a = m.M
	if aN == 0 {
		z = N
		A = f
		goto c
	}
	d9 = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[132])))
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
	aO = Fn8672(m, f, dZ)
	a = m.M
	if aO == 0 {
		z = N
		A = f
		goto c
	}
	ec = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[132])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kc
	C = 1
	kd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[149])))
	aq = Fn8671(m, kd, b+32, C)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[148])))
	aP = Fn8672(m, aq, ej)
	a = m.M
	if aP == 0 {
		z = ei
		A = aq
		goto c
	}
	ek = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[132])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kk
	ep = 3
	kl = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[153])))
	n = Fn8671(m, kl, b+32, ep)
	a = m.M
	if n == 0 {
		d = C
		c = ep
		goto a
	}
	cP = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[152])))
	er = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[151])))
	aQ = 3
	es = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[150])))
	aR = Fn8672(m, n, es)
	a = m.M
	if aR == 0 {
		z = aQ
		A = n
		goto c
	}
	et = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[132])))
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
	aS = Fn8672(m, n, er)
	a = m.M
	if aS == 0 {
		z = aQ
		A = n
		goto c
	}
	ew = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[132])))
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
	aT = Fn8672(m, n, eq)
	a = m.M
	if aT == 0 {
		z = aQ
		A = n
		goto c
	}
	ez = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[132])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[150])))
	D = Fn8673(m, kw)
	a = m.M
	if D == 0 {
		d = C
		c = 5
		goto a
	}
	kx = m.G23
	if D == kx {
		goto W
	}
	ky = m.G24
	if D == ky {
		goto W
	}
	kz = m.G5
	if D != kz {
		goto bS
	}
W:
	kA = m.G23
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
	kB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[155])))
	ar = Fn8671(m, kC, b+32, 1)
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[152])))
	bL = Fn8673(m, kU)
	a = m.M
	if bL == 0 {
		d = C
		c = e8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kW
	aX = Fn8674(m, bL, b+36)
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
	kX = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[132])))
	kY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[156])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[154])))
	aU = Fn8672(m, ar, eM)
	a = m.M
	if aU == 0 {
		z = eL
		A = ar
		goto c
	}
	eN = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[132])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[158])))
	as = Fn8671(m, kI, b+32, 1)
	a = m.M
	if as == 0 {
		d = 1
		c = 7
		goto a
	}
	eT = 7
	kJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[157])))
	aV = Fn8672(m, as, eU)
	a = m.M
	if aV == 0 {
		z = eT
		A = as
		goto c
	}
	eV = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[132])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[160])))
	at = Fn8671(m, kO, b+32, 1)
	a = m.M
	if at == 0 {
		d = 1
		c = 8
		goto a
	}
	e1 = 8
	kP = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[159])))
	aW = Fn8672(m, at, e2)
	a = m.M
	if aW == 0 {
		z = e1
		A = at
		goto c
	}
	e3 = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[132])))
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
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[145])))
	O = Fn8673(m, k1)
	a = m.M
	if O == 0 {
		d = C
		c = 12
		goto a
	}
	cQ = 12
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[151])))
	aY = Fn8673(m, k3)
	a = m.M
	if aY == 0 {
		im = cQ
		in = O
		io = bM
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	k4 = m.G11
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
	a0 = Fn8675(m, O, aZ)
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
	k5 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[132])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[161])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[145])))
	P = Fn8673(m, k9)
	a = m.M
	if P == 0 {
		d = C
		c = 13
		goto a
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[151])))
	a1 = Fn8673(m, lb)
	a = m.M
	if a1 == 0 {
		ch = 13
		ci = cR
		cj = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	lc = m.G11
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
	a3 = Fn8675(m, P, a2)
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
	ld = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[132])))
	le = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[162])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[147])))
	y = Fn8673(m, lh)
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
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[143])))
	au = Fn8673(m, lj)
	a = m.M
	if au == bN {
		h = ce
		i = y
		j = J
		k = bN
		goto b
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[162])))
	a4 = Fn8673(m, ll)
	a = m.M
	if a4 == 0 {
		h3 = ce
		h4 = y
		h5 = J
		h6 = bN
		h7 = au
		goto ar
	}
	a5 = Fn8675(m, au, a4)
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
	a7 = Fn8675(m, y, a6)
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
	lm = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[132])))
	ln = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[163])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[147])))
	E = Fn8673(m, lq)
	a = m.M
	if E == 0 {
		d = C
		c = 16
		goto a
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[162])))
	a8 = Fn8673(m, ls)
	a = m.M
	if a8 == 0 {
		u = 16
		v = cS
		w = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	Q = Fn8676(m, b+32, 1)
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[143])))
	a9 = Fn8673(m, lu)
	a = m.M
	if a9 == cT {
		c3 = fR
		c4 = Q
		c5 = E
		c6 = cT
		goto z
	}
	lv = m.G5
	ba = Fn8675(m, a9, lv)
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
	bc = Fn8675(m, E, bb)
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
	lw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[132])))
	lx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[164])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[147])))
	o = Fn8673(m, lA)
	a = m.M
	if o == 0 {
		d = f6
		c = 18
		goto a
	}
	R = 18
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[161])))
	S = Fn8673(m, lC)
	a = m.M
	if S == 0 {
		im = R
		in = o
		io = F
		goto af
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[163])))
	av = Fn8673(m, lE)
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[164])))
	bd = Fn8673(m, lG)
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
	T = Fn8676(m, b+32, 3)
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
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[143])))
	be = Fn8673(m, lI)
	a = m.M
	if be == 0 {
		ih = R
		ii = o
		ij = F
		ik = T
		goto ag
	}
	lJ = m.G5
	bf = Fn8675(m, be, lJ)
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
	bh = Fn8675(m, o, bg)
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
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[132])))
	lL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[165])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[147])))
	G = Fn8673(m, lO)
	a = m.M
	if G == 0 {
		d = f6
		c = 20
		goto a
	}
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[156])))
	bi = Fn8673(m, lQ)
	a = m.M
	if bi == 0 {
		u = 20
		v = cU
		w = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	U = Fn8676(m, b+32, 1)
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[148])))
	bj = Fn8673(m, lS)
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
	bk = Fn8675(m, bj, lT)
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
	bm = Fn8675(m, G, bl)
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
	lU = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[132])))
	lV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[166])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[147])))
	g = Fn8673(m, lY)
	a = m.M
	if g == 0 {
		d = 1
		c = 21
		goto a
	}
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[156])))
	bn = Fn8673(m, l1)
	a = m.M
	if bn == 0 {
		ch = 21
		ci = cX
		cj = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	x = Fn8676(m, b+32, 1)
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
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[148])))
	H = Fn8673(m, l3)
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[144])))
	V = Fn8673(m, l5)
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[151])))
	bo = Fn8673(m, l7)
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
	l8 = m.G11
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
	bq = Fn8675(m, V, bp)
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
	br = Fn8675(m, H, bq)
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
	bt = Fn8675(m, g, bs)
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
	l9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[132])))
	ma = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[167])))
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
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[166])))
	aw = Fn8673(m, md)
	a = m.M
	if aw == 0 {
		d = cf
		c = 22
		goto a
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[156])))
	bu = Fn8673(m, mf)
	a = m.M
	if bu == 0 {
		aE = 22
		aF = aw
		goto m
	}
	W = Fn8675(m, aw, bu)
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[167])))
	bv = Fn8673(m, mh)
	a = m.M
	if bv == cZ {
		hW = c0
		hX = cZ
		hY = W
		goto a6
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[156])))
	bw = Fn8673(m, mj)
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
	by = Fn8677(m, W, bx)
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
	bx = Fn8675(m, bv, bw)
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
	mk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[132])))
	ml = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[168])))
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
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[147])))
	X = Fn8673(m, mo)
	a = m.M
	if X == 0 {
		d = cf
		c = 24
		goto a
	}
	mp = m.G17
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mq
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ms
	bz = Fn8676(m, b+32, 2)
	a = m.M
	if bz == 0 {
		aE = 24
		aF = X
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[169])))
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
	bB = Fn8675(m, X, bA)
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
	mv = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[132])))
	mw = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[170])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[147])))
	I = Fn8673(m, mz)
	a = m.M
	if I == 0 {
		d = cf
		c = 25
		goto a
	}
	mA = m.G17
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mB
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mD
	Y = Fn8676(m, b+32, 2)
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
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[143])))
	bC = Fn8673(m, mF)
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
	bD = Fn8675(m, bC, mG)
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
	bF = Fn8675(m, I, bE)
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
	mH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[132])))
	mI = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[171])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[170])))
	ax = Fn8673(m, mL)
	a = m.M
	if ax == 0 {
		d = cf
		c = 26
		goto a
	}
	hJ = 26
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[171])))
	bG = Fn8673(m, mN)
	a = m.M
	if bG == 0 {
		ak = hJ
		al = 0
		am = cg
		an = ax
		goto l
	}
	bH = Fn8677(m, ax, bG)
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
	mO = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[132])))
	mP = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[172])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[132])))
	mS = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[173])))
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
	do = m.Env.PyCode_NewEmpty(m, iM+1748, iM+19587, c)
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
	m.Env.PyErr_SetString(m, m4, m2+19587)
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
	aH = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[133]))) = cy
	*(*int64)(unsafe.Add(a, uint32(i2)+uint32(_consts[134]))) = 274877906945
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
	iV = m.Env.PyCode_NewEmpty(m, iU+1748, iU+19587, c)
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
	ao = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[134])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[174]))) = ja
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[133]))) = dv
	ng = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[134])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[134])))
	ji = ni
cg:
	nj = m.G1
	*(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[134]))) = ji + 1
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
func Fn9472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jO
	mR = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 59133
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 21592
	kj = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bo
	}
	et = aw + 4913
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
	km = m.Env.PyErr_Format(m, kl, aw+102398, b)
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
	Fn9284(m, eL+59124, 685, eL+2460)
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
	bx = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[180])))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[181])))
	if eO < 1 {
		goto aw
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if kn != 32 {
		goto aw
	}
	eP = m.G1
	eQ = eO + -1
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[181]))) = eQ
	S = *(*int32)(unsafe.Add(a, uint32(eP+941972+eQ<<2)+2456))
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
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[182])))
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
	Fn9284(m, jm+59124, ai, jm+2460)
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
	jQ = Fn9409(m, l3, l1+l2<<2, b+80, b+128, l2, ci, jP+59133)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if jQ < 0 {
		goto bz
	}
	if av != 0 {
		goto bC
	}
	jR = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[183])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[184])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[184])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[183])))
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
	et = aw + 5666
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
	kD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[185])))
	cI = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[186])))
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
	kJ = m.G28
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
	d = Fn9278(m, aC, fA, fB)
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
	kL = m.G29
	if fG == kL {
		goto ck
	}
	kM = m.G12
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
	k4 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[185])))
	cX = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[187])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[185])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[188])))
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
	le = m.G23
	if y == le {
		goto aQ
	}
	lf = m.G24
	if y == lf {
		goto aQ
	}
	lg = m.G5
	if y != lg {
		goto ct
	}
aQ:
	lh = m.G23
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
	ll = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[189])))
	lm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[190])))
	ln = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	lo = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[191])))
	V = Fn9279(m, aP+819476, gv, ll, c, lm, ln, lo)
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
	ks = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[185])))
	cD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[192])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[193])))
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
	kC = m.G28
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
	cG = Fn9278(m, fh, fg, fi)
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
	ku = m.G17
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
	cE = Fn9297(m, cD)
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
	kF = m.G17
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ft, kG)
	a = m.M
	if kH == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fu = Fn9297(m, cI)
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
	mM = Fn9451(m)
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
	mO = m.G35
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, mN+44210, b+64)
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
	b3 = kX + 21592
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
	kR = m.G35
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+102482, b+32)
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
	fQ = 21592
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP + fQ
	kU = m.G35
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, fP+44210, b+48)
	a = m.M
	l = cN
	n = 0
	o = al
	goto a
cS:
	fQ = 102944
	goto cT
cM:
	kZ = m.G1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aJ == 0 {
		b2 = 1
		b3 = kZ + 102944
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	k0 = m.G1
	aK = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aK == 0 {
		b2 = 2
		b3 = k0 + 21592
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	k1 = m.G1
	aL = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aL == 0 {
		b2 = 3
		b3 = k1 + 21592
		goto i
	}
	f4 = 0
	k2 = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	k3 = Fn9450(m, k2, 4)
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
	k6 = m.G17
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
	cZ = Fn9297(m, cX)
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
	lb = m.G17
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
	c2 = Fn9297(m, c1)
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
	mo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[185])))
	do = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[192])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[194])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[189])))
	ml = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[190])))
	mm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[185])))
	mn = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[195])))
	ag = Fn9279(m, aT+819492, h5, mk, c, ml, mm, mn)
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
	ls = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[185])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[192])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[194])))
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
	lP = m.G62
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
	lR = Fn9302(m, ae, E)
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
	l4 = m.G55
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[196])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[197])))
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
	lu = m.G17
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_GivenExceptionMatches(m, gB, lv)
	a = m.M
	if lw == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	c7 = Fn9297(m, c6)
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[198])))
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
	lC = m.G28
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
	aR = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[199])))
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
	Fn9284(m, bS+59124, D, bS+2460)
	a = m.M
	Fn9285(m, r, b+172, b+164, b+168)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[185])))
	me = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[188])))
	mf = m.G24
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
	lX = m.G20
	df = base.B2i32(E == lX)
	goto a7
dj:
	l5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if hx&67108864 == 0 {
		goto dI
	}
	l6 = Fn9302(m, F, t)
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
	mb = m.G20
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
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[198])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[196])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[197])))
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
	my = m.G28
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
	H = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[199])))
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
	mq = m.G17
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
	dq = Fn9297(m, do)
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
func Fn10879(m *base.Module) int32 {
	a := m.M
	var B, iG, b, e, ch, dz, iH, ci, iI, aQ, dA, dB, iJ, iK, iL, cj int32
	var aR, ck, ah, iM, iN, iO, dC, dD, dE, iP, cl, iQ, aS, dF, dG, iR int32
	var iS, iT, cm, aT, cn, iU, iV, iW, dH, dI, dJ, iX, co, iY, aU, dK int32
	var dL, iZ, i0, i1, cp, aV, cq, i2, i3, i4, dM, dN, dO, i5, cr, i6 int32
	var aW, dP, dQ, i7, i8, i9, cs, aX, ct, ja, jb, jc, dR, dS, dT, jd int32
	var cu, je, aY, dU, dV, jf, jg, jh, cv, aZ, cw, ji, jj, jk, dW, dX int32
	var dY, jl, cx, jm, a0, dZ, d0, jn, jo, jp, cy, a1, cz, jq, jr, js int32
	var d1, d2, d3, jt, cA, ju, a2, d4, d5, jv, jw, jx, cB, ai, aj, J int32
	var a3, d6, jy, jz, jA, d7, d8, d9, jB, cC, ea, jC, jD, j, g, eb int32
	var ec, ed, ee, ef, y, z, K, eg, jE, cD, jF, a4, eh, ei, jG, jH int32
	var jI, cE, a5, cF, bG, jJ, jK, jL, ej, ek, el, jM, cG, jN, a6, em int32
	var en, jO, jP, jQ, cH, eo, ep, ak, a7, cI, jR, jS, jT, eq, er, jU int32
	var jV, aE, cJ, jW, jX, jY, es, et, jZ, j0, aF, eu, j1, j2, j3, ev int32
	var ew, aG, j4, j5, h, ex, j6, ey, j7, ez, j8, j9, al, eA, ka, Z int32
	var eB, kb, kc, c, eC, eD, eE, eF, kd, eG, ke, eH, kf, kg, C, L int32
	var cK, a8, aH, eI, kh, ki, kj, eJ, eK, cL, eL, kk, kl, km, cM, eM int32
	var kn, ko, kp, kq, kr, a9, eN, eO, eP, eQ, eR, eS, ks, eT, kt, eU int32
	var ku, kv, am, eV, bH, aa, kw, kx, ab, eW, ky, kz, kA, eX, aI, eY int32
	var eZ, e0, kB, kC, kD, e1, e2, bI, e3, kE, kF, kG, kH, kI, ba, e4 int32
	var e5, e6, e7, e8, e9, kJ, fa, kK, fb, kL, kM, an, fc, cN, ao, cO int32
	var fd, kN, kO, kP, kQ, kR, bb, fe, ff, fg, fh, fi, fj, kS, fk, kT int32
	var fl, kU, kV, ap, aq, cP, G, fm, fn, kW, kX, kY, fo, kZ, k0, k1 int32
	var k2, fp, fq, k3, k4, k5, cQ, fr, k6, k7, k8, k9, la, bc, fs, ft int32
	var fu, fv, fw, fx, fy, bJ, lb, lc, d, ld, fz, le, fA, lf, lg, ar int32
	var f, fB, fC, fD, lh, fE, li, fF, lj, lk, i, cR, fG, ll, fH, lm int32
	var fI, ln, lo, k, lp, fJ, lq, fK, lr, ls, as, fL, fM, fN, fO, fP int32
	var lt, lu, lv, lw, fQ, fR, fS, lx, fT, ly, fU, lz, lA, aJ, cS, cT int32
	var cU, lB, aK, fV, fW, H, fX, lC, cV, fY, fZ, f0, f1, f2, f3, cW int32
	var bK, cX, f4, lD, lE, bd, be, f5, f6, cY, cZ, f7, f8, bL, at, bf int32
	var bM, bg, f9, ga, gb, lF, lG, bN, gc, gd, ge, gf, gg, gh, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, bO, gi, lH, lI, lJ int32
	var gj, gk, gl, lK, lL, lM, lN, gm, gn, gp, gq, lO, gr, lP, gs, lQ int32
	var lR, A, gt, gu, dd, lS, gv, gw, lT, lU, lV, lW, lX, lY, lZ, l0 int32
	var l1, l2, l3, bP, l4, de, bQ, gx, I, gy, l5, l6, l7, gz, aL, gA int32
	var gB, l8, l9, df, bh, gC, gD, gE, gF, dg, gG, bi, gH, gI, bj, ma int32
	var mb, ac, mc, md, bR, bS, gJ, gK, gL, gM, gN, bk, dh, gO, gP, gQ int32
	var gR, gS, gT, bT, me, mf, mg, au, mh, mi, mj, gU, x, gV, gW, di int32
	var mk, gX, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, bU, bV, D int32
	var mw, gY, mx, gZ, my, mz, av, g0, mA, bW, mB, mC, mD, g1, ad, g2 int32
	var g3, mE, mF, g4, mG, mH, dj, g5, g6, g7, g8, bl, g9, ha, hb, hc int32
	var mI, mJ, hd, bX, he, hf, bY, hg, hh, hi, hj, mK, mL, mM, mN, mO int32
	var aw, hk, mP, hl, mQ, hm, mR, mS, ax, bm, bn, dk, mT, aM, hn, ho int32
	var hp, ae, mU, dl, hq, hr, hs, ht, hu, hv, dm, bZ, dn, hw, mV, mW int32
	var bo, bp, hx, hy, do, dp, hz, hA, b0, ay, bq, b1, br, hB, hC, hD int32
	var mX, mY, b2, hE, hF, hG, hH, hI, hJ, dq, dr, hK, mZ, m0, m1, hL int32
	var hM, hN, hO, hP, hQ, hR, aN, aO, hS, bs, bt, bu, bv, b3, az, hT int32
	var hU, m2, m3, m4, m5, m6, m7, aP, hV, m8, m9, na, hW, hX, hY, hZ int32
	var b4, b5, b6, E, F, aA, aB, aC, b7, af, ag, aD, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, h0, h1, b8, b9, ca, cb, cc, cd int32
	var ds, dt, du, dv, dw, dx, dy, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, l, n, o, p, q, r, s, t, u, v, w, ce, id, ie int32
	var cf, ig, ih, cg, ii, ij, ik, bw, bx, il, by, bz, bA, bB, bC, bD int32
	var bE, bF, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF int32
	B = 0
	iG = m.G0
	b = iG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto bb
	}
	ch = 0
	eb = B
	ec = ch
	ed = 938
	ee = ch
	ef = ch
bc:
	b8 = eb
	b9 = ec
	ca = ed
	cb = ee
	cc = ef
	cd = 0
l:
	ds = b8
	dt = b9
	du = ca
	dv = cb
	dw = cc
	dx = cd
	dy = 0
D:
	h2 = 0
	h3 = ds
	h4 = dt
	h5 = du
	h6 = dv
	h7 = dw
	h8 = dx
	h9 = h2
	ia = h2
	ib = dy
bd:
	ic = 0
	l = h3
	n = h4
	o = h5
	p = h6
	q = h7
	r = ic
	s = h8
	t = ic
	u = h9
	v = ia
	w = ib
a:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ce == 0 {
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < id {
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ie
	if ie != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
m:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cf == 0 {
		goto n
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ig {
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ih
	if ih != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cg == 0 {
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ii {
		goto o
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij
	if ij != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
o:
	ik = m.G1
	Fn10645(m, ik+40468, o, ik+2510)
	a = m.M
	bw = l
	bx = n
	il = 0
	by = p
	bz = q
	bA = r
	bB = s
	bC = t
	bD = u
	bE = v
	bF = w
be:
	if bx == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
p:
	if bw == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	if by == 0 {
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iq {
		goto r
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ir
	if ir != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	if bz == 0 {
		goto s
	}
	is = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < is {
		goto s
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = it
	if it != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
s:
	if bB == 0 {
		goto t
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iu {
		goto t
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iv
	if iv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
t:
	if bF == 0 {
		goto u
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iw {
		goto u
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ix
	if ix != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
u:
	if bE == 0 {
		goto v
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iy {
		goto v
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iz
	if iz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	if bD == 0 {
		goto w
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iA {
		goto w
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iB
	if iB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iC {
		goto x
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iD
	if iD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bA == 0 {
		goto y
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iE {
		goto y
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iF
	if iF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
y:
	m.G0 = b + 80
	return il
e:
	h0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if h0 <= 1073741823 {
		goto bf
	}
	l = N
	n = O
	o = P
	p = Q
	q = R
	r = S
	s = Y
	t = U
	u = V
	v = W
	w = X
	goto a
d:
	aD = 0
	N = j
	O = e
	P = af
	Q = aD
	R = aD
	S = ag
	T = g
	U = aD
	V = aD
	W = aD
	X = aD
	Y = aD
	goto e
f:
	b7 = 0
	N = j
	O = e
	P = aA
	Q = g
	R = h
	S = aB
	T = aC
	U = b7
	V = b7
	W = b7
	X = b7
	Y = c
	goto e
c:
	ds = j
	dt = e
	du = E
	dv = g
	dw = h
	dx = c
	dy = F
	goto D
k:
	b6 = 0
	l = j
	n = e
	o = 964
	p = g
	q = h
	r = b6
	s = c
	t = b6
	u = b6
	v = b6
	w = b5
	goto a
E:
	b4 = 0
	l = j
	n = e
	o = 969
	p = g
	q = h
	r = b4
	s = c
	t = b4
	u = b4
	v = b4
	w = hZ
	goto a
F:
	h3 = j
	h4 = e
	h5 = hX
	h6 = g
	h7 = h
	h8 = c
	h9 = bJ
	ia = 0
	ib = hY
	goto bd
G:
	hX = 975
	hY = d
	goto F
H:
	l = j
	n = e
	o = 980
	p = g
	q = h
	r = hW
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
I:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	na = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10647(m, bj, m8, m9, na)
	a = m.M
	l = j
	n = e
	o = hV
	p = g
	q = h
	r = au
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
i:
	b3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	Fn10620(m, az)
	a = m.M
	Fn10620(m, bt)
	a = m.M
	Fn10620(m, bs)
	a = m.M
	Fn10620(m, bu)
	a = m.M
	Fn10620(m, bv)
	a = m.M
	Fn10881(m, b3, b+28, b+24, b+20)
	a = m.M
	Fn10646(m, b3, b+40, b+36, b+32)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hT {
		goto J
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hU
	if hU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10647(m, b3, m2, m3, m4)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10673(m, b3, m5, m6, m7)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	hV = 992
	goto I
K:
	bs = D
	bt = c
	bu = av
	bv = g0
	goto i
L:
	bw = j
	bx = e
	il = hS
	by = g
	bz = h
	bA = hN
	bB = c
	bC = k
	bD = hO
	bE = f
	bF = d
	goto be
h:
	l = j
	n = e
	o = aN
	p = g
	q = h
	r = aO
	s = c
	t = k
	u = aw
	v = f
	w = d
	goto a
M:
	hP = m.G5
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < hQ {
		hS = hP
		goto L
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(hR))) = hQ + 1
	hS = hR
	goto L
N:
	if gl == 0 {
		goto bg
	}
	lK = m.G23
	if k == lK {
		goto O
	}
	lL = m.G24
	if k == lL {
		goto O
	}
	lM = m.G5
	if k != lM {
		goto bh
	}
O:
	lN = m.G23
	gp = base.B2i32(k == lN)
bi:
	if gp != 0 {
		goto P
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gq + 1
bj:
	lO = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[200])))
	lP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gs == 0 {
		goto bk
	}
	lQ = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, d, gr)
	a = m.M
	A = lQ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gt = 983
	gu = 0
	if A != 0 {
		goto bm
	}
	l = j
	n = e
	o = gt
	p = g
	q = h
	r = gu
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
Q:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == bO {
		goto bn
	}
	lH = m.G30
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = Fn10672(m, gi, lI)
	a = m.M
	if lJ == 0 {
		N = j
		O = e
		P = fX
		Q = g
		R = h
		S = dc
		T = H
		U = k
		V = i
		W = f
		X = d
		Y = c
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gj {
		goto R
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	hN = dc
	hO = i
	goto M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	N = c0
	O = c1
	P = c2
	Q = c3
	R = c4
	S = c5
	T = c6
	U = c7
	V = c8
	W = c9
	X = da
	Y = db
	goto e
bo:
	eg = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[201])))
	cD = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[202])))
	jF = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cD, jF)
	a = m.M
	if a4 == 0 {
		goto bp
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eh + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = a4
br:
	cF = 0
	bG = 948
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[203])))
	jL = m.Env.PyDict_SetItem(m, g, jK, a5)
	a = m.M
	if jL < cF {
		af = bG
		ag = cF
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	el = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[201])))
	cG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[204])))
	jN = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cG, jN)
	a = m.M
	if a6 == 0 {
		goto bs
	}
	em = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = em + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	a7 = a6
bu:
	cI = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[205])))
	jT = m.Env.PyDict_SetItem(m, g, jS, a7)
	a = m.M
	if jT < cI {
		af = bG
		ag = cI
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = er
	if er != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[206])))
	aE = Fn10633(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if aE != 0 {
		goto bv
	}
	af = 950
	ag = cI
	goto d
b:
	K = 0
	N = K
	O = K
	P = y
	Q = K
	R = K
	S = z
	T = e
	U = K
	V = K
	W = K
	X = K
	Y = K
	goto e
bb:
	dz = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[201])))
	ci = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[207])))
	iI = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iH, ci, iI)
	a = m.M
	if aQ == 0 {
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dA + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = aQ
by:
	ck = 0
	ah = 938
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[207])))
	iO = m.Env.PyDict_SetItem(m, e, iN, aR)
	a = m.M
	if iO < ck {
		y = ah
		z = ck
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dC {
		goto U
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dD
	if dD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	dE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[201])))
	cl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[208])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cl, iQ)
	a = m.M
	if aS == 0 {
		goto bz
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dF {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = aS
bB:
	cn = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[208])))
	iW = m.Env.PyDict_SetItem(m, e, iV, aT)
	a = m.M
	if iW < cn {
		y = ah
		z = cn
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dH {
		goto V
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dI
	if dI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	dJ = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[201])))
	co = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[209])))
	iY = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iX, co, iY)
	a = m.M
	if aU == 0 {
		goto bC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dK {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dK + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = aU
bE:
	cq = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[209])))
	i4 = m.Env.PyDict_SetItem(m, e, i3, aV)
	a = m.M
	if i4 < cq {
		y = ah
		z = cq
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dM {
		goto W
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dN
	if dN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	dO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[201])))
	cr = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[210])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, i5, cr, i6)
	a = m.M
	if aW == 0 {
		goto bF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	aX = aW
bH:
	ct = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[210])))
	jc = m.Env.PyDict_SetItem(m, e, jb, aX)
	a = m.M
	if jc < ct {
		y = ah
		z = ct
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	dT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[201])))
	cu = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[211])))
	je = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cu, je)
	a = m.M
	if aY == 0 {
		goto bI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	aZ = aY
bK:
	cw = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[211])))
	jk = m.Env.PyDict_SetItem(m, e, jj, aZ)
	a = m.M
	if jk < cw {
		y = ah
		z = cw
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Y:
	dY = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[201])))
	cx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[212])))
	jm = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cx, jm)
	a = m.M
	if a0 == 0 {
		goto bL
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dZ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dZ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = a0
bN:
	cz = 0
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[212])))
	js = m.Env.PyDict_SetItem(m, e, jr, a1)
	a = m.M
	if js < cz {
		y = ah
		z = cz
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d1 {
		goto Z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d2
	if d2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	d3 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[201])))
	cA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[213])))
	ju = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cA, ju)
	a = m.M
	if a2 == 0 {
		goto bO
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d4 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = a2
bQ:
	d6 = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[213])))
	jA = m.Env.PyDict_SetItem(m, e, jz, a3)
	a = m.M
	if jA < d6 {
		y = ah
		z = d6
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	jB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[214])))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		j = cC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[214])))
	j = jD
bR:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bo
	}
	eb = j
	ec = e
	ed = 948
	ee = 0
	ef = d9
	goto bc
g:
	J = 0
	c0 = J
	c1 = J
	c2 = ai
	c3 = J
	c4 = J
	c5 = aj
	c6 = e
	c7 = J
	c8 = J
	c9 = J
	da = J
	db = J
	goto z
bw:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto ab
	}
	iJ = m.G17
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, dB, iK)
	a = m.M
	if iL != 0 {
		goto bS
	}
	ai = 938
	aj = 0
	goto g
ab:
	cj = Fn10651(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	if cj != 0 {
		aR = cj
		goto by
	}
	y = 938
	z = 0
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bz:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ac
	}
	iR = m.G17
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, dG, iS)
	a = m.M
	if iT != 0 {
		goto bT
	}
	ai = 939
	aj = 0
	goto g
ac:
	cm = Fn10651(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	if cm != 0 {
		aT = cm
		goto bB
	}
	y = 939
	z = ck
	goto b
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bC:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto ad
	}
	iZ = m.G17
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dL, i0)
	a = m.M
	if i1 != 0 {
		goto bU
	}
	ai = 940
	aj = 0
	goto g
ad:
	cp = Fn10651(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	if cp != 0 {
		aV = cp
		goto bE
	}
	y = 940
	z = cn
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bF:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ae
	}
	i7 = m.G17
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dQ, i8)
	a = m.M
	if i9 != 0 {
		goto bV
	}
	ai = 941
	aj = 0
	goto g
ae:
	cs = Fn10651(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if cs != 0 {
		aX = cs
		goto bH
	}
	y = 941
	z = cq
	goto b
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bI:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto af
	}
	jf = m.G17
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dV, jg)
	a = m.M
	if jh != 0 {
		goto bW
	}
	ai = 942
	aj = 0
	goto g
af:
	cv = Fn10651(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		aZ = cv
		goto bK
	}
	y = 942
	z = ct
	goto b
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bL:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto ag
	}
	jn = m.G17
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, d0, jo)
	a = m.M
	if jp != 0 {
		goto bX
	}
	ai = 943
	aj = 0
	goto g
ag:
	cy = Fn10651(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	if cy != 0 {
		a1 = cy
		goto bN
	}
	y = 943
	z = cw
	goto b
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bO:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ah
	}
	jv = m.G17
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, d5, jw)
	a = m.M
	if jx != 0 {
		goto bY
	}
	ai = 944
	aj = 0
	goto g
ah:
	cB = Fn10651(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	if cB != 0 {
		a3 = cB
		goto bQ
	}
	y = 944
	z = cz
	goto b
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
ai:
	ak = 0
	c0 = j
	c1 = e
	c2 = eo
	c3 = ak
	c4 = ak
	c5 = ep
	c6 = g
	c7 = ak
	c8 = ak
	c9 = ak
	da = ak
	db = ak
	goto z
bp:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto aj
	}
	jG = m.G17
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, ei, jH)
	a = m.M
	if jI != 0 {
		goto bZ
	}
	eo = 948
	ep = 0
	goto ai
aj:
	cE = Fn10651(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	if cE != 0 {
		a5 = cE
		goto br
	}
	af = 948
	ag = 0
	goto d
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bs:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto ak
	}
	jO = m.G17
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, en, jP)
	a = m.M
	if jQ != 0 {
		goto b0
	}
	eo = 949
	ep = 0
	goto ai
ak:
	cH = Fn10651(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
	if cH != 0 {
		a7 = cH
		goto bu
	}
	af = 949
	ag = cF
	goto d
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bv:
	cJ = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[215])))
	jY = m.Env.PyDict_SetItem(m, g, jX, aE)
	a = m.M
	if jY < cJ {
		af = bG
		ag = cJ
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < es {
		goto al
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = et
	if et != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[216])))
	aF = Fn10633(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF == 0 {
		af = 951
		ag = cJ
		goto d
	}
	eu = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[217])))
	j3 = m.Env.PyDict_SetItem(m, g, j2, aF)
	a = m.M
	if j3 < eu {
		af = bG
		ag = eu
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ev {
		goto am
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ew
	if ew != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
am:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[218])))
	h = Fn10631(m, j5, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if h == 0 {
		b8 = j
		b9 = e
		ca = 954
		cb = g
		cc = 0
		cd = aG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
b1:
	j6 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[219])))
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if ez == 0 {
		goto b2
	}
	j8 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, h, ey)
	a = m.M
	al = j8
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	if al != 0 {
		goto b4
	}
	b8 = j
	b9 = e
	ca = 956
	cb = g
	cc = h
	cd = aG
	goto l
b2:
	j9 = m.Env.PyObject_GetAttr(m, h, ey)
	a = m.M
	al = j9
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	eA = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ka
	Z = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if Z == 0 {
		goto b5
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eB {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eB + 1
b6:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[222])))
	c = m.Env.PyObject_VectorcallMethod(m, kc, b+52, int32(-2147483647), Z)
	a = m.M
	Fn10620(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eC {
		goto an
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eD
	if eD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eE {
		goto ao
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF
	if eF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if c != 0 {
		goto b7
	}
b5:
	b8 = j
	b9 = e
	ca = 955
	cb = g
	cc = h
	cd = aG
	goto l
b7:
	kd = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[223])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eH == 0 {
		goto b8
	}
	kf = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	C = kf
b9:
	if C != 0 {
		goto ca
	}
	ds = j
	dt = e
	du = 959
	dv = g
	dw = h
	dx = c
	dy = 0
	goto D
b8:
	kg = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	C = kg
	goto b9
ca:
	L = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cK = 0
	a8 = 960
	if L == cK {
		aA = a8
		aB = cK
		aC = C
		goto f
	}
	aH = Fn10880(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	if aH == 0 {
		aA = a8
		aB = cK
		aC = C
		goto f
	}
	eI = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[224])))
	kj = m.Env.PyDict_SetItem(m, L, ki, aH)
	a = m.M
	if kj < eI {
		aA = a8
		aB = eI
		aC = C
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto ap
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	eL = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[225])))
	kl = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[209])))
	km = m.Env.PyDict_SetItem(m, L, kk, kl)
	a = m.M
	if km < cL {
		aA = a8
		aB = cL
		aC = C
		goto f
	}
	cM = 0
	eM = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[226])))
	ko = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[227])))
	kp = m.Env.PyDict_SetItem(m, L, kn, ko)
	a = m.M
	if kp < cM {
		aA = a8
		aB = cM
		aC = C
		goto f
	}
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[228])))
	a9 = Fn10683(m, C, kr, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if a9 == 0 {
		aA = 959
		aB = cM
		aC = C
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	eP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eP {
		goto ar
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eQ
	if eQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
as:
	ks = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[223])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if eU == 0 {
		goto cb
	}
	ku = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	am = ku
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	eV = 963
	bH = 0
	if am == bH {
		E = eV
		F = bH
		goto c
	}
	aa = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if aa == 0 {
		b5 = bH
		goto k
	}
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[229])))
	ab = m.Env.PyUnicode_Join(m, kx, g)
	a = m.M
	if ab == 0 {
		b5 = bH
		goto k
	}
	eW = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	kA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aI = Fn10817(m, b+52, 3, kA+11, eX<<25>>31+int32(uint32(eX)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if aI != 0 {
		goto cd
	}
	aA = 964
	aB = 0
	aC = ab
	goto f
cb:
	kv = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	am = kv
	goto cc
cd:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	e0 = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[232])))
	kD = m.Env.PyDict_SetItem(m, aa, kC, aI)
	a = m.M
	if kD < e0 {
		b5 = e0
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e1 {
		goto au
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e2
	if e2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
au:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	e3 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[226])))
	kF = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[233])))
	kG = m.Env.PyDict_SetItem(m, aa, kE, kF)
	a = m.M
	if kG < bI {
		b5 = bI
		goto k
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[234])))
	ba = Fn10683(m, am, kI, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if ba == 0 {
		E = eV
		F = bI
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e4 {
		goto av
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e5
	if e5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ax:
	kJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[223])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fb == 0 {
		goto ce
	}
	kL = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	an = kL
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	fc = 968
	cN = 0
	if an == cN {
		E = fc
		F = cN
		goto c
	}
	ao = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if ao == 0 {
		hZ = cN
		goto E
	}
	cO = 0
	fd = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[226])))
	kO = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[235])))
	kP = m.Env.PyDict_SetItem(m, ao, kN, kO)
	a = m.M
	if kP < cO {
		hZ = cO
		goto E
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[236])))
	bb = Fn10683(m, an, kR, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	if bb == 0 {
		E = fc
		F = cO
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fe {
		goto ay
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ff
	if ff != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fg {
		goto az
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fi {
		goto aA
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj
	if fj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	kS = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[223])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fl == 0 {
		goto cg
	}
	kU = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, c, fk)
	a = m.M
	ap = kU
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = 971
	cP = 0
	if ap == cP {
		E = aq
		F = cP
		goto c
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if G == 0 {
		E = aq
		F = cP
		goto c
	}
	fm = 0
	fn = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[232])))
	kX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[237])))
	kY = m.Env.PyDict_SetItem(m, G, kW, kX)
	a = m.M
	if kY < fm {
		E = aq
		F = fm
		goto c
	}
	fo = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[238])))
	k1 = m.G25
	k2 = m.Env.PyDict_SetItem(m, G, k0, k1)
	a = m.M
	if k2 < fo {
		E = aq
		F = fo
		goto c
	}
	fp = 0
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[225])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[239])))
	k5 = m.Env.PyDict_SetItem(m, G, k3, k4)
	a = m.M
	if k5 < fp {
		E = aq
		F = fp
		goto c
	}
	cQ = 0
	fr = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[226])))
	k7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[240])))
	k8 = m.Env.PyDict_SetItem(m, G, k6, k7)
	a = m.M
	if k8 < cQ {
		E = aq
		F = cQ
		goto c
	}
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[241])))
	bc = Fn10683(m, ap, la, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	if bc == 0 {
		E = aq
		F = cQ
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto aB
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ft
	if ft != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fu {
		goto aC
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fv
	if fv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aD:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fy + 1
ci:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[242])))
	d = m.Env.PyObject_VectorcallMethod(m, lc, b+8, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	Fn10620(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	if d != 0 {
		goto cj
	}
	hX = 974
	hY = 0
	goto F
ce:
	kM = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	an = kM
	goto cf
cg:
	kV = m.Env.PyObject_GetAttr(m, c, fk)
	a = m.M
	ap = kV
	goto ch
cj:
	ld = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[200])))
	le = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fA == 0 {
		goto ck
	}
	lf = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	ar = lf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	if ar == 0 {
		goto G
	}
	f = Fn10787(m, e, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f == 0 {
		goto G
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fB {
		goto aE
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fC
	if fC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aE:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fD
	lh = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[243])))
	li = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fF == fD {
		goto cm
	}
	lj = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	i = lj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cR = 0
	if i != 0 {
		goto co
	}
	fG = 0
	l = j
	n = e
	o = 976
	p = g
	q = h
	r = cR
	s = c
	t = fG
	u = fG
	v = f
	w = d
	goto a
ck:
	lg = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	ar = lg
	goto cl
cm:
	lk = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	i = lk
	goto cn
co:
	ll = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[244])))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if fI == 0 {
		goto cp
	}
	ln = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, d, fH)
	a = m.M
	k = ln
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	if k != 0 {
		goto cr
	}
	l = j
	n = e
	o = 977
	p = g
	q = h
	r = cR
	s = c
	t = 0
	u = i
	v = f
	w = d
	goto a
cp:
	lo = m.Env.PyObject_GetAttr(m, d, fH)
	a = m.M
	k = lo
	goto cq
cr:
	lp = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[200])))
	lq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if fK == 0 {
		goto cs
	}
	lr = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	as = lr
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	fL = 979
	if as != 0 {
		goto cu
	}
	l = j
	n = e
	o = fL
	p = g
	q = h
	r = cR
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
cs:
	ls = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	as = ls
	goto ct
cu:
	fM = 0
	fN = m.Env.PySequence_Contains(m, j, as)
	a = m.M
	if !(fM <= fN) {
		l = j
		n = e
		o = fL
		p = g
		q = h
		r = fM
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if fN != 1 {
		goto cv
	}
	lt = m.G23
	if i == lt {
		goto aG
	}
	lu = m.G24
	if i == lu {
		goto aG
	}
	lv = m.G5
	if i != lv {
		goto cw
	}
aG:
	lw = m.G23
	gl = base.B2i32(i == lw)
	goto N
cv:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	lx = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[245])))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fU == fS {
		goto cx
	}
	lz = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	aJ = lz
cy:
	cS = 996
	cT = 0
	if aJ != 0 {
		goto cz
	}
	l = j
	n = e
	o = cS
	p = g
	q = h
	r = cT
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
cw:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fQ <= fR {
		gl = fR
		goto N
	}
	hW = fQ
	goto H
cx:
	lA = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	aJ = lA
	goto cy
cz:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	lB = m.G51
	aK = Fn10635(m, lB, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn10620(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto aH
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aH:
	if aK == 0 {
		l = j
		n = e
		o = cS
		p = g
		q = h
		r = cT
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	H = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if H == 0 {
		l = j
		n = e
		o = cS
		p = g
		q = h
		r = cT
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	fX = 996
	lC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(lC)+112))
	if cV == 0 {
		N = j
		O = e
		P = fX
		Q = g
		R = h
		S = 0
		T = H
		U = k
		V = i
		W = f
		X = d
		Y = c
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto aI
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	f0 = 0
	f1 = m.T0[cV].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if f1 == f0 {
		dc = f0
		goto Q
	}
	f2 = b + 12
	cW = 0
	cX = f1
	f3 = cW
	bK = cX
cA:
	Fn10620(m, f3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
cB:
	lD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lE = m.G28
	if lD == lE {
		goto cC
	}
	bL = -2147483648
	at = f
	bf = 0
	bM = f2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = Fn10635(m, at, bM, bL)
	a = m.M
	Fn10620(m, bf)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f9 {
		goto aJ
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ga
	if ga != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if bg == 0 {
		goto aK
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gb
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	bN = Fn10635(m, lG, f2, -2147483647)
	a = m.M
	Fn10620(m, gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gc {
		goto aL
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gd
	if gd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aL:
	if bN == 0 {
		goto aK
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aM:
	gg = m.T0[cV].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if gg != 0 {
		cW = bK
		cX = gg
		f3 = cW
		bK = cX
		goto cA
	}
	dc = bK
	goto Q
cD:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gh
	c0 = j
	c1 = e
	c2 = 997
	c3 = g
	c4 = h
	c5 = bK
	c6 = H
	c7 = k
	c8 = i
	c9 = f
	da = d
	db = c
	goto z
cC:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = f5 + 1
cE:
	f6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = f6 + 1
cF:
	cY = 1
	cZ = b + 8
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		bL = cY
		at = bd
		bf = be
		bM = cZ
		goto A
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		bL = cY
		at = bd
		bf = be
		bM = cZ
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bL = cY
	at = bd
	bf = be
	bM = cZ
	goto A
aK:
	goto cD
P:
	dg = 0
	gG = m.Env.PyDict_Contains(m, g, i)
	a = m.M
	if dg <= gG {
		goto cG
	}
	l = j
	n = e
	o = 986
	p = g
	q = h
	r = dg
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
bh:
	gm = 0
	gn = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gn < gm {
		hW = gm
		goto H
	}
	gp = gn
	goto bi
bk:
	lR = m.Env.PyObject_GetAttr(m, d, gr)
	a = m.M
	A = lR
	goto bl
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lS = m.G11
	if dd != lS {
		goto cH
	}
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if gv <= 1073741823 {
		goto cI
	}
	I = A
B:
	gy = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	l7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aL = Fn10817(m, b+52, 3, l7+110, gz<<25>>31+int32(uint32(gz)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	if aL != 0 {
		goto cJ
	}
	N = j
	O = e
	P = 982
	Q = g
	R = h
	S = 0
	T = I
	U = k
	V = i
	W = f
	X = d
	Y = c
	goto e
aN:
	if 1073741823 < de {
		I = bQ
		goto B
	}
	gx = de + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gx
	if gx != 0 {
		I = bQ
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	I = bQ
	goto B
cH:
	lT = m.G25
	if dd != lT {
		goto cK
	}
	lU = m.G25
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+44))
	lW = m.T0[lV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	bP = lW
aO:
	if bP != 0 {
		goto cL
	}
	l = j
	n = e
	o = gt
	p = g
	q = h
	r = gu
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
cI:
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gw
	de = gw
	bQ = A
	goto aN
cK:
	lX = m.G22
	if dd == lX {
		lY = m.G22
		lZ = *(*int32)(unsafe.Add(a, uint32(lY)+44))
		l0 = m.T0[lZ].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		bP = l0
		goto aO
	}
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[249])))
	l3 = m.Env.PyObject_Format(m, A, l2)
	a = m.M
	bP = l3
	goto aO
cL:
	l4 = *(*int32)(unsafe.Add(a, uint32(A)))
	de = l4
	bQ = bP
	goto aN
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	df = 0
	bh = m.Env.PyObject_VectorcallMethod(m, l9, b+8, int32(-2147483646), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn10620(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = df
	gC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gC {
		goto aQ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gD
	if gD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bh == 0 {
		l = j
		n = e
		o = 981
		p = g
		q = h
		r = df
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto P
cG:
	if gG != 1 {
		goto cM
	}
	bi = Fn10787(m, g, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	if bi != 0 {
		goto cN
	}
	l = j
	n = e
	o = 987
	p = g
	q = h
	r = dg
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
j:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hk
	mP = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[245])))
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hm == hk {
		goto cO
	}
	mR = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, d, hl)
	a = m.M
	ax = mR
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bm = 993
	bn = 0
	if ax == bn {
		aN = bm
		aO = bn
		goto h
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	mT = m.G51
	aM = Fn10635(m, mT, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	Fn10620(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hn {
		goto aS
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ho
	if ho != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aS:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hp
	if aM == hp {
		aN = bm
		aO = bn
		goto h
	}
	ae = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == 0 {
		aN = bm
		aO = bn
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	if dl == 0 {
		aN = bm
		aO = bn
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hq {
		goto aT
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hr
	if hr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aT:
	hs = 0
	ht = m.T0[dl].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if ht == hs {
		dq = hs
		goto cQ
	}
	hu = b + 12
	dm = 0
	dn = ht
	hv = dm
	bZ = dn
cR:
	Fn10620(m, hv)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hw {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hw + 1
cS:
	mV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mW = m.G28
	if mV == mW {
		goto cT
	}
	b0 = -2147483646
	ay = f
	bq = 0
	b1 = hu
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = Fn10635(m, ay, b1, b0)
	a = m.M
	Fn10620(m, bq)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hB {
		goto aU
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hC
	if hC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	if br == 0 {
		goto aV
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hD
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	b2 = Fn10635(m, mY, hu, -2147483647)
	a = m.M
	Fn10620(m, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hE {
		goto aW
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hF
	if hF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	if b2 == 0 {
		goto aV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hG {
		goto aX
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hH
	if hH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aX:
	hI = m.T0[dl].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if hI != 0 {
		dm = bZ
		dn = hI
		hv = dm
		bZ = dn
		goto cR
	}
	dq = bZ
cQ:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == dr {
		goto cU
	}
	mZ = m.G30
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = Fn10672(m, hK, m0)
	a = m.M
	if m1 == 0 {
		aN = bm
		aO = dq
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	hL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hL {
		goto aY
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM
	if hM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hN = dq
	hO = aw
	goto M
cM:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10642(m, bj, b+72, b+48, b+44)
	a = m.M
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[251])))
	ac = Fn10633(m, mb)
	a = m.M
	if ac == 0 {
		goto aZ
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	md = m.G28
	if mc == md {
		goto cV
	}
	gN = b + 12
	bk = ac
	dh = 0
	gO = -2147483647
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	gP = Fn10635(m, bk, gN, gO)
	a = m.M
	Fn10620(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gQ {
		goto a0
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gR
	if gR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a0:
	if gP == 0 {
		goto aZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto a1
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	me = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10620(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	mf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10620(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	mg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10620(m, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	aw = gP
	goto j
cN:
	gH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gH {
		aw = bi
		goto j
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gI
	if gI != 0 {
		aw = bi
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aw = bi
	goto j
aZ:
	au = 0
	Fn10620(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	Fn10620(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	Fn10620(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	mh = m.G35
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = Fn10644(m, bj, mi)
	a = m.M
	if mj != 0 {
		goto cX
	}
	hV = 990
	goto I
cV:
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gJ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gJ + 1
cY:
	gK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gK {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gK + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	gL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gL {
		goto a2
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM
	if gM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a2:
	gN = b + 8
	bk = bS
	dh = bR
	gO = 2
	goto cW
cX:
	gU = m.G1
	Fn10645(m, gU+40468, 990, gU+2510)
	a = m.M
	Fn10646(m, bj, b+64, b+76, b+68)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gV {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gV + 1
c0:
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
c1:
	di = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mk = m.G11
	if di != mk {
		goto c2
	}
	gX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gX {
		D = x
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gX + 1
	D = x
a3:
	mw = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[243])))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if gZ == 0 {
		goto c3
	}
	my = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, d, gY)
	a = m.M
	av = my
c4:
	g0 = 0
	if av != 0 {
		goto c5
	}
	bs = D
	bt = c
	bu = 0
	bv = g0
	goto i
c2:
	ml = m.G25
	if di != ml {
		goto c6
	}
	mm = m.G25
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+44))
	mo = m.T0[mn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bU = mo
a4:
	bV = 0
	if bU == bV {
		bs = bV
		bt = c
		bu = bV
		bv = bV
		goto i
	}
	D = bU
	goto a3
c6:
	mp = m.G22
	if di == mp {
		mq = m.G22
		mr = *(*int32)(unsafe.Add(a, uint32(mq)+44))
		ms = m.T0[mr].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		bU = ms
		goto a4
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[249])))
	mv = m.Env.PyObject_Format(m, x, mu)
	a = m.M
	bU = mv
	goto a4
c3:
	mz = m.Env.PyObject_GetAttr(m, d, gY)
	a = m.M
	av = mz
	goto c4
c5:
	mA = m.G1
	bW = m.Env.PyObject_Repr(m, av)
	a = m.M
	if bW == 0 {
		goto K
	}
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[249])))
	mC = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	mD = m.G11
	if mC == mD {
		ad = bW
		goto c7
	}
	g1 = Fn10816(m, bW, mB)
	a = m.M
	if g1 == 0 {
		goto K
	}
	ad = g1
c7:
	g2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a5:
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	g4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	mG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dj = 2
	g5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	g6 = 25
	g7 = 31
	g8 = 7
	bl = Fn10817(m, b+52, 3, mG+mH+dj, g5<<(uint(g6)%32)>>(uint(g7)%32)+int32(uint32(g5)>>(uint(dj)%32))&g8|(g4<<(uint(g6)%32)>>(uint(g7)%32)+int32(uint32(g4)>>(uint(dj)%32))&g8))
	a = m.M
	if bl == 0 {
		bs = D
		bt = c
		bu = 0
		bv = ad
		goto i
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a6:
	hb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	hd = 0
	bX = m.Env.PyObject_VectorcallMethod(m, mJ, b+8, int32(-2147483646), hd)
	a = m.M
	Fn10620(m, c)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < he {
		goto a8
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hf
	if hf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a8:
	bY = 0
	if bX == bY {
		bs = bY
		bt = hd
		bu = bY
		bv = bY
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hg {
		goto a9
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hh
	if hh != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
a9:
	hi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hi {
		goto ba
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hj
	if hj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ba:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10620(m, mK)
	a = m.M
	Fn10620(m, x)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10620(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10647(m, bj, mM, mN, mO)
	a = m.M
	aw = i
	goto j
cO:
	mS = m.Env.PyObject_GetAttr(m, d, hl)
	a = m.M
	ax = mS
	goto cP
c8:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	aN = 994
	aO = bZ
	goto h
cT:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hx {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hx + 1
c9:
	hy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hy {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hy + 1
da:
	do = 3
	dp = b + 8
	hz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hz {
		b0 = do
		ay = bo
		bq = bp
		b1 = dp
		goto C
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hA
	if hA != 0 {
		b0 = do
		ay = bo
		bq = bp
		b1 = dp
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b0 = do
	ay = bo
	bq = bp
	b1 = dp
	goto C
aV:
	goto c8
bf:
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h1
	if h1 != 0 {
		l = N
		n = O
		o = P
		p = Q
		q = R
		r = S
		s = Y
		t = U
		u = V
		v = W
		w = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
	q = R
	r = S
	s = Y
	t = U
	u = V
	v = W
	w = X
	goto a
}
