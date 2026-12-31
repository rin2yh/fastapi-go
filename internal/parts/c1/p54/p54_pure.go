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
	Fn1193(m, bL+44671, f, bL+2429)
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
	m.Env.PyErr_SetString(m, gr, gp+104007)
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
	bS = m.Env.PyImport_AddModuleRef(m, bR+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2]))) = bS
	if bS == 0 {
		e = bf
		f = 1
		goto a
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+68928)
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
	gu = m.Env.PyObject_SetAttrString(m, gs, bg+88571, gt)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 44676
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi + 58132
	bX = c + 48
	gw = m.Env.PyOS_snprintf(m, bX, int32(200), bi+79590, c+bW)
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
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+107423, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5]))) = b3
	if b3 == 0 {
		e = b1
		f = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+107423, b4)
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
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+166768+bl))))
	aj = b8
	aW = gA | 65280
	Y = bl + 1
ap:
	if aW&1 == 0 {
		goto aq
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+166768+Y))))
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
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+165776+a0))))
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
	cb = gD + 166768 + Y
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
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+166768+Y+2))))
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
	m.Env.PyErr_SetString(m, nc, na+78094)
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
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cj+166672+a3+96))))
	ck = gK & 1023
	cl = m.Env.PyBytes_FromStringAndSize(m, aq+bt, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+917860+a3+1264))) = cl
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
	*(*int32)(unsafe.Add(a, uint32(gJ+917860+a0+272))) = a2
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL+917860+bw)))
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
	bx = cs + 919124
	by = cs + 170186
aD:
	if 10 < uint32(a4) {
		goto aE
	}
	gO = m.G1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(gO+170187+a4))))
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
	cy = Fn1181(m, 0, cx+722000, as)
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
	g4 = m.Env.PyDict_GetItemString(m, bA, g3+44676)
	a = m.M
	if g4 != 0 {
		goto aK
	}
	cC = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[0])))
	g6 = m.Env.PyDict_SetItemString(m, bA, cC+44676, g5)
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
	cD = C + 918848
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = C + 919004
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18]))) = C + 918736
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
	aa = Fn1187(m, at+721600, iQ, iR, iS, iT)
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
	ab = Fn1187(m, au+721616, iY, iZ, i0, i1)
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
	ac = Fn1187(m, av+721632, i6, i7, i8, i9)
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
	ad = Fn1187(m, aw+721648, je, jf, jg, jh)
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
	ae = Fn1187(m, ax+721664, jm, jn, jo, jp)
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
	F = Fn1187(m, ay+721680, jx, jy, jz, jA)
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
	G = Fn1187(m, az+721696, jH, jI, jJ, jK)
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
	H = Fn1187(m, aA+721712, jR, jS, jT, jU)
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
	I = Fn1187(m, aB+721728, j1, j2, j3, j4)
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
	J = Fn1187(m, aC+721744, kb, kc, kd, ke)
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
	K = Fn1187(m, aD+721760, kl, km, kn, ko)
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
	L = Fn1187(m, aE+721776, kv, kw, kx, ky)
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
	D = Fn1187(m, aF+721792, kF, kG, kH, kI)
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
	N = Fn1187(m, aG+721808, kQ, kR, kS, kT)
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
	O = Fn1187(m, aH+721824, k0, k1, k2, k3)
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
	P = Fn1187(m, aI+721840, la, lb, lc, ld)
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
	E = Fn1187(m, aJ+721856, lk, ll, lm, ln)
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
	Q = Fn1187(m, aK+721872, lv, lw, lx, ly)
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
	lR = m.Env.PyDict_SetItemString(m, d, lQ+88903, v)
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
	R = Fn1187(m, aL+721888, lS, lT, lU, lV)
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
	S = Fn1187(m, aM+721904, l3, l4, l5, l6)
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
	T = Fn1187(m, aN+721920, md, me, mf, mg)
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
	U = Fn1187(m, aO+721936, mn, mo, mp, mq)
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
	V = Fn1187(m, aP+721952, mx, my, mz, mA)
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
	W = Fn1187(m, aQ+721968, mH, mI, mJ, mK)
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
	X = Fn1187(m, aR+721984, mR, mS, mT, mU)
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
	m.Env.PyErr_SetString(m, nk, ni+44671)
	a = m.M
	goto f
ak:
	gl = 0
	goto al
}
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, bd, r, b, be, bf, H, ad, bg, bh, bi, n, ae, bj, bk, bl int32
	var af, bm, bn, ag, ah, s, ai, t, aj, bo, ak, I, J, K, L, al int32
	var u, am, bp, bq, br, bs, an, ao, c, v, ap, aq, ar, N, f, e int32
	var w, p, bt, bu, as, bv, O, at, P, au, av, Q, R, aw, ax, S int32
	var x, ay, az, bw, aA, T, bx, aB, by, aC, bz, bA, bB, aD, bC, d int32
	var U, aE, bD, bE, aF, aG, aH, y, bF, aI, bG, V, aJ, aK, aL, aM int32
	var g, z, h, bH, bI, aN, bJ, W, aO, X, aP, Y, aQ, Z, aR, aS int32
	var bK, bL, bM, o, A, B, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, C, a5, a6, aa, a7, bN, a8, D, a9, ba, E, F, bb, i int32
	var j, k, l, ab, bO, bc, G, ac int32
	_ = bl
	q = 0
	bd = m.G0
	r = bd - 16
	m.G0 = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch be {
	case 0:
		goto u
	case 1:
		goto v
	default:
		ac = q
	}
j:
	m.G0 = r + 16
	return ac
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2277(m, l0)
	a = m.M
	ac = G
	goto j
a:
	Fn2243(m, l)
	a = m.M
	Fn2243(m, i)
	a = m.M
	Fn2243(m, j)
	a = m.M
	ab = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == ab {
		G = ab
		goto b
	}
	bc = m.G1
	Fn2388(m)
	a = m.M
	Fn2266(m, bc+37159, k, bc+777)
	a = m.M
	G = ab
	goto b
c:
	bb = 0
	i = bb
	j = E
	k = F
	l = bb
	goto a
k:
	N = an
	f = ao
	e = ap
	w = aq
	p = ar
l:
	switch N {
	case 0:
		goto w
	default:
	}
	if w != 0 {
		goto x
	}
	g = f
	z = e
	h = p
y:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bH != bI {
		goto z
	}
	if h < aN {
		goto A
	}
	o = g
	A = z
	B = h
e:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	N = 0
	f = o
	e = A
	p = B
	goto l
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if l2 == u {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = 1
	ao = am
	c = al
	v = br
	ap = bs
	aq = bp
	ar = bq
	goto k
u:
	bf = m.G5
	if l2 == bf {
		goto C
	}
	H = 0
	ad = 375
	if l2 == H {
		E = H
		F = ad
		goto c
	}
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+38801)
	a = m.M
	E = H
	F = ad
	goto c
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		ae = m.G1
		*(*int32)(unsafe.Add(a, uint32(r))) = ae + 98613
		bj = m.G43
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		bl = m.Env.PyErr_Format(m, bk, ae+10539, r)
		a = m.M
		E = 0
		F = 375
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = m.G11
	if af == bm {
		goto D
	}
	bn = m.G13
	if af != bn {
		goto E
	}
D:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag <= 1073741823 {
		goto F
	}
	I = q
	J = n
	K = 0
	L = 0
n:
	an = 0
	ao = I
	c = J
	v = K
	ap = L
	aq = q
	ar = q
	goto k
E:
	s = 0
	ai = 375
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t == s {
		E = s
		F = ai
		goto c
	}
	aj = 0
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if ak == aj {
		i = aj
		j = s
		k = ai
		l = t
		goto a
	}
	I = s
	J = t
	K = ak
	L = -1
	goto n
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	ah = 0
	I = q
	J = n
	K = ah
	L = ah
	goto n
B:
	i = u
	j = am
	k = 375
	l = al
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	if C == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		a8 = aa
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = bN
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = a8
	goto j
d:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		G = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	G = aZ
	goto b
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
x:
	aR = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aR == 0 {
		goto I
	}
	a0 = f
	a1 = aR
	a2 = e
	a3 = w
	a4 = p
	goto o
w:
	if v != 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != bu {
		goto K
	}
	if as <= e {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bv+e<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at < 1073741824 {
		av = at
		Q = O
		goto q
	}
	R = O
r:
	ax = R
	S = e + 1
L:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	if x == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[158])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aB == 0 {
		goto M
	}
	by = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, T, aA)
	a = m.M
	d = by
N:
	U = 376
	if d != 0 {
		goto O
	}
	i = 0
	j = 0
	k = U
	l = c
	goto a
M:
	bC = m.Env.PyObject_GetAttr(m, T, aA)
	a = m.M
	d = bC
	goto N
P:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto d
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn2288(m, aC, bA)
	a = m.M
	if bB != 0 {
		goto H
	}
	aD = 0
	i = aD
	j = aD
	k = 375
	l = c
	goto a
J:
	aw = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aw == 0 {
		goto P
	}
	ax = aw
	S = e
	goto L
q:
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
	R = Q
	goto r
K:
	if as <= e {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		R = P
		goto r
	}
	av = au
	Q = P
	goto q
O:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G11
	if aE == bD {
		goto Q
	}
	bE = m.G13
	if aE != bE {
		goto R
	}
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		g = d
		z = S
		h = 0
		goto y
	}
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 0
	V = aG
	aJ = d
	aK = aH
	aL = aH
S:
	if 1073741823 < V {
		goto s
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	N = 1
	f = aJ
	e = S
	w = aK
	p = aL
	goto l
R:
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y == 0 {
		i = d
		j = 0
		k = U
		l = c
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	if aI == 0 {
		i = d
		j = y
		k = U
		l = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bG
	aJ = y
	aK = aI
	aL = -1
	goto S
i:
	a0 = g
	a1 = Z
	a2 = z
	a3 = 0
	a4 = h + 1
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
	Z = Y
	goto i
z:
	if h < aN {
		goto T
	}
	o = g
	A = z
	B = h
	goto e
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bJ+h<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if aO < 1073741824 {
		Y = W
		aQ = aO
		goto t
	}
	Z = W
	goto i
T:
	X = *(*int32)(unsafe.Add(a, uint32(g+h<<2+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		Z = X
		goto i
	}
	Y = X
	aQ = aP
	goto t
I:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		o = f
		A = e
		B = p
		goto e
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn2288(m, aS, bL)
	a = m.M
	if bM == 0 {
		i = 0
		j = f
		k = 376
		l = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	o = f
	A = e
	B = p
	goto e
}
func Fn3046(m *base.Module, l0 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[159]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[160]))) = aS
	a8 = 0
	if aS != 0 {
		goto av
	}
	b = a8
	c = 1
a:
	ma = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[159])))
	if fR == 0 {
		goto aw
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[160])))
	if b^1|base.B2i32(mc == 0) != 0 {
		a7 = fR
		goto ax
	}
	bS = m.G1
	Fn3061(m, bS+21969, c, bS+1860)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[159])))
	if fS == 0 {
		goto e
	}
	a7 = fS
ax:
	md = m.G1
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[159]))) = 0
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[159])))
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
	m.Env.PyErr_SetString(m, f0, fY+102542)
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
	bZ = m.Env.PyImport_AddModuleRef(m, bY+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[161]))) = bZ
	if bZ == 0 {
		b = a8
		c = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[162]))) = b1
	if b1 == 0 {
		b = a8
		c = 1
		goto a
	}
	b2 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[159])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[161])))
	f3 = m.Env.PyObject_SetAttrString(m, f1, a9+88571, f2)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb + 21974
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bb + 58132
	b4 = d + 48
	f5 = m.Env.PyOS_snprintf(m, b4, int32(200), bb+79590, d+b3)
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
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[163]))) = b7
	if b7 == 0 {
		b = b6
		c = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+107423, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[164]))) = ca
	if ca == 0 {
		b = b8
		c = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+107423, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[165]))) = cd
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
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+266368+be))))
	W = cf
	aT = f9 | 65280
	F = be + 1
