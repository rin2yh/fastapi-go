//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p53"
	"unsafe"
)

func Fn1180(m *base.Module, l0 int32) int32 {
	a := m.M
	var gm, c, gn, bN, gp, gq, gr, bO, bP, aV, bf, bQ, bR, bS, bT, bU int32
	var bV, bg, gs, gt, gu, gv, bh, bW, bi, bX, gw, bY, bj, gx, bZ, gy int32
	var b0, b1, b2, b3, b4, b5, b6, bk, A, aq, b7, b8, bl, gz, gA, aj int32
	var aW, Y, gB, gC, b9, ca, gD, cb, cc, bm, ar, gE, gF, bn, aX, bo int32
	var bp, aY, aZ, bq, br, a0, bs, gG, gH, cd, ce, a1, gI, a2, cf, cg int32
	var gJ, ch, ci, bt, a3, cj, gK, ck, cl, bu, bv, cm, cn, co, cp, cq int32
	var bw, gL, gM, gN, cr, cs, a4, bx, by, gO, gP, gQ, ct, cu, cv, gR int32
	var gS, cw, as, cx, cy, cz, cA, gT, gU, cB, gV, gW, gX, gY, bz, gZ int32
	var g0, g1, g2, bA, g3, g4, cC, g5, g6, C, g7, bB, cD, g8, g9, u int32
	var ha, bC, hb, hc, ak, cE, cF, hd, he, hf, cG, cH, hg, hh, al, cI int32
	var cJ, hi, hj, hk, cK, cL, bD, hl, hm, hn, ho, bE, hp, hq, hr, hs int32
	var bF, ht, hu, hv, hw, o, hx, hy, hz, hA, cM, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, am, cN, cO int32
	var hT, hU, hV, cP, cQ, Z, hW, hX, hY, hZ, h0, h1, h2, an, cR, cS int32
	var h3, h4, h5, cT, cU, g, cV, z, cW, h6, h7, h8, cX, cY, h9, ia int32
	var ib, cZ, c0, ic, id, ie, c1, c2, ig, ih, ii, c3, c4, ij, ik, il int32
	var c5, c6, im, in, io, c7, c8, ip, iq, ir, c9, da, is, it, iu, db int32
	var dc, iv, iw, ix, dd, de, iy, iz, iA, df, dg, iB, iC, iD, dh, di int32
	var iE, iF, iG, dj, dk, iH, iI, iJ, dl, dm, iK, iL, iM, dn, do, iN int32
	var iO, iP, dp, dq, at, iQ, iR, iS, iT, aa, iU, dr, ds, iV, iW, iX int32
	var dt, du, au, iY, iZ, i0, i1, ab, i2, dv, dw, i3, i4, i5, dx, dy int32
	var av, i6, i7, i8, i9, ac, ja, dz, dA, jb, jc, jd, dB, dC, aw, je int32
	var jf, jg, jh, ad, ji, dD, dE, jj, jk, jl, dF, dG, ax, jm, jn, jo int32
	var jp, ae, jq, dH, dI, jr, js, jt, dJ, dK, dL, a5, ju, dM, jv, jw int32
	var b, dN, ay, jx, jy, jz, jA, F, jB, jC, jD, jE, dO, jF, jG, dP int32
	var dQ, dR, dS, dT, az, jH, jI, jJ, jK, G, jL, jM, jN, jO, dU, jP int32
	var jQ, dV, dW, dX, dY, dZ, aA, jR, jS, jT, jU, H, jV, jW, jX, jY int32
	var d0, jZ, j0, d1, d2, d3, d4, d5, aB, j1, j2, j3, j4, I, j5, j6 int32
	var j7, j8, d6, j9, ka, d7, d8, d9, ea, eb, aC, kb, kc, kd, ke, J int32
	var kf, kg, kh, ki, ec, kj, kk, ed, ee, ef, eg, eh, aD, kl, km, kn int32
	var ko, K, kp, kq, kr, ks, ei, kt, ku, ej, ek, el, em, en, aE, kv int32
	var kw, kx, ky, L, kz, kA, kB, kC, eo, kD, kE, ep, eq, er, es, et int32
	var aF, kF, kG, kH, kI, D, kJ, kK, bG, eu, kL, kM, kN, ev, kO, kP int32
	var ew, ex, ey, ez, eA, aG, kQ, kR, kS, kT, N, kU, kV, kW, kX, eB int32
	var kY, kZ, eC, eD, eE, eF, eG, aH, k0, k1, k2, k3, O, k4, k5, k6 int32
	var k7, eH, k8, k9, eI, eJ, eK, eL, eM, aI, la, lb, lc, ld, P, le int32
	var lf, lg, lh, eN, li, lj, eO, eP, eQ, eR, eS, aJ, lk, ll, lm, ln int32
	var E, lo, lp, bH, eT, lq, lr, ls, eU, lt, lu, eV, eW, eX, eY, eZ int32
	var aK, lv, lw, lx, ly, Q, lz, lA, lB, lC, e0, lD, lE, e1, e2, e3 int32
	var e4, e5, lF, lG, e6, lH, af, lI, e7, e8, lJ, lK, lL, e9, fa, fb int32
	var fc, lM, lN, ao, fd, fe, v, ff, fg, fh, fi, h, fj, fk, n, a6 int32
	var bI, fl, lO, lP, d, lQ, lR, fm, fn, aL, lS, lT, lU, lV, R, lW int32
	var lX, lY, lZ, fo, l1, l2, fp, fq, fr, aM, l3, l4, l5, l6, S, l7 int32
	var l8, l9, ma, fs, mb, mc, ft, fu, fv, aN, md, me, mf, mg, T, mh int32
	var mi, mj, mk, fw, ml, mm, fx, fy, fz, aO, mn, mo, mp, mq, U, mr int32
	var ms, mt, mu, fA, mv, mw, fB, fC, fD, aP, mx, my, mz, mA, V, mB int32
	var mC, mD, mE, fE, mF, mG, fF, fG, fH, aQ, mH, mI, mJ, mK, W, mL int32
	var mM, mN, mO, fI, mP, mQ, fJ, fK, fL, aR, mR, mS, mT, mU, X, mV int32
	var mW, mX, mY, fM, mZ, m0, fN, fO, fP, m1, m2, ag, m3, fQ, m4, m5 int32
	var m6, fR, fS, fT, fU, fV, fW, fX, fY, ap, fZ, f0, m7, m8, m9, f1 int32
	var f2, B, f3, w, x, y, i, j, k, l, q, p, r, s, t, f4 int32
	var f5, a7, a8, a9, ba, f6, f7, aS, aT, aU, bb, bc, bd, f8, f9, ah int32
	var ai, ga, gb, gc, na, nb, nc, bJ, bK, gd, ge, gf, gg, e, f, nd int32
	var gh, ne, nf, bL, gi, be, ng, gj, gk, nh, ni, nj, nk, nl, nm, gl int32
	var bM int32
	var nn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, iU, i2, ja, ji, jq, jB, jL, jV, j5, kf, kp, kz, kJ, kU, k4
	_, _, _, _, _, _, _, _, _, _, _, _ = le, lo, lz, lI, lW, l7, mh, mr, mB, mL, mV, m3
	gm = m.G0
	c = gm - 256
	m.G0 = c
	gn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[0])))
	if bN == 0 {
		goto ae
	}
	if bN != l0 {
		goto af
	}
	bM = 0
k:
	m.G0 = c + 256
	return bM
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ag:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[0]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1]))) = aV
	bf = 0
	if aV != 0 {
		goto ah
	}
	e = bf
	f = 1
a:
	nd = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[0])))
	if gh == 0 {
		goto ai
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	if e^1|base.B2i32(nf == 0) != 0 {
		be = gh
		goto aj
	}
	bL = m.G1
	Fn1193(m, bL+44633, f, bL+2429)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[0])))
	if gi == 0 {
		goto f
	}
	be = gi
aj:
	ng = m.G1
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[0]))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
f:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[0])))
	if nm != 0 {
		goto ak
	}
	gl = -1
al:
	bM = gl
	goto k
af:
	gp = m.G1
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+104126)
	a = m.M
	bM = -1
	goto k
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bQ + 1
am:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2]))) = bS
	if bS == 0 {
		e = bf
		f = 1
		goto a
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3]))) = bU
	if bU == 0 {
		e = bf
		f = 1
		goto a
	}
	bV = 0
	bg = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	gt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	gu = m.Env.PyObject_SetAttrString(m, gs, bg+88690, gt)
	a = m.M
	if !(bV <= gu) {
		e = bV
		f = 1
		goto a
	}
	gv = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if bh&-65536 == 51314688 {
		goto an
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bh)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 44638
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi + 58180
	bX = c + 48
	gw = m.Env.PyOS_snprintf(m, bX, int32(200), bi+79676, c+bW)
	a = m.M
	bY = 1
	bj = 0
	gx = m.Env.PyErr_WarnEx(m, bj, bX, bY)
	a = m.M
	if gx < bj {
		e = bj
		f = bY
		goto a
	}
an:
	bZ = 0
	gy = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[4]))) = b0
	if b0 == 0 {
		e = bZ
		f = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+107542, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5]))) = b3
	if b3 == 0 {
		e = b1
		f = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+107542, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6]))) = b6
	if b6 == 0 {
		e = b4
		f = 1
		goto a
	}
	bk = 0
	A = m.Env.PyBytes_FromStringAndSize(m, bk, int32(5305))
	a = m.M
	if A == bk {
		e = bk
		f = 1
		goto a
	}
	aq = A + 16
	b7 = 0
	b8 = b7
	bl = b7
ao:
	gz = m.G1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+166896+bl))))
	aj = b8
	aW = gA | 65280
	Y = bl + 1
ap:
	if aW&1 == 0 {
		goto aq
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+166896+Y))))
	*(*uint8)(unsafe.Add(a, uint32(aq+aj))) = uint8(gC)
	b9 = 1
	aY = aj + b9
	aZ = Y + b9
ar:
	if 5305 <= uint32(aY) {
		goto as
	}
	if aW&512 == 0 {
		b8 = aY
		bl = aZ
		goto ao
	}
	aj = aY
	aW = int32(uint32(aW) >> 1)
	Y = aZ
	goto ap
as:
	if aZ != 3418 {
		goto at
	}
	bq = 0
	br = bq
	a0 = bq
	bs = bq
au:
	gG = m.G1
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+165904+a0))))
	cd = gH & 511
	ce = 0
	a1 = m.Env.PyUnicode_DecodeUTF8(m, aq+br, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	if a1 == ce {
		a2 = a1
		goto l
	}
	if uint32(bs) < 35 {
		a2 = a1
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = gI
l:
	if a2 != 0 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	e = 0
	f = 1
	goto a
aq:
	ca = Y + 2
	gD = m.G1
	cb = gD + 166896 + Y
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	bm = cc & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto aw
	}
	bn = ca
	aX = ar
	bo = bm
m:
	bp = aX + 3
	if bp == 0 {
		goto ax
	}
	base.MemoryCopy(m, aq+aj, aq+(aj-(bo+aX))+-3, bp)
ax:
	aY = bp + aj
	aZ = bn
	goto ar
aw:
	if !(base.I32_extend8_s(ar) < 0) {
		bn = ca
		aX = ar & 31
		bo = ar<<2&384 + bm
		goto m
	}
	gE = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+166896+Y+2))))
	bn = Y + 3
	aX = gF
	bo = ar<<7&16256 + bm
	goto m
n:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = gf
	f = gg
	goto a
at:
	na = m.G1
	nb = m.G6
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetString(m, nc, na+78180)
	a = m.M
	bJ = 0
	bK = 1
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		e = bJ
		f = bK
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		e = bJ
		f = bK
		goto a
	}
	gf = bJ
	gg = bK
	goto n
ay:
	bt = ch
	a3 = -96
az:
	cj = m.G1
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cj+166800+a3+96))))
	ck = gK & 1023
	cl = m.Env.PyBytes_FromStringAndSize(m, aq+bt, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+918324+a3+1264))) = cl
	if cl != 0 {
		goto aA
	}
	bu = 0
	bv = 1
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		e = bu
		f = bv
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn == 0 {
		gf = bu
		gg = bv
		goto n
	}
	e = bu
	f = bv
	goto a
av:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+918324+a0+272))) = a2
	ch = br + cd
	ci = bs + 1
	if ci != 224 {
		br = ch
		a0 = a0 + 4
		bs = ci
		goto au
	}
	goto ay
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bw = 272
aC:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL+918324+bw)))
	gN = m.Env.PyObject_Hash(m, gM)
	a = m.M
	if gN == -1 {
		goto h
	}
	cr = bw + 4
	if cr != 1264 {
		bw = cr
		goto aC
	}
	cs = m.G1
	a4 = 0
	bx = cs + 919588
	by = cs + 170314
aD:
	if 10 < uint32(a4) {
		goto aE
	}
	gO = m.G1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(gO+170315+a4))))
	ct = gP
aF:
	cu = m.Env.PyLong_FromLong(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu
	if cu == 0 {
		goto h
	}
	cv = a4 + 1
	if cv != 20 {
		a4 = cv
		bx = bx + 4
		by = by + 2
		goto aD
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto g
	}
	gS = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	cw = 1
	as = m.Env.PyTuple_Pack(m, cw, c)
	a = m.M
	if as == 0 {
		goto aG
	}
	cx = m.G1
	cy = Fn1181(m, 0, cx+722160, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[7]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		cB = cy
		goto aH
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[7])))
	cB = gU
aH:
	if cB != 0 {
		goto p
	}
aG:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto p
	}
	e = 1
	f = cw
	goto a
aA:
	co = a3 + 4
	if co != 0 {
		bt = bt + ck
		a3 = co
		goto az
	}
	goto aB
aE:
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(by))))
	ct = gQ
	goto aF
g:
	gc = 1
	e = gc
	f = gc
	goto a
p:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto g
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[8])))
	if gY == 0 {
		goto aJ
	}
	bz = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[0])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[9])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[10])))
	g2 = m.Env.PyObject_SetAttr(m, gZ, g0, g1)
	a = m.M
	if g2 < 0 {
		goto g
	}
aJ:
	bA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bA == 0 {
		goto g
	}
	g3 = m.G1
	g4 = m.Env.PyDict_GetItemString(m, bA, g3+44638)
	a = m.M
	if g4 != 0 {
		goto aK
	}
	cC = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[0])))
	g6 = m.Env.PyDict_SetItemString(m, bA, cC+44638, g5)
	a = m.M
	if g6 < 0 {
		goto g
	}
aK:
	C = m.G1
	g7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11]))) = g7
	bB = m.G9
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))) = bB
	cD = C + 919312
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = C + 919468
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18]))) = C + 919200
	g8 = Fn1182(m)
	a = m.M
	if g8 < 0 {
		goto g
	}
	g9 = Fn1183(m)
	a = m.M
	if g9 < 0 {
		goto g
	}
	u = 1
	ha = Fn1184(m)
	a = m.M
	if !(0 <= ha) {
		e = u
		f = 1
		goto a
	}
	bC = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	nn = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = nn
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hc
	ak = Fn1185(m, c+48, 4)
	a = m.M
	if ak == 0 {
		e = u
		f = 9
		goto a
	}
	cE = 0
	cF = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	he = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ak)
	a = m.M
	if cE <= hf {
		goto aL
	}
	i = 9
	j = ak
	k = cE
	l = 0
b:
	q = i
	p = j
	r = k
	s = l
	t = 0
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto q
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f5
	if f5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if r == 0 {
		aS = q
		aT = s
		aU = t
		goto i
	}
	a7 = q
	a8 = r
	a9 = s
	ba = t
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aS = a7
	aT = a9
	aU = ba
i:
	if aT == 0 {
		ah = aS
		ai = aU
		goto j
	}
	bb = aS
	bc = aT
	bd = aU
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		ah = bb
		ai = bd
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		ah = bb
		ai = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	ah = bb
	ai = bd
j:
	if ai == 0 {
		e = u
		f = ah
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		e = u
		f = ah
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		e = u
		f = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = u
	f = ah
	goto a
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[23])))
	al = Fn1186(m, hh)
	a = m.M
	if al == 0 {
		e = u
		f = 16
		goto a
	}
	cI = 0
	cJ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	hj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, al)
	a = m.M
	if !(cI <= hk) {
		i = 16
		j = al
		k = cI
		l = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	bD = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	hm = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[25])))
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if !(0 <= ho) {
		e = u
		f = 18
		goto a
	}
	bE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	hq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
	hr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[27])))
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if !(0 <= hs) {
		e = u
		f = 19
		goto a
	}
	bF = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	hu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[28])))
	hv = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[29])))
	hw = m.Env.PyDict_SetItem(m, ht, hu, hv)
	a = m.M
	if !(0 <= hw) {
		e = u
		f = 20
		goto a
	}
	o = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hA
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hE
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cM
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hS
	am = Fn1185(m, c+48, 24)
	a = m.M
	if am == 0 {
		e = u
		f = 23
		goto a
	}
	cN = 0
	cO = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	hU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[53])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, am)
	a = m.M
	if !(cN <= hV) {
		i = 23
		j = am
		k = cN
		l = 0
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	Z = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h2
	an = Fn1185(m, c+48, 7)
	a = m.M
	if an == 0 {
		e = u
		f = 28
		goto a
	}
	cR = 0
	cS = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[61])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, an)
	a = m.M
	if !(cR <= h5) {
		i = 28
		j = an
		k = cR
		l = 0
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	g = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if g == 0 {
		e = u
		f = 36
		goto a
	}
	cV = 0
	z = 36
	cW = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[62])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[63])))
	h8 = m.Env.PyDict_SetItem(m, g, h6, h7)
	a = m.M
	if h8 < cV {
		w = z
		x = g
		y = cV
		goto d
	}
	cX = 0
	cY = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[64])))
	ia = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[63])))
	ib = m.Env.PyDict_SetItem(m, g, h9, ia)
	a = m.M
	if ib < cX {
		w = z
		x = g
		y = cX
		goto d
	}
	cZ = 0
	c0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[65])))
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[63])))
	ie = m.Env.PyDict_SetItem(m, g, ic, id)
	a = m.M
	if ie < cZ {
		w = z
		x = g
		y = cZ
		goto d
	}
	c1 = 0
	c2 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[66])))
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[63])))
	ii = m.Env.PyDict_SetItem(m, g, ig, ih)
	a = m.M
	if ii < c1 {
		w = z
		x = g
		y = c1
		goto d
	}
	c3 = 0
	c4 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[67])))
	ik = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[68])))
	il = m.Env.PyDict_SetItem(m, g, ij, ik)
	a = m.M
	if il < c3 {
		w = z
		x = g
		y = c3
		goto d
	}
	c5 = 0
	c6 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[69])))
	in = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[70])))
	io = m.Env.PyDict_SetItem(m, g, im, in)
	a = m.M
	if io < c5 {
		w = z
		x = g
		y = c5
		goto d
	}
	c7 = 0
	c8 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[71])))
	iq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[72])))
	ir = m.Env.PyDict_SetItem(m, g, ip, iq)
	a = m.M
	if ir < c7 {
		w = z
		x = g
		y = c7
		goto d
	}
	c9 = 0
	da = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[73])))
	it = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[68])))
	iu = m.Env.PyDict_SetItem(m, g, is, it)
	a = m.M
	if iu < c9 {
		w = z
		x = g
		y = c9
		goto d
	}
	db = 0
	dc = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[74])))
	iw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[75])))
	ix = m.Env.PyDict_SetItem(m, g, iv, iw)
	a = m.M
	if ix < db {
		w = z
		x = g
		y = db
		goto d
	}
	dd = 0
	de = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[76])))
	iz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[72])))
	iA = m.Env.PyDict_SetItem(m, g, iy, iz)
	a = m.M
	if iA < dd {
		w = z
		x = g
		y = dd
		goto d
	}
	df = 0
	dg = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[77])))
	iC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[78])))
	iD = m.Env.PyDict_SetItem(m, g, iB, iC)
	a = m.M
	if iD < df {
		w = z
		x = g
		y = df
		goto d
	}
	dh = 0
	di = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[79])))
	iF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[75])))
	iG = m.Env.PyDict_SetItem(m, g, iE, iF)
	a = m.M
	if iG < dh {
		w = z
		x = g
		y = dh
		goto d
	}
	dj = 0
	dk = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[80])))
	iI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[81])))
	iJ = m.Env.PyDict_SetItem(m, g, iH, iI)
	a = m.M
	if iJ < dj {
		w = z
		x = g
		y = dj
		goto d
	}
	dl = 0
	dm = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[82])))
	iL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[78])))
	iM = m.Env.PyDict_SetItem(m, g, iK, iL)
	a = m.M
	if iM < dl {
		w = z
		x = g
		y = dl
		goto d
	}
	dn = 0
	do = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	iO = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[83])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, g)
	a = m.M
	if iP < dn {
		w = z
		x = g
		y = dn
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	iR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	iS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[1])))
	iT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[86])))
	aa = Fn1187(m, at+721760, iQ, iR, iS, iT)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = u
	f = 45
	goto a
d:
	i = w
	j = x
	k = y
	l = 0
	goto b
aO:
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	dr = 0
	ds = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	iW = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[84])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aa)
	a = m.M
	if !(dr <= iX) {
		i = 45
		j = aa
		k = dr
		l = 0
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	au = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[87])))
	iZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[85])))
	i0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	i1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[88])))
	ab = Fn1187(m, au+721776, iY, iZ, i0, i1)
	a = m.M
	if ab == 0 {
		e = u
		f = 57
		goto a
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	dv = 0
	dw = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	i4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[87])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, ab)
	a = m.M
	if !(dv <= i5) {
		i = 57
		j = ab
		k = dv
		l = 0
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		goto x
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dy
	if dy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	av = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[20])))
	i7 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[85])))
	i8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	i9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[89])))
	ac = Fn1187(m, av+721792, i6, i7, i8, i9)
	a = m.M
	if ac == 0 {
		e = u
		f = 183
		goto a
	}
	ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	dz = 0
	dA = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	jc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[20])))
	jd = m.Env.PyDict_SetItem(m, jb, jc, ac)
	a = m.M
	if !(dz <= jd) {
		i = 183
		j = ac
		k = dz
		l = 0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aw = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[85])))
	jg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	jh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	ad = Fn1187(m, aw+721808, je, jf, jg, jh)
	a = m.M
	if ad == 0 {
		e = u
		f = 192
		goto a
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	dD = 0
	dE = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	jk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[19])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, ad)
	a = m.M
	if !(dD <= jl) {
		i = 192
		j = ad
		k = dD
		l = 0
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	ax = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[21])))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[85])))
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	ae = Fn1187(m, ax+721824, jm, jn, jo, jp)
	a = m.M
	if ae == 0 {
		e = u
		f = 205
		goto a
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	dH = 0
	dI = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	js = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[21])))
	jt = m.Env.PyDict_SetItem(m, jr, js, ae)
	a = m.M
	if !(dH <= jt) {
		i = 205
		j = ae
		k = dH
		l = 0
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto A
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dL = 0
	a5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	dM = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[92])))
	jv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[93])))
	b = Fn1188(m, dL, ju, dM, dM, jv, jw)
	a = m.M
	if b == 0 {
		e = u
		f = 215
		goto a
	}
	dN = 225
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[85])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	F = Fn1187(m, ay+721840, jx, jy, jz, jA)
	a = m.M
	if F == 0 {
		w = dN
		x = b
		y = dL
		goto d
	}
	jB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	jE = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[96])))
	if jC != jD {
		goto aP
	}
	jF = m.Env.PyDict_SetItem(m, b, dO, F)
	a = m.M
	dP = jF