aD:
	if aT&1 == 0 {
		goto aE
	}
	ga = m.G1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+266368+F))))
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
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+265312+aX))))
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
	ci = gc + 266368 + F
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
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+266368+F+2))))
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
	m.Env.PyErr_SetString(m, l9, l7+78094)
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
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cq+266272+a0+96))))
	cr = gj & 511
	cs = m.Env.PyBytes_FromStringAndSize(m, ar+bm, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq+933412+a0+1324))) = cs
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
	*(*int32)(unsafe.Add(a, uint32(gi+933412+aX+280))) = aZ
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk+933412+bp)))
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
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[166]))) = cz
	if cz == q {
		b = q
		c = bq
		goto a
	}
	gp = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[167]))) = cA
	if cA == 0 {
		b = q
		c = bq
		goto a
	}
	at = 1
	gq = m.G1
	cB = m.Env.PyLong_FromLong(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[168]))) = cB
	if cB == 0 {
		b = q
		c = at
		goto a
	}
	gr = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[169]))) = cC
	if cC == 0 {
		b = q
		c = at
		goto a
	}
	gs = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[170]))) = cD
	if cD == 0 {
		b = q
		c = at
		goto a
	}
	gt = m.G1
	cE = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[171]))) = cE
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
	gv = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	cF = 1
	au = m.Env.PyTuple_Pack(m, cF, d)
	a = m.M
	if au == 0 {
		goto aS
	}
	cG = m.G1
	cH = Fn3047(m, 0, cG+747920, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[172]))) = cH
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[172])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[172])))
	cL = Fn3047(m, gA, br+748008, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[173]))) = cL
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[174])))
	if gD == 0 {
		goto aX
	}
	bs = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[159])))
	gF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[175])))
	gG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[176])))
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
	gJ = m.Env.PyDict_GetItemString(m, bt, gI+21974)
	a = m.M
	if gJ != 0 {
		goto aY
	}
	cM = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[159])))
	gL = m.Env.PyDict_SetItemString(m, bt, cM+21974, gK)
	a = m.M
	if gL < 0 {
		goto c
	}
aY:
	gM = Fn3048(m)
	a = m.M
	if gM < 0 {
		goto c
	}
	gN = Fn3049(m)
	a = m.M
	if gN < 0 {
		goto c
	}
	gO = Fn3050(m)
	a = m.M
	if gO < 0 {
		goto c
	}
	gP = Fn3051(m)
	a = m.M
	if gP < 0 {
		goto c
	}
	gQ = Fn3052(m)
	a = m.M
	if gQ < 0 {
		goto c
	}
	gR = Fn3053(m)
	a = m.M
	if gR < 0 {
		goto c
	}
	n = 1
	gS = Fn3054(m)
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
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gW
	mk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = mk
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = g5
	X = Fn3055(m, d+48, 15)
	a = m.M
	if X == 0 {
		b = n
		c = 7
		goto a
	}
	cN = 0
	cO = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[160])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[191])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[192])))
	Y = Fn3056(m, ha, bu, bu)
	a = m.M
	if Y == 0 {
		b = n
		c = 25
		goto a
	}
	cR = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[160])))
	hc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[192])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[193])))
	Z = Fn3056(m, hf, bv, bv)
	a = m.M
	if Z == 0 {
		b = n
		c = 26
		goto a
	}
	cU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[160])))
	hh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[193])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[194])))
	aa = Fn3056(m, hk, bw, bw)
	a = m.M
	if aa == 0 {
		b = n
		c = 27
		goto a
	}
	cX = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[160])))
	hm = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[194])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[195])))
	ab = Fn3056(m, hp, bx, bx)
	a = m.M
	if ab == 0 {
		b = n
		c = 28
		goto a
	}
	c0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[160])))
	hr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[195])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[196])))
	ac = Fn3056(m, hu, a1, a1)
	a = m.M
	if ac == 0 {
		b = n
		c = 29
		goto a
	}
	c3 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[160])))
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[197])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[199])))
	G = Fn3056(m, hz, d+48, 1)
	a = m.M
	if G == 0 {
		b = 1
		c = 31
		goto a
	}
	c7 = 31
	hA = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[198])))
	ad = Fn3057(m, G, c8)
	a = m.M
	if ad == 0 {
		f = c7
		e = G
		g = a1
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[160])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[199])))
	H = Fn3056(m, hF, d+48, 1)
	a = m.M
	if H == 0 {
		b = 1
		c = 32
		goto a
	}
	de = 32
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[200])))
	ae = Fn3057(m, H, hH)
	a = m.M
	if ae == 0 {
		f = de
		e = H
		g = 0
		goto b
	}
	df = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[160])))
	hJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[201])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[199])))
	I = Fn3056(m, hM, d+48, 1)
	a = m.M
	if I == 0 {
		b = 1
		c = 33
		goto a
	}
	dl = 33
	hN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[185])))
	af = Fn3057(m, I, dm)
	a = m.M
	if af == 0 {
		f = dl
		e = I
		g = 0
		goto b
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[160])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[199])))
	l = Fn3056(m, hU, d+48, 3)
	a = m.M
	if l == 0 {
		b = 1
		c = 35
		goto a
	}
	by = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[202])))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[188])))
	ag = 35
	dt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[187])))
	ah = Fn3057(m, l, dt)
	a = m.M
	if ah == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[160])))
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
	ai = Fn3057(m, l, ds)
	a = m.M
	if ai == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[160])))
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
	aj = Fn3057(m, l, dr)
	a = m.M
	if aj == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[160])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[160])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[203])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[204])))
	h7 = m.Env.PyDict_SetItem(m, h4, h5, h6)
	a = m.M
	if !(0 <= h7) {
		b = 1
		c = 37
		goto a
	}
	bA = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[160])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[205])))
	ia = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[206])))
	ib = m.Env.PyDict_SetItem(m, h8, h9, ia)
	a = m.M
	if !(0 <= ib) {
		b = 1
		c = 38
		goto a
	}
	bB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[160])))
	id = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[207])))
	ie = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[206])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		b = 1
		c = 39
		goto a
	}
	bC = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[160])))
	ii = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[208])))
	ij = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[209])))
	ik = m.Env.PyDict_SetItem(m, ih, ii, ij)
	a = m.M
	if !(0 <= ik) {
		b = 1
		c = 40
		goto a
	}
	bD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[160])))
	im = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[210])))
	in = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[211])))
	io = m.Env.PyDict_SetItem(m, il, im, in)
	a = m.M
	if !(0 <= io) {
		b = 1
		c = 41
		goto a
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[193])))
	r = Fn3058(m, iq)
	a = m.M
	if r == 0 {
		goto t
	}
	ir = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[212])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iw
	al = Fn3059(m, ak, d+52, -2147483647)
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
	ix = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[160])))
	iy = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[214])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[193])))
	s = Fn3058(m, iB)
	a = m.M
	if s == 0 {
		goto u
	}
	iC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[212])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iH
	an = Fn3059(m, am, d+52, -2147483647)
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
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[160])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[216])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[217])))
	iM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[218])))
	iN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[160])))
	iO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[219])))
	J = Fn3060(m, av+747584, iL, iM, iN, iO)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[160])))
	iR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[217])))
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
	iT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[220])))
	iU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[218])))
	iV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[160])))
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[221])))
	K = Fn3060(m, aw+747600, iT, iU, iV, iW)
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
	iY = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[160])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[220])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[181])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[218])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[160])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[222])))
	t = Fn3060(m, ax+747616, i1, i2, i3, i4)
	a = m.M
	if t == 0 {
		b = 1
		c = 72
		goto a
	}
	i5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i6 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bE
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
a6:
	d5 = 0
	d6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[160])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[181])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[224])))
	jb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[218])))
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[160])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[225])))
	L = Fn3060(m, ay+747632, ja, jb, jc, jd)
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
	jf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[160])))
	jg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[224])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[226])))
	jj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[218])))
	jk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[160])))
	jl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[227])))
	N = Fn3060(m, az+747648, ji, jj, jk, jl)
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
	jn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[160])))
	jo = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[226])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[160])))
	jr = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[228])))
	js = m.G26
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[229])))
	jw = m.G26
	jx = m.Env.PyDict_SetItem(m, o, jv, jw)
	a = m.M
	if jx < bF {
		f = ei
		e = o
		g = bF
		goto b
	}
	aA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[183])))
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[218])))
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[160])))
	jB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[230])))
	u = Fn3060(m, aA+747664, jy, jz, jA, jB)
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
	jD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[160])))
	jE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[183])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[231])))
	jH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[218])))
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[160])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[232])))
	O = Fn3060(m, aC+747680, jG, jH, jI, jJ)
	a = m.M
	if O == 0 {
		b = 1
		c = 193
		goto a
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	em = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[160])))
	jM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[231])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[233])))
	jP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[218])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[160])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[234])))
	P = Fn3060(m, aD+747696, jO, jP, jQ, jR)
	a = m.M
	if P == 0 {
		b = 1
		c = 208
		goto a
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ep = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[160])))
	jU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[233])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[235])))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[218])))
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[160])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[236])))
	Q = Fn3060(m, aE+747712, jW, jX, jY, jZ)
	a = m.M
	if Q == 0 {
		b = 1
		c = 218
		goto a
	}
	j0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	es = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[160])))
	j2 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[235])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[218])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[160])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[238])))
	R = Fn3060(m, aF+747728, j4, j5, j6, j7)
	a = m.M
	if R == 0 {
		b = 1
		c = 230
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ev = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[160])))
	ka = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[237])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[239])))
	kd = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[218])))
	ke = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[160])))
	kf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[240])))
	v = Fn3060(m, aG+747744, kc, kd, ke, kf)
	a = m.M
	if v == 0 {
		b = 1
		c = 239
		goto a
	}
	kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	kh = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bG
	ey = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ey {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ey + 1
a7:
	ez = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[160])))
	kj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[239])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[182])))
	km = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[218])))
	kn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[160])))
	ko = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[242])))
	w = Fn3060(m, aH+747760, kl, km, kn, ko)
	a = m.M
	if w == 0 {
		b = 1
		c = 268
		goto a
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	kq = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = bH
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
a8:
	eD = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[160])))
	ks = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[182])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[184])))
	kv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[218])))
	kw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[160])))
	kx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[244])))
	x = Fn3060(m, aI+747776, ku, kv, kw, kx)
	a = m.M
	if x == 0 {
		b = 1
		c = 287
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	kz = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bI
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
a9:
	eH = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[160])))
	kB = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[184])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[189])))
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
	kF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[160])))
	kG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[246])))
	S = Fn3060(m, aJ+747792, kD, kE, kF, kG)
	a = m.M
	if S == 0 {
		b = 1
		c = 315
		goto a
	}
	kH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eK = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[160])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[189])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[229])))
	kN = m.G26
	kO = m.Env.PyDict_SetItem(m, p, kM, kN)
	a = m.M
	if kO < 0 {
		i = eN
		j = p
		goto d
	}
	aK = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[186])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[218])))
	kR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[160])))
	kS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[247])))
	y = Fn3060(m, aK+747808, kP, kQ, kR, kS)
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
	kU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[160])))
	kV = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[186])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[190])))
	kY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[218])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[160])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[248])))
	T = Fn3060(m, aM+747824, kX, kY, kZ, k0)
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
	k2 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[160])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[190])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[179])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[218])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[160])))
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[249])))
	U = Fn3060(m, aN+747840, k5, k6, k7, k8)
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
	la = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[160])))
	lb = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[179])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[180])))
	le = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[218])))
	lf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[160])))
	lg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[250])))
	z = Fn3060(m, aO+747856, ld, le, lf, lg)
	a = m.M
	if z == 0 {
		b = 1
		c = 380
		goto a
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	li = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bJ
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
ba:
	e1 = 0
	e2 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[160])))
	lk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[180])))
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[193])))
	A = Fn3058(m, ln)
	a = m.M
	if A == 0 {
		goto v
	}
	lo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[212])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[193])))
	C = Fn3058(m, lt)
	a = m.M
	if C == 0 {
		bM = e9
		bN = B
		goto g
	}
	lu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[251])))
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
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lz
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ao
	ap = Fn3059(m, B, d+52, -2147483646)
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
	lA = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[160])))
	lB = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[253])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[178])))
	lE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[218])))
	lF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[160])))
	lG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[254])))
	V = Fn3060(m, aP+747872, lD, lE, lF, lG)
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
	lI = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[160])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[178])))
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
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[177])))
	lM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[218])))
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[160])))
	lO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[255])))
	D = Fn3060(m, aQ+747888, lL, lM, lN, lO)
	a = m.M
	if D == 0 {
		b = 1
		c = 452
		goto a
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	lQ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bK
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fq + 1
bh:
	fr = 0
	fs = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[160])))
	lS = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[177])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[257])))
	lV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[218])))
	lW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[160])))
	lX = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[258])))
	E = Fn3060(m, aR+747904, lU, lV, lW, lX)
	a = m.M
	if E == 0 {
		b = 1
		c = 482
		goto a
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lZ = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bL
	fv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fv + 1
bi:
	fw = 0
	fx = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[160])))
	l2 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[257])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[160])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[260])))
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
	m.Env.PyErr_SetString(m, mh, mf+21969)
	a = m.M
	goto e
ay:
	fV = 0
	goto az
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kO = *(*int64)(unsafe.Add(a, uint32(h2)+uint32(_consts[261])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 78832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 107423
	ib = m.G16
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, bj+106803, b)
	a = m.M
e:
	h0 = m.G1
	Fn4497(m, h0+78804, 202, h0+1938)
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
	ig = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[263])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[264])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[265])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[263])))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[266])))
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
	aC = Fn4495(m, aB, cV, cW)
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
	t = Fn4495(m, aD, c5, c6)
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
	iy = m.G26
	if t == iy {
		goto M
	}
	iz = m.G14
	if t == iz {
		goto M
	}
	iA = m.G5
	if t != iA {
		goto bq
	}