aQ:
	dQ = 0
	if dQ <= dP {
		goto aR
	}
	i = dN
	j = b
	k = F
	l = dQ
	goto b
aP:
	jG = m.Env.PyObject_SetItem(m, b, dO, F)
	a = m.M
	dP = jG
	goto aQ
aR:
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	dT = 246
	az = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
	jI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[85])))
	jJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	jK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[98])))
	G = Fn1187(m, az+721856, jH, jI, jJ, jK)
	a = m.M
	if G == 0 {
		B = dT
		goto e
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jN = m.G9
	jO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[99])))
	if jM != jN {
		goto aS
	}
	jP = m.Env.PyDict_SetItem(m, b, dU, G)
	a = m.M
	dV = jP
aT:
	dW = 0
	if dV < dW {
		i = dT
		j = b
		k = G
		l = dW
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	dZ = 260
	aA = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	jS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[85])))
	jT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	jU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[101])))
	H = Fn1187(m, aA+721872, jR, jS, jT, jU)
	a = m.M
	if H == 0 {
		B = dZ
		goto e
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G9
	jY = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[102])))
	if jW != jX {
		goto aU
	}
	jZ = m.Env.PyDict_SetItem(m, b, d0, H)
	a = m.M
	d1 = jZ
aV:
	d2 = 0
	if d1 < d2 {
		i = dZ
		j = b
		k = H
		l = d2
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	d5 = 274
	aB = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[103])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[85])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[104])))
	I = Fn1187(m, aB+721888, j1, j2, j3, j4)
	a = m.M
	if I == 0 {
		B = d5
		goto e
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G9
	j8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[105])))
	if j6 != j7 {
		goto aW
	}
	j9 = m.Env.PyDict_SetItem(m, b, d6, I)
	a = m.M
	d7 = j9
aX:
	d8 = 0
	if d7 < d8 {
		i = d5
		j = b
		k = I
		l = d8
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	eb = 333
	aC = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[106])))
	kc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[85])))
	kd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	ke = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[107])))
	J = Fn1187(m, aC+721904, kb, kc, kd, ke)
	a = m.M
	if J == 0 {
		B = eb
		goto e
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kh = m.G9
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[108])))
	if kg != kh {
		goto aY
	}
	kj = m.Env.PyDict_SetItem(m, b, ec, J)
	a = m.M
	ed = kj
aZ:
	ee = 0
	if ed < ee {
		i = eb
		j = b
		k = J
		l = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	eh = 365
	aD = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	km = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[85])))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	K = Fn1187(m, aD+721920, kl, km, kn, ko)
	a = m.M
	if K == 0 {
		B = eh
		goto e
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G9
	ks = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[111])))
	if kq != kr {
		goto a0
	}
	kt = m.Env.PyDict_SetItem(m, b, ei, K)
	a = m.M
	ej = kt
a1:
	ek = 0
	if ej < ek {
		i = eh
		j = b
		k = K
		l = ek
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	en = 403
	aE = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[112])))
	kw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[85])))
	kx = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	ky = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[113])))
	L = Fn1187(m, aE+721936, kv, kw, kx, ky)
	a = m.M
	if L == 0 {
		B = en
		goto e
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kB = m.G9
	kC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[114])))
	if kA != kB {
		goto a2
	}
	kD = m.Env.PyDict_SetItem(m, b, eo, L)
	a = m.M
	ep = kD
a3:
	eq = 0
	if ep < eq {
		i = en
		j = b
		k = L
		l = eq
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	et = 426
	aF = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[115])))
	kG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[85])))
	kH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	kI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[116])))
	D = Fn1187(m, aF+721952, kF, kG, kH, kI)
	a = m.M
	if D == 0 {
		B = et
		goto e
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	kK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bG
	eu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eu + 1
a4:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G9
	kN = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[118])))
	if kL != kM {
		goto a5
	}
	kO = m.Env.PyDict_SetItem(m, b, ev, D)
	a = m.M
	ew = kO
a6:
	ex = 0
	if ew < ex {
		i = et
		j = b
		k = D
		l = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	eA = 463
	aG = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[119])))
	kR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[85])))
	kS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	kT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[120])))
	N = Fn1187(m, aG+721968, kQ, kR, kS, kT)
	a = m.M
	if N == 0 {
		B = eA
		goto e
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = m.G9
	kX = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[121])))
	if kV != kW {
		goto a7
	}
	kY = m.Env.PyDict_SetItem(m, b, eB, N)
	a = m.M
	eC = kY
a8:
	eD = 0
	if eC < eD {
		i = eA
		j = b
		k = N
		l = eD
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto J
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	eG = 467
	aH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[122])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[123])))
	O = Fn1187(m, aH+721984, k0, k1, k2, k3)
	a = m.M
	if O == 0 {
		B = eG
		goto e
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k6 = m.G9
	k7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[124])))
	if k5 != k6 {
		goto a9
	}
	k8 = m.Env.PyDict_SetItem(m, b, eH, O)
	a = m.M
	eI = k8
ba:
	eJ = 0
	if eI < eJ {
		i = eG
		j = b
		k = O
		l = eJ
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	eM = 471
	aI = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[125])))
	lb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	lc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	ld = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[126])))
	P = Fn1187(m, aI+722000, la, lb, lc, ld)
	a = m.M
	if P == 0 {
		B = eM
		goto e
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lg = m.G9
	lh = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[127])))
	if lf != lg {
		goto bb
	}
	li = m.Env.PyDict_SetItem(m, b, eN, P)
	a = m.M
	eO = li
bc:
	eP = 0
	if eO < eP {
		i = eM
		j = b
		k = P
		l = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto L
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eR
	if eR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	eS = 475
	aJ = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[128])))
	ll = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[85])))
	lm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	ln = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
	E = Fn1187(m, aJ+722016, lk, ll, lm, ln)
	a = m.M
	if E == 0 {
		B = eS
		goto e
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lp = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bH
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
bd:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G9
	ls = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[131])))
	if lq != lr {
		goto be
	}
	lt = m.Env.PyDict_SetItem(m, b, eU, E)
	a = m.M
	eV = lt
bf:
	eW = 0
	if eV < eW {
		i = eS
		j = b
		k = E
		l = eW
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	eZ = 495
	aK = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
	lw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[85])))
	lx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	ly = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	Q = Fn1187(m, aK+722032, lv, lw, lx, ly)
	a = m.M
	if Q == 0 {
		B = eZ
		goto e
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G9
	lC = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[134])))
	if lA != lB {
		goto bg
	}
	lD = m.Env.PyDict_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lD
bh:
	e2 = 0
	if e1 < e2 {
		i = eZ
		j = b
		k = Q
		l = e2
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	e5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[4])))
	lG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[92])))
	e6 = 215
	lH = m.G8
	af = Fn1189(m, lH, lG, lF, b)
	a = m.M
	if af == 0 {
		B = e6
		goto e
	}
	lI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	e7 = 0
	e8 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[92])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, af)
	a = m.M
	if lL < e7 {
		i = e6
		j = b
		k = af
		l = e7
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto O
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[92])))
	ao = Fn1190(m, lN)
	a = m.M
	if ao != 0 {
		goto bi
	}
	e = u
	f = 518
	goto a
e:
	f3 = 0
	i = B
	j = b
	k = f3
	l = f3
	goto b
aS:
	jQ = m.Env.PyObject_SetItem(m, b, dU, G)
	a = m.M
	dV = jQ
	goto aT
aU:
	j0 = m.Env.PyObject_SetItem(m, b, d0, H)
	a = m.M
	d1 = j0
	goto aV
aW:
	ka = m.Env.PyObject_SetItem(m, b, d6, I)
	a = m.M
	d7 = ka
	goto aX
aY:
	kk = m.Env.PyObject_SetItem(m, b, ec, J)
	a = m.M
	ed = kk
	goto aZ
a0:
	ku = m.Env.PyObject_SetItem(m, b, ei, K)
	a = m.M
	ej = ku
	goto a1
a2:
	kE = m.Env.PyObject_SetItem(m, b, eo, L)
	a = m.M
	ep = kE
	goto a3
a5:
	kP = m.Env.PyObject_SetItem(m, b, ev, D)
	a = m.M
	ew = kP
	goto a6
a7:
	kZ = m.Env.PyObject_SetItem(m, b, eB, N)
	a = m.M
	eC = kZ
	goto a8
a9:
	k9 = m.Env.PyObject_SetItem(m, b, eH, O)
	a = m.M
	eI = k9
	goto ba
bb:
	lj = m.Env.PyObject_SetItem(m, b, eN, P)
	a = m.M
	eO = lj
	goto bc
be:
	lu = m.Env.PyObject_SetItem(m, b, eU, E)
	a = m.M
	eV = lu
	goto bf
bg:
	lE = m.Env.PyObject_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lE
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao
	fd = 518
	fe = 0
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		ff = 0
		q = fd
		p = ao
		r = ff
		s = ff
		t = fe
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fi + 1
bj:
	h = Fn1191(m, v)
	a = m.M
	if h == 0 {
		q = fd
		p = v
		r = v
		s = 0
		t = fe
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	n = Fn1192(m, h)
	a = m.M
	if n == 0 {
		a7 = 518
		a8 = v
		a9 = h
		ba = 0
		goto aM
	}
	a6 = 518
	bI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[135])))
	lO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[85])))
	lP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	d = Fn1188(m, n, h, fl, fl, lO, lP)
	a = m.M
	if d == 0 {
		i = a6
		j = n
		k = v
		l = h
		goto b
	}
	if h == v {
		goto bk
	}
	lQ = m.G1
	lR = m.Env.PyDict_SetItemString(m, d, lQ+89022, v)
	a = m.M
	if lR < 0 {
		q = a6
		p = n
		r = v
		s = h
		t = d
		goto c
	}
bk:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aL = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
	lT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[85])))
	lU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	lV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[138])))
	R = Fn1187(m, aL+722048, lS, lT, lU, lV)
	a = m.M
	if R == 0 {
		q = 520
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lY = m.G9
	lZ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[96])))
	if lX != lY {
		goto bl
	}
	l1 = m.Env.PyDict_SetItem(m, d, fo, R)
	a = m.M
	fp = l1
bm:
	if 0 <= fp {
		goto bn
	}
	q = 520
	p = n
	r = R
	s = h
	t = d
	goto c
bl:
	l2 = m.Env.PyObject_SetItem(m, d, fo, R)
	a = m.M
	fp = l2
	goto bm
bn:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto T
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	aM = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[139])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[85])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[140])))
	S = Fn1187(m, aM+722064, l3, l4, l5, l6)
	a = m.M
	if S == 0 {
		q = 527
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G9
	ma = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[141])))
	if l8 != l9 {
		goto bo
	}
	mb = m.Env.PyDict_SetItem(m, d, fs, S)
	a = m.M
	ft = mb
bp:
	if 0 <= ft {
		goto bq
	}
	q = 527
	p = n
	r = S
	s = h
	t = d
	goto c
bo:
	mc = m.Env.PyObject_SetItem(m, d, fs, S)
	a = m.M
	ft = mc
	goto bp
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto U
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	aN = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[142])))
	me = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	mf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	mg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[143])))
	T = Fn1187(m, aN+722080, md, me, mf, mg)
	a = m.M
	if T == 0 {
		q = 530
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mj = m.G9
	mk = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[144])))
	if mi != mj {
		goto br
	}
	ml = m.Env.PyDict_SetItem(m, d, fw, T)
	a = m.M
	fx = ml
bs:
	if 0 <= fx {
		goto bt
	}
	q = 530
	p = n
	r = T
	s = h
	t = d
	goto c
br:
	mm = m.Env.PyObject_SetItem(m, d, fw, T)
	a = m.M
	fx = mm
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	aO = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[145])))
	mo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[85])))
	mp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	mq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[146])))
	U = Fn1187(m, aO+722096, mn, mo, mp, mq)
	a = m.M
	if U == 0 {
		q = 539
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mt = m.G9
	mu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[147])))
	if ms != mt {
		goto bu
	}
	mv = m.Env.PyDict_SetItem(m, d, fA, U)
	a = m.M
	fB = mv
bv:
	if 0 <= fB {
		goto bw
	}
	q = 539
	p = n
	r = U
	s = h
	t = d
	goto c
bu:
	mw = m.Env.PyObject_SetItem(m, d, fA, U)
	a = m.M
	fB = mw
	goto bv
bw:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	aP = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[148])))
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[85])))
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[149])))
	V = Fn1187(m, aP+722112, mx, my, mz, mA)
	a = m.M
	if V == 0 {
		q = 546
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mD = m.G9
	mE = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[150])))
	if mC != mD {
		goto bx
	}
	mF = m.Env.PyDict_SetItem(m, d, fE, V)
	a = m.M
	fF = mF
by:
	if 0 <= fF {
		goto bz
	}
	q = 546
	p = n
	r = V
	s = h
	t = d
	goto c
bx:
	mG = m.Env.PyObject_SetItem(m, d, fE, V)
	a = m.M
	fF = mG
	goto by
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	aQ = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[151])))
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[85])))
	mJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	mK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[152])))
	W = Fn1187(m, aQ+722128, mH, mI, mJ, mK)
	a = m.M
	if W == 0 {
		q = 554
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mN = m.G9
	mO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[153])))
	if mM != mN {
		goto bA
	}
	mP = m.Env.PyDict_SetItem(m, d, fI, W)
	a = m.M
	fJ = mP
bB:
	if 0 <= fJ {
		goto bC
	}
	q = 554
	p = n
	r = W
	s = h
	t = d
	goto c
bA:
	mQ = m.Env.PyObject_SetItem(m, d, fI, W)
	a = m.M
	fJ = mQ
	goto bB
bC:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	aR = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	mS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85])))
	mT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	mU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[155])))
	X = Fn1187(m, aR+722144, mR, mS, mT, mU)
	a = m.M
	if X == 0 {
		q = 561
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mX = m.G9
	mY = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[156])))
	if mW != mX {
		goto bD
	}
	mZ = m.Env.PyDict_SetItem(m, d, fM, X)
	a = m.M
	fN = mZ
bE:
	if 0 <= fN {
		goto bF
	}
	q = 561
	p = n
	r = X
	s = h
	t = d
	goto c
bD:
	m0 = m.Env.PyObject_SetItem(m, d, fM, X)
	a = m.M
	fN = m0
	goto bE
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		goto Z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[135])))
	ag = Fn1189(m, n, m2, h, d)
	a = m.M
	if ag == 0 {
		q = a6
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	m3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	fQ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[135])))
	m6 = m.Env.PyDict_SetItem(m, m4, m5, ag)
	a = m.M
	if m6 < 0 {
		q = a6
		p = n
		r = ag
		s = h
		t = d
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto ab
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fV {
		goto ac
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	if fW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fX {
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fY
	if fY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto g
	}
	fZ = 0
	f0 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	m8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[157])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, ap)
	a = m.M
	if !(fZ <= m9) {
		bb = 1
		bc = ap
		bd = fZ
		goto aN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
ai:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh != 0 {
		goto f
	}
	ni = m.G1
	nj = m.G3
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+44633)
	a = m.M
	goto f
ak:
	gl = 0
	goto al
}
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aQ, b, T, s, U, D, V, E, W, F, X, aR, aS, G, Y int32
	var H, Z, I, aa, t, aT, aU, aV, aW, aX, ab, ac, J, K, aY, L int32
	var N, i, j, aZ, a0, a1, a2, ad, O, f, a3, a4, ae, a5, d, a6 int32
	var a7, c, n, af, ag, ah, a8, ai, a9, aj, ba, bb, k, bc, bd, o int32
	var p, ak, al, P, Q, am, an, u, e, g, v, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, w, aA, aB, aC, R, l, aD, aE, h int32
	var x, aF, aG, y, aH, aI, q, z, be, bf, bg, A, aJ, aK, B, aL int32
	var aM, C, aN, aO, aP, r int32
	var bh, bi int64
	_, _ = aV, bg
	S = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == S {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 96978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+106922, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aP = m.G1
	Fn4343(m, aP+96944, 149, aP+2051)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 96978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29282
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+106922, b+32)
	a = m.M
	goto b
z:
	q = j + 2
	goto a
A:
	q = j + 3
	goto a
B:
	q = l2 + K
	goto a
e:
	O = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[161])))
	ae = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	d = Fn4332(m, a4, b+64, ae, a5, ae)
	a = m.M
	if d == 0 {
		goto f
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[160])))
	c = Fn4333(m, d, a7)
	a = m.M
	if c == 0 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
D:
	a8 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[163])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aj == 0 {
		goto E
	}
	ba = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	k = ba
F:
	if k == 0 {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G32
	if bc == bd {
		goto H
	}
	u = b + 68
	e = 0
	g = c
	v = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ao = Fn4342(m, g, u, v)
	a = m.M
	if e == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ao == 0 {
		goto g
	}
	w = ao
I:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		l = w
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		l = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = w
m:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = l
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		r = h
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		r = h
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto d
v:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto J
	}
	J = b + 80 + l2<<2
	K = 0
K:
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if aY == 0 {
		goto B
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto K
	}
	N = l2 + L
J:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 80 + N<<2
	j = N
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ == 0 {
		q = j
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a0 != 0 {
		goto M
	}
	q = j + 1
	goto a
w:
	aW = m.G1
	aX = Fn4449(m, l3, U, b+64, b+80, l2, s, aW+96978)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto v
p:
	if l2 != 3 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	aR = m.G1
	aS = Fn4449(m, l3, U, b+64, b+80, l2, s, aR+96978)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto v
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto q
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto r
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a1 == 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a2 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto e
f:
	aC = m.G1
	Fn4343(m, aC+96944, 153, aC+2051)
	a = m.M
	R = 0
	if f == R {
		h = R
		goto n
	}
	l = R
	goto m
g:
	az = m.G1
	Fn4343(m, az+96944, 155, az+2051)
	a = m.M
	w = 0
	goto I
G:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
C:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
E:
	bb = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	k = bb
	goto F
H:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
U:
	P = 2
	Q = b + 64
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		u = Q
		e = p
		g = o
		v = P
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		u = Q
		e = p
		g = o
		v = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = Q
	e = p
	g = o
	v = P
	goto k
}
func Fn4621(m *base.Module) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kS
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[166])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[167])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[168])))
	aA = Fn4660(m, b+520, b+528, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[169]))) = aA
	if aA == 0 {
		goto a
	}
	aa = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b3
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kT
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[166])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[172])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	aB = Fn4660(m, b+512, b+528, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174]))) = aB
	if aB == 0 {
		goto a
	}
	ab = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b7
	kU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kU
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[166])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[167])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[168])))
	aC = Fn4660(m, b+504, b+528, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177]))) = aC
	if aC == 0 {
		goto a
	}
	o = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ck
	kV = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[190])))
	aD = Fn4660(m, b+496, b+528, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191]))) = aD
	if aD == 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aE
	as = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[166])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[172])))
	cq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[193])))
	aF = Fn4660(m, b+488, b+528, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[194]))) = aF
	if aF == aE {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aG
	at = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[166])))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[172])))
	ct = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[196])))
	aH = Fn4660(m, b+480, b+528, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[197]))) = aH
	if aH == aG {
		goto a
	}
	d = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cH
	kY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kY
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kZ
	aI = Fn4660(m, b+472, b+528, c4, c3, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c5
	k0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[166])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[167])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[237])))
	aJ = Fn4660(m, b+464, b+528, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[238]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = de
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[245])))
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[246])))
	k1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k1
	aK = Fn4660(m, b+456, b+528, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248]))) = aK
	if aK == 0 {
		goto a
	}
	P = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dk
	k2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[166])))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167])))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	aL = Fn4660(m, b+448, b+528, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[253]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = do
	k3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k3
	dp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[166])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[167])))
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[256])))
	aM = Fn4660(m, b+440, b+528, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[257]))) = aM
	if aM == 0 {
		goto a
	}
	ae = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ds
	k4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k4
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[166])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167])))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[259])))
	aN = Fn4660(m, b+432, b+528, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[260]))) = aN
	if aN == 0 {
		goto a
	}
	af = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dw
	k5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k5
	dx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[166])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[167])))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[256])))
	aO = Fn4660(m, b+424, b+528, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[262]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dA
	k6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k6
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[167])))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[265])))
	aP = Fn4660(m, b+416, b+528, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[266]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k7
	aQ = Fn4660(m, b+408, b+528, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274]))) = aQ
	if aQ == 0 {
		goto a
	}
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dQ
	k8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k8
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[166])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[279])))
	aR = Fn4660(m, b+400, b+528, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[280]))) = aR
	if aR == 0 {
		goto a
	}
	v = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[283])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	k9 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	aS = Fn4660(m, b+392, b+528, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286]))) = aS
	if aS == 0 {
		goto a
	}
	ah = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d4
	la = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[167])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[289])))
	aT = Fn4660(m, b+384, b+528, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[290]))) = aT
	if aT == 0 {
		goto a
	}
	s = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aU
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	lb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lb
	aV = Fn4660(m, b+376, b+528, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296]))) = aV
	if aV == 0 {
		goto a
	}
	g = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = er
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aW
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aW
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	aY = Fn4660(m, b+368, b+528, eB, eA, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309]))) = aY
	if aY == 0 {
		goto a
	}
	ai = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	ld = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ld
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[166])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[167])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[311])))
	aZ = Fn4660(m, b+360, b+528, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[312]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eG
	le = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[166])))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[167])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[314])))
	a0 = Fn4660(m, b+352, b+528, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[315]))) = a0
	if a0 == 0 {
		goto a
	}
	ak = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eK
	lf = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lf
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[166])))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[167])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[317])))
	a1 = Fn4660(m, b+344, b+528, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[318]))) = a1
	if a1 == 0 {
		goto a
	}
	al = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eO
	lg = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lg
	eP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[167])))
	eR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[320])))
	a2 = Fn4660(m, b+336, b+528, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[321]))) = a2
	if a2 == 0 {
		goto a
	}
	am = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eS
	lh = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[166])))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[167])))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[323])))
	a3 = Fn4660(m, b+328, b+528, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[324]))) = a3
	if a3 == 0 {
		goto a
	}
	an = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eW
	li = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = li
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[166])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[167])))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[326])))
	a4 = Fn4660(m, b+320, b+528, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[327]))) = a4
	if a4 == 0 {
		goto a
	}
	ao = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e0
	lj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lj
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[166])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[167])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[329])))
	a5 = Fn4660(m, b+312, b+528, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[330]))) = a5
	if a5 == 0 {
		goto a
	}
	R = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e5
	lk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[334])))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[335])))
	a6 = Fn4660(m, b+304, b+528, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[336]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fb
	ll = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ll
	fc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[166])))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[340])))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[341])))
	a7 = Fn4660(m, b+296, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[342]))) = a7
	if a7 == 0 {
		goto a
	}
	S = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	lm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lm
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[166])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[345])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[346])))
	a8 = Fn4660(m, b+288, b+528, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[347]))) = a8
	if a8 == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fp
	ln = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ln
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[166])))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[353])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[354])))
	a9 = Fn4660(m, b+280, b+528, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[355]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fw
	lo = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lo
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[361])))
	ba = Fn4660(m, b+272, b+528, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[362]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fB
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	lp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lp
	fC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[365])))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[366])))
	bc = Fn4660(m, b+264, b+528, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[367]))) = bc
	if bc == 0 {
		goto a
	}
	T = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fG
	lq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lq
	fH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[166])))
	fI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[369])))
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[370])))
	bd = Fn4660(m, b+256, b+528, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[371]))) = bd
	if bd == 0 {
		goto a
	}
	F = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fN
	lr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lr
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[166])))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[375])))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[376])))
	be = Fn4660(m, b+248, b+528, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[377]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f0
	ls = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ls
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[386])))
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[387])))
	bf = Fn4660(m, b+240, b+528, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388]))) = bf
	if bf == 0 {
		goto a
	}
	I = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	lt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[392])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[393])))
	bg = Fn4660(m, b+232, b+528, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[394]))) = bg
	if bg == 0 {
		goto a
	}
	y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gd
	lu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lu
	ge = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ge
	lv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lv
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[400])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[401])))
	bh = Fn4660(m, b+224, b+528, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[402]))) = bh
	if bh == 0 {
		goto a
	}
	U = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gj
	lw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lw
	gk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[166])))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[404])))
	gm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[405])))
	bi = Fn4660(m, b+216, b+528, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[406]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gs
	lx = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lx
	gt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[408])))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[409])))
	bj = Fn4660(m, b+208, b+528, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[410]))) = bj
	if bj == 0 {
		goto a
	}
	J = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gy
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ly
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[166])))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[414])))
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[415])))
	bk = Fn4660(m, b+200, b+528, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[416]))) = bk
	if bk == 0 {
		goto a
	}
	K = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gE
	lz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lz
	gF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[166])))
	gG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[419])))
	gH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[420])))
	bl = Fn4660(m, b+192, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[421]))) = bl
	if bl == 0 {
		goto a
	}
	w = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[424])))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[425])))
	lA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lA
	bm = Fn4660(m, b+184, b+528, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[427]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g5
	lB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lB
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	lC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lC
	bn = Fn4660(m, b+176, b+528, hc, hb, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442]))) = bn
	if bn == 0 {
		goto a
	}
	L = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hf
	lD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lD
	hg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[166])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[444])))
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[445])))
	bo = Fn4660(m, b+168, b+528, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[446]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hz
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[455])))
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[456])))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	lE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lE
	bq = Fn4660(m, b+160, b+528, hC, hB, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[458]))) = bq
	if bq == 0 {
		goto a
	}
	N = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hE
	lF = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	hF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166])))
	hG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[460])))
	hH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[461])))
	br = Fn4660(m, b+152, b+528, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[462]))) = br
	if br == 0 {
		goto a
	}
	B = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hM
	lH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[465])))
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[466])))
	bs = Fn4660(m, b+144, b+528, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[467]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hQ
	bt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bt
	lI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lI
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[469])))
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[470])))
	bu = Fn4660(m, b+136, b+528, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[471]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hU
	lJ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lJ
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[473])))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[474])))
	bv = Fn4660(m, b+128, b+528, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[475]))) = bv
	if bv == 0 {
		goto a
	}
	C = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h2
	lK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[477])))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[478])))
	bw = Fn4660(m, b+120, b+528, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[479]))) = bw
	if bw == 0 {
		goto a
	}
	e = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ir
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = lL
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = au
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[489])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[490])))
	lM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	bx = Fn4660(m, b+112, b+528, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[492]))) = bx
	if bx == 0 {
		goto a
	}
	l = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iI
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = by
	lN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lN
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[494])))
	iL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[495])))
	bz = Fn4660(m, b+104, b+528, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[496]))) = bz
	if bz == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iO
	lO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[498])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[499])))
	bA = Fn4660(m, b+96, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[500]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iY
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bB
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[504])))
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[505])))
	lP = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lP
	bC = Fn4660(m, b+88, b+528, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[507]))) = bC
	if bC == 0 {
		goto a
	}
	q = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i5
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bD
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = av
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	i7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i8
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lQ
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	ja = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[511])))
	jb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[512])))
	bE = Fn4660(m, b+80, b+528, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[513]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jd
	lR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lR
	je = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[166])))
	jf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[515])))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[516])))
	bF = Fn4660(m, b+72, b+528, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[517]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ji
	lS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	jj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166])))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[519])))
	jl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[520])))
	bG = Fn4660(m, b+64, b+528, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[521]))) = bG
	if bG == 0 {
		goto a
	}
	D = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lT
	jq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	jr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[524])))
	js = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[525])))
	bI = Fn4660(m, b+56, b+528, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[526]))) = bI
	if bI == 0 {
		goto a
	}
	z = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jy
	lU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lU
	jz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	jA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[528])))
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[529])))
	bJ = Fn4660(m, b+48, b+528, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[530]))) = bJ
	if bJ == 0 {
		goto a
	}
	k = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jN
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aw
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[539])))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[540])))
	lV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lV
	bK = Fn4660(m, b+40, b+528, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[542]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = j3
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bL
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = j6
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bM
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bL
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[548])))
	kc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[549])))
	kd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	lW = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lW
	bN = Fn4660(m, b+32, b+528, kd, kc, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[551]))) = bN
	if bN == 0 {
		goto a
	}
	f = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kv
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aq
	kw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[562])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[563])))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	lX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lX
	bO = Fn4660(m, b+24, b+528, kA, kz, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[565]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kC
	lY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lY
	kD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[166])))
	kE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[568])))
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[569])))
	bP = Fn4660(m, b+16, b+528, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[570]))) = bP
	if bP == 0 {
		goto a
	}
	n = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kH
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bQ
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kM
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bQ
	kN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kO
	lZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lZ
	kP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[573])))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[574])))
	bS = Fn4660(m, b+8, b+528, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[575]))) = bS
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
func Fn5056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k5
	op = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[577])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ + 107542
	li = m.G16
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, cJ+106922, b+48)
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
	Fn4659(m, fo+25506, 1577, fo+1823)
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
	Fn4659(m, kM+25506, cv, kM+1823)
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
	c = Fn4655(m, bq, fv, fw, fx)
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
	ll = m.G20
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fp, lm)
	a = m.M
	if ln == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	fq = Fn4666(m, dV)
	a = m.M
	if fq == 0 {
		goto ac
	}
	J = fq
	goto G
I:
	fk = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[578])))
	dV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[568])))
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
	le = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fi {
		goto bB
	}
	lf = m.G14
	*(*int32)(unsafe.Add(a, uint32(lf))) = fi + 1
bB:
	fj = m.G14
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
	k7 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, l2, dR, k6+25533)
	a = m.M
	if k7 < 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fc != 0 {
		dT = fc
		goto bC
	}
	k8 = m.G14
	fd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fd {
		goto bD
	}
	k9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k9))) = fd + 1
bD:
	fe = m.G14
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH + 107542
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, cH+106922, b+80)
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
	lr = m.G14
	ls = m.G26
	fE = base.B2i32(I == ls) | (base.B2i32(I == lr) | base.B2i32(I == lq))
	if fE != 1 {
		goto bI
	}
	lt = m.G26
	fH = base.B2i32(I == lt)
bJ:
	if fH == 0 {
		d = c
		goto d
	}
	lu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[250])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[448])))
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
	fL = Fn4941(m, c, aa)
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
	fO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[579])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[580])))
	lD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lD)+64))
	if fR == 0 {
		goto bU
	}
	dZ = 1584
	lE = m.G1
	lF = m.Env.Py_EnterRecursiveCall(m, lE+14230)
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
	lI = m.G24
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+53211)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[454])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[448])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[578])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[581])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[582])))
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
	lY = m.G20
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, f9, lZ)
	a = m.M
	if l4 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn4666(m, d1)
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
	l9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[578])))
	d3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[583])))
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
	mb = m.G20
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gn, mc)
	a = m.M
	if md == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	gp = Fn4666(m, d3)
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
	mg = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[578])))
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[584])))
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
	mi = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gz, mj)
	a = m.M
	if mk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gA = Fn4666(m, d6)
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
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[501])))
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
	Fn4616(m, bQ)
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
	Fn4616(m, bO)
	a = m.M
	Fn4616(m, bP)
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
	ol = Fn4931(m)
	a = m.M
	if ol != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jI = m.G1
	if ak != 0 {
		goto cp
	}
	jJ = 29282
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI + jJ
	om = m.G34
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jI+55781, b+32)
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
	ix = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[250])))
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
	hU = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[555])))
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
	ni = m.G26
	if j == ni {
		goto aP
	}
	nj = m.G14
	if j == nj {
		goto aP
	}
	nk = m.G5
	if j != nk {
		goto cx
	}
aP:
	nl = m.G26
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
	nm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[586])))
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
	no = m.G14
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
	ib = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[586])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[587])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[588])))
	if gH < 1 {
		goto aT
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if mp != 16 {
		goto aT
	}
	gI = m.G1
	gJ = gH + -1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[588]))) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(gI+946612+gJ<<2)+uint32(_consts[589])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[590])))
	mu = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[330])))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[167])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[591])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[592])))
	w = Fn4943(m, mt, ms+2574, mu, ae, mv, mw, mx)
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
	Fn4676(m, w)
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
	mC = m.G26
	if x == mC {
		goto aX
	}
	mD = m.G14
	if x == mD {
		goto aX
	}
	mE = m.G5
	if x != mE {
		goto cK
	}
aX:
	mF = m.G26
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
	mB = Fn4679(m, w, mA, b+112, d9)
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
	Fn4659(m, gT+34941, cO, gT+1823)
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
	mG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[578])))
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[593])))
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
	mL = m.G11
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
	mM = m.G33
	mN = m.G11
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
	mI = m.G20
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, g8, mJ)
	a = m.M
	if mK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	g9 = Fn4666(m, ea)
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
		mQ = m.G33
		mR = m.G11
		mS = Fn4973(m, mR, mQ)
		a = m.M
		U = mS
		goto a1
	}
cQ:
	mT = m.G33
	mU = m.G11
	mV = Fn4974(m, mU, mT)
	a = m.M
	U = mV
	goto a1
cO:
	mW = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[501])))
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
	q = Fn4655(m, bB, hl, hm, hn)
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
	m2 = m.G11
	if hw == m2 {
		goto cW
	}
	m3 = m.G13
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
	m7 = m.G11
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
	Fn4616(m, el)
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
	Fn4616(m, af)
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
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn4694(m, hI, na)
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[594])))
	bG = Fn4697(m, ai, nu, id)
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
	nv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[586])))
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
	nx = m.G26
	if z == nx {
		goto bf
	}
	ny = m.G14
	if z == ny {
		goto bf
	}
	nz = m.G5
	if z != nz {
		goto de
	}
bf:
	nA = m.G26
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
	nF = m.G26
	iA = base.B2i32(I == nF)
dg:
	if iA == 0 {
		i = r
		goto bg
	}
	nG = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[579])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[586])))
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
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[580])))
	iE = Fn4697(m, aj, nL, iD)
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
	nO = m.G14
	nP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[250])))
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
	Fn4616(m, jp)
	a = m.M
	Fn4616(m, jo)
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
	nY = m.G13
	if iV == nY {
		goto dA
	}
	nZ = m.G11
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
	n2 = m.G34
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, n1+107006, b)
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
	i3 = 29282
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + i3
	n5 = m.G34
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, i2+55781, b+16)
	a = m.M
	c6 = ew
	goto t
dK:
	i3 = 107542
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
	oa = Fn4934(m, n9, 2)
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
	jx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[250])))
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
	ok = Fn4952(m, g, Y)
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
	jJ = 107542
	goto cq
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jK, b, dM, jL, bB, dN, cw, dO, cx, dP, cy, jM, jN, cz, dQ, cA int32
	var dR, bC, jO, jP, jQ, cB, jR, jS, dS, cC, cD, dT, jT, dU, dV, cE int32
	var ap, aq, jU, jV, jW, jX, dW, p, g, bD, dX, jY, cF, jZ, aR, dY int32
	var dZ, j0, j1, j2, d0, v, j3, j4, cG, cH, d1, d2, d3, d4, d5, aS int32
	var ar, d6, d7, i, d8, d9, ea, eb, ec, ed, j5, cI, j6, aT, ee, ef int32
	var j7, j8, j9, eg, w, eh, ka, cJ, kb, aU, ei, ej, kc, kd, ke, ek int32
	var as, kf, kg, h, el, em, en, eo, ep, eq, er, kh, cK, ki, aV, es int32
	var et, kj, kk, kl, eu, J, ev, km, bE, ew, kn, ex, ko, ey, kp, kq int32
	var ae, ez, eA, kr, cL, ks, aW, eB, eC, kt, ku, kv, eD, at, kw, eE int32
	var eF, eG, eH, eI, kx, ky, au, c, eJ, eK, eL, kz, kA, eM, eN, bF int32
	var eO, kB, cM, bG, eP, kC, cN, bH, eQ, kD, eR, bI, eS, eT, aX, kE int32
	var kF, kG, kH, cO, eU, eV, eW, kI, kJ, kK, bJ, eX, bK, eY, bL, eZ int32
	var bM, e0, cP, f, bN, bO, cQ, kL, kM, aY, av, cR, kN, e1, af, kO int32
	var aw, kP, aZ, e2, kQ, kR, e3, e4, d, x, j, k, e5, e6, e7, kS int32
	var cS, kT, a0, e8, e9, kU, kV, kW, fa, y, kX, fb, kY, fc, kZ, k0 int32
	var ag, fd, fe, ff, fg, fh, fi, fj, fk, fl, t, fm, cT, cU, fn, fo int32
	var cV, a1, k1, k2, z, fp, A, k3, k4, ax, fq, k5, fr, fs, ft, k6 int32
	var fu, fv, fw, fx, k7, fy, k8, fz, k9, la, q, a2, fA, lb, lc, bP int32
	var e, fB, cW, fC, fD, fE, fF, ld, le, fG, fH, bQ, fI, lf, fJ, cX int32
	var fK, fL, a3, lg, lh, li, lj, cY, fM, fN, lk, ll, lm, bR, fO, cZ int32
	var fP, fQ, fR, c0, a4, a5, fS, fT, l, fU, fV, ln, c1, ah, a6, fW int32
	var lo, lp, fX, fY, fZ, f0, f1, ay, az, f2, f3, f4, B, a7, C, a8 int32
	var D, f5, lq, c2, lr, a9, f6, f7, ls, lt, lu, f8, E, lv, f9, lw int32
	var ga, lx, ly, ai, gb, c3, gc, gd, ge, gf, gg, gh, gi, gj, lz, lA int32
	var bS, n, gk, gl, c4, lB, ba, lC, lD, c5, lE, lF, lG, F, lH, lI int32
	var lJ, lK, lL, c6, gm, gn, gp, lM, bb, gq, gr, c7, lN, lO, K, lP int32
	var lQ, c8, c9, gs, gt, gu, gv, gw, bc, da, gx, u, gy, gz, db, lR int32
	var lS, lT, lU, gA, gB, gC, gD, gE, gF, lV, lW, gG, lX, lY, lZ, aj int32
	var gH, gI, l4, l5, l6, gJ, gK, dc, gL, gM, gN, aA, bT, gO, r, gP int32
	var dd, de, gQ, gR, gS, gT, gU, gV, bU, bV, gW, aB, aC, aD, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, l7, g9, ha, l8, l9, ma int32
	var bW, hb, bX, bY, bZ, L, N, O, P, Q, df, hc, hd, mb, dg, mc int32
	var bd, he, hf, md, me, mf, hg, o, hh, mg, dh, mh, be, hi, hj, mi int32
	var mj, mk, hk, aE, ml, mm, di, dj, hl, hm, hn, ho, bf, aF, hp, hq int32
	var hr, b0, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, dk, dl, dm int32
	var bg, bh, bi, bj, bk, hD, b1, b2, b3, b4, hE, hF, mn, mo, mp, mq int32
	var mr, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, dn, hT int32
	var do, dp, hU, hV, hW, hX, hY, hZ, h0, dq, dr, ds, dt, du, bl, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ak, R, S, al, bm, am, T int32
	var an, ao, U, V, aG, b5, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, G, dv, ms, in, io, dw, ip, bn, iq, dx, ir, H, I, dy, is int32
	var mt, dz, mu, bo, it, iu, mv, mw, mx, iv, s, iw, my, dA, mz, bp int32
	var ix, iy, mA, mB, mC, iz, aH, mD, mE, dB, dC, iA, iB, iC, iD, bq int32
	var aI, iE, iF, iG, b6, iH, iI, iJ, iK, iL, iM, iN, iO, iP, b7, iQ int32
	var iR, iS, iT, iU, iV, aJ, b8, b9, mF, mG, ca, iW, iX, iY, iZ, i0 int32
	var i1, dD, cb, cc, i2, cd, i3, i4, i5, i6, i7, i8, ce, i9, ja, jb int32
	var cf, jc, jd, je, cg, jf, jg, jh, ji, br, bs, bt, bu, bv, bw, bx int32
	var jj, ch, ci, by, cj, ck, cl, cm, cn, co, cp, cq, jk, jl, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, W, X, Y, Z, aa, ab, ac, jm, aK, aL int32
	var aM, aN, aO, aP, aQ, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, ad, cr, jB, jC, cs, jD, jE, bz, ct, mH, mI, mJ, cu int32
	var jF, jG, cv, jH, jI, jJ, bA int32
	var mK int64
	_, _, _, _, _, _, _, _, _ = jQ, kH, kK, lj, lm, ma, mr, mG, mJ
	jK = m.G0
	b = jK - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dM = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jL
	mK = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mK
	if l3 == 0 {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto h
	}
	if bB == 0 {
		goto ah
	}
	dN = l1 + l2<<2
	switch l2 {
	case 0:
		goto by
	case 1:
		goto ai
	case 2:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC + 29282
	jO = m.G16
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, bC+106922, b+96)
	a = m.M
i:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cv == 0 {
		goto x
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jH {
		goto x
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jI
	if jI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
x:
	jJ = m.G1
	Fn6255(m, jJ+27296, 2058, jJ+2714)
	a = m.M
	bA = 0
j:
	m.G0 = b + 192
	return bA
h:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cu == 0 {
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jF {
		goto i
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jG
	if jG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct + 29282
	mH = m.G16
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, ct+106922, b+128)
	a = m.M
	goto h
bB:
	bz = ap + 2
	goto d
bC:
	bz = ap + 3
	goto d
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bD
	dX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[598])))
	cF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[599])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cF, jZ)
	a = m.M
	if aR == bD {
		goto bD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dY {
		v = aR
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dY + 1
	v = aR
aj:
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j4 = m.G32
	if j3 == j4 {
		goto bE
	}
	d5 = b + 164
	aS = v
	ar = 0
	d6 = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ar
	d7 = 0
	i = Fn6235(m, aS, d5, d6, d7)
	a = m.M
	if ar == d7 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d9
	if d9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	ea = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ea {
		goto ak
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eb
	if eb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ak:
	if i == 0 {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
bG:
	ed = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[598])))
	cI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[600])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cI, j6)
	a = m.M
	if aT == 0 {
		goto bH
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ee {
		w = aT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ee + 1
	w = aT
al:
	eh = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[598])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[601])))
	kb = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cJ, kb)
	a = m.M
	if aU == 0 {
		goto bI
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		as = aU
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ei + 1
	as = aU
am:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	h = m.Env.PyObject_VectorcallMethod(m, kg, b+160, int32(-2147483645), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto ao
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		goto ap
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	if h != 0 {
		goto bJ
	}
	ji = 2060
bK:
	br = 0
	bs = br
	bt = br
	bu = ji
	bv = br
	bw = br
	bx = br
l:
	jj = m.G1
	Fn6255(m, jj+27296, bu, jj+2714)
	a = m.M
	aK = bs
	aL = h
	aM = 0
	aN = bt
	aO = bv
	aP = bw
	aQ = bx
aq:
	jn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jn {
		goto ar
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jo
	if jo != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if aL == 0 {
		goto A
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto A
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aN == 0 {
		goto B
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jr {
		goto B
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = js
	if js != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	if aK == 0 {
		goto C
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jt {
		goto C
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ju
	if ju != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if aP == 0 {
		goto D
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jv {
		goto D
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jw
	if jw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	if aQ == 0 {
		goto E
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jx {
		goto E
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jy
	if jy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if aO == 0 {
		ad = aM
		goto m
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jz {
		ad = aM
		goto m
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jA
	if jA != 0 {
		ad = aM
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ad = aM
m:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cr == 0 {
		goto F
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jB {
		goto F
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jC
	if jC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs == 0 {
		bA = ad
		goto j
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jD {
		bA = ad
		goto j
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jE
	if jE != 0 {
		bA = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bA = ad
	goto j
as:
	dS = (2 - l2) & 3
	if dS == 0 {
		cE = l2
		goto bL
	}
	cC = l2
	cD = b + 152 + l2<<2
	dT = dS
bM:
	jT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if jT == 0 {
		bz = cC
		goto d
	}
	dU = cC + 1
	dV = dT + -1
	if dV != 0 {
		cC = dU
		cD = cD + 4
		dT = dV
		goto bM
	}
	cE = dU
bL:
	if uint32(l2+1) < 3 {
		goto k
	}
	ap = cE
	aq = b + 152 + cE<<2
bN:
	jU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if jU == 0 {
		bz = ap
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if jV != 0 {
		goto bO
	}
	bz = ap + 1
	goto d
by:
	cB = 0
	jR = m.G1
	jS = Fn6687(m, l3, dN, b+160, cB, b+152, l2, bB, jR+27520, cB)
	a = m.M
	if jS < cB {
		goto h
	}
	goto as
ah:
	if l2 != 2 {
		goto bA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dR + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cA
	goto k
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dP {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dP + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = 0
	jM = m.G1
	jN = Fn6687(m, l3, dN, b+160, cy, b+152, l2, bB, jM+27520, cy)
	a = m.M
	if jN < cy {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto as
bz:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dO {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dO + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	goto ai
bO:
	jW = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if jW == 0 {
		goto bB
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if jX == 0 {
		goto bC
	}
	dW = ap + 4
	if dW != 2 {
		ap = dW
		aq = aq + 16
		goto bN
	}
	goto k
a:
	jm = m.G1
	Fn6255(m, jm+27296, X, jm+2714)
	a = m.M
	aK = W
	aL = Y
	aM = 0
	aN = Z
	aO = aa
	aP = ab
	aQ = ac
	goto aq
G:
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	W = dE
	X = dG
	Y = dH
	Z = dI
	aa = dJ
	ab = dK
	ac = dL
	goto a
at:
	jk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jk {
		W = cj
		X = cl
		Y = cm
		Z = cn
		aa = co
		ab = cp
		ac = cq
		goto a
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jl
	if jl != 0 {
		W = cj
		X = cl
		Y = cm
		Z = cn
		aa = co
		ab = cp
		ac = cq
		goto a
	}
	dE = cj
	dF = ck
	dG = cl
	dH = cm
	dI = cn
	dJ = co
	dK = cp
	dL = cq
	goto G
n:
	by = 0
	cj = by
	ck = i
	cl = ch
	cm = ci
	cn = by
	co = by
	cp = by
	cq = by
	goto at
au:
	ch = 2061
	ci = 0
	goto n
av:
	ji = 2063
	goto bK
e:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b5
	if R == b5 {
		goto H
	}
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto H
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if V == 0 {
		goto I
	}
	id = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < id {
		goto I
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ie
	if ie != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if S == 0 {
		goto J
	}
	ig = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ig {
		goto J
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ih
	if ih != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	if T == 0 {
		goto K
	}
	ii = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ii {
		goto K
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ij
	if ij != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	if U == 0 {
		goto L
	}
	ik = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ik {
		goto L
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = il
	if il != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	im = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	G = *(*int32)(unsafe.Add(a, uint32(im)))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(im))) = dv
	if G == dv {
		goto bT
	}
	ms = m.G5
	if G != ms {
		goto bU
	}
bT:
	if G == 0 {
		goto M
	}
	in = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < in {
		goto M
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = io
	if io != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	ir = 0
	H = ir
	I = ir
	dy = dv
bV:
	Fn6697(m, aG, b+188, b+184, b+180)
	a = m.M
	is = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[598])))
	dz = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[603])))
	mu = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mt, dz, mu)
	a = m.M
	if bo == 0 {
		goto bW
	}
	it = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < it {
		s = bo
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = it + 1
	s = bo
aw:
	iw = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[598])))
	dA = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[600])))
	mz = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, my, dA, mz)
	a = m.M
	if bp == 0 {
		goto bX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ix {
		aH = bp
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ix + 1
	aH = bp
ax:
	mD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mE = m.G32
	if mD == mE {
		goto bY
	}
	bq = s
	aI = 0
	iE = b + 160 | 4
	iF = -2147483645
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aI
	iG = 0
	b6 = Fn6235(m, bq, iE, iF, iG)
	a = m.M
	if aI == iG {
		goto N
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iH {
		goto N
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iI
	if iI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	iJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iJ {
		goto ay
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iK
	if iK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ay:
	iL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iL {
		goto az
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iM
	if iM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
az:
	if b6 == 0 {
		goto O
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iN {
		goto aA
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iO
	if iO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aA:
	iP = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = dy
	if b7 == 0 {
		goto P
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iQ {
		goto P
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iR
	if iR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	if H == 0 {
		goto Q
	}
	iS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iS {
		goto Q
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iT
	if iT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	iU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iU {
		goto R
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iV
	if iV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b9 == 0 {
		goto aB
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if mF == aJ {
		goto aB
	}
	mG = m.Env.PyException_SetTraceback(m, b9, aJ)
	a = m.M
aB:
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = b9
	if ca == 0 {
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iW {
		goto S
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX
	if iX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
S:
	if b8 == 0 {
		goto T
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iY {
		goto T
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iZ
	if iZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	if aJ == 0 {
		goto U
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i0 {
		goto U
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i1
	if i1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	bs = ak
	bt = al
	bu = bm
	bv = am
	bw = an
	bx = ao
	goto l
aC:
	ak = h1
	R = h2
	S = h3
	al = 0
	bm = h4
	am = h5
	T = h6
	an = h7
	ao = h8
	U = h9
	V = ia
	goto e
V:
	bl = 0
	h1 = bl
	h2 = dq
	h3 = dr
	h4 = ds
	h5 = bl
	h6 = dt
	h7 = bl
	h8 = bl
	h9 = bl
	ia = du
	goto aC
aD:
	dq = hX
	dr = 0
	ds = hY
	dt = hZ
	du = h0
	goto V
aE:
	hX = hU
	hY = hV
	hZ = hW
	h0 = 0
	goto aD
W:
	hU = 0
	hV = do
	hW = dp
	goto aE
aF:
	do = hT
	dp = 0
	goto W
aG:
	hU = ae
	hV = ez
	hW = 0
	goto aE
aH:
	dn = 0
	ak = dn
	R = hM
	S = hN
	al = c
	bm = hO
	am = hP
	T = hQ
	an = dn
	ao = dn
	U = hR
	V = hS
	goto e
aI:
	hL = 0
	hM = hG
	hN = hH
	hO = hI
	hP = hL
	hQ = hJ
	hR = hL
	hS = hK
	goto aH
o:
	hE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hE {
		goto aJ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hF
	if hF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	mn = Fn6738(m)
	a = m.M
	if mn != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	mo = m.G1
	mp = m.G34
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, mo+55781, b+32)
	a = m.M
b0:
	hG = b2
	hH = 0
	hI = cP
	hJ = av
	hK = b4
	goto aI
f:
	hD = 0
	ak = d
	R = bg
	S = bh
	al = c
	bm = bi
	am = hD
	T = bj
	an = j
	ao = k
	U = hD
	V = bk
	goto e
X:
	dm = 0
	bg = dm
	bh = dm
	bi = dk
	bj = dl
	bk = dm
	goto f
aK:
	dk = 2068
	dl = au
	goto X
aL:
	*(*int32)(unsafe.Add(a, uint32(df)+20)) = hc
	hd = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[598])))
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[603])))
	mc = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mb, dg, mc)
	a = m.M
	if bd == 0 {
		goto b1
	}
	he = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < he {
		o = bd
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = he + 1
	o = bd
aM:
	hh = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[598])))
	dh = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[600])))
	mh = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mg, dh, mh)
	a = m.M
	if be == 0 {
		goto b2
	}
	hi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hi {
		aE = be
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hi + 1
	aE = be
aN:
	ml = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mm = m.G32
	if ml == mm {
		goto b3
	}
	bf = o
	aF = 0
	hp = b + 160 | 4
	hq = -2147483645
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	hr = 0
	b0 = Fn6235(m, bf, hp, hq, hr)
	a = m.M
	if aF == hr {
		goto Y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hs {
		goto Y
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ht
	if ht != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	hu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hu {
		goto aO
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hv
	if hv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	hw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hw {
		goto aP
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hx
	if hx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aP:
	if b0 != 0 {
		goto b5
	}
	bs = L
	bt = N
	bu = 2087
	bv = O
	bw = P
	bx = Q
	goto l
p:
	bg = bX
	bh = t
	bi = cV
	bj = bY
	bk = bZ
	goto f
q:
	hb = 0
	dq = hb
	dr = e
	ds = a2
	dt = bW
	du = hb
	goto V
aQ:
	g7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	l7 = Fn6738(m)
	a = m.M
	if l7 != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g6
	g9 = m.G1
	if ah != 0 {
		goto b7
	}
	ha = 29282
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9 + ha
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, g9+55781, b+80)
	a = m.M
b6:
	hX = 0
	hY = a2
	hZ = 0
	h0 = ah
	goto aD
aS:
	ak = B
	R = g1
	S = g2
	al = a7
	bm = g3
	am = D
	T = g4
	an = C
	ao = a8
	U = 0
	V = g5
	goto e
aT:
	g1 = gX
	g2 = 0
	g3 = gY
	g4 = gZ
	g5 = g0
	goto aS
b:
	gX = aB
	gY = aC
	gZ = aD
	g0 = 0
	goto aT
aU:
	gW = 0
	aB = gW
	aC = 2080
	aD = gW
	goto b
r:
	aB = 0
	aC = bU
	aD = bV
	goto b
aV:
	gX = gT
	gY = gU
	gZ = 0
	g0 = gV
	goto aT
z:
	gS = m.G1
	Fn6255(m, gS+27296, 2059, gS+2714)
	a = m.M
	ad = 0
	goto m
bD:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto b9
	}
	j0 = m.G20
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, dZ, j1)
	a = m.M
	if j2 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	d0 = Fn6258(m, cF)
	a = m.M
	if d0 == 0 {
		goto z
	}
	v = d0
	goto aj
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < d1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = d1 + 1
ca:
	d2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d2 + 1
cb:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto aW
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	d5 = b + 160
	aS = cG
	ar = cH
	d6 = 2
	goto bF
bH:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cc
	}
	j7 = m.G20
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ef, j8)
	a = m.M
	if j9 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eg = Fn6258(m, cI)
	a = m.M
	if eg == 0 {
		goto au
	}
	w = eg
	goto al
aX:
	dd = 2061
	de = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gQ {
		ch = dd
		ci = de
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gR
	if gR != 0 {
		ch = dd
		ci = de
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ch = dd
	ci = de
	goto n
bI:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto cd
	}
	kc = m.G20
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, ej, kd)
	a = m.M
	if ke == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ek = Fn6258(m, cJ)
	a = m.M
	if ek == 0 {
		goto aX
	}
	as = ek
	goto am
bJ:
	er = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[598])))
	cK = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[600])))
	ki = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cK, ki)
	a = m.M
	if aV == 0 {
		goto ce
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		J = aV
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = es + 1
	J = aV
aY:
	ev = 0
	km = m.Env.PyObject_SetItem(m, i, J, g)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if km < ev {
		goto cf
	}
	if 1073741823 < bE {
		goto aZ
	}
	ew = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ew
	if ew != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aZ:
	kn = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[604])))
	ko = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ey == 0 {
		goto cg
	}
	kp = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, g, ex)
	a = m.M
	ae = kp
ch:
	ez = 2065
	if ae == 0 {
		hT = ez
		goto aF
	}
	eA = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[598])))
	cL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[605])))
	ks = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cL, ks)
	a = m.M
	if aW == 0 {
		goto ci
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eB {
		at = aW
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eB + 1
	at = aW
a0:
	kw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto a1
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	eG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eG {
		goto a2
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eH
	if eH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a2:
	if kw != at {
		goto cj
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eI + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	au = 0
	c = m.Env.PyObject_VectorcallMethod(m, ky, b+160, int32(-2147483646), au)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto a3
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a3:
	if c != 0 {
		goto cl
	}
	do = 2066
	dp = au
	goto W
ce:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cm
	}
	kj = m.G20
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, et, kk)
	a = m.M
	if kl == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eu = Fn6258(m, cK)
	a = m.M
	if eu == 0 {
		goto av
	}
	J = eu
	goto aY
cf:
	if bE <= 1073741823 {
		goto cn
	}
	bT = 0
	W = bT
	X = 2063
	Y = h
	Z = bT
	aa = ev
	ab = bT
	ac = bT
	goto a
cg:
	kq = m.Env.PyObject_GetAttr(m, g, ex)
	a = m.M
	ae = kq
	goto ch
ci:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto co
	}
	kt = m.G20
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, eC, ku)
	a = m.M
	if kv == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	eD = Fn6258(m, cL)
	a = m.M
	if eD == 0 {
		goto aG
	}
	at = eD
	goto a0
cp:
	aA = 0
	h1 = ay
	h2 = aA
	h3 = aA
	h4 = 2077
	h5 = aA
	h6 = f2
	h7 = az
	h8 = aA
	h9 = aA
	ia = aA
	goto aC
s:
	f5 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[598])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[607])))
	lr = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c2, lr)
	a = m.M
	if a9 == 0 {
		goto cq
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f6 {
		E = a9
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f6 + 1
	E = a9
a4:
	lv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[608])))
	lw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if ga == 0 {
		goto cr
	}
	lx = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, E, f9)
	a = m.M
	ai = lx
cs:
	gb = 2080
	if ai != 0 {
		goto ct
	}
	c3 = 0
	g1 = c3
	g2 = E
	g3 = gb
	g4 = c3
	g5 = c3
	goto aS
cj:
	k7 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[604])))
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fz == 0 {
		goto cu
	}
	k9 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, g, fy)
	a = m.M
	q = k9
cv:
	a2 = 2076
	if q == 0 {
		hT = a2
		goto aF
	}
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fA + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	bP = 0
	e = m.Env.PyObject_VectorcallMethod(m, lc, b+160, int32(-2147483646), bP)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto Z
	}
	cW = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		fD = cW
		goto cx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fC {
		goto Z
	}
	fD = fC
cx:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if e == 0 {
		do = a2
		dp = bP
		goto W
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ld = m.G13
	if fF == ld {
		goto cy
	}
	le = m.G11
	if fF != le {
		goto cz
	}
	fG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fG != 2 {
		a3 = fG
		goto a5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fI {
		fJ = fH
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fI + 1
	lf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fJ = lf
cA:
	cX = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if fK <= 1073741823 {
		fQ = bQ
		fR = fK
		c0 = cX
		goto a6
	}
	a4 = bQ
	a5 = cX
a7:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fS {
		ay = a4
		az = a5
		goto t
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	if fT == 0 {
		fZ = a4
		f0 = e
		f1 = a5
		goto a8
	}
	ay = a4
	az = a5
t:
	f2 = 0
	f3 = m.Env.PyDict_New(m)
	a = m.M
	if f3 == f2 {
		goto cp
	}
	f4 = 0
	B = ay
	a7 = f4
	C = az
	a8 = f4
	D = f3
	goto s
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = m.G13
	if eL == kz {
		goto cB
	}
	kA = m.G11
	if eL != kA {
		goto cC
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eM != 4 {
		aX = eM
		goto a9
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eO {
		cM = eN
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eO + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = kB
cD:
	bG = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eP {
		cN = cM
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eP + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = kC
cE:
	bH = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eQ {
		eR = cN
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eQ + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = kD
cF:
	bI = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eS {
		d = bF
		x = bH
		j = bG
		k = bI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eS + 1
	d = bF
	x = bH
	j = bG
	k = bI
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto ba
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ba:
	e7 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[598])))
	cS = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[607])))
	kT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cS, kT)
	a = m.M
	if a0 == 0 {
		goto cG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e8 {
		y = a0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e8 + 1
	y = a0
bb:
	kX = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[610])))
	kY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fc == 0 {
		goto cH
	}
	kZ = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, y, fb)
	a = m.M
	ag = kZ
cI:
	fd = 2068
	if ag != 0 {
		goto cJ
	}
	fe = 0
	bg = fe
	bh = y
	bi = fd
	bj = au
	bk = fe
	goto f
cK:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(kM)+112))
	av = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if av != 0 {
		goto cL
	}
	cR = 0
	b1 = kL + 29282
	b2 = cR
	b3 = cR
	b4 = cR
	goto o
u:
	cQ = 0
	hG = cQ
	hH = cQ
	hI = bN
	hJ = bO
	hK = cQ
	goto aI
cC:
	cP = 2067
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto cK
	}
	bN = cP
	bO = au
	goto u
cM:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eX {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eX + 1
cN:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eY + 1
cO:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eZ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eZ + 1
cP:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e0 {
		d = bJ
		x = bL
		j = bK
		k = bM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = e0 + 1
	d = bJ
	x = bL
	j = bK
	k = bM
	goto c
a9:
	if aX < 5 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	kE = m.G1
	kF = m.G34
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, kE+107006, b)
	a = m.M
	bN = 2067
	bO = au
	goto u
cB:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eT == 4 {
		goto cM
	}
	aX = eT
	goto a9
cQ:
	cO = 0
	eU = 2067
	if aX < cO {
		bN = eU
		bO = cO
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	eV = m.G1
	if aX == 1 {
		goto cR
	}
	eW = 29282
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eV + eW
	kI = m.G34
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, eV+55781, b+16)
	a = m.M
	bN = eU
	bO = cO
	goto u
cR:
	eW = 107542
	goto cS
cL:
	kN = m.G1
	e1 = 0
	af = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if af == 0 {
		b1 = kN + 107542
		b2 = 0
		b3 = 1
		b4 = e1
		goto o
	}
	kO = m.G1
	aw = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aw == 0 {
		b1 = kO + 29282
		b2 = af
		b3 = 2
		b4 = e1
		goto o
	}
	kP = m.G1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aZ == 0 {
		b1 = kP + 29282
		b2 = af
		b3 = 3
		b4 = aw
		goto o
	}
	e2 = 0
	kQ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	kR = Fn6741(m, kQ, 4)
	a = m.M
	if !(e2 <= kR) {
		hM = af
		hN = aZ
		hO = cP
		hP = e2
		hQ = av
		hR = f
		hS = aw
		goto aH
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		d = av
		x = aw
		j = af
		k = aZ
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e4
	if e4 != 0 {
		d = av
		x = aw
		j = af
		k = aZ
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = av
	x = aw
	j = af
	k = aZ
	goto c
cG:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cT
	}
	kU = m.G20
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, e9, kV)
	a = m.M
	if kW == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fa = Fn6258(m, cS)
	a = m.M
	if fa == 0 {
		goto aK
	}
	y = fa
	goto bb
cH:
	k0 = m.Env.PyObject_GetAttr(m, y, fb)
	a = m.M
	ag = k0
	goto cI
cJ:
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto bc
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bc:
	fh = 0
	fi = Fn6847(m, d, ag)
	a = m.M
	if !(fh <= fi) {
		fj = 0
		bg = fj
		bh = fj
		bi = fd
		bj = fh
		bk = ag
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto bd
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bd:
	t = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		goto cU
	}
	fm = 2069
	cT = 0
	if t == cT {
		dk = fm
		dl = cT
		goto X
	}
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU != 0 {
		goto cV
	}
	fn = 0
	bg = fn
	bh = fn
	bi = fm
	bj = cT
	bk = t
	goto f
cU:
	cV = 2072
	a1 = 0
	if t == a1 {
		dk = cV
		dl = a1
		goto X
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[611])))
	z = Fn6228(m, k2)
	a = m.M
	if z != 0 {
		goto cW
	}
	fp = 0
	bX = fp
	bY = a1
	bZ = fp
	goto p
cV:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = d
	L = d
	N = c
	O = 0
	P = j
	Q = k
	df = cU
	hc = t
	goto aL