M:
	iB = m.G26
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
	iC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[263])))
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[267])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[263])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[266])))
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
	aH = Fn4495(m, aG, du, dv)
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
	u = Fn4495(m, aI, dE, dF)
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
	iQ = m.G26
	if u == iQ {
		goto U
	}
	iR = m.G14
	if u == iR {
		goto U
	}
	iS = m.G5
	if u != iS {
		goto by
	}
U:
	iT = m.G26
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
	dR = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		bl = dQ
		bm = dR
		goto s
	}
	dT = m.G26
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
	cB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[262])))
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
	h4 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, bp, h3+78832)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 78832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 107423
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bh+106803, b+32)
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
	Fn4497(m, hR+78804, r, hR+1938)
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
	Fn4497(m, hQ+78804, o, hQ+1938)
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
	Fn4497(m, de+78804, 204, de+1938)
	a = m.M
	aa = 0
	goto l
bi:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bF
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cH, ij)
	a = m.M
	if ik == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cI = Fn4500(m, br)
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
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, cP, is)
	a = m.M
	if it == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cQ = Fn4500(m, bs)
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
	iU = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[263])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[264])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[265])))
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
	iE = m.G20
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
	dl = Fn4500(m, by)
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
	iJ = m.G20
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
	dp = Fn4500(m, bz)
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
	iW = m.G20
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
	dX = Fn4500(m, bE)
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
	i3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[263])))
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[268])))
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
	aM = Fn4495(m, aL, ea, eb)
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
	w = Fn4495(m, aN, ek, el)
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
	jc = m.G26
	if w == jc {
		goto ai
	}
	jd = m.G14
	if w == jd {
		goto ai
	}
	je = m.G5
	if w != je {
		goto b2
	}
ai:
	jf = m.G26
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
	jg = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[263])))
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[267])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[263])))
	bL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[268])))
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
	aR = Fn4495(m, aQ, eI, eJ)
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
	y = Fn4495(m, aS, eS, eT)
	a = m.M
	Fn4479(m, bQ)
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
	i5 = m.G20
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, d4, i6)
	a = m.M
	if i7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	d5 = Fn4500(m, bF)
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
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[264])))
	Q = Fn4490(m, jz)
	a = m.M
	if Q == 0 {
		hD = bk
		goto as
	}
	jA = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[269])))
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
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, ey, jj)
	a = m.M
	if jk == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	ez = Fn4500(m, bK)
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
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eC, jo)
	a = m.M
	if jp == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eD = Fn4500(m, bL)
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
	ju = m.G26
	if y == ju {
		goto aw
	}
	jv = m.G14
	if y == jv {
		goto aw
	}
	jw = m.G5
	if y != jw {
		goto cp
	}
aw:
	jx = m.G26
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
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		bl = e2
		bm = e3
		goto s
	}
	e5 = m.G26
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
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[268])))
	R = Fn4490(m, jF)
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
	aU = Fn4495(m, aT, fe, ff)
	a = m.M
	Fn4479(m, bT)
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
	A = Fn4495(m, aV, fm, fn)
	a = m.M
	Fn4479(m, bW)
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
	jK = m.G26
	if A == jK {
		goto aD
	}
	jL = m.G14
	if A == jL {
		goto aD
	}
	jM = m.G5
	if A != jM {
		goto cv
	}
aD:
	jN = m.G26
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
	fx = m.G14
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < fy {
		bl = fw
		bm = fx
		goto s
	}
	fz = m.G14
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[266])))
	S = Fn4490(m, jP)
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
	at = Fn4495(m, aW, fF, fG)
	a = m.M
	Fn4479(m, b0)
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[270])))
	c = Fn4607(m, at, jT)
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
	fL = m.G14
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = 0
	jV = m.G5
	if 1073741823 < fM {
		e = jV
		f = fL
		g = fN
		goto a
	}
	fO = m.G14
	*(*int32)(unsafe.Add(a, uint32(fO))) = fM + 1
	jW = m.G5
	e = jW
	f = fO
	g = fN
	goto a
cH:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[267])))
	B = Fn4490(m, jY)
	a = m.M
	if B == 0 {
		p = c
		q = b1
		r = 220
		goto b
	}
	fP = 220
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[266])))
	T = Fn4490(m, j0)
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
	aY = Fn4495(m, aX, fU, fV)
	a = m.M
	Fn4479(m, b4)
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
	C = Fn4495(m, aZ, f2, f3)
	a = m.M
	Fn4479(m, b7)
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
	j5 = m.G26
	if C == j5 {
		goto aP
	}
	j6 = m.G14
	if C == j6 {
		goto aP
	}
	j7 = m.G5
	if C != j7 {
		goto cS
	}
aP:
	j8 = m.G26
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
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[267])))
	D = Fn4490(m, ka)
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
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[268])))
	V = Fn4490(m, km)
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
	au = Fn4495(m, a3, gL, gM)
	a = m.M
	Fn4479(m, cg)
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
	gD = m.G26
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		e = c
		f = gD
		g = gC
		goto a
	}
	gF = m.G26
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE + 1
	e = c
	f = gF
	g = gC
	goto a
cU:
	gd = 221
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[268])))
	U = Fn4490(m, kc)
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
	a1 = Fn4495(m, a0, gi, gj)
	a = m.M
	Fn4479(m, ca)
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
	E = Fn4495(m, a2, gr, gs)
	a = m.M
	Fn4479(m, cd)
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
	kh = m.G26
	if E == kh {
		goto aY
	}
	ki = m.G14
	if E == ki {
		goto aY
	}
	kj = m.G5
	if E != kj {
		goto c9
	}
aY:
	kk = m.G26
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[270])))
	d = Fn4607(m, au, kq)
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
	gR = m.G14
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ks = m.G5
	if 1073741823 < gS {
		e = c
		f = gR
		g = ks
		goto a
	}
	gT = m.G14
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	kt = m.G5
	e = c
	f = gT
	g = kt
	goto a
dd:
	gU = 227
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[267])))
	F = Fn4490(m, kv)
	a = m.M
	if F == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	gV = 228
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[266])))
	W = Fn4490(m, kx)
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
	a5 = Fn4495(m, a4, g0, g1)
	a = m.M
	Fn4479(m, cj)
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
	h = Fn4495(m, a6, g8, g9)
	a = m.M
	Fn4479(m, cm)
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
	kC = m.G26
	if h == kC {
		goto a6
	}
	kD = m.G14
	if h == kD {
		goto a6
	}
	kE = m.G5
	if h != kE {
		goto dl
	}
a6:
	kF = m.G26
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[267])))
	k = Fn4490(m, kH)
	a = m.M
	if k == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[268])))
	X = Fn4490(m, kJ)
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
	a8 = Fn4495(m, a7, hm, hn)
	a = m.M
	Fn4479(m, cp)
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
	P = Fn4495(m, a9, hu, hv)
	a = m.M
	Fn4479(m, cs)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kS
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[274])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	aA = Fn4660(m, b+520, b+528, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276]))) = aA
	if aA == 0 {
		goto a
	}
	aa = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b3
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kT
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[273])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[279])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	aB = Fn4660(m, b+512, b+528, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[281]))) = aB
	if aB == 0 {
		goto a
	}
	ab = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b7
	kU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kU
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[273])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[274])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[275])))
	aC = Fn4660(m, b+504, b+528, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[284]))) = aC
	if aC == 0 {
		goto a
	}
	o = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ck
	kV = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	aD = Fn4660(m, b+496, b+528, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298]))) = aD
	if aD == 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aE
	as = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[273])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[279])))
	cq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[300])))
	aF = Fn4660(m, b+488, b+528, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[301]))) = aF
	if aF == aE {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aG
	at = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[273])))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[279])))
	ct = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[303])))
	aH = Fn4660(m, b+480, b+528, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[304]))) = aH
	if aH == aG {
		goto a
	}
	d = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cH
	kY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kY
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kZ
	aI = Fn4660(m, b+472, b+528, c4, c3, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[341]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c5
	k0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[273])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[274])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[344])))
	aJ = Fn4660(m, b+464, b+528, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[345]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = de
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[273])))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[352])))
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[353])))
	k1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k1
	aK = Fn4660(m, b+456, b+528, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[355]))) = aK
	if aK == 0 {
		goto a
	}
	P = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dk
	k2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[273])))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[274])))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[359])))
	aL = Fn4660(m, b+448, b+528, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[360]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = do
	k3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k3
	dp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[273])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[274])))
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[363])))
	aM = Fn4660(m, b+440, b+528, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[364]))) = aM
	if aM == 0 {
		goto a
	}
	ae = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ds
	k4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k4
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[273])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[274])))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[366])))
	aN = Fn4660(m, b+432, b+528, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[367]))) = aN
	if aN == 0 {
		goto a
	}
	af = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dw
	k5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k5
	dx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[274])))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[363])))
	aO = Fn4660(m, b+424, b+528, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[369]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dA
	k6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k6
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[273])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[274])))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[372])))
	aP = Fn4660(m, b+416, b+528, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[373]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[378])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[379])))
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k7
	aQ = Fn4660(m, b+408, b+528, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[381]))) = aQ
	if aQ == 0 {
		goto a
	}
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dQ
	k8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k8
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[273])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[385])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[386])))
	aR = Fn4660(m, b+400, b+528, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[387]))) = aR
	if aR == 0 {
		goto a
	}
	v = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[390])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[391])))
	k9 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	aS = Fn4660(m, b+392, b+528, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[393]))) = aS
	if aS == 0 {
		goto a
	}
	ah = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d4
	la = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[273])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[274])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[396])))
	aT = Fn4660(m, b+384, b+528, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[397]))) = aT
	if aT == 0 {
		goto a
	}
	s = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aU
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[400])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[401])))
	lb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lb
	aV = Fn4660(m, b+376, b+528, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[403]))) = aV
	if aV == 0 {
		goto a
	}
	g = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = er
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aW
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aW
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[413])))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[414])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	aY = Fn4660(m, b+368, b+528, eB, eA, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[416]))) = aY
	if aY == 0 {
		goto a
	}
	ai = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	ld = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ld
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[273])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[274])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[418])))
	aZ = Fn4660(m, b+360, b+528, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[419]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eG
	le = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[273])))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[274])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[421])))
	a0 = Fn4660(m, b+352, b+528, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[422]))) = a0
	if a0 == 0 {
		goto a
	}
	ak = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eK
	lf = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lf
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[274])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[424])))
	a1 = Fn4660(m, b+344, b+528, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[425]))) = a1
	if a1 == 0 {
		goto a
	}
	al = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eO
	lg = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lg
	eP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[273])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[274])))
	eR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[427])))
	a2 = Fn4660(m, b+336, b+528, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[428]))) = a2
	if a2 == 0 {
		goto a
	}
	am = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eS
	lh = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[273])))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[274])))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[430])))
	a3 = Fn4660(m, b+328, b+528, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[431]))) = a3
	if a3 == 0 {
		goto a
	}
	an = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eW
	li = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = li
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[273])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[274])))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[433])))
	a4 = Fn4660(m, b+320, b+528, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[434]))) = a4
	if a4 == 0 {
		goto a
	}
	ao = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e0
	lj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lj
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[273])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[274])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[436])))
	a5 = Fn4660(m, b+312, b+528, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[437]))) = a5
	if a5 == 0 {
		goto a
	}
	R = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e5
	lk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[273])))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[441])))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[442])))
	a6 = Fn4660(m, b+304, b+528, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[443]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fb
	ll = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ll
	fc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[273])))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[447])))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[448])))
	a7 = Fn4660(m, b+296, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[449]))) = a7
	if a7 == 0 {
		goto a
	}
	S = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	lm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lm
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[273])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[452])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[453])))
	a8 = Fn4660(m, b+288, b+528, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[454]))) = a8
	if a8 == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fp
	ln = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ln
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[273])))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[460])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[461])))
	a9 = Fn4660(m, b+280, b+528, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[462]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fw
	lo = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lo
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[467])))
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[468])))
	ba = Fn4660(m, b+272, b+528, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[469]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fB
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	lp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lp
	fC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[273])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[472])))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[473])))
	bc = Fn4660(m, b+264, b+528, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[474]))) = bc
	if bc == 0 {
		goto a
	}
	T = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fG
	lq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lq
	fH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[273])))
	fI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[476])))
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[477])))
	bd = Fn4660(m, b+256, b+528, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[478]))) = bd
	if bd == 0 {
		goto a
	}
	F = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fN
	lr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lr
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[482])))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[483])))
	be = Fn4660(m, b+248, b+528, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[484]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f0
	ls = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ls
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[273])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[493])))
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[494])))
	bf = Fn4660(m, b+240, b+528, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[495]))) = bf
	if bf == 0 {
		goto a
	}
	I = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	lt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[273])))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[499])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[500])))
	bg = Fn4660(m, b+232, b+528, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[501]))) = bg
	if bg == 0 {
		goto a
	}
	y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gd
	lu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lu
	ge = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ge
	lv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lv
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[507])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[508])))
	bh = Fn4660(m, b+224, b+528, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[509]))) = bh
	if bh == 0 {
		goto a
	}
	U = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gj
	lw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lw
	gk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[273])))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[511])))
	gm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[512])))
	bi = Fn4660(m, b+216, b+528, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[513]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gs
	lx = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lx
	gt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[273])))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[515])))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[516])))
	bj = Fn4660(m, b+208, b+528, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[517]))) = bj
	if bj == 0 {
		goto a
	}
	J = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gy
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ly
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[521])))
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[522])))
	bk = Fn4660(m, b+200, b+528, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[523]))) = bk
	if bk == 0 {
		goto a
	}
	K = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gE
	lz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lz
	gF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[273])))
	gG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[526])))
	gH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[527])))
	bl = Fn4660(m, b+192, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[528]))) = bl
	if bl == 0 {
		goto a
	}
	w = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[273])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[531])))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[532])))
	lA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lA
	bm = Fn4660(m, b+184, b+528, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[534]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g5
	lB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lB
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[546])))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[547])))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	lC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lC
	bn = Fn4660(m, b+176, b+528, hc, hb, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[549]))) = bn
	if bn == 0 {
		goto a
	}
	L = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hf
	lD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lD
	hg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[273])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[551])))
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[552])))
	bo = Fn4660(m, b+168, b+528, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[553]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hz
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[562])))
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[563])))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	lE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lE
	bq = Fn4660(m, b+160, b+528, hC, hB, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[565]))) = bq
	if bq == 0 {
		goto a
	}
	N = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hE
	lF = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	hF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[273])))
	hG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[567])))
	hH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[568])))
	br = Fn4660(m, b+152, b+528, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[569]))) = br
	if br == 0 {
		goto a
	}
	B = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hM
	lH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[572])))
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[573])))
	bs = Fn4660(m, b+144, b+528, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[574]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hQ
	bt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bt
	lI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lI
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[273])))
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[576])))
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[577])))
	bu = Fn4660(m, b+136, b+528, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[578]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hU
	lJ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lJ
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[273])))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[580])))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[581])))
	bv = Fn4660(m, b+128, b+528, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[582]))) = bv
	if bv == 0 {
		goto a
	}
	C = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h2
	lK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[584])))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[585])))
	bw = Fn4660(m, b+120, b+528, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[586]))) = bw
	if bw == 0 {
		goto a
	}
	e = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ir
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = lL
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = au
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[596])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[597])))
	lM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	bx = Fn4660(m, b+112, b+528, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[599]))) = bx
	if bx == 0 {
		goto a
	}
	l = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iI
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = by
	lN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lN
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[601])))
	iL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[602])))
	bz = Fn4660(m, b+104, b+528, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[603]))) = bz
	if bz == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iO
	lO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[273])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[605])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[606])))
	bA = Fn4660(m, b+96, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[607]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iY
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bB
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[273])))
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[611])))
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[612])))
	lP = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lP
	bC = Fn4660(m, b+88, b+528, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[614]))) = bC
	if bC == 0 {
		goto a
	}
	q = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i5
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bD
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = av
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	i7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i8
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lQ
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273])))
	ja = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[618])))
	jb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[619])))
	bE = Fn4660(m, b+80, b+528, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[620]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jd
	lR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lR
	je = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[273])))
	jf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[622])))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[623])))
	bF = Fn4660(m, b+72, b+528, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[624]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ji
	lS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	jj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[273])))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[626])))
	jl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[627])))
	bG = Fn4660(m, b+64, b+528, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[628]))) = bG
	if bG == 0 {
		goto a
	}
	D = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lT
	jq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273])))
	jr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[631])))
	js = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[632])))
	bI = Fn4660(m, b+56, b+528, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[633]))) = bI
	if bI == 0 {
		goto a
	}
	z = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jy
	lU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lU
	jz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[273])))
	jA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[635])))
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[636])))
	bJ = Fn4660(m, b+48, b+528, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[637]))) = bJ
	if bJ == 0 {
		goto a
	}
	k = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jN
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aw
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[646])))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[647])))
	lV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lV
	bK = Fn4660(m, b+40, b+528, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[649]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = j3
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bL
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = j6
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bM
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bL
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[655])))
	kc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[656])))
	kd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	lW = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lW
	bN = Fn4660(m, b+32, b+528, kd, kc, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[658]))) = bN
	if bN == 0 {
		goto a
	}
	f = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kv
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aq
	kw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[669])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[670])))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	lX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[671])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lX
	bO = Fn4660(m, b+24, b+528, kA, kz, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[672]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kC
	lY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[674])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lY
	kD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[273])))
	kE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[675])))
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[676])))
	bP = Fn4660(m, b+16, b+528, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[677]))) = bP
	if bP == 0 {
		goto a
	}
	n = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kH
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bQ
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kM
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bQ
	kN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kO
	lZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[679])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lZ
	kP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[680])))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[681])))
	bS = Fn4660(m, b+8, b+528, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[682]))) = bS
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
	jL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jL
	mK = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[684])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC + 29060
	jO = m.G16
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, bC+106803, b+96)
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
	Fn6255(m, jJ+27074, 2058, jJ+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct + 27298
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct + 29060
	mH = m.G16
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, ct+106803, b+128)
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
	jY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[685])))
	cF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[686])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[685])))
	cI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[687])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[685])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[688])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[689])))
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
	Fn6255(m, jj+27074, bu, jj+2714)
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
	jS = Fn6687(m, l3, dN, b+160, cB, b+152, l2, bB, jR+27298, cB)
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
	jN = Fn6687(m, l3, dN, b+160, cy, b+152, l2, bB, jM+27298, cy)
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
	Fn6255(m, jm+27074, X, jm+2714)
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
	mt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[685])))
	dz = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[690])))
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
	my = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[685])))
	dA = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[687])))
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
	mr = m.Env.PyErr_Format(m, mq, mo+55889, b+32)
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
	mb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[685])))
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[690])))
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
	mg = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[685])))
	dh = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[687])))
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
	ha = 29060
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9 + ha
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, g9+55889, b+80)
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
	Fn6255(m, gS+27074, 2059, gS+2714)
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
	kh = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[685])))
	cK = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[687])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[691])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[685])))
	cL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[692])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[693])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[685])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[694])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[695])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[691])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[696])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[685])))
	cS = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[694])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[697])))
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
	b1 = kL + 29060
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
	kH = m.Env.PyErr_Format(m, kG, kE+106887, b)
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
	eW = 29060
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eV + eW
	kI = m.G34
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, eV+55889, b+16)
	a = m.M
	bN = eU
	bO = cO
	goto u