cW:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		bX = 0
		bY = a1
		bZ = z
		goto p
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[612])))
	ax = Fn6228(m, k4)
	a = m.M
	if ax == 0 {
		bX = A
		bY = a1
		bZ = z
		goto p
	}
	fq = 0
	k5 = m.Env.PyDict_SetItem(m, A, ax, c)
	a = m.M
	if !(fq <= k5) {
		ak = d
		R = A
		S = t
		al = c
		bm = cV
		am = 0
		T = ax
		an = j
		ao = k
		U = fq
		V = z
		goto e
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fr {
		goto be
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fs
	if fs != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
be:
	ft = 0
	k6 = m.Env.PyDict_SetItem(m, t, z, A)
	a = m.M
	if k6 < ft {
		bX = A
		bY = ft
		bZ = z
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fu {
		goto bf
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fv
	if fv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bf:
	fw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fw {
		B = d
		a7 = c
		C = j
		a8 = k
		D = t
		goto s
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fx
	if fx != 0 {
		B = d
		a7 = c
		C = j
		a8 = k
		D = t
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = d
	a7 = c
	C = j
	a8 = k
	D = t
	goto s
cu:
	la = m.Env.PyObject_GetAttr(m, g, fy)
	a = m.M
	q = la
	goto cv
a8:
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	ay = fZ
	az = f1
	goto t
cz:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		bW = bP
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fU {
		goto bg
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fV
	if fV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	ln = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	ah = m.T0[c1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ah != 0 {
		goto cY
	}
	g6 = 0
	goto aQ
a6:
	*(*int32)(unsafe.Add(a, uint32(c0))) = fR + 1
	a4 = fQ
	a5 = c0
	goto a7
cZ:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fO {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fO + 1
c0:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741824 <= fP {
		a4 = bR
		a5 = cZ
		goto a7
	}
	fQ = bR
	fR = fP
	c0 = cZ
	goto a6
a5:
	if a3 < 3 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lg = m.G1
	lh = m.G34
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+107006, b+48)
	a = m.M
	bW = bP
	goto q
cy:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL == 2 {
		goto cZ
	}
	a3 = fL
	goto a5
c1:
	cY = 0
	if a3 < cY {
		bW = cY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	fM = m.G1
	if a3 == 1 {
		goto c2
	}
	fN = 29282
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM + fN
	lk = m.G34
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, fM+55781, b+64)
	a = m.M
	bW = cY
	goto q
c2:
	fN = 107542
	goto c3
cY:
	a6 = m.T0[c1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if a6 == 0 {
		g6 = 1
		goto aQ
	}
	fW = 0
	lo = m.T0[c1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lp = Fn6741(m, lo, 2)
	a = m.M
	if !(fW <= lp) {
		dq = a6
		dr = fW
		ds = a2
		dt = l
		du = ah
		goto V
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fX {
		ay = ah
		az = a6
		goto t
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fY
	if fY != 0 {
		ay = ah
		az = a6
		goto t
	}
	fZ = ah
	f0 = l
	f1 = a6
	goto a8
cq:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto c4
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, f7, lt)
	a = m.M
	if lu == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	f8 = Fn6258(m, c2)
	a = m.M
	if f8 == 0 {
		goto aU
	}
	E = f8
	goto a4
cr:
	ly = m.Env.PyObject_GetAttr(m, E, f9)
	a = m.M
	ai = ly
	goto cs
ct:
	gc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gc {
		goto bh
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	ge = 0
	gf = Fn6847(m, B, ai)
	a = m.M
	if gf < ge {
		aB = ai
		aC = gb
		aD = ge
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gg {
		goto bi
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gh
	if gh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	if gf == 0 {
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gi + 1
c5:
	gj = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	bS = 0
	n = m.Env.PyObject_VectorcallMethod(m, lA, b+160, int32(-2147483646), bS)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gk {
		goto bj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gl
	if gl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bj:
	c4 = 2081
	if n == 0 {
		bU = c4
		bV = bS
		goto r
	}
	lB = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[614])))
	lC = m.G5
	if ba != lC {
		goto c6
	}
	lD = m.G5
	if n != lD {
		goto v
	}
	bb = 1
w:
	gq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gq {
		goto bk
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gr
	if gr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	if bb == 0 {
		goto g
	}
	c7 = 2082
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[615])))
	K = Fn6228(m, lO)
	a = m.M
	if K == 0 {
		bU = c7
		bV = bS
		goto r
	}
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lQ = m.G32
	if lP == lQ {
		goto c7
	}
	gw = b + 164
	bc = K
	da = 0
	gx = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	u = Fn6235(m, bc, gw, gx, 0)
	a = m.M
	Fn6160(m, da)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gy {
		goto bl
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	if gz != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bl:
	db = 0
	if u == db {
		bU = c7
		bV = db
		goto r
	}
	lR = m.G26
	if u == lR {
		goto bm
	}
	lS = m.G14
	if u == lS {
		goto bm
	}
	lT = m.G5
	if u != lT {
		goto c9
	}
bm:
	lU = m.G26
	gC = base.B2i32(u == lU)
da:
	gD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gD {
		goto bn
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gE
	if gE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bn:
	if gC == 0 {
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lV = m.G9
	lW = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[616])))
	if gF == lV {
		goto db
	}
	lX = m.G10
	if gF != lX {
		goto dc
	}
db:
	lY = Fn6799(m, C, gG)
	a = m.M
	aj = lY
dd:
	gH = 2084
	if aj == 0 {
		bU = gH
		bV = db
		goto r
	}
	gI = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[616])))
	l6 = m.Env.PyDict_SetItem(m, D, l5, aj)
	a = m.M
	if l6 < gI {
		aB = aj
		aC = gH
		aD = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gJ {
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gK
	if gK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
g:
	dc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dc != 0 {
		goto de
	}
	gL = 0
	aB = gL
	aC = 2085
	aD = gL
	goto b
df:
	lM = m.Env.PyUnicode_Equal(m, n, ba)
	a = m.M
	bb = base.B2i32(lM != 0)
	goto w
v:
	F = m.Env.PyObject_RichCompare(m, n, ba, int32(2))
	a = m.M
	if F == 0 {
		aB = n
		aC = c4
		aD = bS
		goto b
	}
	lH = m.G26
	if F == lH {
		goto bo
	}
	lI = m.G14
	if F == lI {
		goto bo
	}
	lJ = m.G5
	if F != lJ {
		goto dg
	}
bo:
	lK = m.G26
	c6 = base.B2i32(F == lK)
dh:
	gm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gm {
		goto bp
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gn
	if gn != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	gp = 0
	if gp <= c6 {
		bb = c6
		goto w
	}
	gT = n
	gU = c4
	gV = gp
	goto aV
c6:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lE = m.G25
	if c5 == lE {
		goto v
	}
	lF = m.G27
	if c5 != lF {
		goto di
	}
	if n != ba {
		goto v
	}
	bb = 1
	goto w
di:
	lG = m.G33
	if c5 != lG {
		goto v
	}
	if n != ba {
		goto df
	}
	bb = 1
	goto w
dg:
	lL = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	c6 = lL
	goto dh
c7:
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gs {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gs + 1
dj:
	gt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gt {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gt + 1
dk:
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gu {
		goto bq
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gv
	if gv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bq:
	gw = b + 160
	bc = c8
	da = c9
	gx = 2
	goto c8
c9:
	gA = 0
	gB = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if gB < gA {
		gT = u
		gU = c7
		gV = gA
		goto aV
	}
	gC = gB
	goto da
dc:
	lZ = m.Env.PyObject_GetItem(m, C, gG)
	a = m.M
	aj = lZ
	goto dd
de:
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gM {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gM + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = B
	gN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gN {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gN + 1
dm:
	L = B
	N = a7
	O = D
	P = C
	Q = a8
	df = dc
	hc = D
	goto aL
cn:
	gO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gO
	r = 0
	gP = 2063
	if gO == r {
		dE = r
		dF = J
		dG = gP
		dH = h
		dI = r
		dJ = r
		dK = r
		dL = r
		goto G
	}
	W = r
	X = gP
	Y = h
	Z = r
	aa = r
	ab = r
	ac = r
	goto a
b7:
	ha = 107542
	goto b8
b1:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto br
	}
	md = m.G20
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, hf, me)
	a = m.M
	if mf != 0 {
		goto dn
	}
	bs = L
	bt = N
	bu = 2087
	bv = O
	bw = P
	bx = Q
	goto l
br:
	hg = Fn6258(m, dg)
	a = m.M
	if hg != 0 {
		o = hg
		goto aM
	}
	bs = L
	bt = N
	bu = 2087
	bv = O
	bw = P
	bx = Q
	goto l
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
bs:
	hA = *(*int32)(unsafe.Add(a, uint32(o)))
	if hA <= 1073741823 {
		goto do
	}
	W = L
	X = 2088
	Y = h
	Z = N
	aa = O
	ab = P
	ac = Q
	goto a
b2:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto dp
	}
	mi = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, hj, mj)
	a = m.M
	if mk == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hk = Fn6258(m, dh)
	a = m.M
	if hk == 0 {
		goto bs
	}
	aE = hk
	goto aN
b3:
	di = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hl {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hl + 1
dq:
	hm = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hm {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hm + 1
dr:
	hn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hn {
		goto bt
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ho
	if ho != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bt:
	bf = di
	aF = dj
	hp = b + 160
	hq = 4
	goto b4
b5:
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hy {
		goto bu
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hz
	if hz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bu:
	aK = L
	aL = h
	aM = df
	aN = N
	aO = O
	aP = P
	aQ = Q
	goto aq
do:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	hC = 2088
	if hB != 0 {
		W = L
		X = hC
		Y = h
		Z = N
		aa = O
		ab = P
		ac = Q
		goto a
	}
	dE = L
	dF = o
	dG = hC
	dH = h
	dI = N
	dJ = O
	dK = P
	dL = Q
	goto G
bU:
	dw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ip {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ip + 1
ds:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bn != 0 {
		goto dt
	}
	dx = 0
bv:
	H = dw
	I = dx
	dy = G
	goto bV
dt:
	iq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iq {
		dx = bn
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq + 1
	dx = bn
	goto bv
aa:
	i2 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = dy
	if cd == 0 {
		goto ab
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i3 {
		goto ab
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i4
	if i4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ab:
	if H == 0 {
		goto ac
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i5 {
		goto ac
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i6
	if i6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if I == 0 {
		goto ad
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i7 {
		goto ad
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i8
	if i8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ce == 0 {
		goto ae
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < i9 {
		goto ae
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ja
	if ja != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ae:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jb
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cf == jb {
		goto af
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jc {
		goto af
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jd
	if jd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
af:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = je
	cg = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cg == je {
		goto ag
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jf {
		goto ag
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jg
	if jg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ag:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jh
	if cb == jh {
		W = ak
		X = cc
		Y = h
		Z = al
		aa = am
		ab = an
		ac = ao
		goto a
	}
	cj = ak
	ck = cb
	cl = cc
	cm = h
	cn = al
	co = am
	cp = an
	cq = ao
	goto at
O:
	cb = 0
	cc = 2087
	goto aa
bW:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto du
	}
	mv = m.G20
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, iu, mw)
	a = m.M
	if mx == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	iv = Fn6258(m, dz)
	a = m.M
	if iv == 0 {
		goto O
	}
	s = iv
	goto aw
bX:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto bw
	}
	mA = m.G20
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, iy, mB)
	a = m.M
	if mC != 0 {
		goto dv
	}
	cb = s
	cc = 2088
	goto aa
bw:
	iz = Fn6258(m, dA)
	a = m.M
	if iz != 0 {
		aH = iz
		goto ax
	}
	cb = s
	cc = 2088
	goto aa
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
bY:
	dB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iA {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iA + 1
dw:
	iB = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iB {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = iB + 1
dx:
	iC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iC {
		goto bx
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iD
	if iD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bx:
	bq = dB
	aI = dC
	iE = b + 160
	iF = 4
	goto bZ
}
func Fn9116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, km, b, d, ej, ek, f, el, em, en, c7, c8, eo, c9, ep, eq int32
	var kn, ko, kp, kq, cj, er, ck, es, e, da, et, eu, ev, kr, db, ks int32
	var ba, ew, cl, kt, ku, kv, cm, ex, ey, cn, ez, eA, eB, eC, kw, kx int32
	var ky, eD, ab, eE, eF, eG, kz, eH, kA, dc, kB, bb, eI, eJ, kC, kD int32
	var kE, eK, ac, kF, kG, dd, kH, kI, co, kJ, kK, bc, aI, eL, eM, kL int32
	var de, kM, bd, eN, eO, kN, kO, kP, eP, s, kQ, kR, F, kS, kT, kU int32
	var kV, eQ, cp, kW, kX, kY, eR, I, eS, kZ, k0, k1, eT, eU, aJ, aK int32
	var eV, eW, eX, k2, k3, be, eY, eZ, e0, cq, aL, e1, e2, g, e3, J int32
	var e4, e5, k4, df, k5, bf, e6, e7, k6, k7, k8, dg, dh, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, aM, fh, fi, fj, fk, di, k9, la, lb, lc int32
	var aN, fl, cr, fm, fn, fo, fp, fq, ld, fr, h, le, dj, fs, lf, r int32
	var ft, fu, fv, lg, cs, lh, bg, fw, fx, li, lj, lk, ll, lm, ln, dk int32
	var lo, fy, fz, lp, lq, lr, ls, lt, fA, bh, dl, fB, lu, fC, lv, lw int32
	var lx, fD, fE, G, ly, lz, fF, lA, fG, lB, lC, c, lD, fH, lE, fI int32
	var lF, lG, A, bi, lH, k, dm, fJ, fK, lI, lJ, lK, lL, fL, fM, fN int32
	var lM, fO, lN, fP, lO, lP, dn, fQ, fR, fS, lQ, do, lR, bj, fT, fU int32
	var lS, lT, lU, fV, dp, dq, K, lV, lW, ct, dr, fW, fX, fY, fZ, bk int32
	var aO, f0, f1, n, f2, f3, f4, f5, f6, f7, lX, lY, f8, f9, bl, ga int32
	var lZ, gb, ds, gc, gd, bm, l4, l5, l6, l7, dt, ge, gf, gg, l8, l9 int32
	var ma, bn, gh, du, gi, dv, gj, gk, bo, bp, gl, gm, t, gn, gp, mb int32
	var dw, aP, bq, gq, mc, md, dx, gr, gs, gt, gu, gv, br, bs, dy, gw int32
	var gx, gy, gz, gA, me, gB, gC, mf, mg, mh, cu, cv, dz, dA, bt, gD int32
	var gE, gF, cw, mi, mj, gG, mk, ml, i, mm, gH, mn, bu, dB, gI, dC int32
	var gJ, gK, gL, gM, bv, gN, dD, dE, dF, mo, mp, dG, gO, mq, mr, ms int32
	var mt, dH, gP, mu, mv, bw, gQ, cx, gR, mw, mx, dI, gS, dJ, ad, gT int32
	var gU, ae, aQ, gV, gW, gX, gY, gZ, g0, cy, g1, g2, g3, g4, y, g5 int32
	var my, mz, g6, H, g7, g8, g9, ha, hb, hc, dK, hd, he, mA, dL, mB int32
	var mC, hf, mD, cz, dM, hg, dN, hh, hi, hj, dO, hk, hl, hm, aR, cA int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, dP int32
	var hC, hD, hE, hF, q, o, hG, mE, dQ, mF, bx, hH, hI, mG, mH, mI int32
	var hJ, dR, hK, by, dS, dT, L, mJ, mK, cB, dU, hL, hM, hN, hO, bz int32
	var hP, aS, hQ, l, hR, hS, hT, hU, hV, hW, mL, mM, hX, hY, bA, hZ int32
	var mN, h0, dV, h1, h2, bB, mO, mP, mQ, mR, dW, h3, h4, h5, mS, mT int32
	var mU, bC, h6, dX, h7, dY, h8, h9, bD, bE, ia, ib, u, ic, id, mV int32
	var dZ, aT, bF, ie, mW, mX, ig, ih, ii, ij, ik, il, bG, bH, B, C int32
	var D, E, mY, im, mZ, in, m0, m1, p, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, cC, io, ip, iq, na, cD, ir, is, it, z, nb, iu, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, iv, iw, nl, ix, nm, iy, nn, no, bI, iz int32
	var iA, N, O, aU, P, aV, Q, R, np, aW, iB, nq, nr, iC, j, iD int32
	var iE, ns, iF, nt, iG, nu, nv, iH, nw, iI, nx, iJ, ny, nz, iK, nA int32
	var iL, nB, iM, nC, nD, iN, nE, iO, nF, iP, nG, nH, iQ, nI, iR, nJ int32
	var iS, nK, nL, iT, iU, bJ, aX, S, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, iV, iW, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, iX, iY, iZ, i0, i1, nM, i2, i3, nN, nO, nP, cS, cT, cU, cV int32
	var cW, i4, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i5, i6, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i7 int32
	var i8, i9, d0, ja, jb, jc, jd, je, jf, jg, jh, ji, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, T, U, V, W, ef, jj int32
	var jk, eg, nQ, nR, cX, nS, nT, bX, a7, jl, jm, X, Y, Z, jn, jo int32
	var jp, jq, eh, jr, js, jt, ju, jv, jw, jx, cY, jy, jz, v, w, x int32
	var ei, jA, jB, jC, jD, jE, jF, jG, jH, jI, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, jJ, at, au, av, aa, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, cZ, jK, jL, jM, cb, cc, cd, a8, c0, c1 int32
	var c2, c3, ce, c4, cf, cg, ch, ci, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, c5, j7, j8, c6 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aG, aH int32
	_, _, _, _, _, _, _, _, _, _ = kv, ln, lt, l7, ma, mh, mR, mU, nk, nP
	a9 = 0
	km = m.G0
	b = km - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == a9 {
		aG = b
		aH = a9
		goto d
	}
	ej = 2
	if ej < l2 {
		goto bi
	}
	ek = ej
bj:
	f = m.Env.PyTuple_FromArray(m, l1+8, ek+-2)
	a = m.M
	if f != 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		aG = b
		aH = a9
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em == 0 {
		kf = b
		kg = a9
		kh = d
		goto V
	}
	aG = b
	aH = a9
d:
	m.G0 = aG + 192
	return aH
u:
	kj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kj {
		goto W
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kk
	if kk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	kl = m.G1
	Fn8894(m, kl+5372, 313, kl+1770)
	a = m.M
	aG = b
	aH = 0
	goto d
bl:
	ki = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
V:
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	aG = kf
	aH = kg
	goto d
bk:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	if l3 == en {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 <= -1 {
		goto e
	}
	if c7 == 0 {
		goto X
	}
	if uint32(l2) < 2 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eo {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eo + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ep + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c9
	eq = 0
	kn = m.G1
	ko = Fn9055(m, l3, l1+l2<<2, b+180, d, b+152, eq, c7, kn+5382, 1)
	a = m.M
	if ko < eq {
		goto bo
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = kp
	da = kq
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= et {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
bq:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
br:
	ev = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[617])))
	db = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[618])))
	ks = *(*int32)(unsafe.Add(a, uint32(db)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kr, db, ks)
	a = m.M
	if ba == 0 {
		goto bs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		ab = ba
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	ab = ba
Z:
	eE = m.Env.PyObject_IsSubclass(m, da, ab)
	a = m.M
	if eE != -1 {
		goto bt
	}
	e8 = ab
	e9 = 0
	fa = 314
bu:
	fb = 0
	fc = e8
	fd = e9
	fe = 0
	ff = fa
bv:
	fg = 0
	hn = fb
	ho = fc
	hp = fd
	hq = fe
	hr = ff
	hs = fg
	ht = fg
bw:
	hu = hn
	hv = ho
	hw = hp
	hx = hq
	hy = hr
	hz = hs
	hA = 0
	hB = ht
bx:
	dP = 0
	aX = hu
	S = hv
	aY = dP
	aZ = hw
	a0 = hx
	a1 = hy
	a2 = dP
	a3 = hz
	a4 = hA
	a5 = dP
	a6 = hB
h:
	iV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iV {
		goto aa
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iW
	if iW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cE = aX
	cF = aY
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = aZ
	cL = a0
	cM = a1
	cN = a2
	cO = a3
	cP = a5
	cQ = a4
	cR = a6
ab:
	if cN != 0 {
		af = cE
		ag = cF
		ah = cG
		ai = cH
		aj = cI
		ak = cJ
		al = cK
		am = cL
		an = cM
		ao = cN
		ap = cO
		aq = cP
		ar = cQ
		as = cR
		goto i
	}
	bK = cE
	bL = cF
	bM = cG
	bN = cH
	bO = cI
	bP = cJ
	bQ = cK
	bR = cL
	bS = cM
	bT = cO
	bU = cP
	bV = cQ
	bW = cR
v:
	if bU == 0 {
		goto by
	}
	jn = bK
	jo = bL
	jp = bW
	jq = bM
	eh = bN
	jr = bO
	js = bP
	jt = bQ
	ju = bS
	jv = bR
	jw = bT
	jx = bV
	cY = bU
bz:
	jy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jy {
		goto ac
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jz
	if jz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ac:
	at = jn
	au = jo
	av = jp
	aa = jq
	aw = eh
	ax = jr
	ay = js
	az = jt
	aA = ju
	aB = eh
	aC = jv
	aD = jw
	aE = jx
	aF = 0
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if cZ == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
w:
	jM = m.G1
	Fn8894(m, jM+5372, aA, jM+1770)
	a = m.M
	cb = at
	cc = au
	cd = av
	a8 = aa
	c0 = 0
	c1 = aw
	c2 = ax
	c3 = ay
	ce = az
	c4 = aB
	cf = aC
	cg = aD
	ch = aE
	ci = aF
bA:
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ad:
	if ce == 0 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jP {
		goto x
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jQ
	if jQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
x:
	if cb == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if cf == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
z:
	if cd == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
A:
	if cg == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if ch == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	if cc == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j5 {
		goto ae
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j6
	if j6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+152))
	if c5 == 0 {
		goto F
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < j7 {
		goto F
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = j8
	if j8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	if c6 == 0 {
		goto G
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		goto G
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ka
	if ka != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
G:
	kb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741824 <= kb {
		goto af
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kc
	if kc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
af:
	kd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kd {
		aG = a8
		aH = c0
		goto d
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ke
	if ke != 0 {
		aG = a8
		aH = c0
		goto d
	}
	kf = a8
	kg = c0
	kh = c1
	goto V
bi:
	ek = l2
	goto bj
j:
	jJ = 0
	at = b4
	au = jJ
	av = b5
	aa = b
	aw = d
	ax = f
	ay = e
	az = b6
	aA = b7
	aB = d
	aC = b8
	aD = b9
	aE = ca
	aF = jJ
	goto f
k:
	b4 = bY
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = 0
	goto j
ag:
	jI = 0
	bY = jE
	bZ = jI
	b0 = jF
	b1 = jG
	b2 = jH
	b3 = jI
	goto k
ah:
	jE = jB
	jF = jC
	jG = jD
	jH = 0
	goto ag
H:
	jA = 0
	jB = jA
	jC = jA
	jD = ei
	goto ah
ai:
	ei = 314
	goto H
bs:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto bB
	}
	kw = m.G20
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eC, kx)
	a = m.M
	if ky == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	eD = Fn8892(m, db)
	a = m.M
	if eD == 0 {
		goto ai
	}
	ab = eD
	goto Z
e:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		goto bl
	}
	goto u
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ex {
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ey
	if ey != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl + 29282
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cl+106922, b)
	a = m.M
	goto e
X:
	if l2 < 2 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < er {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = er + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < es {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = es + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	e = ck
	da = cj
	goto bp
aj:
	ei = 315
	goto H
a:
	jB = v
	jC = w
	jD = x
	goto ah
ak:
	ei = 319
	goto H
b:
	jE = X
	jF = g
	jG = Y
	jH = Z
	goto ag
J:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nR
	cX = 328
	nS = m.G16
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bX = Fn8882(m, nT, b+184, -2147483647)
	a = m.M
	if bX == eg {
		X = r
		Y = cX
		Z = eg
		goto b
	}
	a7 = 0
	Fn8927(m, bX, a7, a7, a7)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	X = r
	Y = cX
	Z = a7
	goto b
al:
	bY = h
	bZ = 0
	b0 = g
	b1 = jj
	b2 = jk
	b3 = G
	goto k
K:
	b4 = h
	b5 = k
	b6 = g
	b7 = 336
	b8 = c
	b9 = 0
	ca = ef
	goto j
c:
	b4 = h
	b5 = W
	b6 = g
	b7 = T
	b8 = c
	b9 = U
	ca = V
	goto j
L:
	at = d1
	au = d2
	av = ee
	aa = d3
	aw = d4
	ax = d5
	ay = d6
	az = d7
	aA = d9
	aB = ea
	aC = d8
	aD = eb
	aE = ed
	aF = ec
	goto f
am:
	d1 = i7
	d2 = i8
	d3 = i9
	d4 = d0
	d5 = ja
	d6 = jb
	d7 = jc
	d8 = jd
	d9 = je
	ea = d0
	eb = jf
	ec = jg
	ed = jh
	ee = ji
	goto L
i:
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i5 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i6
	if i6 != 0 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bK = af
	bL = ag
	bM = ah
	bN = ai
	bO = aj
	bP = ak
	bQ = al
	bR = am
	bS = an
	bT = ap
	bU = aq
	bV = ar
	bW = as
	goto v
n:
	i4 = 0
	af = h
	ag = i4
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = cS
	ao = cT
	ap = cU
	aq = cV
	ar = i4
	as = cW
	goto i
an:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ao
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	i0 = 342
	i1 = 0
	nM = Fn9090(m)
	a = m.M
	if nM != 0 {
		T = i0
		U = q
		V = i1
		W = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iX
	i2 = m.G1
	if aT != 0 {
		goto bE
	}
	i3 = 29282
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2 + i3
	nN = m.G34
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, i2+55781, b+80)
	a = m.M
	T = i0
	U = q
	V = i1
	W = o
	goto c
ap:
	aX = h
	S = z
	aY = B
	aZ = g
	a0 = c
	a1 = 345
	a2 = iu
	a3 = C
	a4 = D
	a5 = 0
	a6 = E
	goto h
o:
	np = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[620])))
	iB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = da
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	iC = 0
	j = m.Env.PyObject_VectorcallMethod(m, nr, b+180, int32(-2147483646), iC)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	if j != 0 {
		goto bH
	}
	d1 = h
	d2 = N
	d3 = b
	d4 = d
	d5 = f
	d6 = O
	d7 = g
	d8 = aU
	d9 = 351
	ea = P
	eb = aV
	ec = iC
	ed = Q
	ee = R
	goto L
ar:
	mY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[622])))
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if in == 0 {
		goto bI
	}
	m0 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	p = m0
bJ:
	if p != 0 {
		goto bK
	}
	i7 = h
	i8 = B
	i9 = b
	d0 = d
	ja = f
	jb = e
	jc = g
	jd = c
	je = 345
	jf = C
	jg = bi
	jh = D
	ji = E
	goto am
as:
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mK = m.G32
	if mJ == mK {
		goto bL
	}
	bz = L
	hP = -2147483647
	aS = 0
	hQ = fr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	l = Fn8882(m, bz, hQ, hP)
	a = m.M
	if aS == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	hT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hV
	if l != 0 {
		goto bN
	}
	T = 342
	U = q
	V = hV
	W = o
	goto c
N:
	b4 = h
	b5 = H
	b6 = g
	b7 = dS
	b8 = c
	b9 = i
	ca = dT
	goto j
bO:
	hK = 341
	by = 0
	if c != 0 {
		aX = h
		S = c
		aY = by
		aZ = g
		a0 = c
		a1 = hK
		a2 = by
		a3 = i
		a4 = by
		a5 = by
		a6 = H
		goto h
	}
	dS = hK
	dT = by
	goto N
l:
	hG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[617])))
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[623])))
	mF = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mE, dQ, mF)
	a = m.M
	if bx == 0 {
		goto bP
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	L = bx
	goto as
bR:
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		q = i
		o = cA
		goto l
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		q = i
		o = cA
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = i
	o = cA
	goto l
av:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = m.Env.PyDict_Size(m, d)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fq + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ld = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp != ld {
		fC = fo
		goto aw
	}
	fr = b + 184
	h = 0
bT:
	le = m.Env.PyDict_Next(m, d, b+176, b+180, b+164)
	a = m.M
	if le == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fs {
		r = dj
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fs + 1
	lf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = lf
bV:
	if h == 0 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto O
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	fv = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[617])))
	cs = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[624])))
	lh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cs, lh)
	a = m.M
	if bg == 0 {
		goto bW
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fw < 1073741824 {
		goto bX
	}
	if r != bg {
		goto P
	}
	goto J
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	if J != aM {
		goto av
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = la
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aN = Fn8882(m, lc, b+184, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	fl = 325
	if aN == di {
		v = di
		w = g
		x = fl
		goto a
	}
	cr = 0
	Fn8927(m, aN, cr, cr, cr)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	v = cr
	w = g
	x = fl
	goto a
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	kz = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[617])))
	if eE == 0 {
		goto bY
	}
	kA = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[618])))
	kB = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, eH, dc, kB)
	a = m.M
	if bb == 0 {
		goto bZ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		ac = bb
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eI + 1
	ac = bb
aB:
	kF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+64))
	if kG != 0 {
		g = ac
		goto R
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	co = 317
	kJ = m.G16
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	bc = Fn8882(m, kK, b+184, -2147483647)
	a = m.M
	if bc == dd {
		v = dd
		w = ac
		x = co
		goto a
	}
	aI = 0
	Fn8927(m, bc, aI, aI, aI)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		v = aI
		w = ac
		x = co
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eM
	if eM != 0 {
		v = aI
		w = ac
		x = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	v = aI
	w = ac
	x = co
	goto a
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 == 0 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+e3<<2+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e4 + 1
b0:
	e5 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[617])))
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[624])))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, k4, df, k5)
	a = m.M
	if bf == 0 {
		goto b1
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e6 {
		aM = bf
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6 + 1
	aM = bf
	goto Q
bY:
	kL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[627])))
	kM = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, eH, de, kM)
	a = m.M
	if bd == 0 {
		goto b2
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		s = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eN + 1
	s = bd
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if kR != 0 {
		g = s
		goto R
	}
	F = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[628])))
	kU = m.Env.PyObject_HasAttrWithError(m, e, kT)
	a = m.M
	switch kU + 1 {
	case 0:
		at = F
		au = F
		av = F
		aa = b
		aw = d
		ax = f
		ay = e
		az = s
		aA = 321
		aB = d
		aC = F
		aD = F
		aE = F
		aF = F
		goto f
	case 1:
		goto b3
	default:
		g = s
		goto R
	}
bZ:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b4
	}
	kC = m.G20
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, eJ, kD)
	a = m.M
	if kE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	eK = Fn8892(m, dc)
	a = m.M
	if eK == 0 {
		goto aj
	}
	ac = eK
	goto aB
b2:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto b5
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eO, kO)
	a = m.M
	if kP == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eP = Fn8892(m, de)
	a = m.M
	if eP == 0 {
		goto ak
	}
	s = eP
	goto aC
b3:
	kV = m.G1
	eQ = 322
	cp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if cp == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[629])))
	kX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kY = m.G33
	if kX == kY {
		I = cp
		goto b6
	}
	eR = Fn9117(m, cp, kW)
	a = m.M
	if eR == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	I = eR
b6:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	k1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eT = k1 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aJ = Fn9109(m, b+180, 3, eT, eU<<25>>31+int32(uint32(eU)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aJ == 0 {
		aK = 0
		jn = aK
		jo = aK
		jp = aK
		jq = b
		eh = d
		jr = f
		js = e
		jt = s
		ju = 322
		jv = aK
		jw = aK
		jx = aK
		cY = I
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	be = Fn8882(m, k3, b+168, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	cq = 322
	if be == e0 {
		v = eX
		w = s
		x = cq
		goto a
	}
	aL = 0
	Fn8927(m, be, aL, aL, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e1 {
		v = aL
		w = s
		x = cq
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e2
	if e2 != 0 {
		v = aL
		w = s
		x = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	v = aL
	w = s
	x = cq
	goto a
b1:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	k6 = m.G20
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, e7, k7)
	a = m.M
	if k8 != 0 {
		goto b7
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	fb = dg
	fc = J
	fd = g
	fe = dg
	ff = 324
	goto bv
aF:
	dh = Fn8892(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	if dh != 0 {
		aM = dh
		goto Q
	}
	e8 = J
	e9 = g
	fa = 324
	goto bu
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aG
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	ly = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	switch ly + 1 {
	case 0:
		at = h
		au = G
		av = G
		aa = b
		aw = d
		ax = f
		ay = e
		az = g
		aA = 329
		aB = d
		aC = G
		aD = G
		aE = G
		aF = G
		goto f
	case 1:
		goto b8
	default:
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[632])))
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto b9
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, e, fF)
	a = m.M
	c = lB
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto cb
	}
	jj = 330
	jk = 0
	goto al
aw:
	lv = m.G1
	lw = m.G6
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+49217)
	a = m.M
	X = fC
	Y = 326
	Z = 0
	goto b
cc:
	fC = r
	goto aw
P:
	lu = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp == lu {
		h = r
		goto bT
	}
	goto cc
aH:
	if 1073741823 < dl {
		goto aI
	}
	fB = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB
	if fB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if r == bh {
		goto J
	}
	goto P
bX:
	fA = fw + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	bh = bg
	dl = fA
	goto aH
bW:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aJ
	}
	li = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, fx, lj)
	a = m.M
	if lk != 0 {
		goto cd
	}
	X = r
	Y = 327
	Z = 0
	goto b
aJ:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[633])))
	ln = m.Env.PyObject_GetOptionalAttr(m, lm, cs, b+180)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dk == 0 {
		goto ce
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dk)))
	bh = dk
	dl = lo
	goto aH
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	fy = 327
	fz = 0
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp != 0 {
		X = r
		Y = fy
		Z = fz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	lq = m.G1
	lr = m.G17
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+77923, b+144)
	a = m.M
	X = r
	Y = fy
	Z = fz
	goto b
aI:
	if r == bh {
		goto J
	}
	goto P
aK:
	if gD != 0 {
		goto cf
	}
	q = 0
	o = k
	goto l
S:
	bt = 0
	aX = h
	S = n
	aY = bt
	aZ = g
	a0 = dz
	a1 = dA
	a2 = bt
	a3 = bt
	a4 = bt
	a5 = bt
	a6 = f
	goto h
p:
	bY = h
	bZ = f
	b0 = g
	b1 = cu
	b2 = cv
	b3 = 0
	goto k
aL:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cg
	}
	bk = K
	aO = 0
	f0 = -2147483647
	f1 = fr
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	n = Fn8882(m, bk, f1, f0)
	a = m.M
	if aO == 0 {
		goto T
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aM:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if n != 0 {
		goto ci
	}
	cu = 349
	cv = f6
	goto p
cj:
	dq = 0
	af = h
	ag = dq
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = 344
	ao = c
	ap = dq
	aq = fQ
	ar = dq
	as = A
	goto i
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fR + 1
ck:
	fS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[617])))
	do = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[623])))
	lR = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, do, lR)
	a = m.M
	if bj == 0 {
		goto cl
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	K = bj
	goto aL
b9:
	lC = m.Env.PyObject_GetAttr(m, e, fF)
	a = m.M
	c = lC
	goto ca
cb:
	lD = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[634])))
	lE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fI == 0 {
		goto cn
	}
	lF = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, e, fH)
	a = m.M
	A = lF
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto cp
	}
	jj = 331
	jk = c
	goto al
cn:
	lG = m.Env.PyObject_GetAttr(m, e, fH)
	a = m.M
	A = lG
	goto co
cp:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH == bi {
		goto cq
	}
	k = m.Env.PyNumber_InPlaceAdd(m, A, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto cr
	}
	dm = 0
	at = h
	au = dm
	av = A
	aa = b
	aw = d
	ax = f
	ay = e
	az = g
	aA = 333
	aB = d
	aC = c
	aD = dm
	aE = dm
	aF = bi
	goto f
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cs:
	lM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[635])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fP == 0 {
		goto ct
	}
	lO = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, e, fO)
	a = m.M
	dn = lO
cu:
	fQ = 0
	if dn == fQ {
		goto cj
	}
	B = dn
	C = 0
	D = c
	E = A
	goto ar
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lI = m.G26
	if c == lI {
		goto aO
	}
	lJ = m.G14
	if c == lJ {
		goto aO
	}
	lK = m.G5
	if c != lK {
		goto cv
	}
aO:
	lL = m.G26
	gD = base.B2i32(c == lL)
	goto aK
cv:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fL <= fM {
		gD = fM
		goto aK
	}
	bY = h
	bZ = k
	b0 = g
	b1 = 334
	b2 = c
	b3 = fL
	goto k
ct:
	lP = m.Env.PyObject_GetAttr(m, e, fO)
	a = m.M
	dn = lP
	goto cu
cl:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aP
	}
	lS = m.G20
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fU, lT)
	a = m.M
	if lU != 0 {
		goto cw
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	cu = 349
	cv = fV
	goto p
aP:
	dp = Fn8892(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	if dp != 0 {
		K = dp
		goto aL
	}
	bY = h
	bZ = f
	b0 = g
	b1 = 349
	b2 = 0
	b3 = G
	goto k
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cg:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fX {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fX + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	bk = ct
	aO = dr
	f0 = 2
	f1 = b + 180
	goto ch
ci:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lX = m.G13
	if f7 == lX {
		goto cz
	}
	lY = m.G11
	if f7 != lY {
		goto cA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f8 != 2 {
		bm = f8
		goto aR
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		gb = f9
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ga + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gb = lZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	ds = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gc <= 1073741823 {
		dv = ds
		gj = gc
		gk = bl
		goto aS
	}
	bo = ds
	bp = bl
aT:
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		br = bo
		bs = bp
		goto q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm == 0 {
		gt = bo
		gu = n
		gv = bp
		goto aU
	}
	br = bo
	bs = bp
q:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dy
	N = br
	O = e
	aU = dy
	P = d
	aV = dy
	Q = bs
	R = f
	goto o
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	gz = 349
	gA = 0
	me = Fn9090(m)
	a = m.M
	if me != 0 {
		cu = gz
		cv = gA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gw
	gB = m.G1
	if aP != 0 {
		goto cC
	}
	gC = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB + gC
	mf = m.G34
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gB+55781, b+128)
	a = m.M
	cu = gz
	cv = gA
	goto p
aU:
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
	br = gt
	bs = gv
	goto q
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	mb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aP = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP != 0 {
		goto cF
	}
	gw = 0
	goto aV
aY:
	dz = 0
	dA = 349
	goto S
cA:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cE
	}
	goto aY
aS:
	*(*int32)(unsafe.Add(a, uint32(dv))) = gj + 1
	bo = dv
	bp = gk
	goto aT
cG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gh + 1
cH:
	du = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= gi {
		bo = du
		bp = bn
		goto aT
	}
	dv = du
	gj = gi
	gk = bn
	goto aS
aR:
	if bm < 3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	l4 = m.G1
	l5 = m.G34
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+107006, b+96)
	a = m.M
	goto aY
cz:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gd == 2 {
		goto cG
	}
	bm = gd
	goto aR
cI:
	dt = 0
	ge = 349
	if bm < dt {
		dz = dt
		dA = ge
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	gf = m.G1
	if bm == 1 {
		goto cJ
	}
	gg = 29282
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf + gg
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, gf+55781, b+112)
	a = m.M
	dz = dt
	dA = ge
	goto S
cJ:
	gg = 107542
	goto cK
cF:
	bq = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bq == 0 {
		gw = 1
		goto aV
	}
	gq = 0
	mc = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	md = Fn9088(m, mc, 2)
	a = m.M
	if !(gq <= md) {
		dx = 0
		af = h
		ag = dx
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = dx
		an = 349
		ao = bq
		ap = gq
		aq = t
		ar = dx
		as = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		br = bq
		bs = aP
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		br = bq
		bs = aP
		goto q
	}
	gt = bq
	gu = t
	gv = aP
	goto aU
cC:
	gC = 107542
	goto cD
cf:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gF == -1 {
		ef = gE
		goto K
	}
	cw = m.Env.PyLong_FromSsize_t(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		ef = gE
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mj = m.G27
	if mi == mj {
		i = cw
		goto cL
	}
	gG = 0
	mk = Fn9114(m, b+172)
	a = m.M
	if mk < gG {
		ef = gG
		goto K
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = ml
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mm = m.G5
	if i == mm {
		goto aZ
	}
	if i != c {
		goto cM
	}
	y = k
g:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g5 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	g6 = 0
	H = m.Env.PyObject_VectorcallMethod(m, mz, b+180, int32(-2147483646), g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g7 {
		goto a0
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g8
	if g8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if H != 0 {
		goto cO
	}
	b4 = h
	b5 = y
	b6 = g
	b7 = 339
	b8 = c
	b9 = i
	ca = g6
	goto j
a1:
	if gR != 0 {
		goto cP
	}
	y = k
	goto g
r:
	gR = int32(uint32(cx) >> 31)
	goto a1
U:
	if bw != 0 {
		goto cQ
	}
	y = k
	goto g
cR:
	mu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = mu - mv
	goto U
a2:
	gP = 0
	if gP <= dH {
		gR = dH
		goto a1
	}
	T = 337
	U = i
	V = gP
	W = k
	goto c
aZ:
	ms = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	mt = Fn9119(m, ms)
	a = m.M
	dH = mt
	goto a2
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G27
	if gH != mn {
		goto cS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != dB {
		goto cT
	}
	bv = int32(uint32(bu) >> 3)
cU:
	if bv != 0 {
		goto cV
	}
	y = k
	goto g
cS:
	mq = m.G25
	if gH != mq {
		goto aZ
	}
	mr = Fn9118(m, i, c)
	a = m.M
	dH = mr
	goto a2
cT:
	gI = 3
	dC = bu & gI
	gJ = dB & gI
	if !(uint32(dC) <= uint32(gJ)) {
		cx = -1
		goto r
	}
	if !(uint32(gJ) <= uint32(dC)) {
		cx = 1
		goto r
	}
	gK = 3
	gL = int32(uint32(bu) >> (uint(gK) % 32))
	gM = (gL - int32(uint32(dB)>>(uint(gK)%32))) * (1 - dC)
	if gM != 0 {
		cx = gM
		goto r
	}
	bv = gL
	goto cU
cV:
	if bv == 1 {
		goto cR
	}
	gN = bv<<2 + 8
	dD = bv
	dE = c + gN
	dF = i + gN
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(dF)))
	mp = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = mo - mp
	if uint32(dD) < 2 {
		bw = dG
		goto U
	}
	gO = -4
	if dG == 0 {
		dD = dD + -1
		dE = dE + gO
		dF = dF + gO
		goto cW
	}
	bw = dG
	goto U
cQ:
	if bu&2 != 0 {
		goto cX
	}
	gQ = bw
cY:
	cx = gQ
	goto r
cX:
	gQ = 0 - bw
	goto cY
cP:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[624])))
	dI = Fn8879(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	gS = 338
	dJ = 0
	if dI == dJ {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	ad = Fn9120(m, c, i)
	a = m.M
	if ad == 0 {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	gT = 338
	gU = 0
	ae = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ae == 0 {
		hu = h
		hv = ad
		hw = g
		hx = c
		hy = gT
		hz = i
		hA = gU
		hB = k
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = dI
	aQ = m.Env.PyNumber_InPlaceMultiply(m, ae, ad)
	a = m.M
	if aQ == 0 {
		gV = 0
		aX = h
		S = ad
		aY = gV
		aZ = g
		a0 = c
		a1 = gT
		a2 = ae
		a3 = i
		a4 = gU
		a5 = gV
		a6 = k
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	cy = m.Env.PyNumber_InPlaceAdd(m, k, aQ)
	a = m.M
	if cy == 0 {
		cS = 338
		cT = aQ
		cU = i
		cV = gY
		cW = k
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g3 {
		y = cy
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g4
	if g4 != 0 {
		y = cy
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = cy
	goto g
cO:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	hb = 0
	hc = Fn9121(m, i, c)
	a = m.M
	if !(hb <= hc) {
		dS = 340
		dT = hb
		goto N
	}
	if hc == 0 {
		q = i
		o = H
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		he = dK
		goto cZ
	}
	hd = dK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	he = hd
cZ:
	mA = m.G5
	if c != mA {
		goto c0
	}
	cz = 0
	dM = he
c1:
	if 1073741823 < dM {
		goto a7
	}
	hg = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	dN = 0
	hh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hi = hh + cz
	if dN < hi {
		goto c2
	}
	hj = dN
c3:
	if cz < 0 {
		goto c4
	}
	dO = cz
c5:
	hk = hh - dO
	hl = 0
	if hl < hk {
		goto c6
	}
	hm = hl
c7:
	aR = m.Env.PyTuple_FromArray(m, f+dO<<2+16, hm)
	a = m.M
	if aR != 0 {
		goto c8
	}
	dS = 341
	dT = dN
	goto N
c0:
	dL = Fn9093(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	if dL != -1 {
		hf = dL
		goto c9
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto bO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hf = mC
c9:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = hf
	dM = mD
	goto c1
c8:
	cA = m.Env.PyNumber_InPlaceAdd(m, H, aR)
	a = m.M
	if cA != 0 {
		goto bR
	}
	hn = h
	ho = aR
	hp = g
	hq = c
	hr = 341
	hs = i
	ht = H
	goto bw
c2:
	hj = hi
	goto c3
c4:
	dO = hj
	goto c5
c6:
	hm = hk
	goto c7
bP:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto a8
	}
	mG = m.G20
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hI, mH)
	a = m.M
	if mI != 0 {
		goto da
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hJ
	T = 342
	U = q
	V = hJ
	W = o
	goto c
a8:
	dR = Fn8892(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if dR != 0 {
		L = dR
		goto as
	}
	T = 342
	U = q
	V = 0
	W = o
	goto c
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
bL:
	cB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hL {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hL + 1
db:
	hM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hM {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hM + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	hN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hN {
		goto a9
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if hO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	bz = cB
	hP = 2
	aS = dU
	hQ = b + 180
	goto bM
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mL = m.G13
	if hW == mL {
		goto dd
	}
	mM = m.G11
	if hW != mM {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hX != 2 {
		bB = hX
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		h0 = hY
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h0 = mN
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	dV = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h1 <= 1073741823 {
		dY = dV
		h8 = h1
		h9 = bA
		goto bb
	}
	bD = dV
	bE = bA
bc:
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		bG = bD
		bH = bE
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ib
	if ib == 0 {
		ij = bD
		ik = l
		il = bE
		goto bd
	}
	bG = bD
	bH = bE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	B = bG
	C = q
	D = bH
	E = o
	goto ar
bd:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	bG = ij
	bH = il
	goto s
dg:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto be
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aT = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	if aT != 0 {
		goto dh
	}
	iX = 0
	goto an
bf:
	cS = 342
	cT = l
	cU = q
	cV = 0
	cW = o
	goto n
de:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto dg
	}
	goto bf
bb:
	*(*int32)(unsafe.Add(a, uint32(dY))) = h8 + 1
	bD = dY
	bE = h9
	goto bc
di:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h6 + 1
dj:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= h7 {
		bD = dX
		bE = bC
		goto bc
	}
	dY = dX
	h8 = h7
	h9 = bC
	goto bb
ba:
	if bB < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mO = m.G1
	mP = m.G34
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+107006, b+48)
	a = m.M
	goto bf
dd:
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h2 == 2 {
		goto di
	}
	bB = h2
	goto ba
dk:
	dW = 0
	h3 = 342
	if bB < dW {
		cS = h3
		cT = l
		cU = q
		cV = dW
		cW = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	h4 = m.G1
	if bB == 1 {
		goto dl
	}
	h5 = 29282
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4 + h5
	mS = m.G34
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, h4+55781, b+64)
	a = m.M
	cS = h3
	cT = l
	cU = q
	cV = dW
	cW = o
	goto n
dl:
	h5 = 107542
	goto dm
dh:
	bF = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bF == 0 {
		iX = 1
		goto an
	}
	ie = 0
	mW = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mX = Fn9088(m, mW, 2)
	a = m.M
	if !(ie <= mX) {
		ig = 0
		aX = h
		S = bF
		aY = ig
		aZ = g
		a0 = c
		a1 = 342
		a2 = ig
		a3 = q
		a4 = ie
		a5 = u
		a6 = o
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		bG = bF
		bH = aT
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		bG = bF
		bH = aT
		goto s
	}
	ij = bF
	ik = u
	il = aT
	goto bd
bI:
	m1 = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	p = m1
	goto bJ
bK:
	m2 = m.G5
	if p == m2 {
		m3 = m.G1
		m4 = m.G16
		m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
		m.Env.PyErr_SetString(m, m5, m3+67634)
		a = m.M
		m6 = m.G5
		af = h
		ag = B
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = c
		an = 345
		ao = m6
		ap = C
		aq = 0
		ar = D
		as = E
		goto i
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G9
	if m7 != m8 {
		goto dn
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if m9 != 1 {
		goto do
	}
	z = p
m:
	nb = m.Env.PyDict_Update(m, z, d)
	a = m.M
	if -1 < nb {
		goto dp
	}
	iu = 0
	nc = m.G4
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_ExceptionMatches(m, nd)
	a = m.M
	if ne == iu {
		goto ap
	}
	nf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nh = m.G1
	ni = m.G16
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+59230, b+32)
	a = m.M
	goto ap
bg:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = it
	goto m
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iq
	na = m.G9
	cD = Fn8882(m, na, b+184, -2147483647)
	a = m.M
	if cD != 0 {
		goto dq
	}
	cE = h
	cF = B
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = g
	cL = c
	cM = 345
	cN = p
	cO = C
	cP = iq
	cQ = D
	cR = E
	goto ab
do:
	cC = m.Env.PyDict_Copy(m, p)
	a = m.M
	if cC == 0 {
		cE = h
		cF = B
		cG = b
		cH = d
		cI = f
		cJ = e
		cK = g
		cL = c
		cM = 345
		cN = p
		cO = C
		cP = 0
		cQ = D
		cR = E
		goto ab
	}
	io = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < io {
		z = cC
		goto m
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ip
	if ip == 0 {
		it = cC
		goto bg
	}
	z = cC
	goto m
dq:
	ir = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ir {
		z = cD
		goto m
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = is
	if is != 0 {
		z = cD
		goto m
	}
	it = cD
	goto bg
dp:
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	nl = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[636])))
	nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if iy == 0 {
		goto dr
	}
	nn = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, e, ix)
	a = m.M
	bI = nn
ds:
	if bI != 0 {
		goto dt
	}
	d1 = h
	d2 = B
	d3 = b
	d4 = d
	d5 = f
	d6 = e
	d7 = g
	d8 = c
	d9 = 346
	ea = z
	eb = C
	ec = bi
	ed = D
	ee = E
	goto L
dr:
	no = m.Env.PyObject_GetAttr(m, e, ix)
	a = m.M
	bI = no
	goto ds
dt:
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(iz <= 1073741823) {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	if iA != 0 {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = B
	O = bI
	aU = c
	P = z
	aV = C
	Q = D
	R = E
	goto o
bH:
	ns = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[636])))
	nt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if iG == 0 {
		goto du
	}
	nu = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, j, iF, O)
	a = m.M
	iH = nu
dv:
	if 0 <= iH {
		goto dw
	}
	bJ = 352
t:
	at = h
	au = N
	av = R
	aa = b
	aw = d
	ax = f
	ay = O
	az = g
	aA = bJ
	aB = P
	aC = aU
	aD = aV
	aE = Q
	aF = j
	goto f
du:
	nv = m.Env.PyObject_SetAttr(m, j, iF, O)
	a = m.M
	iH = nv
	goto dv
dw:
	nw = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[634])))
	nx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(nx)+76))
	if iJ == 0 {
		goto dx
	}
	ny = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, j, iI, R)
	a = m.M
	iK = ny
dy:
	if 0 <= iK {
		goto dz
	}
	bJ = 353
	goto t
dx:
	nz = m.Env.PyObject_SetAttr(m, j, iI, R)
	a = m.M
	iK = nz
	goto dy
dz:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[622])))
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+76))
	if iM == 0 {
		goto dA
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, j, iL, P)
	a = m.M
	iN = nC
dB:
	if 0 <= iN {
		goto dC
	}
	bJ = 354
	goto t
dA:
	nD = m.Env.PyObject_SetAttr(m, j, iL, P)
	a = m.M
	iN = nD
	goto dB
dC:
	nE = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[632])))
	nF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if iP == 0 {
		goto dD
	}
	nG = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, j, iO, Q)
	a = m.M
	iQ = nG