cR:
	eW = 107423
	goto cS
cL:
	kN = m.G1
	e1 = 0
	af = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if af == 0 {
		b1 = kN + 107423
		b2 = 0
		b3 = 1
		b4 = e1
		goto o
	}
	kO = m.G1
	aw = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aw == 0 {
		b1 = kO + 29060
		b2 = af
		b3 = 2
		b4 = e1
		goto o
	}
	kP = m.G1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aZ == 0 {
		b1 = kP + 29060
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[698])))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[699])))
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
	lj = m.Env.PyErr_Format(m, li, lg+106887, b+48)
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
	fN = 29060
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM + fN
	lk = m.G34
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, fM+55889, b+64)
	a = m.M
	bW = cY
	goto q
c2:
	fN = 107423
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
	lz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[700])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[689])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[701])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[702])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[703])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[703])))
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
	ha = 107423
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
func Fn10472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	m6 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[705])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 59112
	i2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bK
	}
	dn = aF + 7696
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
	dp = aF + 29060
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	i3 = m.G16
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, aF+106803, b)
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
	Fn10331(m, ds+59092, 420, ds+2132)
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
	Fn10331(m, iz+59092, c8, iz+2132)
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
	dt = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[706])))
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
	iT = Fn10423(m, l3, l1+l2<<2, b+120, b+112, l2, b2, iS+59112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 59112
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 107423
	iX = m.G16
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, bo+106803, b+80)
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
	dn = aF + 8377
	goto bL