dE:
	if 0 <= iQ {
		goto dF
	}
	bJ = 355
	goto t
dD:
	nH = m.Env.PyObject_SetAttr(m, j, iO, Q)
	a = m.M
	iQ = nH
	goto dE
dF:
	nI = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[635])))
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if iS == 0 {
		goto dG
	}
	nK = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, j, iR, N)
	a = m.M
	iT = nK
dH:
	if 0 <= iT {
		goto dI
	}
	bJ = 356
	goto t
dG:
	nL = m.Env.PyObject_SetAttr(m, j, iR, N)
	a = m.M
	iT = nL
	goto dH
dI:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iU + 1
dJ:
	cb = h
	cc = N
	cd = R
	a8 = b
	c0 = j
	c1 = d
	c2 = f
	c3 = O
	ce = g
	c4 = P
	cf = aU
	cg = aV
	ch = Q
	ci = j
	goto bA
bE:
	i3 = 107542
	goto bF
by:
	i7 = bK
	i8 = bL
	i9 = bM
	d0 = bN
	ja = bO
	jb = bP
	jc = bQ
	jd = bR
	je = bS
	jf = bT
	jg = 0
	jh = bV
	ji = bW
	goto am
}
func Fn10484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iQ, b, da, iR, b2, b3, db, b4, dc, iS, iT, dd, iU, de, iV, df int32
	var b5, iW, bo, iX, iY, iZ, bp, dg, dh, bq, di, b6, b7, dj, i0, dk int32
	var i1, dl, j, f, dm, br, d, aF, i2, dn, do, dp, i3, i4, i5, bs int32
	var dq, dr, ds, i6, dt, i7, du, i8, i9, aa, ja, dv, jb, dw, jc, jd int32
	var ab, je, dx, b8, bt, jf, jg, jh, dy, z, dz, dA, ji, dB, jj, dC int32
	var jk, jl, ao, jm, dD, bu, jn, jo, jp, dE, ac, dF, dG, jq, jr, dH int32
	var js, jt, dI, dJ, dK, dL, dM, A, dN, dO, aT, dP, dQ, dR, dS, dT int32
	var bv, dU, ju, jv, dV, dW, jw, jx, dX, jy, dY, jz, jA, b9, jB, jC int32
	var dZ, jD, d0, jE, h, d1, ca, jF, jG, aG, d2, d3, g, d4, d5, d6 int32
	var jH, bw, cb, d7, d8, jI, d9, ea, bx, B, C, cc, eb, jJ, i, ec int32
	var ed, jK, jL, ee, ef, by, eg, jM, eh, cd, ei, ej, aU, jN, jO, jP int32
	var jQ, ek, el, em, jR, jS, jT, bz, en, ce, eo, ep, cf, eq, aV, aW int32
	var er, es, o, et, eu, jU, cg, ap, aX, jV, jW, ev, ew, ex, ey, ez int32
	var c, e, eA, eB, eC, eD, jX, aY, jY, jZ, ch, j0, j1, j2, j3, eE int32
	var D, j4, j5, j6, j7, j8, ci, eF, eG, eH, eI, E, eJ, j9, aZ, ka int32
	var kb, cj, kc, kd, ke, kf, eK, F, kg, kh, ki, kj, kk, ck, eL, eM int32
	var eN, eO, kl, km, kn, eP, ko, eQ, kp, kq, a0, kr, ks, kt, t, eR int32
	var eS, eT, eU, ku, kv, kw, kx, G, eV, eW, ky, cl, eX, bA, kz, kA int32
	var kB, eY, p, eZ, e0, e1, kC, cm, kD, a1, e2, e3, kE, kF, kG, e4 int32
	var aq, cn, co, aH, e5, e6, kH, bB, kI, kJ, kK, e7, ad, e8, e9, kL int32
	var kM, fa, kN, kO, fb, fc, fd, fe, ff, H, fg, fh, fi, fj, fk, bC int32
	var fl, kP, kQ, cp, kR, kS, kT, kU, fm, I, kV, kW, kX, kY, kZ, cq int32
	var fn, fo, fp, fq, k0, k1, k2, fr, k3, fs, k4, k5, u, ft, fu, fv int32
	var fw, k6, k7, k8, k9, J, fx, fy, la, cr, fz, bD, lb, lc, ld, fA int32
	var q, fB, fC, fD, le, fE, fF, fG, bE, lf, lg, fH, fI, fJ, cs, lh int32
	var li, lj, lk, ll, a2, lm, ln, ct, lo, lp, lq, lr, fK, K, ls, lt int32
	var lu, lv, lw, cu, fL, fM, fN, fO, lx, ly, lz, fP, lA, fQ, lB, lC int32
	var v, fR, fS, fT, fU, lD, lE, lF, lG, L, fV, fW, lH, cv, fX, bF int32
	var lI, lJ, lK, fY, r, fZ, f0, f1, lL, cw, lM, a3, f2, f3, lN, lO int32
	var lP, f4, ar, cx, cy, aI, f5, f6, lQ, bG, lR, lS, lT, f7, ae, f8 int32
	var f9, lU, lV, ga, lW, lX, gb, gc, gd, ge, gf, N, gg, gh, gi, gj int32
	var gk, bH, gl, lY, lZ, l4, gm, l5, gn, l6, l7, as, gp, gq, gr, gs int32
	var l8, l9, ma, mb, gt, gu, mc, gv, md, gw, me, mf, w, gx, gy, gz int32
	var gA, mg, mh, mi, mj, O, gB, gC, mk, cz, gD, bI, ml, mm, mn, gE int32
	var P, gF, gG, mo, gH, cA, bJ, mp, mq, mr, gI, af, ms, mt, gJ, mu int32
	var mv, gK, gL, gM, gN, gO, Q, gP, gQ, gR, gS, gT, bK, gU, mw, mx int32
	var gV, gW, gX, my, gY, mz, gZ, mA, mB, x, g0, g1, g2, g3, mC, mD int32
	var mE, mF, k, g4, g5, g6, mG, mH, g7, g8, g9, mI, cB, bL, ha, s int32
	var hb, bM, hc, mJ, mK, hd, he, hf, hg, hh, cC, at, mL, mM, ag, hi int32
	var hj, hk, hl, mN, mO, hm, mP, mQ, hn, ho, hp, hq, hr, R, hs, ht int32
	var hu, hv, hw, bN, hx, mR, mS, hy, hz, hA, hB, hC, bO, bP, hD, hE int32
	var hF, S, T, U, V, hG, hH, a4, hI, hJ, hK, cD, cE, cF, cG, W int32
	var X, Y, cH, hL, hM, hN, cI, cJ, l, n, hO, mT, mU, cK, cL, cM int32
	var hP, hQ, mV, cN, mW, a5, hR, hS, mX, mY, mZ, hT, Z, m0, m1, cO int32
	var cP, hU, hV, hW, hX, a6, aJ, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, m2, h8, h9, m3, m4, m5, cQ, bQ, bR, bS, bT, ia, ib, ic, id int32
	var ie, ig, ih, ii, y, ah, ai, aj, ak, al, am, an, ij, ik, a7, cR int32
	var cS, cT, cU, cV, cW, cX, aK, aL, aM, aN, aO, aP, aQ, aR, aS, il int32
	var im, a8, a9, ba, bb, bc, bd, be, bf, au, av, aw, ax, ay, az, aA int32
	var aB, in, io, bU, bV, bW, bX, bY, aC, aD, ip, iq, ir, is, it, cY int32
	var cZ, c0, iu, iv, iw, ix, iy, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var iz, bg, bh, aE, bi, bZ, bj, bk, bl, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, b0, iM, iN, b1, iO, iP, bm, bn int32
	var m6 int64
	_, _, _, _, _, _ = iZ, i2, i5, jQ, jT, m5
	iQ = m.G0
	b = iQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	da = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	m6 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m6
	if l3 == 0 {
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto t
	}
	if b2 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto bI
	default:
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 59160
	i2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bK
	}
	dn = aF + 7868
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto bM
	}
	do = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto bO
	}
	dp = aF + 29282
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	i3 = m.G16
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, aF+106922, b)
	a = m.M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	ds = m.G1
	Fn10343(m, ds+59140, 420, ds+2132)
	a = m.M
	bm = b
	bn = 0
h:
	m.G0 = bm + 144
	return bn
X:
	if bk == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	if bl == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bi == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		goto Y
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if b0 == 0 {
		goto A
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iM {
		goto A
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iN
	if iN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+116))
	if b1 == 0 {
		bm = aE
		bn = bj
		goto h
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iO {
		bm = aE
		bn = bj
		goto h
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iP
	if iP != 0 {
		bm = aE
		bn = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bm = aE
	bn = bj
	goto h
B:
	iz = m.G1
	Fn10343(m, iz+59140, c8, iz+2132)
	a = m.M
	bg = c1
	bh = c2
	aE = c3
	bi = c4
	bZ = c5
	bj = c6
	bk = c7
	bl = c9
	goto X
Z:
	iy = 0
	c1 = iy
	c2 = iy
	c3 = b
	c4 = iu
	c5 = iv
	c6 = br
	c7 = d
	c8 = iw
	c9 = ix
	goto B
C:
	iu = 0
	iv = cY
	iw = cZ
	ix = c0
	goto Z
aa:
	cY = j
	cZ = it
	c0 = 0
	goto C
bQ:
	i6 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[639])))
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if du == 0 {
		goto bR
	}
	i8 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	aa = i8
bS:
	if aa != 0 {
		goto bT
	}
	it = 424
	goto aa
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dm + 1
bU:
	br = 0
	d = m.Env.PyList_New(m, br)
	a = m.M
	if d != 0 {
		goto bQ
	}
	it = 423
	goto aa
U:
	switch l2 + -1 {
	case 0:
		b6 = 0
		goto ab
	case 1:
		goto bV
	default:
		goto bJ
	}
t:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dg {
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh
	if dh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto g
V:
	iS = m.G1
	iT = Fn10435(m, l3, l1+l2<<2, b+120, b+112, l2, b2, iS+59160)
	a = m.M
	if iT < 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dd != 0 {
		b5 = dd
		goto bW
	}
	iU = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < de {
		goto bX
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = de + 1
bX:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	b5 = df
bW:
	if l2 != 0 {
		j = b5
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iW != 0 {
		j = b5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 59160
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 107542
	iX = m.G16
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, bo+106922, b+80)
	a = m.M
	goto t
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dc + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	goto V
bI:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < db {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = db + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	goto W
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dj {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dj + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if b6 != 0 {
		j = b6
		goto i
	}
	i0 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < dk {
		goto b1
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = dk + 1
b1:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	j = dl
	goto i
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < di {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	b6 = bq
	goto ab
bK:
	dn = aF + 8549
	goto bL
bM:
	do = 1
	goto bN
bO:
	dp = aF + 107542
	goto bP
bR:
	i9 = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	aa = i9
	goto bS
bT:
	ja = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[640])))
	jb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dw == 0 {
		goto b3
	}
	jc = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, f, dv)
	a = m.M
	ab = jc
b4:
	if ab != 0 {
		goto b5
	}
	cY = j
	cZ = 427
	c0 = aa
	goto C
b3:
	jd = m.Env.PyObject_GetAttr(m, f, dv)
	a = m.M
	ab = jd
	goto b4
b5:
	je = m.G1
	dx = 427
	b8 = 0
	bt = m.Env.PyObject_Str(m, ab)
	a = m.M
	if bt == b8 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[641])))
	jg = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jh = m.G33
	if jg == jh {
		z = bt
		goto b6
	}
	dy = Fn10453(m, bt, jf)
	a = m.M
	if dy == 0 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	z = dy
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	ji = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[642])))
	jj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dC == 0 {
		goto b7
	}
	jk = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, f, dB)
	a = m.M
	ao = jk
b8:
	if ao != 0 {
		goto b9
	}
	dN = 0
	dO = 427
ca:
	aT = 0
	aK = aT
	aL = dN
	aM = aT
	aN = aT
	aO = j
	aP = dO
	aQ = z
	aR = aT
	aS = aT
D:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < il {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = im
	if im != 0 {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a8 = aK
	a9 = aL
	ba = aM
	bb = aN
	bc = aO
	bd = aP
	be = aR
	bf = aS
E:
	if a9 == 0 {
		bU = a8
		bV = ba
		bW = bb
		bX = bc
		bY = bd
		aC = be
		aD = bf
		goto F
	}
	au = a8
	av = a9
	aw = ba
	ax = bb
	ay = bc
	az = bd
	aA = be
	aB = bf
k:
	in = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < in {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	if io != 0 {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bU = au
	bV = aw
	bW = ax
	bX = ay
	bY = az
	aC = aA
	aD = aB
F:
	if aC == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto G
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if aD == 0 {
		goto H
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ir {
		goto H
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = is
	if is != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	c1 = bV
	c2 = bW
	c3 = b
	c4 = bU
	c5 = bX
	c6 = br
	c7 = d
	c8 = bY
	c9 = aa
	goto B
ad:
	cX = 0
	if cV == cX {
		a8 = a7
		a9 = a7
		ba = cR
		bb = cS
		bc = cT
		bd = cU
		be = cW
		bf = cX
		goto E
	}
	aK = a7
	aL = a7
	aM = cR
	aN = cS
	aO = cT
	aP = cU
	aQ = cV
	aR = cW
	aS = cX
	goto D
e:
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	a7 = ah
	cR = ai
	cS = aj
	cT = ak
	cU = al
	cV = an
	cW = am
	goto ad
af:
	ii = 0
	y = ib
	ah = ic
	ai = id
	aj = ie
	ak = ig
	al = ih
	am = ii
	an = ii
	goto e
j:
	ia = 0
	ib = bQ
	ic = bR
	id = ia
	ie = ia
	ig = bS
	ih = bT
	goto af
b7:
	jl = m.Env.PyObject_GetAttr(m, f, dB)
	a = m.M
	ao = jl
	goto b8
ag:
	cQ = 0
	y = ao
	ah = cQ
	ai = dD
	aj = cQ
	ak = j
	al = 427
	am = cQ
	an = z
	goto e
cb:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT <= bv {
		goto aj
	}
	if bv <= dT>>1 {
		goto aj
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dU + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv + 1
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+bv<<2))) = A
cd:
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	jw = m.G5
	if j != jw {
		h = j
		goto al
	}
	jx = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[643])))
	jy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dY == 0 {
		goto ce
	}
	jz = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, f, dX)
	a = m.M
	b9 = jz
cf:
	jB = m.G5
	if b9 != 0 {
		goto cg
	}
	cY = jB
	cZ = 431
	c0 = aa
	goto C
b9:
	jm = m.G1
	dD = 0
	bu = m.Env.PyObject_Str(m, ao)
	a = m.M
	if bu == dD {
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[641])))
	jo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jp = m.G33
	if jo == jp {
		ac = bu
		goto ch
	}
	dE = Fn10453(m, bu, jn)
	a = m.M
	if dE == 0 {
		goto ag
	}
	ac = dE
ch:
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	dH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	js = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	A = Fn10454(m, b+120, 3, js+jt+1, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if A != 0 {
		goto cb
	}
	dN = ac
	dO = 427
	goto ca
aj:
	jv = m.Env.PyList_Append(m, d, A)
	a = m.M
	if jv != -1 {
		goto cd
	}
	bQ = A
	bR = 0
	bS = j
	bT = 427
	goto j
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d1 + 1
ci:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, jG, b+136, int32(-2147483647), ca)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if aG != 0 {
		goto cj
	}
	iu = ca
	iv = h
	iw = 432
	ix = aa
	goto Z
ce:
	jA = m.Env.PyObject_GetAttr(m, f, dX)
	a = m.M
	b9 = jA
	goto cf
cg:
	jC = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dZ {
		goto ao
	}
	jD = m.G5
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	if d0 != 0 {
		goto ao
	}
	jE = m.G5
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
ao:
	h = b9
	goto al
cj:
	g = m.Env.PySequence_List(m, aG)
	a = m.M
	if g == 0 {
		bQ = aG
		bR = 0
		bS = h
		bT = 432
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ap:
	d6 = 0
	jH = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(d6 <= jH) {
		bw = 0
		au = d6
		av = g
		aw = bw
		ax = bw
		ay = h
		az = 432
		aA = bw
		aB = bw
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		d8 = cb
		goto ck
	}
	d7 = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	d8 = d7
ck:
	jI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jI {
		goto cl
	}
	d9 = 0
	cK = d9
	cL = d8
	cM = d9
cm:
	if 1073741823 < cL {
		goto aq
	}
	hP = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	hQ = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[646])))
	cN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[647])))
	mW = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cN, mW)
	a = m.M
	if a5 == 0 {
		goto cn
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		Z = a5
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR + 1
	Z = a5
ar:
	m0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m1 = m.G32
	if m0 == m1 {
		goto co
	}
	a6 = Z
	aJ = 0
	hY = b + 140
	hZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	h0 = Fn10335(m, a6, hY, hZ)
	a = m.M
	if aJ == 0 {
		goto I
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto I
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	h3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h3 {
		goto as
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h4
	if h4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
as:
	if h0 == 0 {
		goto J
	}
	bg = cK
	bh = cM
	aE = b
	bi = g
	bZ = h
	bj = h0
	bk = d
	bl = aa
	goto X
at:
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h6 {
		goto au
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h7
	if h7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	m2 = Fn10455(m)
	a = m.M
	if m2 != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h5
	h8 = m.G1
	if ap != 0 {
		goto cr
	}
	h9 = 29282
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8 + h9
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, h8+55781, b+64)
	a = m.M
cq:
	a7 = g
	cR = B
	cS = C
	cT = h
	cU = 433
	cV = ap
	cW = 0
	goto ad
cl:
	ea = b + 140
	bx = 0
	B = bx
	C = bx
	cc = bx
	eb = bx
ct:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(jJ+cc)))
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
cu:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jK = m.G13
	if ed == jK {
		goto cv
	}
	jL = m.G11
	if ed != jL {
		goto cw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee != 2 {
		aU = ee
		goto av
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eg {
		eh = ef
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eg + 1
	jM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = jM
cx:
	cd = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ei <= 1073741823 {
		ep = by
		cf = cd
		eq = ei
		goto aw
	}
	aV = by
	aW = cd
ax:
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		c = aV
		e = aW
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es == 0 {
		ex = aV
		ey = i
		ez = aW
		goto ay
	}
	c = aV
	e = aW
l:
	if B == 0 {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto K
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if C == 0 {
		goto L
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	jX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[648])))
	jY = m.G5
	if aY != jY {
		goto cy
	}
	jZ = m.G5
	if e != jZ {
		goto m
	}
a:
	hO = eb + 1
	mT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hO < mT {
		B = c
		C = e
		cc = cc + 4
		eb = hO
		goto ct
	}
	mU = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = c
	cL = mU
	cM = e
	goto cm
ay:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	c = ex
	e = ez
	goto l
cz:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	jU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(jU)+112))
	ap = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap != 0 {
		goto cA
	}
	h5 = 0
	goto at
aA:
	ib = i
	ic = g
	id = B
	ie = C
	ig = h
	ih = 433
	goto af
cw:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto cz
	}
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = eq + 1
	aV = ep
	aW = cf
	goto ax
cB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = en + 1
cC:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741824 <= eo {
		aV = bz
		aW = ce
		goto ax
	}
	ep = bz
	cf = ce
	eq = eo
	goto aw
av:
	if aU < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jN = m.G1
	jO = m.G34
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, jN+107006, b+32)
	a = m.M
	goto aA
cv:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej == 2 {
		goto cB
	}
	aU = ej
	goto av
cD:
	ek = 0
	if aU < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	el = m.G1
	if aU == 1 {
		goto cF
	}
	em = 29282
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	jR = m.G34
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, el+55781, b+48)
	a = m.M
cE:
	y = i
	ah = g
	ai = B
	aj = C
	ak = h
	al = 433
	am = 0
	an = ek
	goto e
cF:
	em = 107542
	goto cG