bM:
	do = 1
	goto bN
bO:
	dp = aF + 107423
	goto bP
bR:
	i9 = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	aa = i9
	goto bS
bT:
	ja = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[707])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[708])))
	jg = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jh = m.G33
	if jg == jh {
		z = bt
		goto b6
	}
	dy = Fn10441(m, bt, jf)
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
	dB = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[709])))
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
	dX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[710])))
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
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[708])))
	jo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jp = m.G33
	if jo == jp {
		ac = bu
		goto ch
	}
	dE = Fn10441(m, bu, jn)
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[711])))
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
	A = Fn10442(m, b+120, 3, js+jt+1, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[712])))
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
	mV = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[713])))
	cN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[714])))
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
	h0 = Fn10323(m, a6, hY, hZ)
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
	m2 = Fn10443(m)
	a = m.M
	if m2 != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h5
	h8 = m.G1
	if ap != 0 {
		goto cr
	}
	h9 = 29060
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8 + h9
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, h8+55889, b+64)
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
	aY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[715])))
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
	jQ = m.Env.PyErr_Format(m, jP, jN+106887, b+32)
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
	em = 29060
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	jR = m.G34
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, el+55889, b+48)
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
	em = 107423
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
	jW = Fn10438(m, jV, 2)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[716])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[710])))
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[717])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[718])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[710])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[710])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[719])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[708])))
	kA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kB = m.G33
	if kA == kB {
		p = bA
		goto c5
	}
	eY = Fn10441(m, bA, kz)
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
	kC = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[713])))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[720])))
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
	aH = Fn10323(m, aq, ea, -2147483647)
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[708])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	kK = m.G33
	if kJ == kK {
		ad = bB
		goto c7
	}
	e7 = Fn10441(m, bB, kI)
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[711])))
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
	H = Fn10442(m, b+120, 3, kN+kO+1, fb<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fb)>>(uint(fe)%32))&ff|(fa<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fa)>>(uint(fe)%32))&ff))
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
		kw = Fn10439(m, t, c)
		a = m.M
		G = kw
		goto aW
	}
c9:
	kx = Fn10440(m, t, c)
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
	e4 = Fn10324(m, cm)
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
		k8 = Fn10439(m, u, c)
		a = m.M
		J = k8
		goto a6
	}
dc:
	k9 = Fn10440(m, u, c)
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
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[708])))
	lc = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ld = m.G33
	if lc == ld {
		q = bD
		goto dd
	}
	fA = Fn10441(m, bD, lb)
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
	fH = Fn10434(m, bE)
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
	m.Env.PyErr_SetString(m, lk, li+77664)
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
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[721])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[708])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	lK = m.G33
	if lJ == lK {
		r = bF
		goto dl
	}
	fY = Fn10441(m, bF, lI)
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
	lL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[713])))
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[722])))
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
	aI = Fn10323(m, ar, ea, -2147483647)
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
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[708])))
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lT = m.G33
	if lS == lT {
		ae = bG
		goto dn
	}
	f7 = Fn10441(m, bG, lR)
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[711])))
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
	N = Fn10442(m, b+120, 3, lW+lX+1, gb<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(gb)>>(uint(ge)%32))&gf|(ga<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(ga)>>(uint(ge)%32))&gf))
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
		lF = Fn10439(m, v, c)
		a = m.M
		L = lF
		goto bf
	}
dp:
	lG = Fn10440(m, v, c)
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
	f4 = Fn10324(m, cw)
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
	gY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[710])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[710])))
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
		mi = Fn10439(m, w, c)
		a = m.M
		O = mi
		goto br
	}
dB:
	mj = Fn10440(m, w, c)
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[708])))
	mm = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	mn = m.G33
	if mm == mn {
		P = bI
		goto dC
	}
	gE = Fn10441(m, bI, ml)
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[708])))
	mq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mr = m.G33
	if mq == mr {
		af = bJ
		goto dD
	}
	gI = Fn10441(m, bJ, mp)
	a = m.M
	if gI == 0 {
		goto bu
	}
	af = gI
dD:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[711])))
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
	Q = Fn10442(m, b+120, 3, mu+mv+1, gK<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gK)>>(uint(gN)%32))&gO|(gJ<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gJ)>>(uint(gN)%32))&gO))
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
		mE = Fn10439(m, x, c)
		a = m.M
		k = mE
		goto bz
	}
dL:
	mF = Fn10440(m, x, c)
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[711])))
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
	R = Fn10442(m, b+120, 3, mP+mQ+1, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hm<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hm)>>(uint(hq)%32))&hr))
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
	hT = Fn10324(m, cN)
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
	h9 = 107423
	goto cs
}