cA:
	aX = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aX == 0 {
		h5 = 1
		goto at
	}
	jV = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jW = Fn10450(m, jV, 2)
	a = m.M
	if !(0 <= jW) {
		aK = g
		aL = g
		aM = B
		aN = C
		aO = h
		aP = 433
		aQ = ap
		aR = aX
		aS = o
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ev {
		c = ap
		e = aX
		goto l
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		c = ap
		e = aX
		goto l
	}
	ex = ap
	ey = o
	ez = aX
	goto ay
b:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = l
	aA = 0
	aB = n
	goto k
aB:
	if eI != 0 {
		goto a
	}
	E = 0
	eJ = m.Env.PySequence_Contains(m, h, c)
	a = m.M
	if E <= eJ {
		goto cH
	}
	l = 436
	n = E
	goto b
m:
	eE = 434
	D = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	if D != 0 {
		goto cI
	}
	l = eE
	n = 0
	goto b
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j0 = m.G25
	if ch == j0 {
		goto m
	}
	j1 = m.G27
	if ch != j1 {
		goto cJ
	}
	if e == aY {
		goto a
	}
	goto m
cJ:
	j2 = m.G33
	if ch != j2 {
		goto m
	}
	if e == aY {
		goto a
	}
	j3 = m.Env.PyUnicode_Equal(m, e, aY)
	a = m.M
	eI = base.B2i32(j3 != 0)
	goto aB
cI:
	j4 = m.G26
	if D == j4 {
		goto aC
	}
	j5 = m.G14
	if D == j5 {
		goto aC
	}
	j6 = m.G5
	if D != j6 {
		goto cK
	}
aC:
	j7 = m.G26
	ci = base.B2i32(D == j7)
cL:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	eH = 0
	if ci < eH {
		l = eE
		n = eH
		goto b
	}
	eI = ci
	goto aB
cK:
	j8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	ci = j8
	goto cL
cH:
	if eJ == 0 {
		goto a
	}
	j9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[649])))
	ka = m.G5
	if aZ != ka {
		goto cM
	}
	kb = m.G5
	if c != kb {
		goto n
	}
M:
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&1 == 0 {
		goto aE
	}
	kn = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[643])))
	ko = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eQ == 0 {
		goto cN
	}
	kp = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	t = kp
cO:
	if t != 0 {
		goto cP
	}
	l = 439
	n = E
	goto b
N:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = cI
	aA = cJ
	aB = 0
	goto k
aF:
	hN = 0
	y = hL
	ah = g
	ai = c
	aj = e
	ak = h
	al = hM
	am = hN
	an = hN
	goto e
O:
	hL = cH
	hM = 439
	goto aF
c:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = W
	aA = X
	aB = Y
	goto k
P:
	y = cD
	ah = g
	ai = c
	aj = e
	ak = h
	al = cE
	am = cF
	an = cG
	goto e
aG:
	y = p
	ah = g
	ai = c
	aj = e
	ak = h
	al = co
	am = 0
	an = aH
	goto e
aH:
	cD = hI
	cE = hJ
	cF = hK
	cG = 0
	goto P
f:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto a
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hG {
		goto a
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hH
	if hH != 0 {
		goto a
	}
	a4 = H
	goto f
d:
	aK = g
	aL = g
	aM = c
	aN = e
	aO = h
	aP = S
	aQ = T
	aR = U
	aS = V
	goto D
aJ:
	S = hD
	T = hE
	U = hF
	V = 0
	goto d
o:
	hD = bO
	hE = bP
	hF = 0
	goto aJ
aK:
	hB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hB {
		goto a
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hC
	if hC != 0 {
		goto a
	}
	a4 = R
	goto f
aL:
	hA = 0
	y = hz
	ah = g
	ai = c
	aj = e
	ak = h
	al = hy
	am = hA
	an = hA
	goto e
p:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[650])))
	ag = m.Env.PyObject_Format(m, at, mM)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hi {
		goto aM
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hj
	if hj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	hk = 441
	hl = 0
	if ag != 0 {
		goto cQ
	}
	S = hk
	T = q
	U = 0
	V = hl
	goto d
aN:
	ll = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[651])))
	lm = m.G5
	if a2 != lm {
		goto cR
	}
	ln = m.G5
	if c != ln {
		goto q
	}
Q:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+87)))
	if ly&16 == 0 {
		goto aO
	}
	lz = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[643])))
	lA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fQ == 0 {
		goto cS
	}
	lB = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, f, fP)
	a = m.M
	v = lB
cT:
	if v != 0 {
		goto cU
	}
	l = 443
	n = E
	goto b
r:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+87)))
	if k1&1 == 0 {
		goto aN
	}
	k2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[643])))
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fs == 0 {
		goto cV
	}
	k4 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, f, fr)
	a = m.M
	u = k4
cW:
	if u != 0 {
		goto cX
	}
	l = 441
	n = E
	goto b
aP:
	if fq == 0 {
		goto aN
	}
	goto r
s:
	fm = 440
	I = m.Env.PyObject_RichCompare(m, c, a0, int32(2))
	a = m.M
	if I == 0 {
		l = fm
		n = E
		goto b
	}
	kV = m.G26
	if I == kV {
		goto aQ
	}
	kW = m.G14
	if I == kW {
		goto aQ
	}
	kX = m.G5
	if I != kX {
		goto cY
	}
aQ:
	kY = m.G26
	cq = base.B2i32(I == kY)
cZ:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	fp = 0
	if cq < fp {
		cI = fm
		cJ = fp
		goto N
	}
	fq = cq
	goto aP
c0:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = m.G25
	if cp == kR {
		goto s
	}
	kS = m.G27
	if cp != kS {
		goto c1
	}
	if c == a0 {
		goto r
	}
	goto s
cN:
	kt = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	t = kt
	goto cO
aE:
	kq = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[652])))
	kr = m.G5
	if a0 != kr {
		goto c0
	}
	ks = m.G5
	if c != ks {
		goto s
	}
	goto r
aS:
	if eO == 0 {
		goto aE
	}
	goto M
n:
	eK = 438
	F = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if F == 0 {
		l = eK
		n = E
		goto b
	}
	kg = m.G26
	if F == kg {
		goto aT
	}
	kh = m.G14
	if F == kh {
		goto aT
	}
	ki = m.G5
	if F != ki {
		goto c2
	}
aT:
	kj = m.G26
	ck = base.B2i32(F == kj)
c3:
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aU
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	eN = 0
	if ck < eN {
		cI = eK
		cJ = eN
		goto N
	}
	eO = ck
	goto aS
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = m.G25
	if cj == kc {
		goto n
	}
	kd = m.G27
	if cj != kd {
		goto c4
	}
	if c == aZ {
		goto M
	}
	goto n
c4:
	ke = m.G33
	if cj != ke {
		goto n
	}
	if c == aZ {
		goto M
	}
	kf = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	eO = base.B2i32(kf != 0)
	goto aS
c2:
	kk = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ck = kk
	goto c3
cP:
	eR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	if eT == 0 {
		goto aV
	}
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if eU == 0 {
		goto aV
	}
	ku = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, t, c)
	a = m.M
	G = ku
aW:
	if G == 0 {
		cH = t
		goto O
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	ky = m.G1
	cl = 0
	eX = 439
	bA = m.Env.PyObject_Str(m, G)
	a = m.M
	if bA == cl {
		W = eX
		X = G
		Y = cl
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[641])))
	kA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kB = m.G33
	if kA == kB {
		p = bA
		goto c5
	}
	eY = Fn10453(m, bA, kz)
	a = m.M
	if eY == 0 {
		W = eX
		X = G
		Y = cl
		goto c
	}
	p = eY
c5:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aY
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	e1 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[646])))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[653])))
	kD = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cm, kD)
	a = m.M
	if a1 == 0 {
		goto c6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		aq = a1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e2 + 1
	aq = a1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	co = 439
	aH = Fn10335(m, aq, ea, -2147483647)
	a = m.M
	if aH == cn {
		cD = p
		cE = co
		cF = aq
		cG = cn
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		goto a0
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e6
	if e6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	kH = m.G1
	bB = m.Env.PyObject_Str(m, aH)
	a = m.M
	if bB == 0 {
		goto aG
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[641])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	kK = m.G33
	if kJ == kK {
		ad = bB
		goto c7
	}
	e7 = Fn10453(m, bB, kI)
	a = m.M
	if e7 == 0 {
		goto aG
	}
	ad = e7
c7:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a1:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	fa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	kN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fc = 25
	fd = 31
	fe = 2
	ff = 7
	H = Fn10454(m, b+120, 3, kN+kO+1, fb<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fb)>>(uint(fe)%32))&ff|(fa<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fa)>>(uint(fe)%32))&ff))
	a = m.M
	if H == 0 {
		hI = p
		hJ = co
		hK = ad
		goto aH
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto a2
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fi {
		goto a3
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	if fj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a3:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fk <= bC {
		goto a4
	}
	if bC <= fk>>1 {
		goto a4
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kP+bC<<2))) = H
	goto aI
aV:
	if eS == 0 {
		goto c9
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if kv != 0 {
		kw = Fn10451(m, t, c)
		a = m.M
		G = kw
		goto aW
	}
c9:
	kx = Fn10452(m, t, c)
	a = m.M
	G = kx
	goto aW
c6:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto da
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e3, kF)
	a = m.M
	if kG == 0 {
		cH = p
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	e4 = Fn10336(m, cm)
	a = m.M
	if e4 == 0 {
		cH = p
		goto O
	}
	aq = e4
	goto aZ
a4:
	kQ = m.Env.PyList_Append(m, d, H)
	a = m.M
	if kQ != -1 {
		goto aI
	}
	bO = 439
	bP = H
	goto o
c1:
	kT = m.G33
	if cp != kT {
		goto s
	}
	if c == a0 {
		goto r
	}
	kU = m.Env.PyUnicode_Equal(m, c, a0)
	a = m.M
	fq = base.B2i32(kU != 0)
	goto aP
cY:
	kZ = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cq = kZ
	goto cZ
cV:
	k5 = m.Env.PyObject_GetAttr(m, f, fr)
	a = m.M
	u = k5
	goto cW
cX:
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fv == 0 {
		goto a5
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == 0 {
		goto a5
	}
	k6 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, u, c)
	a = m.M
	J = k6
a6:
	if J != 0 {
		goto db
	}
	bO = 441
	bP = u
	goto o
a5:
	if fu == 0 {
		goto dc
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if k7 != 0 {
		k8 = Fn10451(m, u, c)
		a = m.M
		J = k8
		goto a6
	}
dc:
	k9 = Fn10452(m, u, c)
	a = m.M
	J = k9
	goto a6
db:
	fx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	la = m.G1
	cr = 0
	fz = 441
	bD = m.Env.PyObject_Str(m, J)
	a = m.M
	if bD == cr {
		W = fz
		X = J
		Y = cr
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[641])))
	lc = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ld = m.G33
	if lc == ld {
		q = bD
		goto dd
	}
	fA = Fn10453(m, bD, lb)
	a = m.M
	if fA == 0 {
		W = fz
		X = J
		Y = cr
		goto c
	}
	q = fA
dd:
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto a8
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if le&1 == 0 {
		goto de
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		at = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
	at = e
	goto p
de:
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if fF == 0 {
		goto R
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if fG == 0 {
		goto R
	}
	bE = m.T0[fG].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bE == 0 {
		goto R
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lg = m.G27
	if lf == lg {
		at = bE
		goto p
	}
	fH = Fn10446(m, bE)
	a = m.M
	if fH != 0 {
		at = fH
		goto p
	}
	fI = 0
	S = 441
	T = q
	U = fI
	V = fI
	goto d
R:
	fJ = 441
	cs = 0
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != cs {
		S = fJ
		T = q
		U = cs
		V = 0
		goto d
	}
	li = m.G1
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+77750)
	a = m.M
	S = fJ
	T = q
	U = cs
	V = 0
	goto d
S:
	hL = cC
	hM = 443
	goto aF
a9:
	y = r
	ah = g
	ai = c
	aj = e
	ak = h
	al = cy
	am = 0
	an = aI
	goto e
ba:
	hg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hg {
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hh
	if hh != 0 {
		goto a
	}
	a4 = N
	goto f
aO:
	l4 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[654])))
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gn == 0 {
		goto df
	}
	l6 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, f, gm)
	a = m.M
	as = l6
dg:
	if as != 0 {
		goto dh
	}
	l = 444
	n = E
	goto b
bb:
	if fO == 0 {
		goto aO
	}
	goto Q
q:
	fK = 442
	K = m.Env.PyObject_RichCompare(m, c, a2, int32(2))
	a = m.M
	if K == 0 {
		l = fK
		n = E
		goto b
	}
	ls = m.G26
	if K == ls {
		goto bc
	}
	lt = m.G14
	if K == lt {
		goto bc
	}
	lu = m.G5
	if K != lu {
		goto di
	}
bc:
	lv = m.G26
	cu = base.B2i32(K == lv)
dj:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bd
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	fN = 0
	if cu < fN {
		cI = fK
		cJ = fN
		goto N
	}
	fO = cu
	goto bb
cR:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lo = m.G25
	if ct == lo {
		goto q
	}
	lp = m.G27
	if ct != lp {
		goto dk
	}
	if c == a2 {
		goto Q
	}
	goto q
dk:
	lq = m.G33
	if ct != lq {
		goto q
	}
	if c == a2 {
		goto Q
	}
	lr = m.Env.PyUnicode_Equal(m, c, a2)
	a = m.M
	fO = base.B2i32(lr != 0)
	goto bb
di:
	lw = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	cu = lw
	goto dj
cS:
	lC = m.Env.PyObject_GetAttr(m, f, fP)
	a = m.M
	v = lC
	goto cT
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+52))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	if fT == 0 {
		goto be
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto be
	}
	lD = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	L = lD
bf:
	if L == 0 {
		cC = v
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	lH = m.G1
	cv = 0
	fX = 443
	bF = m.Env.PyObject_Str(m, L)
	a = m.M
	if bF == cv {
		W = fX
		X = L
		Y = cv
		goto c
	}
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[641])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	lK = m.G33
	if lJ == lK {
		r = bF
		goto dl
	}
	fY = Fn10453(m, bF, lI)
	a = m.M
	if fY == 0 {
		W = fX
		X = L
		Y = cv
		goto c
	}
	r = fY
dl:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bh
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	f1 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[646])))
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[655])))
	lM = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, cw, lM)
	a = m.M
	if a3 == 0 {
		goto dm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f2 {
		ar = a3
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f2 + 1
	ar = a3
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = 443
	aI = Fn10335(m, ar, ea, -2147483647)
	a = m.M
	if aI == cx {
		cD = r
		cE = cy
		cF = ar
		cG = cx
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f5 {
		goto bj
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f6
	if f6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	lQ = m.G1
	bG = m.Env.PyObject_Str(m, aI)
	a = m.M
	if bG == 0 {
		goto a9
	}
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[641])))
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lT = m.G33
	if lS == lT {
		ae = bG
		goto dn
	}
	f7 = Fn10453(m, bG, lR)
	a = m.M
	if f7 == 0 {
		goto a9
	}
	ae = f7
dn:
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f8 {
		goto bk
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f9
	if f9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bk:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	ga = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	lW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	gc = 25
	gd = 31
	ge = 2
	gf = 7
	N = Fn10454(m, b+120, 3, lW+lX+1, gb<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(gb)>>(uint(ge)%32))&gf|(ga<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(ga)>>(uint(ge)%32))&gf))
	a = m.M
	if N == 0 {
		hI = r
		hJ = cy
		hK = ae
		goto aH
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto bl
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gi {
		goto bm
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gj
	if gj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bm:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gk <= bH {
		goto bn
	}
	if bH <= gk>>1 {
		goto bn
	}
	gl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gl {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gl + 1
do:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH + 1
	lY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lY+bH<<2))) = N
	goto ba
be:
	if fS == 0 {
		goto dp
	}
	lE = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if lE != 0 {
		lF = Fn10451(m, v, c)
		a = m.M
		L = lF
		goto bf
	}
dp:
	lG = Fn10452(m, v, c)
	a = m.M
	L = lG
	goto bf
dm:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dq
	}
	lN = m.G20
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, f3, lO)
	a = m.M
	if lP == 0 {
		cC = r
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	f4 = Fn10336(m, cw)
	a = m.M
	if f4 == 0 {
		cC = r
		goto S
	}
	ar = f4
	goto bi
bn:
	lZ = m.Env.PyList_Append(m, d, N)
	a = m.M
	if lZ != -1 {
		goto ba
	}
	bO = 443
	bP = N
	goto o
df:
	l7 = m.Env.PyObject_GetAttr(m, f, gm)
	a = m.M
	as = l7
	goto dg
dh:
	gp = 0
	gq = m.Env.PySequence_Contains(m, as, c)
	a = m.M
	if !(gp <= gq) {
		hD = 444
		hE = as
		hF = gp
		goto aJ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto bo
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	if gq != 1 {
		goto dr
	}
	l8 = m.G26
	if e == l8 {
		goto bp
	}
	l9 = m.G14
	if e == l9 {
		goto bp
	}
	ma = m.G5
	if e != ma {
		goto ds
	}
bp:
	mb = m.G26
	gX = base.B2i32(e == mb)
dt:
	if gX == 0 {
		goto a
	}
	my = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[643])))
	mz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gZ == 0 {
		goto du
	}
	mA = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, f, gY)
	a = m.M
	x = mA
dv:
	if x != 0 {
		goto dw
	}
	l = 446
	n = 0
	goto b
dr:
	mc = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[643])))
	md = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gw == 0 {
		goto dx
	}
	me = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, f, gv)
	a = m.M
	w = me
dy:
	if w != 0 {
		goto dz
	}
	l = 448
	n = 0
	goto b
ds:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gt <= gu {
		gX = gu
		goto dt
	}
	l = 445
	n = gt
	goto b
dx:
	mf = m.Env.PyObject_GetAttr(m, f, gv)
	a = m.M
	w = mf
	goto dy
dz:
	gx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+52))
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+56))
	if gz == 0 {
		goto bq
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if gA == 0 {
		goto bq
	}
	mg = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, w, c)
	a = m.M
	O = mg
br:
	if O != 0 {
		goto dA
	}
	bO = 448
	bP = w
	goto o
bq:
	if gy == 0 {
		goto dB
	}
	mh = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if mh != 0 {
		mi = Fn10451(m, w, c)
		a = m.M
		O = mi
		goto br
	}
dB:
	mj = Fn10452(m, w, c)
	a = m.M
	O = mj
	goto br
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto bs
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	mk = m.G1
	cz = 0
	gD = 448
	bI = m.Env.PyObject_Str(m, O)
	a = m.M
	if bI == cz {
		W = gD
		X = O
		Y = cz
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[641])))
	mm = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	mn = m.G33
	if mm == mn {
		P = bI
		goto dC
	}
	gE = Fn10453(m, bI, ml)
	a = m.M
	if gE == 0 {
		W = gD
		X = O
		Y = cz
		goto c
	}
	P = gE
dC:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto bt
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bt:
	mo = m.G1
	gH = 448
	cA = 0
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	if bJ == cA {
		goto bu
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[641])))
	mq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mr = m.G33
	if mq == mr {
		af = bJ
		goto dD
	}
	gI = Fn10453(m, bJ, mp)
	a = m.M
	if gI == 0 {
		goto bu
	}
	af = gI
dD:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	mu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gL = 25
	gM = 31
	gN = 2
	gO = 7
	Q = Fn10454(m, b+120, 3, mu+mv+1, gK<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gK)>>(uint(gN)%32))&gO|(gJ<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gJ)>>(uint(gN)%32))&gO))
	a = m.M
	if Q != 0 {
		goto dE
	}
	S = gH
	T = P
	U = af
	V = cA
	goto d
bu:
	S = gH
	T = P
	U = 0
	V = cA
	goto d
dE:
	gP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gP {
		goto bv
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gQ
	if gQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bv:
	gR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gR {
		goto bw
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	if gS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bw:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gT <= bK {
		goto bx
	}
	if bK <= gT>>1 {
		goto bx
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gU {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	mw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mw+bK<<2))) = Q
dG:
	gV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gV {
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gW
	if gW != 0 {
		goto a
	}
	a4 = Q
	goto f
bx:
	mx = m.Env.PyList_Append(m, d, Q)
	a = m.M
	if mx != -1 {
		goto dG
	}
	hy = 448
	hz = Q
	goto aL
du:
	mB = m.Env.PyObject_GetAttr(m, f, gY)
	a = m.M
	x = mB
	goto dv
dw:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+52))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g2 == 0 {
		goto by
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto by
	}
	mC = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, x, c)
	a = m.M
	k = mC
bz:
	g4 = 0
	if k == g4 {
		hf = x
		goto bA
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g5 {
		goto bB
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mH = m.G33
	if mG != mH {
		goto dH
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if g7 <= 1073741823 {
		goto dI
	}
	s = k
T:
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hb <= bM {
		goto bC
	}
	if bM <= hb>>1 {
		goto bC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hc + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mJ+bM<<2))) = s
dK:
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto a
	}
	a4 = s
	goto f
by:
	if g1 == 0 {
		goto dL
	}
	mD = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if mD != 0 {
		mE = Fn10451(m, x, c)
		a = m.M
		k = mE
		goto bz
	}
dL:
	mF = Fn10452(m, x, c)
	a = m.M
	k = mF
	goto bz
bA:
	S = 446
	T = hf
	U = 0
	V = g4
	goto d
bD:
	if 1073741823 < cB {
		s = bL
		goto T
	}
	ha = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ha
	if ha != 0 {
		s = bL
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = bL
	goto T
dH:
	g9 = m.Env.PyObject_Str(m, k)
	a = m.M
	if g9 != 0 {
		goto dM
	}
	W = 446
	X = k
	Y = 0
	goto c
dI:
	g8 = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = g8
	cB = g8
	bL = k
	goto bD
dM:
	mI = *(*int32)(unsafe.Add(a, uint32(k)))
	cB = mI
	bL = g9
	goto bD
bC:
	mK = m.Env.PyList_Append(m, d, s)
	a = m.M
	if mK == -1 {
		hf = s
		goto bA
	}
	goto dK
cQ:
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	hm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	mP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	R = Fn10454(m, b+120, 3, mP+mQ+1, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hm<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hm)>>(uint(hq)%32))&hr))
	a = m.M
	if R == 0 {
		S = hk
		T = q
		U = ag
		V = hl
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto bE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bE:
	hu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hu {
		goto bF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hv
	if hv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bF:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw <= bN {
		goto bG
	}
	if bN <= hw>>1 {
		goto bG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hx + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN + 1
	mR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mR+bN<<2))) = R
	goto aK
bG:
	mS = m.Env.PyList_Append(m, d, R)
	a = m.M
	if mS != -1 {
		goto aK
	}
	hy = 441
	hz = R
	goto aL
J:
	c1 = cK
	c2 = cM
	c3 = b
	c4 = g
	c5 = h
	c6 = br
	c7 = d
	c8 = 451
	c9 = aa
	goto B
cn:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dO
	}
	mX = m.G20
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, hS, mY)
	a = m.M
	if mZ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	hT = Fn10336(m, cN)
	a = m.M
	if hT == 0 {
		goto J
	}
	Z = hT
	goto ar
co:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hU {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hU + 1
dP:
	hV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hV + 1
dQ:
	hW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hW {
		goto bH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hX
	if hX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	a6 = cO
	aJ = cP
	hY = b + 136
	hZ = 2
	goto cp
cr:
	h9 = 107542
	goto cs
}
