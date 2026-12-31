//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p52"
	"unsafe"
)

func Fn319(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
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
	Fn1193(m, bL+44490, f, bL+2429)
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
	m.Env.PyErr_SetString(m, gr, gp+103720)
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
	bU = m.Env.PyImport_AddModuleRef(m, bT+68677)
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
	gu = m.Env.PyObject_SetAttrString(m, gs, bg+88284, gt)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 44495
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi + 57881
	bX = c + 48
	gw = m.Env.PyOS_snprintf(m, bX, int32(200), bi+79303, c+bW)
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
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+107136, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5]))) = b3
	if b3 == 0 {
		e = b1
		f = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+107136, b4)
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
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+166496+bl))))
	aj = b8
	aW = gA | 65280
	Y = bl + 1
ap:
	if aW&1 == 0 {
		goto aq
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+166496+Y))))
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
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+165504+a0))))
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
	cb = gD + 166496 + Y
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
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+166496+Y+2))))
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
	m.Env.PyErr_SetString(m, nc, na+77807)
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
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cj+166400+a3+96))))
	ck = gK & 1023
	cl = m.Env.PyBytes_FromStringAndSize(m, aq+bt, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+916340+a3+1264))) = cl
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
	*(*int32)(unsafe.Add(a, uint32(gJ+916340+a0+272))) = a2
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL+916340+bw)))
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
	bx = cs + 917604
	by = cs + 169914
aD:
	if 10 < uint32(a4) {
		goto aE
	}
	gO = m.G1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(gO+169915+a4))))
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
	cy = Fn1181(m, 0, cx+721056, as)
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
	g4 = m.Env.PyDict_GetItemString(m, bA, g3+44495)
	a = m.M
	if g4 != 0 {
		goto aK
	}
	cC = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[0])))
	g6 = m.Env.PyDict_SetItemString(m, bA, cC+44495, g5)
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
	cD = C + 917328
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = C + 917484
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18]))) = C + 917216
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
	aa = Fn1187(m, at+720656, iQ, iR, iS, iT)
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
	ab = Fn1187(m, au+720672, iY, iZ, i0, i1)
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
	ac = Fn1187(m, av+720688, i6, i7, i8, i9)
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
	ad = Fn1187(m, aw+720704, je, jf, jg, jh)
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
	ae = Fn1187(m, ax+720720, jm, jn, jo, jp)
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
	F = Fn1187(m, ay+720736, jx, jy, jz, jA)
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
	G = Fn1187(m, az+720752, jH, jI, jJ, jK)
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
	H = Fn1187(m, aA+720768, jR, jS, jT, jU)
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
	I = Fn1187(m, aB+720784, j1, j2, j3, j4)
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
	J = Fn1187(m, aC+720800, kb, kc, kd, ke)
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
	K = Fn1187(m, aD+720816, kl, km, kn, ko)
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
	L = Fn1187(m, aE+720832, kv, kw, kx, ky)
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
	D = Fn1187(m, aF+720848, kF, kG, kH, kI)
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
	N = Fn1187(m, aG+720864, kQ, kR, kS, kT)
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
	O = Fn1187(m, aH+720880, k0, k1, k2, k3)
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
	P = Fn1187(m, aI+720896, la, lb, lc, ld)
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
	E = Fn1187(m, aJ+720912, lk, ll, lm, ln)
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
	Q = Fn1187(m, aK+720928, lv, lw, lx, ly)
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
	lR = m.Env.PyDict_SetItemString(m, d, lQ+88616, v)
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
	R = Fn1187(m, aL+720944, lS, lT, lU, lV)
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
	S = Fn1187(m, aM+720960, l3, l4, l5, l6)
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
	T = Fn1187(m, aN+720976, md, me, mf, mg)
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
	U = Fn1187(m, aO+720992, mn, mo, mp, mq)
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
	V = Fn1187(m, aP+721008, mx, my, mz, mA)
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
	W = Fn1187(m, aQ+721024, mH, mI, mJ, mK)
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
	X = Fn1187(m, aR+721040, mR, mS, mT, mU)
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
	m.Env.PyErr_SetString(m, nk, ni+44490)
	a = m.M
	goto f
ak:
	gl = 0
	goto al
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
	bU = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[158]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[159]))) = aS
	a8 = 0
	if aS != 0 {
		goto av
	}
	b = a8
	c = 1
a:
	ma = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[158])))
	if fR == 0 {
		goto aw
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[159])))
	if b^1|base.B2i32(mc == 0) != 0 {
		a7 = fR
		goto ax
	}
	bS = m.G1
	Fn3061(m, bS+21969, c, bS+1860)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[158])))
	if fS == 0 {
		goto e
	}
	a7 = fS
ax:
	md = m.G1
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[158]))) = 0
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[158])))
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
	m.Env.PyErr_SetString(m, f0, fY+102255)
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
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[160]))) = bZ
	if bZ == 0 {
		b = a8
		c = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[161]))) = b1
	if b1 == 0 {
		b = a8
		c = 1
		goto a
	}
	b2 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[158])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[160])))
	f3 = m.Env.PyObject_SetAttrString(m, f1, a9+88284, f2)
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
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bb + 57881
	b4 = d + 48
	f5 = m.Env.PyOS_snprintf(m, b4, int32(200), bb+79303, d+b3)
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
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[162]))) = b7
	if b7 == 0 {
		b = b6
		c = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+107136, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[163]))) = ca
	if ca == 0 {
		b = b8
		c = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+107136, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[164]))) = cd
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
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+266096+be))))
	W = cf
	aT = f9 | 65280
	F = be + 1
aD:
	if aT&1 == 0 {
		goto aE
	}
	ga = m.G1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+266096+F))))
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
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+265040+aX))))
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
	ci = gc + 266096 + F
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
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+266096+F+2))))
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
	m.Env.PyErr_SetString(m, l9, l7+77807)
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
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cq+266000+a0+96))))
	cr = gj & 511
	cs = m.Env.PyBytes_FromStringAndSize(m, ar+bm, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq+931892+a0+1324))) = cs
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
	*(*int32)(unsafe.Add(a, uint32(gi+931892+aX+280))) = aZ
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk+931892+bp)))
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
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[165]))) = cz
	if cz == q {
		b = q
		c = bq
		goto a
	}
	gp = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[166]))) = cA
	if cA == 0 {
		b = q
		c = bq
		goto a
	}
	at = 1
	gq = m.G1
	cB = m.Env.PyLong_FromLong(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[167]))) = cB
	if cB == 0 {
		b = q
		c = at
		goto a
	}
	gr = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[168]))) = cC
	if cC == 0 {
		b = q
		c = at
		goto a
	}
	gs = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[169]))) = cD
	if cD == 0 {
		b = q
		c = at
		goto a
	}
	gt = m.G1
	cE = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[170]))) = cE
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
	cH = Fn3047(m, 0, cG+746976, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[171]))) = cH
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[171])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[171])))
	cL = Fn3047(m, gA, br+747064, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[172]))) = cL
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[173])))
	if gD == 0 {
		goto aX
	}
	bs = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[158])))
	gF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[174])))
	gG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[175])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[158])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gW
	mk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = mk
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[159])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[190])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[191])))
	Y = Fn3056(m, ha, bu, bu)
	a = m.M
	if Y == 0 {
		b = n
		c = 25
		goto a
	}
	cR = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[159])))
	hc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[191])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[192])))
	Z = Fn3056(m, hf, bv, bv)
	a = m.M
	if Z == 0 {
		b = n
		c = 26
		goto a
	}
	cU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[159])))
	hh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[192])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[193])))
	aa = Fn3056(m, hk, bw, bw)
	a = m.M
	if aa == 0 {
		b = n
		c = 27
		goto a
	}
	cX = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[159])))
	hm = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[193])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[194])))
	ab = Fn3056(m, hp, bx, bx)
	a = m.M
	if ab == 0 {
		b = n
		c = 28
		goto a
	}
	c0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[159])))
	hr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[194])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[195])))
	ac = Fn3056(m, hu, a1, a1)
	a = m.M
	if ac == 0 {
		b = n
		c = 29
		goto a
	}
	c3 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[159])))
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[196])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[198])))
	G = Fn3056(m, hz, d+48, 1)
	a = m.M
	if G == 0 {
		b = 1
		c = 31
		goto a
	}
	c7 = 31
	hA = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[197])))
	ad = Fn3057(m, G, c8)
	a = m.M
	if ad == 0 {
		f = c7
		e = G
		g = a1
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[159])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[198])))
	H = Fn3056(m, hF, d+48, 1)
	a = m.M
	if H == 0 {
		b = 1
		c = 32
		goto a
	}
	de = 32
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[199])))
	ae = Fn3057(m, H, hH)
	a = m.M
	if ae == 0 {
		f = de
		e = H
		g = 0
		goto b
	}
	df = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[159])))
	hJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[200])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[198])))
	I = Fn3056(m, hM, d+48, 1)
	a = m.M
	if I == 0 {
		b = 1
		c = 33
		goto a
	}
	dl = 33
	hN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[184])))
	af = Fn3057(m, I, dm)
	a = m.M
	if af == 0 {
		f = dl
		e = I
		g = 0
		goto b
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[159])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[198])))
	l = Fn3056(m, hU, d+48, 3)
	a = m.M
	if l == 0 {
		b = 1
		c = 35
		goto a
	}
	by = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[201])))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[187])))
	ag = 35
	dt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[186])))
	ah = Fn3057(m, l, dt)
	a = m.M
	if ah == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[159])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[159])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[159])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[159])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[202])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[203])))
	h7 = m.Env.PyDict_SetItem(m, h4, h5, h6)
	a = m.M
	if !(0 <= h7) {
		b = 1
		c = 37
		goto a
	}
	bA = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[159])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[204])))
	ia = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[205])))
	ib = m.Env.PyDict_SetItem(m, h8, h9, ia)
	a = m.M
	if !(0 <= ib) {
		b = 1
		c = 38
		goto a
	}
	bB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[159])))
	id = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[206])))
	ie = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[205])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		b = 1
		c = 39
		goto a
	}
	bC = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[159])))
	ii = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[207])))
	ij = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[208])))
	ik = m.Env.PyDict_SetItem(m, ih, ii, ij)
	a = m.M
	if !(0 <= ik) {
		b = 1
		c = 40
		goto a
	}
	bD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[159])))
	im = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[209])))
	in = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[210])))
	io = m.Env.PyDict_SetItem(m, il, im, in)
	a = m.M
	if !(0 <= io) {
		b = 1
		c = 41
		goto a
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[192])))
	r = Fn3058(m, iq)
	a = m.M
	if r == 0 {
		goto t
	}
	ir = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[211])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[212])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[159])))
	iy = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[213])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[192])))
	s = Fn3058(m, iB)
	a = m.M
	if s == 0 {
		goto u
	}
	iC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[211])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[214])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[159])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[215])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[216])))
	iM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[217])))
	iN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[159])))
	iO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[218])))
	J = Fn3060(m, av+746640, iL, iM, iN, iO)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[159])))
	iR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[216])))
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
	iT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[219])))
	iU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[217])))
	iV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[159])))
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[220])))
	K = Fn3060(m, aw+746656, iT, iU, iV, iW)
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
	iY = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[159])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[219])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[217])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[159])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[221])))
	t = Fn3060(m, ax+746672, i1, i2, i3, i4)
	a = m.M
	if t == 0 {
		b = 1
		c = 72
		goto a
	}
	i5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i6 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bE
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
a6:
	d5 = 0
	d6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[159])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[180])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[223])))
	jb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[217])))
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[159])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[224])))
	L = Fn3060(m, ay+746688, ja, jb, jc, jd)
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
	jf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[159])))
	jg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[223])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[225])))
	jj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	jk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[159])))
	jl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[226])))
	N = Fn3060(m, az+746704, ji, jj, jk, jl)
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
	jn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[159])))
	jo = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[225])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[159])))
	jr = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[227])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[228])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[182])))
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[217])))
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[159])))
	jB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[229])))
	u = Fn3060(m, aA+746720, jy, jz, jA, jB)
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
	jD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[159])))
	jE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[182])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[230])))
	jH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[217])))
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[159])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[231])))
	O = Fn3060(m, aC+746736, jG, jH, jI, jJ)
	a = m.M
	if O == 0 {
		b = 1
		c = 193
		goto a
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	em = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[159])))
	jM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[230])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[232])))
	jP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[217])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[159])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[233])))
	P = Fn3060(m, aD+746752, jO, jP, jQ, jR)
	a = m.M
	if P == 0 {
		b = 1
		c = 208
		goto a
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ep = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[159])))
	jU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[232])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[234])))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[217])))
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[159])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[235])))
	Q = Fn3060(m, aE+746768, jW, jX, jY, jZ)
	a = m.M
	if Q == 0 {
		b = 1
		c = 218
		goto a
	}
	j0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	es = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[159])))
	j2 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[234])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[236])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[217])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[159])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237])))
	R = Fn3060(m, aF+746784, j4, j5, j6, j7)
	a = m.M
	if R == 0 {
		b = 1
		c = 230
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ev = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[159])))
	ka = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[236])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[238])))
	kd = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[217])))
	ke = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[159])))
	kf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[239])))
	v = Fn3060(m, aG+746800, kc, kd, ke, kf)
	a = m.M
	if v == 0 {
		b = 1
		c = 239
		goto a
	}
	kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	kh = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bG
	ey = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ey {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ey + 1
a7:
	ez = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[159])))
	kj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[238])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[181])))
	km = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[217])))
	kn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[159])))
	ko = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[241])))
	w = Fn3060(m, aH+746816, kl, km, kn, ko)
	a = m.M
	if w == 0 {
		b = 1
		c = 268
		goto a
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	kq = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = bH
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
a8:
	eD = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[159])))
	ks = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[181])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[183])))
	kv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[217])))
	kw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[159])))
	kx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[243])))
	x = Fn3060(m, aI+746832, ku, kv, kw, kx)
	a = m.M
	if x == 0 {
		b = 1
		c = 287
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	kz = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bI
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
a9:
	eH = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[159])))
	kB = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[183])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[188])))
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[217])))
	kF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	kG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[245])))
	S = Fn3060(m, aJ+746848, kD, kE, kF, kG)
	a = m.M
	if S == 0 {
		b = 1
		c = 315
		goto a
	}
	kH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eK = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[159])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[188])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[228])))
	kN = m.G26
	kO = m.Env.PyDict_SetItem(m, p, kM, kN)
	a = m.M
	if kO < 0 {
		i = eN
		j = p
		goto d
	}
	aK = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[185])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[217])))
	kR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	kS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[246])))
	y = Fn3060(m, aK+746864, kP, kQ, kR, kS)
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
	kU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[159])))
	kV = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[185])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[189])))
	kY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[217])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[159])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[247])))
	T = Fn3060(m, aM+746880, kX, kY, kZ, k0)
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
	k2 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[159])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[189])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[178])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[217])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[159])))
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[248])))
	U = Fn3060(m, aN+746896, k5, k6, k7, k8)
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
	la = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[159])))
	lb = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[178])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[179])))
	le = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
	lf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[159])))
	lg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[249])))
	z = Fn3060(m, aO+746912, ld, le, lf, lg)
	a = m.M
	if z == 0 {
		b = 1
		c = 380
		goto a
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	li = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bJ
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
ba:
	e1 = 0
	e2 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[159])))
	lk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[179])))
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[192])))
	A = Fn3058(m, ln)
	a = m.M
	if A == 0 {
		goto v
	}
	lo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[211])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[192])))
	C = Fn3058(m, lt)
	a = m.M
	if C == 0 {
		bM = e9
		bN = B
		goto g
	}
	lu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[250])))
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
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[251])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[159])))
	lB = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[252])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[177])))
	lE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[217])))
	lF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[159])))
	lG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[253])))
	V = Fn3060(m, aP+746928, lD, lE, lF, lG)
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
	lI = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[159])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[177])))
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
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[176])))
	lM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[217])))
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[159])))
	lO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[254])))
	D = Fn3060(m, aQ+746944, lL, lM, lN, lO)
	a = m.M
	if D == 0 {
		b = 1
		c = 452
		goto a
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	lQ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bK
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fq + 1
bh:
	fr = 0
	fs = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[159])))
	lS = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[176])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[256])))
	lV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[217])))
	lW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[159])))
	lX = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[257])))
	E = Fn3060(m, aR+746960, lU, lV, lW, lX)
	a = m.M
	if E == 0 {
		b = 1
		c = 482
		goto a
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lZ = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bL
	fv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fv + 1
bi:
	fw = 0
	fx = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[159])))
	l2 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[256])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[159])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[259])))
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
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ih, b, c, ii, ij, b2, c0, ik, il, im, c1, c2, in, b3, io int32
	var aO, c3, c4, ip, iq, ir, c5, b4, c6, d, e, f, c7, af, is, it int32
	var iu, c8, c9, iv, b5, iw, aP, da, db, ix, iy, iz, dc, r, iA, iB int32
	var bf, b6, dd, de, df, dg, dh, ag, di, dj, iC, iD, aQ, dk, iE, bg int32
	var dl, dm, b7, dn, do, dp, dq, t, iF, dr, ds, H, iG, dt, du, b8 int32
	var bh, dv, iH, dw, dx, I, dy, dz, dA, bi, iI, J, dB, iJ, bj, bk int32
	var dC, dD, dE, dF, aR, ah, dG, dH, dI, bl, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, iK, b9, u, iL, dS, aS, dT, bm, dU, iM, ca, dV, cb int32
	var dW, iN, cc, iO, aT, dX, dY, iP, iQ, iR, dZ, cd, d0, d1, d2, d3 int32
	var d4, iS, iT, iU, iV, iW, d5, d6, d7, bn, d8, bo, iX, iY, v, iZ int32
	var i0, ce, cf, d9, ea, eb, ec, ed, bp, ee, ai, i1, i2, w, ef, K int32
	var eg, eh, ei, ej, ek, el, i3, i4, L, cg, i5, i6, x, i7, i8, ch int32
	var ci, em, en, eo, ep, cj, aU, eq, er, es, bq, et, eu, ev, ew, ex int32
	var ey, aV, i9, ja, y, jb, ez, jc, eA, jd, je, l, eB, eC, eD, eE int32
	var jf, eF, ck, jg, eG, jh, ji, z, eH, jj, aj, eI, jk, jl, A, jm int32
	var eJ, jn, jo, ak, eK, eL, eM, eN, eO, eP, eQ, eR, eS, br, eT, eU int32
	var eV, eW, jp, jq, jr, js, jt, ju, al, cl, jv, cm, cn, jw, co, jx int32
	var jy, jz, eX, eY, o, s, am, an, ao, jA, jB, jC, jD, eZ, e0, e1 int32
	var e2, e3, cp, bs, e4, e5, e6, bt, e7, e8, e9, bu, fa, fb, fc, jE int32
	var fd, jF, fe, jG, jH, jI, ff, jJ, jK, jL, jM, ap, fg, fh, fi, fj int32
	var fk, fl, fm, jN, jO, fn, fo, fp, fq, cq, cr, cs, ct, cu, fr, aq int32
	var ar, as, N, O, P, at, jP, aW, jQ, jR, fs, cv, cw, cx, aX, bv int32
	var p, ft, fu, fv, fw, jS, jT, jU, jV, jW, cy, fx, fy, fz, jX, cz int32
	var jY, jZ, j0, cA, j1, j2, j3, bw, Q, R, j4, j5, j6, j7, j8, aY int32
	var cB, fA, fB, fC, bx, fD, fE, fF, by, fG, fH, fI, bz, fJ, fK, fL int32
	var bA, fM, fN, fO, fP, fQ, fR, fS, fT, S, T, U, V, W, X, n int32
	var aZ, j9, ka, kb, cC, fU, fV, Y, kc, kd, ke, kf, kg, kh, fW, B int32
	var ki, fX, kj, fY, kk, kl, k, bB, fZ, f0, f1, km, f2, cD, kn, f3 int32
	var ko, kp, C, cE, kq, kr, D, f4, ks, kt, au, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, bC, gd, ge, gf, gg, cF, gh, gi, a0, bD, bE, bF, gj int32
	var gk, gl, bG, gm, gn, gp, bH, gq, gr, gs, Z, ku, gt, kv, gu, kw int32
	var kx, ky, kz, gv, kA, kB, kC, kD, aa, gw, gx, cG, gy, gz, a1, a2 int32
	var a3, a4, a5, ab, ac, a6, a7, a8, bI, gA, bJ, gB, gC, gD, gE, gF int32
	var gG, bK, gH, gI, gJ, gK, gL, gM, cH, cI, cJ, av, bL, q, gN, gO int32
	var gP, gQ, gR, kE, kF, kG, kH, kI, cK, gS, gT, gU, kJ, cL, kK, kL int32
	var kM, cM, kN, kO, kP, aw, ax, ay, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, kQ, az, aA, aB, aC, ad, aD, aE, cN, aF, aG, g4, bM, g5, g6 int32
	var g7, g8, g9, ha, E, kR, kS, bN, bO, hb, hc, hd, he, hf, aH, a9 int32
	var hg, kT, kU, cO, hh, hi, hj, hk, hl, cP, hm, kV, cQ, kW, ba, hn int32
	var ho, kX, kY, kZ, hp, cR, F, k0, hq, cS, k1, hr, k2, k3, aI, hs int32
	var k4, k5, bP, bQ, ht, hu, hv, hw, aJ, bb, hx, hy, aK, hz, hA, hB int32
	var hC, hD, hE, cT, hF, hG, hH, hI, bR, hJ, hK, k6, bS, k7, cU, ae int32
	var k8, hL, cV, hM, cW, hN, k9, la, hO, bT, hP, hQ, hR, lb, aL, bU int32
	var hS, hT, lc, hU, hV, hW, hX, ld, le, hY, cX, hZ, h0, g, h, i int32
	var bV, h1, h2, bc, G, bd, bW, h3, h4, bX, h5, h6, h7, h8, bY, h9 int32
	var ia, bZ, ib, ic, b0, id, ie, lf, ig, be, lg, b1, aM, aN int32
	var cY, cZ int64
	j = 0
	ih = m.G0
	b = ih - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ii {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	case 4:
		goto bl
	default:
		aM = b
		aN = j
	}
f:
	m.G0 = aM + 80
	return aN
ac:
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aL
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	aM = b
	aN = b1
	goto f
i:
	lg = *(*int32)(unsafe.Add(a, uint32(be)+76))
	aM = be
	aN = lg
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4178(m, l0)
	a = m.M
	be = b
	goto i
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bX == 0 {
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h5 {
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h6
	if h6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bY == 0 {
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h9 {
		goto p
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ia
	if ia != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bZ == 0 {
		goto q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ib {
		goto q
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ic
	if ic != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b0 == 0 {
		goto r
	}
	id = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < id {
		goto r
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ie
	if ie != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	lf = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if lf == 0 {
		goto j
	}
	ig = m.G1
	Fn4311(m)
	a = m.M
	Fn4167(m, ig+52290, bd, ig+843)
	a = m.M
	goto j
a:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h1 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h2
	if h2 != 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bc = g
	G = h
	bd = i
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cU = k7
bm:
	ae = *(*int32)(unsafe.Add(a, uint32(cU)))
	if ae == 0 {
		goto bn
	}
	k8 = m.G5
	if ae != k8 {
		goto bo
	}
bn:
	hL = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hL != 0 {
		cU = hL
		goto bm
	}
	cV = 0
	hO = cV
	bT = bS
	hP = cV
	hQ = cV
bp:
	hR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hR {
		aL = bT
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hR + 1
	lb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = lb
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bU == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hS {
		goto t
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hT
	if hT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	lc = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[260])))
	if hU == 0 {
		goto br
	}
	hV = m.G1
	hW = hU + -1
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[260]))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(hV+941300+hW<<2+712)))
	m.Env.X_Py_NewReference(m, hX)
	a = m.M
	b1 = hX
	goto ac
ad:
	k0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[261])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hr == 0 {
		goto bs
	}
	k2 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, cS, hq)
	a = m.M
	aI = k2
bt:
	hs = 45
	if aI != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = hs
	goto a
ae:
	g = l1
	h = 0
	i = 45
	goto a
af:
	kR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kS = m.G32
	if kR == kS {
		goto bv
	}
	hf = b + 4
	aH = 0
	a9 = E
	hg = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
	cO = Fn4163(m, a9, hf, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if aH == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto ag
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if cO != 0 {
		goto bx
	}
	g = l1
	h = hj
	i = 42
	goto a
v:
	g4 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cN
	if bM == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g5 {
		goto w
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6
	if g6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	g = ad
	h = aD
	i = aE
	goto a
d:
	ad = l1
	aD = az
	aE = 58
	cN = aA
	aF = aB
	aG = aC
	goto v
y:
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b:
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < g3 {
		goto j
	}
	kQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kQ))) = g3 + 1
	goto j
ah:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	goto b
z:
	if ax == 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto A
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if ay == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gZ {
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g0
	if g0 != 0 {
		goto b
	}
	g1 = ay
	goto ah
k:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gA {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gD
	if ac == gD {
		goto D
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == gG {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
E:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gJ
	if ab == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	gM = m.G1
	Fn4167(m, gM+52270, bI, gM+843)
	a = m.M
	Fn4304(m, l1, b+72, b+64, b+44)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	av = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if av == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = Fn4204(m, bL, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	gN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gP {
		goto aj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gQ
	if gQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gR
	if q == gR {
		goto G
	}
	kE = m.G26
	if q == kE {
		goto ak
	}
	kF = m.G14
	if q == kF {
		goto ak
	}
	kG = m.G5
	if q != kG {
		goto by
	}
ak:
	kH = m.G26
	cK = base.B2i32(q == kH)
bz:
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		goto al
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gT
	if gT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	if cK < gU {
		goto G
	}
	if cK != 0 {
		goto bA
	}
	kJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, kJ, cH, cI, cJ)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
G:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4309(m, l1, kK, kL, kM)
	a = m.M
	az = 0
	aA = a6
	aB = a7
	aC = a8
	goto d
h:
	ab = 0
	ac = a1
	a6 = a2
	a7 = a3
	a8 = a4
	bI = a5
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	gw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gw {
		goto am
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gx
	if gx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	if aa == cG {
		az = cG
		aA = bD
		aB = bE
		aC = bF
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gy {
		goto an
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gz
	if gz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aw = bD
	ax = bE
	ay = bF
	goto z
bB:
	ky = m.G1
	kz = m.Env.Py_EnterRecursiveCall(m, ky+14034)
	a = m.M
	if kz != 0 {
		goto ao
	}
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, Z, gt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gv != 0 {
		aa = gv
		goto H
	}
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto ao
	}
	kB = m.G1
	kC = m.G24
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+53068)
	a = m.M
ao:
	aa = 0
	goto H
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	kx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kx
	Fn4189(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	be = b
	goto i
ap:
	if a0 == 0 {
		goto I
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto I
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bH == gp {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gq {
		goto K
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gr
	if gr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gs
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == gs {
		aw = bD
		ax = bE
		ay = bF
		goto z
	}
	ku = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[263])))
	kv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kv)+64))
	if gu != 0 {
		goto bB
	}
	kw = m.Env.PyObject_Call(m, Z, gt, int32(0))
	a = m.M
	aa = kw
	goto H
aq:
	ki = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[264])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fY == 0 {
		goto bD
	}
	kk = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, B, fX)
	a = m.M
	k = kk
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bB = 59
	if k == 0 {
		a1 = B
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 + 1
bF:
	km = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[265])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f3 == 0 {
		goto bG
	}
	ko = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, cD, f2)
	a = m.M
	C = ko
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	if C != 0 {
		goto bI
	}
	ab = k
	ac = 0
	a6 = d
	a7 = e
	a8 = f
	bI = 60
	goto k
l:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	az = fW
	aA = d
	aB = e
	aC = f
	goto d
c:
	n = 0
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4151(m, S)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4151(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4151(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn4151(m, n)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4151(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn4151(m, U)
	a = m.M
	Fn4310(m, aZ, b+48, b+40, b+28)
	a = m.M
	Fn4304(m, aZ, b+60, b+56, b+52)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	kc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4309(m, aZ, kc, kd, ke)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4196(m, aZ, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	ad = aZ
	aD = n
	aE = T
	cN = V
	aF = W
	aG = X
	goto v
at:
	fT = 0
	S = fT
	T = bo
	U = fT
	V = d
	W = e
	X = f
	goto c
L:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j4 != 0 {
		goto bJ
	}
	j5 = m.Env.PyThreadState_Get(m)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4196(m, j5, j6, j7, j8)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	S = aY
	T = 56
	U = aY
	V = bw
	W = Q
	X = R
	goto c
e:
	Fn4151(m, aq)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4151(m, jP)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4151(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	Fn4151(m, at)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4151(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn4151(m, as)
	a = m.M
	fs = m.G1
	Fn4167(m, fs+52270, ar, fs+843)
	a = m.M
	Fn4304(m, l1, b+68, b+36, b+32)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aX == aW {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = Fn4204(m, bv, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	ft = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ft {
		goto au
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fu
	if fu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto av
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fw
	if fw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	if p == 0 {
		goto M
	}
	jS = m.G26
	if p == jS {
		goto aw
	}
	jT = m.G14
	if p == jT {
		goto aw
	}
	jU = m.G5
	if p != jU {
		goto bK
	}
aw:
	jV = m.G26
	cy = base.B2i32(p == jV)
bL:
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	if cy < fz {
		goto M
	}
	if cy != 0 {
		goto bM
	}
	jX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, jX, cv, cw, cx)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
M:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4309(m, l1, jY, jZ, j0)
	a = m.M
	S = aW
	T = 49
	U = 0
	V = N
	W = O
	X = P
	goto c
N:
	fr = 0
	aq = fr
	ar = cq
	as = fr
	N = cr
	O = cs
	P = ct
	at = cu
	goto e
ay:
	cq = 51
	cr = fn
	cs = fo
	ct = fp
	cu = fq
	goto N
bN:
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.Env.PyErr_SetObject(m, jO, ds)
	a = m.M
	goto l
az:
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	S = 0
	T = bo
	U = 0
	V = d
	W = e
	X = f
	goto c
O:
	jA = m.G26
	if o == jA {
		goto aB
	}
	jB = m.G14
	if o == jB {
		goto aB
	}
	jC = m.G5
	if o != jC {
		goto bO
	}
aB:
	jD = m.G26
	e1 = base.B2i32(o == jD)
bP:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.B2i32(e1 != cp)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bs == cp {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == e6 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu == e9 {
		goto R
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto R
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if s == fc {
		bw = am
		Q = an
		R = ao
		goto L
	}
	jE = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[263])))
	jF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jF)+64))
	if fe != 0 {
		goto bQ
	}
	jG = m.Env.PyObject_Call(m, s, fd, int32(0))
	a = m.M
	ap = jG
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	if ap != 0 {
		goto bR
	}
	S = fi
	T = 49
	U = 0
	V = am
	W = an
	X = ao
	goto c
bS:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	o = eY
	s = L
	am = d
	an = e
	ao = f
	goto O
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cZ
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cZ
	jw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	co = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	if l2 == al {
		fn = cn
		fo = cl
		fp = cm
		fq = al
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eX {
		o = l2
		s = co
		am = cn
		an = cl
		ao = cm
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eX + 1
	o = l2
	s = co
	am = cn
	an = cl
	ao = cm
	goto O
bT:
	d7 = m.G1
	Fn4167(m, d7+52270, 47, d7+843)
	a = m.M
	Fn4304(m, l1, b+44, b+64, b+72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	bo = 49
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[266])))
	v = Fn4162(m, iY)
	a = m.M
	if v == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i0 = m.G32
	if iZ == i0 {
		goto bV
	}
	ed = b + 4
	bp = 0
	ee = -2147483648
	ai = v
bW:
	i1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	i2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w != 0 {
		goto bX
	}
	S = ai
	T = bo
	U = bp
	V = d
	W = e
	X = f
	goto c
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto l
bY:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cY
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cY
	iT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	if l2 != 0 {
		a0 = d4
		bD = d0
		bE = d1
		bF = d2
		goto ap
	}
	a1 = d3
	a2 = d0
	a3 = d1
	a4 = d2
	a5 = 59
	goto h
bj:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c7
	if l2 != 0 {
		goto bZ
	}
	af = 0
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	is = m.G64
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn4303(m, l1, it)
	a = m.M
	if iu != 0 {
		goto bT
	}
	ad = l1
	aD = c7
	aE = 47
	cN = d
	aF = e
	aG = f
	goto v
bi:
	if l2 == 0 {
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		bS = l2
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
	bS = l2
	goto s
bh:
	ij = m.G5
	if l2 == ij {
		goto b0
	}
	b2 = 0
	c0 = 32
	if l2 == b2 {
		g = l1
		h = b2
		i = c0
		goto a
	}
	ik = m.G1
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetString(m, im, ik+38893)
	a = m.M
	g = l1
	h = b2
	i = c0
	goto a
b0:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	c2 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[268])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[269])))
	io = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, in, b3, io)
	a = m.M
	if aO == c1 {
		goto b1
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c3 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	E = aO
	goto af
b1:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aF
	}
	ip = m.G20
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, c4, iq)
	a = m.M
	if ir != 0 {
		goto b3
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	g = l1
	h = c5
	i = 42
	goto a
aF:
	b4 = Fn4170(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	if b4 != 0 {
		E = b4
		goto af
	}
	g = l1
	h = 0
	i = 42
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bZ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[268])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[266])))
	iw = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b5, iw)
	a = m.M
	if aP == c8 {
		goto b4
	}
	da = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < da {
		r = aP
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = da + 1
	r = aP
aG:
	iA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iB = m.G32
	if iA == iB {
		goto b5
	}
	dh = b + 4
	ag = r
	di = -2147483648
	dj = 0
b6:
	iC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	iD = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		az = ag
		aA = d
		aB = e
		aC = f
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dk + 1
b7:
	iE = m.Env.PyObject_Vectorcall(m, ag, dh, di, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iE
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dl {
		goto T
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto aH
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = do
	if do != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t != 0 {
		goto b8
	}
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b4:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b9
	}
	ix = m.G20
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, db, iy)
	a = m.M
	if iz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dc = Fn4170(m, b5)
	a = m.M
	if dc == 0 {
		goto y
	}
	r = dc
	goto aG
b5:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dd + 1
ca:
	de = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < de {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = de + 1
cb:
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto aJ
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	dh = b
	ag = b6
	di = 1
	dj = bf
	goto b6
b8:
	iF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[265])))
	H = m.Env.X_PyType_Lookup(m, dr, ds)
	a = m.M
	if H == 0 {
		goto bN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dt != 0 {
		goto cc
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = du + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bh = H
ce:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	iH = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[261])))
	I = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if I == dv {
		goto bY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto cf
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = I
	dB = dy
ch:
	iJ = m.G32
	if dB == iJ {
		goto ci
	}
	aR = J
	ah = 0
	dG = b + 4
	dH = -2147483648
cj:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	bl = Fn4163(m, aR, dG, dH)
	a = m.M
	if ah == dI {
		goto U
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		goto aK
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	if bl == dN {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto aL
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP
	if dP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aM
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = iK
ck:
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	if u == 0 {
		goto cl
	}
	iL = m.G5
	if u != iL {
		goto cm
	}
cl:
	dS = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dS != 0 {
		b9 = dS
		goto ck
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	ca = aS
	dV = aS
	cb = aS
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dW = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[268])))
	cc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[270])))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cc, iO)
	a = m.M
	if aT == 0 {
		goto co
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	B = aT
	goto aq
cc:
	b8 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, H, t, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	if b8 == 0 {
		goto y
	}
	bh = b8
	goto ce
cf:
	bi = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, I, t, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi == 0 {
		goto S
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = bi
	dB = iI
	goto ch
ci:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
cq:
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dD {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dD + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	aR = bk
	ah = bj
	dG = b
	dH = 1
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dT + 1
cs:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
ct:
	iM = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	ca = bm
	dV = u
	cb = iM
	goto cn
co:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aO
	}
	iP = m.G20
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dY, iQ)
	a = m.M
	if iR != 0 {
		goto cu
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	a1 = dZ
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
aO:
	cd = Fn4170(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	if cd != 0 {
		B = cd
		goto aq
	}
	a1 = 0
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bV:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cv:
	ea = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ea {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ea + 1
cw:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	ed = b
	bp = cf
	ee = 1
	ai = ce
	goto bW
bX:
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ef + 1
cx:
	K = m.Env.PyObject_Vectorcall(m, ai, ed, ee, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	Fn4151(m, bp)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eg {
		goto aQ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eh
	if eh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto aR
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	el = 0
	if K == el {
		S = ei
		T = bo
		U = el
		V = d
		W = e
		X = f
		goto c
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[265])))
	L = Fn4305(m, K, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		goto at
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[261])))
	x = Fn4305(m, K, i6)
	a = m.M
	if x == cg {
		goto az
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = m.G32
	if i7 == i8 {
		goto cy
	}
	cj = cg
	aU = x
	eq = b + 4
	er = -2147483648
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	bq = Fn4163(m, aU, eq, er)
	a = m.M
	Fn4151(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	if bq == 0 {
		goto az
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aU
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4306(m, l1, b+48, b+52, b+56)
	a = m.M
	aV = 51
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[270])))
	y = Fn4162(m, ja)
	a = m.M
	if y != 0 {
		goto cA
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = 0
	goto N
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < em {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = em + 1
cB:
	en = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = en + 1
cC:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto aV
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	cj = ci
	aU = ch
	eq = b
	er = 1
	goto cz
cA:
	jb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[264])))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eA == 0 {
		goto cD
	}
	jd = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, y, ez)
	a = m.M
	l = jd
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l != 0 {
		goto cF
	}
	eB = 0
	aq = eB
	ar = aV
	as = y
	N = d
	O = e
	P = f
	at = eB
	goto e
cD:
	je = m.Env.PyObject_GetAttr(m, y, ez)
	a = m.M
	l = je
	goto cE
cF:
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto aW
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eE {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eE + 1
cG:
	jf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[265])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eG == 0 {
		goto cH
	}
	jh = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ck, eF)
	a = m.M
	z = jh
cI:
	if z != 0 {
		goto cJ
	}
	eH = 0
	aq = l
	ar = 52
	as = eH
	N = d
	O = e
	P = f
	at = eH
	goto e
cH:
	ji = m.Env.PyObject_GetAttr(m, ck, eF)
	a = m.M
	z = ji
	goto cI
cJ:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = Fn4307(m, jj)
	a = m.M
	if aj == 0 {
		aq = l
		ar = 52
		as = z
		N = d
		O = e
		P = f
		at = 0
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eI
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jk
	jl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jm
	if A == 0 {
		aq = l
		ar = aV
		as = z
		N = d
		O = e
		P = f
		at = aj
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ + 1
cK:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[272])))
	ak = m.Env.PyObject_VectorcallMethod(m, jo, b, int32(-2147483643), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn4151(m, l)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aX
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto aY
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto aZ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto a0
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eS
	if eS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	if ak == br {
		aq = br
		ar = aV
		as = br
		N = d
		O = e
		P = f
		at = eQ
		goto e
	}
	eT = Fn4308(m, l0, ak, b+76)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	if eT == 1 {
		goto cL
	}
	if eT == 0 {
		goto bS
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = eW
	goto N
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bn
	jp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	be = b
	goto i
bO:
	eZ = 0
	e0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if e0 < eZ {
		fn = am
		fo = an
		fp = ao
		fq = eZ
		goto ay
	}
	e1 = e0
	goto bP
bQ:
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+14034)
	a = m.M
	if jI != 0 {
		goto a2
	}
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, s, fd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ff != 0 {
		ap = ff
		goto aD
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto a2
	}
	jK = m.G1
	jL = m.G24
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+53068)
	a = m.M
a2:
	ap = 0
	goto aD
bR:
	fj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fj {
		goto a3
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fk
	if fk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = am
	Q = an
	R = ao
	goto L
bM:
	Fn4151(m, cv)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	Fn4151(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA
	Fn4151(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4309(m, l1, j1, j2, j3)
	a = m.M
	bw = N
	Q = O
	R = P
	goto L
bK:
	jW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	cy = jW
	goto bL
bJ:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bx == fC {
		goto V
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fD {
		goto V
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fE
	if fE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fI
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bw
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	if bA == fM {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Y:
	if Q == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto b
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS == 0 {
		g1 = R
		goto ah
	}
	goto b
bD:
	kl = m.Env.PyObject_GetAttr(m, B, fX)
	a = m.M
	k = kl
	goto bE
bG:
	kp = m.Env.PyObject_GetAttr(m, cD, f2)
	a = m.M
	C = kp
	goto bH
bI:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kq
	kr = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		ab = k
		ac = C
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f4 + 1
cM:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[272])))
	au = m.Env.PyObject_VectorcallMethod(m, kt, b, int32(-2147483643), D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	f5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f5 {
		goto a5
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f6
	if f6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gb {
		goto a8
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gc
	if gc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a8:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	if au == bC {
		ab = bC
		ac = bC
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	gd = Fn4308(m, l0, au, b+76)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a9:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gd == 1 {
		goto bC
	}
	if gd != 0 {
		a1 = gg
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gh {
		goto ba
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gi
	if gi != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = ca
	bD = d
	bE = e
	bF = f
	goto ap
bA:
	Fn4151(m, cH)
	a = m.M
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn4151(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn4151(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4309(m, l1, kN, kO, kP)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	goto z
by:
	kI = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	cK = kI
	goto bz
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hb + 1
cN:
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	hd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	hf = b
	aH = bN
	a9 = bO
	hg = 2
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	hm = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[268])))
	cQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[273])))
	kW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cQ, kW)
	a = m.M
	if ba == cP {
		goto cP
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hn {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hn + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	F = ba
	goto ad
cP:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto bc
	}
	kX = m.G20
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, ho, kY)
	a = m.M
	if kZ != 0 {
		goto cR
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	g = l1
	h = hp
	i = 45
	goto a
bc:
	cR = Fn4170(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	if cR != 0 {
		F = cR
		goto ad
	}
	goto ae
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
bs:
	k3 = m.Env.PyObject_GetAttr(m, cS, hq)
	a = m.M
	aI = k3
	goto bt
bu:
	k4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k5 = m.G32
	if k4 == k5 {
		goto cS
	}
	aJ = 0
	bb = F
	hx = b + 4
	hy = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = Fn4163(m, bb, hx, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if aJ == 0 {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hB {
		goto bd
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hC
	if hC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bd:
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto be
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	if aK == cT {
		g = l1
		h = cT
		i = hs
		goto a
	}
	hF = Fn4308(m, l0, aK, b+76)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto bf
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	if hF == 1 {
		goto cU
	}
	if hF == 0 {
		goto cV
	}
	bc = l1
	G = hI
	bd = 45
	goto g
cS:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ht {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht + 1
cW:
	hu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hu {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hu + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	aJ = bP
	bb = bQ
	hx = b
	hy = 2
	goto cT
cV:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bS = k6
	goto s
cU:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hJ {
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hK
	if hK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	be = b
	goto i
bo:
	hM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hM {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM + 1
cY:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hN {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN + 1
cZ:
	k9 = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hO = k9
	bT = la
	hP = cW
	hQ = ae
	goto bp
br:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[274])))
	hY = m.Env.X_PyObject_GC_New(m, le)
	a = m.M
	if hY != 0 {
		b1 = hY
		goto ac
	}
	cX = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hZ {
		aM = b
		aN = cX
		goto f
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h0
	if h0 != 0 {
		aM = b
		aN = cX
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aM = b
	aN = cX
	goto f
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j0, b, dq, j1, bT, dr, cu, ds, cv, dt, j2, j3, cw, du, cx, dv int32
	var bU, j4, j5, j6, j7, j8, dw, cy, cz, dx, j9, dy, dz, cA, a8, a9 int32
	var ka, kb, kc, kd, dA, dB, bV, cB, at, dC, ke, dD, dE, bg, kf, kg int32
	var dF, dG, dH, dI, dJ, D, dK, E, cC, cD, dL, dM, F, kh, ki, kj int32
	var kk, dN, dO, bW, dP, dQ, au, dR, kl, km, dS, dT, bX, kn, dU, R int32
	var g, cE, dV, dW, cF, av, A, S, d, e, n, j, k, i, h, f int32
	var aw, ko, kp, dX, kq, cG, dY, cH, dZ, cI, d0, cJ, d1, d2, kr, ks int32
	var kt, d3, d4, bY, d5, d6, c, bh, d7, d8, d9, ku, cK, kv, bi, ea int32
	var eb, kw, kx, ky, ec, ay, kz, kA, cL, cM, ed, ee, ef, eg, ba, bj int32
	var eh, ei, ej, p, ek, el, em, en, cN, eo, ep, eq, er, es, kB, kC int32
	var et, kD, cO, kE, bk, eu, ev, kF, kG, kH, ew, az, kI, kJ, cP, cQ int32
	var ex, ey, ez, eA, bb, bl, eB, eC, kK, eD, s, eE, eF, eG, eH, bZ int32
	var b0, eI, kL, kM, eJ, eK, b1, eL, kN, eM, cR, eN, eO, bm, kO, kP int32
	var kQ, kR, cS, eP, eQ, kS, kT, kU, b2, eR, cT, eS, cU, eT, eU, bn int32
	var bo, eV, eW, G, b3, eX, eY, kV, cV, aL, bp, kW, kX, eZ, e0, e1 int32
	var e2, e3, aE, aF, e4, e5, e6, e7, kY, cW, kZ, bq, e8, e9, k0, k1 int32
	var k2, k3, k4, fa, aA, k5, k6, cX, cY, fb, fc, fd, fe, bc, br, ff int32
	var fg, fh, l, fi, fj, fk, fl, cZ, k7, fm, fn, fo, b4, fp, k8, fq int32
	var fr, aM, k9, la, fs, ft, fu, fv, aG, fw, fx, lb, bs, lc, ld, le int32
	var lf, lg, aH, fy, fz, b5, lh, bd, fA, bt, c0, fB, fC, li, fD, lj int32
	var lk, fE, fF, fG, ll, fH, t, fI, fJ, fK, fL, fM, lm, ln, fN, fO int32
	var b6, fP, lo, fQ, c1, fR, fS, bu, lp, lq, lr, ls, lt, c2, fT, lu int32
	var fU, fV, lv, lw, lx, ly, b7, fW, c3, fX, fY, c4, fZ, bv, bw, f0 int32
	var f1, b8, lz, H, f2, f3, lA, c5, aI, bx, f4, lB, lC, lD, f5, f6 int32
	var f7, f8, f9, o, v, ga, gb, gc, gd, ge, lE, c6, lF, by, gf, gg int32
	var lG, lH, lI, lJ, lK, gh, aB, lL, lM, c7, c8, gi, gj, gk, gl, be int32
	var aN, gm, gn, lN, lO, aO, gp, T, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, lP, gA, gB, lQ, gC, lR, gD, lS, lT, r, c9, lU, gE, gF int32
	var lV, lW, lX, lY, b9, lZ, aJ, l4, gG, l5, gH, l6, l7, aP, l8, gI int32
	var gJ, gK, l9, gL, gM, ma, mb, da, mc, md, me, mf, gN, mg, gO, mh int32
	var mi, aC, db, mj, mk, gP, ml, gQ, mm, mn, ca, mo, gR, gS, mp, I int32
	var gT, gU, gV, gW, mq, dc, mr, bz, gX, gY, ms, mt, mu, mv, mw, gZ int32
	var aD, mx, my, dd, de, g0, g1, g2, g3, aQ, g4, bf, g5, mz, aR, g6 int32
	var u, g7, g8, g9, ha, hb, hc, hd, he, hf, mA, hg, mB, mC, hh, hi int32
	var cb, hj, mD, hk, df, hl, hm, bA, mE, mF, mG, mH, mI, dg, hn, mJ int32
	var ho, hp, mK, mL, mM, mN, cc, hq, dh, hr, di, hs, ht, bB, bC, hu int32
	var hv, dj, mO, J, hw, hx, mP, dk, aS, bD, hy, mQ, mR, mS, hz, hA int32
	var hB, hC, hD, aT, aU, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, mT, mU, mV, mW, mX, mY, q, K, L, N, O, P, Q, B, mZ int32
	var m0, m1, m2, hQ, hR, hS, m3, m4, hT, m5, hU, m6, m7, aV, hV, hW int32
	var hX, m8, hY, hZ, h0, h1, h2, m9, na, h3, h4, nb, nc, nd, ne, h5 int32
	var cd, ce, cf, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, dl, dm, dn, do, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, dp, nf, ng, iy, iz, nh, ni, nj, nk, cg, ch, ci, iA, iB int32
	var iC, iD, iE, iF, iG, iH, nl, iI, iJ, nm, nn, no, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cj int32
	var ck, cl, cm, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, i3, w int32
	var ai, x, aj, C, ak, al, am, an, ao, ap, aq, ar, as, y, z, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, cn, jq, ax, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, aK, a7, jP, jQ, co int32
	var jR, jS, cp, jT, jU, bR, cq, np, nq, nr, cr, jV, jW, cs, jX, jY int32
	var jZ, bS int32
	var ns, ct int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = j6, kf, kR, kU, k9, ls, lx, mH, mM, mX, nd, nj, no, nr
	j0 = m.G0
	b = j0 - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	dq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	ns = *(*int64)(unsafe.Add(a, uint32(dq)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ns
	if l3 == 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto ac
	}
	dr = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ad
	case 2:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU + 23092
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU + 29060
	j4 = m.G16
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, bU+106516, b+160)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs == 0 {
		goto s
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jX {
		goto s
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jY
	if jY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	jZ = m.G1
	Fn4659(m, jZ+23065, 1075, jZ+1823)
	a = m.M
	bS = 0
g:
	m.G0 = b + 256
	return bS
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cr == 0 {
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jV {
		goto f
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jW
	if jW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+208))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq + 23092
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq + 29060
	np = m.G16
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, cq+106516, b+192)
	a = m.M
	goto e
bt:
	bR = a8 + 2
	goto c
bu:
	bR = a8 + 3
	goto c
h:
	dB = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[277])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	at = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[278])))
	if dC < 1 {
		goto ae
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if ke != 12 {
		goto ae
	}
	dD = m.G1
	dE = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[278]))) = dE
	bg = *(*int32)(unsafe.Add(a, uint32(dD+944628+dE<<2)+3860))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	kf = m.Env.PyObject_Init(m, bg, bV)
	a = m.M
	m.Env.PyObject_GC_Track(m, bg)
	a = m.M
	D = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cB
	dK = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dK + 1
bw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bx
	}
	cC = 1079
	cD = D
af:
	dL = m.G1
	Fn4659(m, dL+23065, cC, dL+1823)
	a = m.M
	aK = 0
	a7 = cD
i:
	jP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jP {
		goto ag
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jQ
	if jQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if co == 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jR {
		goto t
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jS
	if jS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cp == 0 {
		bS = aK
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jT {
		bS = aK
		goto g
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jU
	if jU != 0 {
		bS = aK
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bS = aK
	goto g
ah:
	dw = (2 - l2) & 3
	if dw == 0 {
		cA = l2
		goto by
	}
	cy = l2
	cz = b + 216 + l2<<2
	dx = dw
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if j9 == 0 {
		bR = cy
		goto c
	}
	dy = cy + 1
	dz = dx + -1
	if dz != 0 {
		cy = dy
		cz = cz + 4
		dx = dz
		goto bz
	}
	cA = dy
by:
	if uint32(l2+1) < 3 {
		goto h
	}
	a8 = cA
	a9 = b + 216 + cA<<2
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ka == 0 {
		bR = a8
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if kb != 0 {
		goto bB
	}
	bR = a8 + 1
	goto c
bq:
	j7 = m.G1
	j8 = Fn4926(m, l3, dr, b+224, b+216, l2, bT, j7+23092)
	a = m.M
	if j8 < 0 {
		goto e
	}
	goto ah
ac:
	if l2 != 2 {
		goto bs
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < du {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = du + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dv + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	goto h
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dt {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dt + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	j2 = m.G1
	j3 = Fn4926(m, l3, dr, b+224, b+216, l2, bT, j2+23092)
	a = m.M
	if j3 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto ah
br:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ds + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cu
	goto ad
bB:
	kc = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if kc == 0 {
		goto bt
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if kd == 0 {
		goto bu
	}
	dA = a8 + 4
	if dA != 2 {
		a8 = dA
		a9 = a9 + 16
		goto bA
	}
	goto h
bx:
	dM = 0
	F = m.Env.PyList_New(m, dM)
	a = m.M
	if F != 0 {
		goto bG
	}
	cn = 1080
u:
	jq = m.G1
	Fn4659(m, jq+23065, cn, jq+1823)
	a = m.M
	ax = 0
	aW = ax
	aX = ax
	aY = dM
	aZ = ax
	a0 = ax
	a1 = ax
	a2 = ax
	a3 = ax
	a4 = ax
	a5 = ax
	a6 = ax
v:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto ai
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if F == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jz {
		goto z
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jA
	if jA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if a1 == 0 {
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto A
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jD {
		goto B
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jE
	if jE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jF {
		goto C
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jG
	if jG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a4 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if aX == 0 {
		aK = aW
		a7 = D
		goto i
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		aK = aW
		a7 = D
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		aK = aW
		a7 = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aK = aW
	a7 = D
	goto i
ae:
	kg = *(*int32)(unsafe.Add(a, uint32(bV)+152))
	dF = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, bV, 0)
	a = m.M
	if dF != 0 {
		D = dF
		goto bv
	}
	dG = 1075
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		cC = dG
		cD = dH
		goto af
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	cC = dG
	cD = dJ
	goto af
bG:
	kh = m.G26
	if at == kh {
		goto aj
	}
	ki = m.G14
	if at == ki {
		goto aj
	}
	kj = m.G5
	if at != kj {
		goto bH
	}
aj:
	kk = m.G26
	dO = base.B2i32(at == kk)
bI:
	if dO != 0 {
		goto bJ
	}
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto bK
	}
	cn = 1082
	goto u
bH:
	dN = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= dN {
		dO = dN
		goto bI
	}
	cn = 1081
	goto u
bJ:
	dR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kl = m.G11
	if dR == kl {
		goto bL
	}
	km = m.G13
	if dR != km {
		goto bM
	}
bL:
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		dT = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dS + 1
	dT = 0
bN:
	g = at
	cE = dT
	dV = 0
bO:
	dW = b + 228
	cF = b + 224 | 4
	av = 0
	A = av
	S = av
	d = av
	e = av
	n = av
	j = av
	k = av
	i = av
	h = av
	f = av
	aw = dV
j:
	if cE != 0 {
		goto bP
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kp = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ko != kp {
		goto bQ
	}
	if dX <= aw {
		goto k
	}
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(kq+aw<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if dY < 1073741824 {
		cI = cG
		d0 = dY
		goto ak
	}
	cJ = cG
al:
	c = cJ
	bh = aw + 1
bR:
	if S == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	d9 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[279])))
	cK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[280])))
	kv = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cK, kv)
	a = m.M
	if bi == 0 {
		goto bS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ea {
		ay = bi
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea + 1
	ay = bi
am:
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kA = m.G32
	if kz == kA {
		goto bT
	}
	ba = 0
	bj = ay
	eh = -2147483647
	ei = dW
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ba
	ej = 0
	p = Fn4655(m, bj, ei, eh, ej)
	a = m.M
	if ba == ej {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
an:
	cN = 0
	if p != 0 {
		goto bV
	}
	cj = c
	ck = A
	cl = 1084
	cm = cN
I:
	bE = cj
	bF = ck
	bG = g
	bH = d
	bI = e
	bJ = j
	bK = k
	bL = i
	bM = h
	bN = f
	bO = cl
	bP = n
	bQ = cm
l:
	U = bE
	V = 0
	W = bF
	X = bG
	Y = bH
	Z = bI
	aa = bJ
	ab = bK
	ac = bL
	ad = bM
	ae = bN
	af = bO
	ag = bP
	ah = bQ
a:
	i3 = 0
	w = i3
	ai = U
	x = V
	aj = W
	C = X
	ak = Y
	al = Z
	am = aa
	an = ab
	ao = ac
	ap = ad
	aq = ae
	ar = af
	as = ag
	y = ah
	z = i3
b:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto ao
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if y == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if x == 0 {
		goto K
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i8 {
		goto K
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i9
	if i9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		goto L
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	if jb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if z == 0 {
		goto M
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jc {
		goto M
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jd
	if jd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	je = aj
	jf = ai
	jg = ak
	jh = al
	ji = as
	jj = am
	jk = an
	jl = ao
	jm = ap
	jn = aq
	jo = ar
bW:
	jp = m.G1
	Fn4659(m, jp+23065, jo, jp+1823)
	a = m.M
	aW = 0
	aX = je
	aY = jf
	aZ = jg
	a0 = jh
	a1 = ji
	a2 = jj
	a3 = jk
	a4 = jl
	a5 = jm
	a6 = jn
	goto v
bK:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dP + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = E
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = F
	au = 0
	aW = bW
	aX = au
	aY = au
	aZ = au
	a0 = au
	a1 = au
	a2 = au
	a3 = au
	a4 = au
	a5 = au
	a6 = au
	goto v
bM:
	bX = m.Env.PyObject_GetIter(m, at)
	a = m.M
	if bX == 0 {
		cn = 1083
		goto u
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	if dU != 0 {
		g = bX
		cE = dU
		dV = -1
		goto bO
	}
	R = 0
	bE = R
	bF = R
	bG = bX
	bH = R
	bI = R
	bJ = R
	bK = R
	bL = R
	bM = R
	bN = R
	bO = 1083
	bP = R
	bQ = R
	goto l
ap:
	cj = c
	ck = A
	cl = 1084
	cm = 0
	goto I
aq:
	bE = c
	bF = p
	bG = g
	bH = iU
	bI = iV
	bJ = iX
	bK = iY
	bL = iZ
	bM = i0
	bN = i1
	bO = i2
	bP = iW
	bQ = cN
	goto l
ar:
	iU = d
	iV = e
	iW = n
	iX = j
	iY = k
	iZ = i
	i0 = h
	i1 = f
	i2 = 1085
	goto aq
as:
	U = c
	V = iK
	W = p
	X = g
	Y = iL
	Z = iM
	aa = iO
	ab = iP
	ac = iQ
	ad = iR
	ae = iS
	af = iT
	ag = iN
	ah = 0
	goto a
at:
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto au
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iH
	if iH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
au:
	nl = Fn4931(m)
	a = m.M
	if nl != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iF
	iI = m.G1
	if aL != 0 {
		goto b0
	}
	iJ = 29060
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iI + iJ
	nm = m.G34
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, iI+55638, b+144)
	a = m.M
bZ:
	U = c
	V = aL
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = 0
	goto a
av:
	cj = c
	ck = iE
	cl = 1087
	cm = cN
	goto I
aw:
	U = c
	V = cZ
	W = iD
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
ax:
	w = b5
	ai = c
	x = bd
	aj = iB
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = iC
	as = l
	y = aH
	z = 0
	goto b
m:
	iA = 0
	w = t
	ai = c
	x = iA
	aj = cg
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = ch
	as = l
	y = ci
	z = iA
	goto b
ay:
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto az
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dp = 0
	nf = m.G5
	ng = Fn4931(m)
	a = m.M
	if ng == dp {
		goto b2
	}
	U = c
	V = aI
	W = nf
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
aA:
	bE = c
	bF = iu
	bG = g
	bH = d
	bI = e
	bJ = v
	bK = o
	bL = i
	bM = h
	bN = f
	bO = 1091
	bP = l
	bQ = 0
	goto l
aB:
	it = 0
	w = it
	ai = c
	x = it
	aj = in
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = io
	aq = ip
	ar = iq
	as = l
	y = ir
	z = is
	goto b
N:
	in = dl
	io = dm
	ip = dn
	iq = do
	ir = 0
	is = c9
	goto aB
aC:
	dl = il
	dm = r
	dn = f
	do = im
	goto N
aD:
	w = ie
	ai = c
	x = 0
	aj = ig
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = ih
	ar = ii
	as = l
	y = ij
	z = ik
	goto b
aE:
	ie = ib
	ig = ic
	ih = f
	ii = id
	ij = 0
	ik = c9
	goto aD
aF:
	ia = 0
	w = ia
	ai = c
	x = h7
	aj = h8
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = f
	ar = h9
	as = l
	y = ia
	z = c9
	goto b
aG:
	dl = h6
	dm = r
	dn = I
	do = 1097
	goto N
n:
	U = c
	V = u
	W = cd
	X = g
	Y = d
	Z = e
	aa = v
	ab = o
	ac = T
	ad = r
	ae = I
	af = ce
	ag = l
	ah = cf
	goto a
b3:
	h1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	m9 = m.G5
	na = Fn4931(m)
	a = m.M
	if na != 0 {
		h5 = m9
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h0
	h3 = m.G1
	if aS != 0 {
		goto b5
	}
	h4 = 29060
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3 + h4
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, h3+55638, b+48)
	a = m.M
	ne = m.G5
	h5 = ne
b4:
	in = h5
	io = r
	ip = I
	iq = dj
	ir = 0
	is = aS
	goto aB
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY != 0 {
		goto b7
	}
	je = A
	jf = S
	jg = d
	jh = e
	ji = n
	jj = j
	jk = k
	jl = i
	jm = h
	jn = f
	jo = 1104
	goto bW
bP:
	d1 = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if d1 != 0 {
		c = d1
		bh = aw
		goto bR
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto k
	}
	kr = m.G15
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = Fn4694(m, d2, ks)
	a = m.M
	if kt != 0 {
		goto b8
	}
	cj = S
	ck = A
	cl = 1083
	cm = 0
	goto I
ak:
	*(*int32)(unsafe.Add(a, uint32(cI))) = d0 + 1
	cJ = cI
	goto al
bQ:
	if dX <= aw {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+16+aw<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dZ {
		cJ = cH
		goto al
	}
	cI = cH
	d0 = dZ
	goto ak
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
b7:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d5 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d5 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = E
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d6 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = F
	aW = bY
	aX = A
	aY = S
	aZ = d
	a0 = e
	a1 = n
	a2 = j
	a3 = k
	a4 = i
	a5 = h
	a6 = f
	goto v
bS:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cb
	}
	kw = m.G20
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eb, kx)
	a = m.M
	if ky == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	ec = Fn4666(m, cK)
	a = m.M
	if ec == 0 {
		goto ap
	}
	ay = ec
	goto am
bT:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ed {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ed + 1
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
cd:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	ba = cM
	bj = cL
	eh = 2
	ei = b + 224
	goto bU
bV:
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eo + 1
ce:
	if A == 0 {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	kB = m.G5
	kC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[279])))
	if p == kB {
		goto cf
	}
	kD = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[281])))
	kE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, et, cO, kE)
	a = m.M
	if bk == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eu {
		az = bk
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eu + 1
	az = bk
aL:
	kI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kJ = m.G32
	if kI == kJ {
		goto ch
	}
	bb = 0
	bl = az
	eB = -2147483645
	eC = cF
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bb
	kK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kK
	eD = 0
	s = Fn4655(m, bl, eC, eB, eD)
	a = m.M
	if bb == eD {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	bZ = 1085
	b0 = 0
	if s == b0 {
		iK = b0
		iL = d
		iM = e
		iN = n
		iO = j
		iP = k
		iQ = i
		iR = h
		iS = f
		iT = bZ
		goto as
	}
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kL = m.G13
	if eI == kL {
		goto cj
	}
	kM = m.G11
	if eI != kM {
		goto ck
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eJ != 2 {
		bm = eJ
		goto aN
	}
	eK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		eM = eK
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
	kN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eM = kN
cl:
	cR = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if eN <= 1073741823 {
		cU = cR
		eT = eN
		eU = b1
		goto aO
	}
	bn = cR
	bo = b1
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eV {
		aE = bn
		aF = bo
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW == 0 {
		e1 = bn
		e2 = s
		e3 = bo
		goto aQ
	}
	aE = bn
	aF = bo
o:
	if d == 0 {
		goto Q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if e == 0 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 == 0 {
		hI = aE
		hJ = n
		hK = j
		hL = k
		hM = i
		hN = h
		hO = f
		hP = aF
		goto aR
	}
	q = aE
	K = n
	L = j
	N = k
	O = i
	P = h
	Q = f
	B = aF
d:
	mZ = m.G26
	if q == mZ {
		goto aS
	}
	m0 = m.G14
	if q == m0 {
		goto aS
	}
	m1 = m.G5
	if q != m1 {
		goto cm
	}
aS:
	m2 = m.G26
	hS = base.B2i32(q == m2)
cn:
	if hS == 0 {
		goto co
	}
	m3 = m.Env.PyList_Extend(m, F, q)
	a = m.M
	if m3 != -1 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hW = 1101
cp:
	iU = B
	iV = q
	iW = K
	iX = L
	iY = N
	iZ = O
	i0 = P
	i1 = Q
	i2 = hW
	goto aq
aT:
	goto b3
aU:
	q = aT
	K = l
	L = v
	N = o
	O = T
	P = r
	Q = I
	B = aU
	goto d
cq:
	mT = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = mT
	mU = m.G1
	mV = m.G16
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+38511, b)
	a = m.M
	mY = m.G5
	iB = mY
	iC = 1088
	goto ax
aR:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = hI
	K = hJ
	L = hK
	N = hL
	O = hM
	P = hN
	Q = hO
	B = hP
	goto d
cf:
	kY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[282])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, et, cW, kZ)
	a = m.M
	if bq == 0 {
		goto cr
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e8 {
		aA = bq
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = e8 + 1
	aA = bq
aV:
	k5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k6 = m.G32
	if k5 == k6 {
		goto cs
	}
	bc = 0
	br = aA
	ff = -2147483647
	fg = dW
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bc
	fh = 0
	l = Fn4655(m, br, fg, ff, fh)
	a = m.M
	if bc == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	fk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	cZ = 0
	k7 = m.G5
	if l != 0 {
		goto cu
	}
	U = c
	V = cZ
	W = k7
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = 1087
	ag = n
	ah = 0
	goto a
cg:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cv
	}
	kF = m.G20
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ev, kG)
	a = m.M
	if kH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	ew = Fn4666(m, cO)
	a = m.M
	if ew == 0 {
		goto ar
	}
	az = ew
	goto aL
ch:
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ex + 1
cw:
	ey = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ey {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ey + 1
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ez {
		goto aX
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eA
	if eA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	bb = cQ
	bl = cP
	eB = 4
	eC = b + 224
	goto ci
aQ:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	aE = e1
	aF = e3
	goto o
cy:
	eX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	kV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(kV)+112))
	aL = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aL != 0 {
		goto cz
	}
	iF = 0
	goto at
p:
	U = c
	V = b3
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = s
	goto a
ck:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if G != 0 {
		goto cy
	}
	b3 = b0
	goto p
aO:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eT + 1
	bn = cU
	bo = eU
	goto aP
cA:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR + 1
cB:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741824 <= eS {
		bn = cT
		bo = b2
		goto aP
	}
	cU = cT
	eT = eS
	eU = b2
	goto aO
aN:
	if bm < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kO = m.G1
	kP = m.G34
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+106600, b+112)
	a = m.M
	b3 = b0
	goto p
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eO == 2 {
		goto cA
	}
	bm = eO
	goto aN
cC:
	cS = 0
	if bm < cS {
		b3 = cS
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	eP = m.G1
	if bm == 1 {
		goto cD
	}
	eQ = 29060
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eP + eQ
	kS = m.G34
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eP+55638, b+128)
	a = m.M
	b3 = cS
	goto p
cD:
	eQ = 107136
	goto cE
cz:
	bp = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bp == 0 {
		iF = 1
		goto at
	}
	kW = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	kX = Fn4934(m, kW, 2)
	a = m.M
	if !(0 <= kX) {
		w = bp
		ai = c
		x = aL
		aj = p
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = bZ
		as = n
		y = 0
		z = G
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		aE = bp
		aF = aL
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		aE = bp
		aF = aL
		goto o
	}
	e1 = bp
	e2 = G
	e3 = aL
	goto aQ
cr:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cF
	}
	k0 = m.G20
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.G5
	k3 = m.Env.PyErr_GivenExceptionMatches(m, e9, k1)
	a = m.M
	if k3 == 0 {
		iE = k2
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	k4 = m.G5
	fa = Fn4666(m, cW)
	a = m.M
	if fa == 0 {
		iE = k4
		goto av
	}
	aA = fa
	goto aV
cs:
	cX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fd {
		goto aZ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe
	if fe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aZ:
	bc = cY
	br = cX
	ff = 2
	fg = b + 224
	goto ct
cu:
	if n == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	fo = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[283])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[284])))
	if fp < 1 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if k8 != 32 {
		goto a0
	}
	fq = m.G1
	fr = fp + -1
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[284]))) = fr
	aM = *(*int32)(unsafe.Add(a, uint32(fq+944628+fr<<2)+3896))
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM))) = ct
	k9 = m.Env.PyObject_Init(m, aM, b4)
	a = m.M
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	aG = aM
cI:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = D
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fw + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = l
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fx + 1
cK:
	lb = m.G2
	bs = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[285])))
	ld = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[286])))
	le = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[287])))
	lf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[288])))
	lg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[289])))
	aH = Fn4943(m, lc, lb+2559, ld, aG, le, lf, lg)
	a = m.M
	if aH == 0 {
		bt = aG
		goto T
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a1:
	b5 = 0
	lh = m.G5
	bd = Fn4965(m, l, b5, b5)
	a = m.M
	if bd == 0 {
		fA = 0
		w = b5
		ai = c
		x = fA
		aj = lh
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = 1089
		as = l
		y = aH
		z = fA
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	if fF == 0 {
		goto cq
	}
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	if fG != 0 {
		t = fG
		goto a2
	}
	ll = m.G5
	fH = Fn4944(m, bd)
	a = m.M
	if fH != 0 {
		t = fH
		goto a2
	}
	iB = ll
	iC = 1088
	goto ax
T:
	c0 = 1089
	fB = m.G1
	Fn4659(m, fB+34394, c0, fB+1823)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bt)))
	li = m.G5
	if 1073741823 < fC {
		iD = li
		goto aw
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fD
	lj = m.G5
	if fD != 0 {
		iD = lj
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	lk = m.G5
	U = c
	V = cZ
	W = lk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
a0:
	la = *(*int32)(unsafe.Add(a, uint32(b4)+152))
	fs = m.T0[la].(func(*base.Module, int32, int32) int32)(m, b4, 0)
	a = m.M
	if fs != 0 {
		aG = fs
		goto cI
	}
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		bt = ft
		goto T
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	bt = fv
	goto T
a2:
	fI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fI {
		goto a3
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fJ
	if fJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	fK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fK {
		goto a4
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fL
	if fL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G13
	if fM == lm {
		goto cL
	}
	ln = m.G11
	if fM != ln {
		goto cM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fN != 2 {
		bu = fN
		goto a5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fP {
		fQ = fO
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fP + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fQ = lo
cN:
	c1 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fR <= 1073741823 {
		fY = fR
		c4 = c1
		fZ = b6
		goto a6
	}
	bv = c1
	bw = b6
a7:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		o = bv
		v = bw
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 == 0 {
		f7 = t
		f8 = bv
		f9 = bw
		goto a8
	}
	o = bv
	v = bw
q:
	if j == 0 {
		goto U
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto U
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto V
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	ge = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[279])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[290])))
	lF = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c6, lF)
	a = m.M
	if by == 0 {
		goto cO
	}
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gf {
		aB = by
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gf + 1
	aB = by
a9:
	lL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lM = m.G32
	if lL == lM {
		goto cP
	}
	be = aB
	aN = 0
	gm = -2147483646
	gn = cF
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aN
	lN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	lO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[291])))
	if aO != 0 {
		goto cR
	}
	gx = be
	gy = aN
cS:
	gz = 0
	lP = m.G5
	w = gz
	ai = c
	x = gx
	aj = lP
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = i
	ap = h
	aq = f
	ar = 1091
	as = l
	y = gy
	z = gz
	goto b
a8:
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	o = f8
	v = f9
	goto q
cM:
	b8 = 1088
	lz = m.G5
	H = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if H != 0 {
		goto cT
	}
	cg = lz
	ch = b8
	ci = 0
	goto m
a6:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fY + 1
	bv = c4
	bw = fZ
	goto a7
cU:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fW {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fW + 1
cV:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741824 <= fX {
		bv = c3
		bw = b7
		goto a7
	}
	fY = fX
	c4 = c3
	fZ = b7
	goto a6
a5:
	if bu < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	lp = m.G1
	lq = m.G34
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, lp+106600, b+64)
	a = m.M
	lt = m.G5
	cg = lt
	ch = 1088
	ci = 0
	goto m
cL:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fS == 2 {
		goto cU
	}
	bu = fS
	goto a5
cW:
	c2 = 0
	fT = 1088
	lu = m.G5
	if bu < c2 {
		cg = lu
		ch = fT
		ci = c2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	fU = m.G1
	if bu == 1 {
		goto cX
	}
	fV = 29060
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU + fV
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fU+55638, b+80)
	a = m.M
	ly = m.G5
	cg = ly
	ch = fT
	ci = c2
	goto m
cX:
	fV = 107136
	goto cY
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto ba
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	if f3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	lA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(lA)+112))
	aI = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aI == 0 {
		iv = 0
		goto ay
	}
	bx = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bx == 0 {
		iv = 1
		goto ay
	}
	f4 = 0
	lB = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	lC = Fn4934(m, lB, 2)
	a = m.M
	lD = m.G5
	if !(f4 <= lC) {
		w = f4
		ai = c
		x = aI
		aj = lD
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = b8
		as = l
		y = bx
		z = H
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		o = bx
		v = aI
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		o = bx
		v = aI
		goto q
	}
	f7 = H
	f8 = bx
	f9 = aI
	goto a8
cO:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cZ
	}
	lG = m.G20
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.G5
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gg, lH)
	a = m.M
	if lJ == 0 {
		iu = lI
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	lK = m.G5
	gh = Fn4666(m, c6)
	a = m.M
	if gh == 0 {
		iu = lK
		goto aA
	}
	aB = gh
	goto a9
cP:
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gi + 1
c0:
	gj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gj {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gj + 1
c1:
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto bb
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bb:
	be = c7
	aN = c8
	gm = 3
	gn = b + 224
	goto cQ
c2:
	if i == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	lQ = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[292])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if gD == 0 {
		goto c3
	}
	lS = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	r = lS
c4:
	c9 = 0
	lU = m.G5
	if r != 0 {
		goto c5
	}
	dl = lU
	dm = h
	dn = f
	do = 1092
	goto N
cR:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
c6:
	T = m.Env.PyObject_Vectorcall(m, be, gn, gm, aO)
	a = m.M
	if aN == 0 {
		goto X
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gq {
		goto X
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gr
	if gr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	gs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gs {
		goto bc
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gt
	if gt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bc:
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto bd
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	if T != 0 {
		goto c2
	}
	gw = 0
	gx = gw
	gy = gw
	goto cS
c3:
	lT = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	r = lT
	goto c4
c5:
	if h == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[293])))
	if lW == 0 {
		goto c7
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[294])))
	b9 = 1093
	lZ = m.G5
	aJ = Fn4654(m, lY)
	a = m.M
	if aJ == 0 {
		il = lZ
		im = b9
		goto aC
	}
	l4 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[295])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gH == 0 {
		goto c8
	}
	l6 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, aJ, gG)
	a = m.M
	aP = l6
c9:
	l8 = m.G5
	if aP == 0 {
		ib = aJ
		ic = l8
		id = b9
		goto aE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	gK = m.Env.PyObject_IsInstance(m, r, aP)
	a = m.M
	l9 = m.G5
	if gK == -1 {
		h7 = aP
		h8 = l9
		h9 = b9
		goto aF
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	if gK == 0 {
		ma = m.G1
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[296])))
		da = 0
		mc = m.G12
		md = *(*int32)(unsafe.Add(a, uint32(mc)))
		Fn4693(m, md, mb, da, da)
		a = m.M
		me = m.G5
		bE = c
		bF = me
		bG = g
		bH = d
		bI = e
		bJ = v
		bK = o
		bL = T
		bM = r
		bN = f
		bO = b9
		bP = l
		bQ = da
		goto l
	}
c7:
	mf = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[297])))
	mg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gO == 0 {
		goto da
	}
	mh = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, r, gN)
	a = m.M
	aC = mh
db:
	db = 1096
	mj = m.G5
	if aC == 0 {
		il = mj
		im = db
		goto aC
	}
	mk = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[298])))
	ml = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if gQ == 0 {
		goto dc
	}
	mm = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, aC, gP)
	a = m.M
	ca = mm
dd:
	mo = m.G5
	if ca == 0 {
		h7 = aC
		h8 = mo
		h9 = db
		goto aF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gR {
		goto bg
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gS
	if gS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	mp = m.G5
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		ib = ca
		ic = mp
		id = db
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ca
	gT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gT {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gT + 1
de:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	if f == 0 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gU {
		goto Z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gV
	if gV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	gW = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[279])))
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[299])))
	mr = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mq, dc, mr)
	a = m.M
	if bz == 0 {
		goto df
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gX {
		aD = bz
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX + 1
	aD = bz
bh:
	mx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	my = m.G32
	if mx == my {
		goto dg
	}
	aQ = 0
	g4 = -2147483648
	bf = aD
	g5 = cF
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aQ
	mz = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[300])))
	if aR != 0 {
		goto di
	}
	he = aQ
	hf = bf
dj:
	mA = m.G5
	ie = he
	ig = mA
	ih = I
	ii = 1097
	ij = 0
	ik = hf
	goto aD
c8:
	l7 = m.Env.PyObject_GetAttr(m, aJ, gG)
	a = m.M
	aP = l7
	goto c9
da:
	mi = m.Env.PyObject_GetAttr(m, r, gN)
	a = m.M
	aC = mi
	goto db
dc:
	mn = m.Env.PyObject_GetAttr(m, aC, gP)
	a = m.M
	ca = mn
	goto dd
df:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dk
	}
	ms = m.G20
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.G5
	mv = m.Env.PyErr_GivenExceptionMatches(m, gY, mt)
	a = m.M
	if mv == 0 {
		h6 = mu
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	mw = m.G5
	gZ = Fn4666(m, dc)
	a = m.M
	if gZ == 0 {
		h6 = mw
		goto aG
	}
	aD = gZ
	goto bh
dg:
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g0 + 1
dl:
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g1 + 1
dm:
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g2 {
		goto bi
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	if g3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	aQ = de
	g4 = 1
	bf = dd
	g5 = b + 224
	goto dh
dn:
	hg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mB = m.G13
	if hg == mB {
		goto do
	}
	mC = m.G11
	if hg != mC {
		goto dp
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hh != 2 {
		bA = hh
		goto bj
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hj {
		hk = hi
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hj + 1
	mD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hk = mD
dq:
	df = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(df)))
	if hl <= 1073741823 {
		di = df
		hs = hl
		ht = cb
		goto bk
	}
	bB = df
	bC = cb
bl:
	hu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hu {
		aT = bB
		aU = bC
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hv
	if hv == 0 {
		hB = bB
		hC = u
		hD = bC
		goto bm
	}
	aT = bB
	aU = bC
r:
	if d == 0 {
		goto aa
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aa
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if e == 0 {
		goto aU
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hG {
		goto aU
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hH
	if hH != 0 {
		q = aT
		K = l
		L = v
		N = o
		O = T
		P = r
		Q = I
		B = aU
		goto d
	}
	hI = aT
	hJ = l
	hK = v
	hL = o
	hM = T
	hN = r
	hO = I
	hP = aU
	goto aR
di:
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6 + 1
dr:
	u = m.Env.PyObject_Vectorcall(m, bf, g5, g4, aR)
	a = m.M
	if aQ == 0 {
		goto ab
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto ab
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g9 {
		goto bn
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ha
	if ha != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bn:
	hb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bo:
	if u != 0 {
		goto dn
	}
	hd = 0
	he = hd
	hf = hd
	goto dj
bm:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	aT = hB
	aU = hD
	goto r
dp:
	dj = 1097
	mO = m.G5
	J = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if J != 0 {
		goto ds
	}
	cd = mO
	ce = dj
	cf = 0
	goto n
bk:
	*(*int32)(unsafe.Add(a, uint32(di))) = hs + 1
	bB = di
	bC = ht
	goto bl
dt:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hq {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hq + 1
du:
	dh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741824 <= hr {
		bB = dh
		bC = cc
		goto bl
	}
	di = dh
	hs = hr
	ht = cc
	goto bk
bj:
	if bA < 3 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mE = m.G1
	mF = m.G34
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+106600, b+16)
	a = m.M
	mI = m.G5
	cd = mI
	ce = 1097
	cf = 0
	goto n
do:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm == 2 {
		goto dt
	}
	bA = hm
	goto bj
dv:
	dg = 0
	hn = 1097
	mJ = m.G5
	if bA < dg {
		cd = mJ
		ce = hn
		cf = dg
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	ho = m.G1
	if bA == 1 {
		goto dw
	}
	hp = 29060
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ho + hp
	mK = m.G34
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, ho+55638, b+32)
	a = m.M
	mN = m.G5
	cd = mN
	ce = hn
	cf = dg
	goto n
dw:
	hp = 107136
	goto dx
ds:
	hw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bp:
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(mP)+112))
	aS = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aS == 0 {
		h0 = 0
		goto aT
	}
	bD = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bD == 0 {
		h0 = 1
		goto aT
	}
	hy = 0
	mQ = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mR = Fn4934(m, mQ, 2)
	a = m.M
	mS = m.G5
	if !(hy <= mR) {
		w = J
		ai = c
		x = hy
		aj = mS
		C = g
		ak = d
		al = e
		am = v
		an = o
		ao = T
		ap = r
		aq = I
		ar = dj
		as = l
		y = bD
		z = aS
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hz {
		aT = bD
		aU = aS
		goto r
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hA
	if hA != 0 {
		aT = bD
		aU = aS
		goto r
	}
	hB = bD
	hC = J
	hD = aS
	goto bm
cm:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if hQ <= hR {
		hS = hR
		goto cn
	}
	iK = hQ
	iL = B
	iM = q
	iN = K
	iO = L
	iP = N
	iQ = O
	iR = P
	iS = Q
	iT = 1100
	goto as
dy:
	hX = 0
	m8 = m.Env.PyDict_SetItem(m, E, aV, B)
	a = m.M
	if hX <= m8 {
		goto dz
	}
	U = c
	V = aV
	W = p
	X = g
	Y = B
	Z = q
	aa = L
	ab = N
	ac = O
	ad = P
	ae = Q
	af = hV
	ag = K
	ah = hX
	goto a
co:
	m4 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[301])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if hU == 0 {
		goto dA
	}
	m6 = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, c, hT)
	a = m.M
	aV = m6
dB:
	hV = 1103
	if aV != 0 {
		goto dy
	}
	hW = hV
	goto cp
dA:
	m7 = m.Env.PyObject_GetAttr(m, c, hT)
	a = m.M
	aV = m7
	goto dB
dz:
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hY {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hZ
	if hZ != 0 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	A = p
	S = c
	d = B
	e = q
	n = K
	j = L
	k = N
	i = O
	h = P
	f = Q
	aw = bh
	goto j
b5:
	h4 = 107136
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iy = m.G1
	if aI != 0 {
		goto dC
	}
	iz = 29060
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	nh = m.G34
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, iy+55638, b+96)
	a = m.M
	nk = m.G5
	U = c
	V = aI
	W = nk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
dC:
	iz = 107136
	goto dD
b0:
	iJ = 107136
	goto b1
}
func Fn9368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bo, jf, b, c, jg, jh, dh, ji, jj, jk, di, jl, b4, jm, aJ, dj int32
	var dk, jn, jo, jp, dl, dm, dn, jq, jr, js, jt, A, ju, do, jv, dp int32
	var jw, jx, n, dq, dr, ds, jy, jz, jA, i, dt, b5, du, dv, dw, dx int32
	var jB, jC, dy, dz, bp, dA, jD, dB, b6, dC, dD, aK, jE, jF, jG, jH int32
	var b7, dE, dF, dG, jI, jJ, jK, bq, dH, b8, dI, dJ, b9, dK, aL, aM int32
	var dL, dM, j, dN, dO, jL, ca, Q, aN, dP, jM, jN, dQ, dR, dS, dT int32
	var dU, aO, al, dV, jO, cb, jP, aP, dW, dX, jQ, jR, jS, dY, B, jT int32
	var jU, cc, cd, dZ, d0, d1, d2, am, aQ, d3, d4, jV, r, d5, d6, d7 int32
	var d8, jW, jX, jY, jZ, d9, ea, eb, ec, ed, j0, j1, aR, j2, j3, j4 int32
	var j5, ee, aS, j6, j7, j8, j9, ef, eg, aT, ka, kb, kc, kd, eh, ce int32
	var ke, kf, ei, kg, kh, R, ki, kj, cf, cg, ej, ek, el, em, ch, aU int32
	var en, eo, kk, s, ep, eq, kl, km, kn, ko, er, es, et, eu, ev, kp int32
	var kq, S, kr, ks, ci, cj, ew, ex, ey, ez, an, aV, eA, eB, kt, ku int32
	var kv, kw, kx, ky, kz, af, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ck int32
	var cl, eL, kA, eM, kB, eN, eO, eP, kC, kD, T, kE, kF, cm, cn, eQ int32
	var eR, eS, eT, co, aW, eU, eV, kG, t, eW, eX, kH, kI, kJ, kK, eY int32
	var eZ, e0, e1, e2, aX, kL, kM, kN, kO, e3, kP, kQ, e4, e5, e6, kR int32
	var kS, U, kT, kU, cp, cq, e7, e8, e9, fa, cr, aY, fb, fc, kV, u int32
	var fd, fe, kW, kX, kY, kZ, ff, fg, fh, fi, fj, k0, k1, fk, k2, k3 int32
	var fl, cs, aZ, fm, k4, k5, fn, fo, br, k6, fp, fq, fr, fs, ft, fu int32
	var h, fv, fw, bs, fx, ct, V, bt, ao, k, k7, k8, fy, k9, cu, fz int32
	var cv, fA, cw, fB, cx, fC, fD, cy, cz, fE, fF, cA, fG, la, o, fH int32
	var lb, cB, lc, a0, fI, fJ, ld, le, lf, fK, lg, lh, li, fL, C, lj int32
	var lk, a1, a2, fM, fN, cC, cD, fO, fP, bu, W, ag, bv, ll, lm, ap int32
	var fQ, fR, fS, fT, a3, ln, lo, a4, a5, fU, fV, cE, cF, fW, fX, bw int32
	var D, X, bx, lp, lq, lr, ls, lt, ah, fY, l, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, lu, lv, f8, f9, ga, gb, by, gc, lw, gd, lx, cG int32
	var ge, gf, gg, gh, Y, Z, bz, ly, lz, gi, lA, cH, gj, cI, gk, cJ int32
	var gl, cK, gm, gn, lB, lC, lD, ai, bA, bB, gp, gq, gr, gs, gt, gu int32
	var lE, gv, aq, gw, gx, gy, bC, gz, gA, gB, lF, cL, lG, a6, gC, gD int32
	var lH, lI, lJ, gE, E, lK, gF, lL, gG, lM, lN, p, gH, gI, gJ, gK int32
	var lO, lP, lQ, lR, gL, gM, gN, cM, gO, gP, gQ, bD, gR, gS, cN, cO int32
	var cP, gT, gU, lS, lT, aa, lU, lV, cQ, cR, gV, gW, gX, gY, gZ, cS int32
	var a7, g0, lW, v, g1, g2, lX, lY, lZ, l3, g3, g4, g5, g6, g7, g8 int32
	var l4, l5, ab, l6, l7, cT, cU, g9, ha, hb, hc, bE, ar, hd, he, l8 int32
	var l9, ma, mb, mc, md, aj, hf, a8, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, cV, hq, hr, hs, me, mf, ac, mg, mh, cW, cX, ht, hu, hv int32
	var hw, as, bF, hx, hy, mi, mj, mk, ml, mm, mn, ak, hz, a9, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, cY, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, mo, hT, mp, mq, hU, ba, mr, ms, mt, mu, hV, hW, mv, mw int32
	var F, mx, my, ad, mz, mA, cZ, c0, hX, hY, hZ, h0, h1, bb, c1, h2 int32
	var mB, mC, bc, h3, h4, mD, mE, c2, c3, h5, h6, h7, h8, bd, c4, h9 int32
	var ia, mF, w, ib, ic, id, ie, mG, mH, mI, mJ, ig, ih, mK, mL, x int32
	var ii, mM, mN, ae, mO, mP, c5, c6, ij, ik, il, im, c7, in, be, io int32
	var mQ, mR, bf, ip, iq, mS, mT, c8, c9, ir, is, it, iu, iv, da, bg int32
	var iw, mU, y, ix, iy, iz, iA, mV, mW, mX, mY, iB, iC, G, H, I int32
	var at, au, av, aw, iD, iE, iF, iG, iH, bG, bH, bI, bJ, bK, bL, iI int32
	var iJ, iK, db, iL, mZ, iM, dc, dd, iN, iO, iP, iQ, de, iR, m0, iS int32
	var bM, iT, iU, m1, iV, iW, df, iX, iY, iZ, i0, i1, m2, i2, i3, m3 int32
	var m4, m5, bN, bO, bP, dg, bQ, bR, bS, bT, bU, bV, i4, i5, ax, ay int32
	var az, aA, aB, bh, bi, bj, bk, bl, i6, i7, aC, aD, aE, aF, aG, aH int32
	var aI, bW, bX, bY, bZ, b0, b1, b2, i8, i9, J, K, L, N, O, P int32
	var ja, jb, jc, jd, d, f, e, g, m6, je, q, z, b3, m7, bm, bn int32
	_, _, _ = jH, jK, m5
	bo = 0
	jf = m.G0
	b = jf - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jg {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	case 4:
		goto br
	case 5:
		goto bs
	default:
		bm = b
		bn = bo
	}
i:
	m.G0 = bm + 80
	return bn
o:
	m7 = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	bm = b3
	bn = m7
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	Fn9217(m, q)
	a = m.M
	b3 = z
	goto o
a:
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if m6 == 0 {
		q = d
		z = e
		goto b
	}
	je = m.G1
	Fn9374(m)
	a = m.M
	Fn9206(m, je+80186, g, je+3054)
	a = m.M
	q = d
	z = e
	goto b
e:
	if P == 0 {
		goto p
	}
	ja = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ja {
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jb
	if jb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if L == 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jc {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = J
	f = K
	e = N
	g = O
	goto a
H:
	i8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i8 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i9
	if i9 != 0 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	J = bW
	K = bX
	L = bY
	N = bZ
	O = b0
	P = b1
	goto e
g:
	if aI == 0 {
		J = aC
		K = aD
		L = aE
		N = aF
		O = aG
		P = aH
		goto e
	}
	bW = aC
	bX = aD
	bY = aE
	bZ = aF
	b0 = aG
	b1 = aH
	b2 = aI
	goto H
q:
	i6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i6 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i7
	if i7 != 0 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aC = l0
	aD = l1
	aE = bh
	aF = b
	aG = bj
	aH = bk
	aI = bl
	goto g
h:
	if ay == 0 {
		aC = l0
		aD = l1
		aE = ax
		aF = b
		aG = az
		aH = aA
		aI = aB
		goto g
	}
	bh = ax
	bi = ay
	bj = az
	bk = aA
	bl = aB
	goto q
I:
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ax = bQ
	ay = bR
	az = bS
	aA = bT
	aB = bU
	goto h
j:
	dg = 0
	bQ = dg
	bR = bN
	bS = bO
	bT = dg
	bU = dg
	bV = bP
	goto I
J:
	iY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iY {
		goto K
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iZ
	if iZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	i0 = 92
	i1 = 0
	m2 = Fn9373(m)
	a = m.M
	if m2 != 0 {
		J = l0
		K = l1
		L = i1
		N = b
		O = i0
		P = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iX
	i2 = m.G1
	if Q != 0 {
		goto bt
	}
	i3 = 29060
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, i2+55638, b+32)
	a = m.M
	J = l0
	K = l1
	L = i1
	N = b
	O = i0
	P = Q
	goto e
L:
	df = 0
	bh = df
	bi = F
	bj = 96
	bk = df
	bl = df
	goto q
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < iU {
		goto bv
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = iU + 1
bv:
	if bM == 0 {
		q = l0
		z = b
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iV {
		q = l0
		z = b
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iW
	if iW != 0 {
		q = l0
		z = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = l0
	z = b
	goto b
M:
	iP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iP {
		goto N
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iQ
	if iQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if iO == 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iR {
		iS = de
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = iR + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iS = m0
bw:
	Fn9228(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bm = b
	bn = iS
	goto i
r:
	iN = 0
	bW = l0
	bX = l1
	bY = iN
	bZ = b
	b0 = dc
	b1 = iN
	b2 = dd
	goto H
O:
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		goto P
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if iI == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iL {
		iM = db
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iL + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iM = mZ
bx:
	Fn9228(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bm = b
	bn = iM
	goto i
s:
	if bL == 0 {
		ax = bG
		ay = bH
		az = bI
		aA = bJ
		aB = bK
		goto h
	}
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	goto I
Q:
	bG = iD
	bH = 0
	bI = iE
	bJ = iF
	bK = iG
	bL = iH
	goto s
f:
	iD = at
	iE = au
	iF = av
	iG = 0
	iH = aw
	goto Q
c:
	at = G
	au = H
	av = 0
	aw = I
	goto f
R:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = m.G26
	if ba == mr {
		goto S
	}
	ms = m.G14
	if ba == ms {
		goto S
	}
	mt = m.G5
	if ba != mt {
		goto by
	}
S:
	mu = m.G26
	hW = base.B2i32(ba == mu)
bz:
	if hW == 0 {
		goto bA
	}
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[302])))
	F = Fn9198(m, mw)
	a = m.M
	if F != 0 {
		goto bB
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
T:
	if hT == 0 {
		goto R
	}
	mp = m.G12
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hU = 0
	Fn9241(m, mq, hU, hU)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 94
	goto a
d:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		q = l0
		z = b
		goto b
	}
	mo = m.G5
	*(*int32)(unsafe.Add(a, uint32(mo))) = hS + 1
	q = l0
	z = b
	goto b
U:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
V:
	ax = 0
	ay = hM
	az = hN
	aA = hO
	aB = hP
	goto h
W:
	if gT == 0 {
		goto X
	}
	gU = 104
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[303])))
	aa = Fn9198(m, lT)
	a = m.M
	if aa == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lV = m.G32
	if lU == lV {
		goto bC
	}
	gZ = b + 52
	cS = 0
	a7 = aa
	g0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	v = Fn9199(m, a7, gZ, g0)
	a = m.M
	Fn9174(m, cS)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	if v == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lX = m.G26
	if v == lX {
		goto Z
	}
	lY = m.G14
	if v == lY {
		goto Z
	}
	lZ = m.G5
	if v != lZ {
		goto bE
	}
Z:
	l3 = m.G26
	g5 = base.B2i32(v == l3)
bF:
	g6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g6 {
		goto aa
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g7
	if g7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if g5 == 0 {
		goto X
	}
	g8 = 105
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[304])))
	ab = Fn9198(m, l5)
	a = m.M
	if ab == 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l7 = m.G32
	if l6 == l7 {
		goto bG
	}
	bE = 0
	ar = ab
	hd = b + 48 | 4
	he = -2147483644
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l9
	md = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[305])))
	if aj == 0 {
		hl = bE
		hm = ar
		goto bI
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hf {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf + 1
bJ:
	a8 = m.Env.PyObject_Vectorcall(m, ar, hd, he, aj)
	a = m.M
	Fn9174(m, bE)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hg {
		goto ab
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh
	if hh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	hi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	if a8 != 0 {
		goto bK
	}
	hk = 0
	hl = hk
	hm = hk
bI:
	aC = l0
	aD = l1
	aE = 0
	aF = b
	aG = 105
	aH = hl
	aI = hm
	goto g
t:
	at = 0
	au = 127
	av = cP
	aw = h
	goto f
u:
	at = 0
	au = 129
	av = cN
	aw = cO
	goto f
ad:
	ct = ft
	V = fu
	bt = fv
	ao = fw
	k = fx
ae:
	switch ct {
	case 0:
		goto bL
	default:
	}
	if bt != 0 {
		goto bM
	}
	Y = V
	Z = ao
	bz = k
bN:
	ly = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lz = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ly != lz {
		goto bO
	}
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	lA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(lA+Z<<2)))
	gj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if gj < 1073741824 {
		cJ = cH
		gl = gj
		goto af
	}
	cK = cH
ag:
	gv = cK
	aq = Y
	gw = 0
	gx = Z + 1
	gy = bz
bP:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gv
	if bC == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	gB = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[306])))
	cL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[307])))
	lG = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lF, cL, lG)
	a = m.M
	if a6 == 0 {
		goto bQ
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		E = a6
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC + 1
	E = a6
ah:
	lK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[308])))
	lL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gG == 0 {
		goto bR
	}
	lM = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, E, gF)
	a = m.M
	p = lM
bS:
	gH = 129
	if p == 0 {
		at = E
		au = gH
		av = aq
		aw = h
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gK + 1
bT:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	gL = 0
	gM = m.Env.PyObject_VectorcallMethod(m, lR, b+48, int32(-2147483645), gL)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gN {
		goto w
	}
	cM = gN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		gP = cM
		goto bU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto w
	}
	gP = gO
bU:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if gM == 0 {
		at = gL
		au = gH
		av = aq
		aw = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gy
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bD == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	bm = b
	bn = gM
	goto i
y:
	ju = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[308])))
	jv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dp == 0 {
		goto bV
	}
	jw = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, A, do)
	a = m.M
	n = jw
bW:
	if n != 0 {
		goto bX
	}
	dc = 92
	dd = A
	goto r
bs:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 == 0 {
		cN = dm
		cO = dn
		goto u
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	js = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ft = 1
	fu = dm
	h = dn
	fv = jq
	fw = jr
	bs = js
	fx = jt
	goto ad
br:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 108
	goto a
bq:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 105
	goto a
bp:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 101
	goto a
bo:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 97
	goto a
bn:
	jh = m.G5
	if l2 == jh {
		goto bY
	}
	dh = 90
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = dh
		goto a
	}
	ji = m.G1
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+38801)
	a = m.M
	d = l0
	f = l1
	e = b
	g = dh
	goto a
bY:
	di = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[306])))
	b4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[307])))
	jm = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b4, jm)
	a = m.M
	if aJ == 0 {
		goto bZ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		A = aJ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
	A = aJ
	goto y
bZ:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto aj
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dk, jo)
	a = m.M
	if jp != 0 {
		goto b0
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
aj:
	dl = Fn9213(m, b4)
	a = m.M
	if dl != 0 {
		A = dl
		goto y
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bV:
	jx = m.Env.PyObject_GetAttr(m, A, do)
	a = m.M
	n = jx
	goto bW
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ds + 1
b1:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	i = m.Env.PyObject_VectorcallMethod(m, jA, b+48, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto z
	}
	b5 = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		dv = b5
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto z
	}
	dv = du
b2:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if i == 0 {
		d = l0
		f = l1
		e = b
		g = 92
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jB = m.G13
	if dx == jB {
		goto b3
	}
	jC = m.G11
	if dx != jC {
		goto b4
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dy != 2 {
		aK = dy
		goto al
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dA {
		dB = dz
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA + 1
	jD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dB = jD
b5:
	b6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dC <= 1073741823 {
		dJ = dC
		b9 = b6
		dK = bp
		goto am
	}
	aL = b6
	aM = bp
an:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		aO = aL
		al = aM
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM == 0 {
		dS = aL
		dT = aM
		dU = i
		goto ao
	}
	aO = aL
	al = aM
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	dV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[306])))
	cb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[311])))
	jP = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cb, jP)
	a = m.M
	if aP == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		B = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW + 1
	B = aP
ap:
	jT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jU = m.G32
	if jT == jU {
		goto b7
	}
	am = 0
	aQ = B
	d3 = b + 52
	d4 = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	jV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jV
	r = Fn9199(m, aQ, d3, d4)
	a = m.M
	if am == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	if r != 0 {
		goto b9
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ao:
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	aO = dS
	al = dT
	goto m
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	jL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q != 0 {
		goto cb
	}
	iX = 0
	goto J
as:
	bN = 0
	bO = 92
	bP = i
	goto j
b4:
	j = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if j != 0 {
		goto ca
	}
	goto as
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dJ + 1
	aL = b9
	aM = dK
	goto an
cc:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
cd:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= dI {
		aL = b8
		aM = bq
		goto an
	}
	dJ = dI
	b9 = b8
	dK = bq
	goto am
al:
	if aK < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jE = m.G1
	jF = m.G34
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+106600, b)
	a = m.M
	goto as
b3:
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dD == 2 {
		goto cc
	}
	aK = dD
	goto al
ce:
	b7 = 0
	dE = 92
	if aK < b7 {
		bN = b7
		bO = dE
		bP = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	dF = m.G1
	if aK == 1 {
		goto cf
	}
	dG = 29060
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF + dG
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, dF+55638, b+16)
	a = m.M
	bN = b7
	bO = dE
	bP = i
	goto j
cf:
	dG = 107136
	goto cg
cb:
	aN = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aN == 0 {
		iX = 1
		goto J
	}
	dP = 0
	jM = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	jN = Fn9370(m, jM, 2)
	a = m.M
	if !(dP <= jN) {
		bh = dP
		bi = aN
		bj = 92
		bk = Q
		bl = j
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		aO = aN
		al = Q
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		aO = aN
		al = Q
		goto m
	}
	dS = aN
	dT = Q
	dU = j
	goto ao
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto at
	}
	jQ = m.G20
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, dX, jR)
	a = m.M
	if jS != 0 {
		goto ch
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
at:
	dY = Fn9213(m, cb)
	a = m.M
	if dY != 0 {
		B = dY
		goto ap
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dZ + 1
ci:
	d0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d0 + 1
cj:
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	am = cd
	aQ = cc
	d3 = b + 48
	d4 = 2
	goto b8
b9:
	jW = m.G26
	if r == jW {
		goto av
	}
	jX = m.G14
	if r == jX {
		goto av
	}
	jY = m.G5
	if r != jY {
		goto ck
	}
av:
	jZ = m.G26
	eb = base.B2i32(r == jZ)
cl:
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	if eb != 0 {
		goto cm
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[312])))
	if j1 == 0 {
		goto R
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j2 = m.G26
	if aR == j2 {
		goto ax
	}
	j3 = m.G14
	if aR == j3 {
		goto ax
	}
	j4 = m.G5
	if aR != j4 {
		goto cn
	}
ax:
	j5 = m.G26
	hT = base.B2i32(aR == j5)
	goto T
ck:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto cl
	}
	G = d9
	H = 93
	I = r
	goto c
cm:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j6 = m.G26
	if aS == j6 {
		goto ay
	}
	j7 = m.G14
	if aS == j7 {
		goto ay
	}
	j8 = m.G5
	if aS != j8 {
		goto co
	}
ay:
	j9 = m.G26
	eg = base.B2i32(aS == j9)
cp:
	if eg != 0 {
		goto cq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ka = m.G26
	if aT == ka {
		goto az
	}
	kb = m.G14
	if aT == kb {
		goto az
	}
	kc = m.G5
	if aT != kc {
		goto cr
	}
az:
	kd = m.G26
	gT = base.B2i32(aT == kd)
	goto W
cn:
	ee = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if 0 <= ee {
		hT = ee
		goto T
	}
	d = l0
	f = l1
	e = b
	g = 94
	goto a
co:
	ef = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if 0 <= ef {
		eg = ef
		goto cp
	}
	d = l0
	f = l1
	e = b
	g = 103
	goto a
cq:
	ce = 114
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ei = Fn9371(m, ke, kf)
	a = m.M
	if ei < 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	if ei == 0 {
		goto aA
	}
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[311])))
	R = Fn9198(m, kh)
	a = m.M
	if R == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G32
	if ki == kj {
		goto cs
	}
	ch = 0
	aU = R
	en = b + 52
	eo = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ch
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	s = Fn9199(m, aU, en, eo)
	a = m.M
	Fn9174(m, ch)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	if s == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	kl = m.G26
	if s == kl {
		goto aC
	}
	km = m.G14
	if s == km {
		goto aC
	}
	kn = m.G5
	if s != kn {
		goto cu
	}
aC:
	ko = m.G26
	et = base.B2i32(s == ko)
cv:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	if et == 0 {
		goto aA
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[313])))
	S = Fn9198(m, kq)
	a = m.M
	if S != 0 {
		goto cw
	}
	d = l0
	f = l1
	e = b
	g = 115
	goto a
cr:
	eh = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if 0 <= eh {
		gT = eh
		goto W
	}
	d = l0
	f = l1
	e = b
	g = 104
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eN
	eP = 119
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[311])))
	T = Fn9198(m, kD)
	a = m.M
	if T == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kF = m.G32
	if kE == kF {
		goto cx
	}
	co = 0
	aW = T
	eU = b + 52
	eV = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG
	t = Fn9199(m, aW, eU, eV)
	a = m.M
	Fn9174(m, co)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto aF
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	if t == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kH = m.G26
	if t == kH {
		goto aG
	}
	kI = m.G14
	if t == kI {
		goto aG
	}
	kJ = m.G5
	if t != kJ {
		goto cz
	}
aG:
	kK = m.G26
	e0 = base.B2i32(t == kK)
cA:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto aH
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	if e0 == 0 {
		goto cB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kL = m.G26
	if aX == kL {
		goto aI
	}
	kM = m.G14
	if aX == kM {
		goto aI
	}
	kN = m.G5
	if aX != kN {
		goto cC
	}
aI:
	kO = m.G26
	e5 = base.B2i32(aX == kO)
cD:
	if e5 == 0 {
		goto aJ
	}
	e6 = 120
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[303])))
	U = Fn9198(m, kS)
	a = m.M
	if U == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kU = m.G32
	if kT == kU {
		goto cE
	}
	cr = 0
	aY = U
	fb = b + 52
	fc = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	kV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	u = Fn9199(m, aY, fb, fc)
	a = m.M
	Fn9174(m, cr)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aK:
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kW = m.G26
	if u == kW {
		goto aL
	}
	kX = m.G14
	if u == kX {
		goto aL
	}
	kY = m.G5
	if u != kY {
		goto cG
	}
aL:
	kZ = m.G26
	fh = base.B2i32(u == kZ)
cH:
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	if fh == 0 {
		goto aJ
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[304])))
	fk = Fn9198(m, k1)
	a = m.M
	if fk != 0 {
		cs = fk
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 121
	goto a
aA:
	ck = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ck != 0 {
		goto cI
	}
	d = l0
	f = l1
	e = b
	g = 118
	goto a
cs:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ej {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ej + 1
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
cK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aN
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	ch = cg
	aU = cf
	en = b + 48
	eo = 2
	goto ct
cu:
	er = 0
	es = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if er <= es {
		et = es
		goto cv
	}
	G = er
	H = 114
	I = s
	goto c
cw:
	kr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ks = m.G32
	if kr == ks {
		goto cL
	}
	an = S
	aV = 0
	eA = b + 48 | 4
	eB = -2147483643
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	kt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ku
	ky = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kt
	kz = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[305])))
	if af == 0 {
		eJ = an
		eK = aV
		goto cN
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eC + 1
cO:
	eD = m.Env.PyObject_Vectorcall(m, an, eA, eB, af)
	a = m.M
	Fn9174(m, aV)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eF
	if eF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aP
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	if eD != 0 {
		eN = eD
		eO = aV
		goto aE
	}
	eI = 0
	eJ = eI
	eK = eI
cN:
	hM = eJ
	hN = 115
	hO = eK
	hP = 0
	goto V
cL:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ex {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ex + 1
cQ:
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aQ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	an = ci
	aV = cj
	eA = b + 48
	eB = 6
	goto cM
cI:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eL {
		eM = cl
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eL + 1
	kA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = kA
cR:
	kB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eM
	eN = ck
	eO = al
	goto aE
cx:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eQ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eQ + 1
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eR + 1
cT:
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	co = cn
	aW = cm
	eU = b + 48
	eV = 2
	goto cy
cz:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto cA
	}
	G = eY
	H = 119
	I = t
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cs
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	k4 = m.G11
	if fm == k4 {
		goto cU
	}
	k5 = m.G13
	if fm != k5 {
		goto cV
	}
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		fo = 0
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fn + 1
	fo = 0
cW:
	fq = aZ
	fr = fo
	fs = 0
cX:
	ft = 0
	fu = eO
	h = fq
	fv = bo
	fw = bo
	bs = fr
	fx = fs
	goto ad
cB:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[314])))
	e4 = Fn9198(m, kQ)
	a = m.M
	if e4 != 0 {
		cs = e4
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 125
	goto a
cC:
	e3 = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if 0 <= e3 {
		e5 = e3
		goto cD
	}
	d = l0
	f = l1
	e = b
	g = 120
	goto a
aJ:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[315])))
	fl = Fn9198(m, k3)
	a = m.M
	if fl != 0 {
		cs = fl
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 123
	goto a
cE:
	cp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e7 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e7 + 1
cY:
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e8 + 1
cZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	cr = cq
	aY = cp
	fb = b + 48
	fc = 2
	goto cF
cG:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ff <= fg {
		fh = fg
		goto cH
	}
	G = ff
	H = 120
	I = u
	goto c
cV:
	br = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if br == 0 {
		d = l0
		f = l1
		e = b
		g = 126
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fp != 0 {
		fq = br
		fr = fp
		fs = -1
		goto cX
	}
	bN = 0
	bO = 126
	bP = br
	goto j
C:
	ct = 0
	V = ai
	ao = bA
	k = bB
	goto ae
n:
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gr {
		goto aT
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gs
	if gs != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < gu {
		q = l0
		z = b
		goto b
	}
	lE = m.G5
	*(*int32)(unsafe.Add(a, uint32(lE))) = gu + 1
	q = l0
	z = b
	goto b
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
l:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto C
bM:
	gm = m.T0[bt].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if gm != 0 {
		gv = gm
		aq = V
		gw = bt
		gx = ao
		gy = k
		goto bP
	}
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		ai = V
		bA = ao
		bB = k
		goto l
	}
	lB = m.G15
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = Fn9230(m, gn, lC)
	a = m.M
	if lD == 0 {
		cP = V
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ai = V
	bA = ao
	bB = k
	goto l
bL:
	if bs != 0 {
		goto c1
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k8 = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k7 != k8 {
		goto c2
	}
	if fy <= k {
		goto n
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(k9+k<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fz < 1073741824 {
		cw = cu
		fB = fz
		goto aU
	}
	cx = cu
aV:
	fD = cx
	cy = k + 1
c3:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fE {
		goto aW
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fF
	if fF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fG {
		o = cA
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fG + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = la
c4:
	fH = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[306])))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[316])))
	lc = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cB, lc)
	a = m.M
	if a0 == 0 {
		goto c5
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fI {
		C = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fI + 1
	C = a0
aX:
	lj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lk = m.G32
	if lj == lk {
		goto c6
	}
	bu = -2147483646
	W = 0
	ag = C
	bv = b + 52
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	ll = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lm
	ap = Fn9199(m, ag, bv, bu)
	a = m.M
	if W == 0 {
		goto E
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto E
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fR
	if fR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aY:
	a3 = 127
	if ap != 0 {
		goto c7
	}
	at = 0
	au = a3
	av = o
	aw = h
	goto f
c5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c8
	}
	lg = m.G20
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, fK, lh)
	a = m.M
	if li == 0 {
		cP = o
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	fL = Fn9213(m, cB)
	a = m.M
	if fL == 0 {
		cP = o
		goto t
	}
	C = fL
	goto aX
c9:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto n
	}
	ld = m.G15
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn9230(m, fJ, le)
	a = m.M
	if lf != 0 {
		goto c0
	}
	G = 0
	H = 126
	I = h
	goto c
c1:
	fC = m.T0[bs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if fC == 0 {
		goto c9
	}
	fD = fC
	cy = k
	goto c3
aU:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fB + 1
	cx = cw
	goto aV
c2:
	if fy <= k {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+k<<2+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fA {
		cx = cv
		goto aV
	}
	cw = cv
	fB = fA
	goto aU
c6:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fM + 1
da:
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fN + 1
db:
	cC = 3
	cD = b + 48
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bu = cC
	W = a2
	ag = a1
	bv = cD
	goto D
c7:
	ln = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lo = m.G32
	if ln == lo {
		goto dc
	}
	bw = -2147483644
	D = 0
	X = o
	bx = b + 48 | 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	lp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lp
	lt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[305])))
	if ah != 0 {
		goto dd
	}
	iD = ap
	iE = a3
	iF = X
	iG = D
	iH = h
	goto Q
dc:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU + 1
de:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
df:
	cE = 5
	cF = b + 48
	fW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fW {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fX
	if fX != 0 {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bw = cE
	D = a5
	X = a4
	bx = cF
	goto F
dd:
	fY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, X, bx, bw, ah)
	a = m.M
	if D == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto a1
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	if l == 0 {
		G = 0
		H = a3
		I = h
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lu = m.G11
	if f7 == lu {
		goto dh
	}
	lv = m.G13
	if f7 != lv {
		goto di
	}
dh:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f8 <= 1073741823 {
		goto dj
	}
	Y = l
	Z = 0
	bz = cy
	goto bN
a2:
	if 1073741823 < cG {
		goto a3
	}
	gh = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ct = 1
	V = ge
	bt = gf
	ao = gg
	k = cy
	goto ae
di:
	gb = 0
	by = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if by != 0 {
		goto dk
	}
	gc = 0
	bG = gb
	bH = l
	bI = a3
	bJ = gc
	bK = gc
	bL = h
	goto s
dj:
	f9 = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	ga = 0
	cG = f9
	ge = l
	gf = ga
	gg = ga
	goto a2
dk:
	lw = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if gd == 0 {
		bG = gb
		bH = l
		bI = a3
		bJ = by
		bK = 0
		bL = h
		goto s
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = lx
	ge = by
	gf = gd
	gg = -1
	goto a2
af:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gl + 1
	cK = cJ
	goto ag
bO:
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2+16)))
	gk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gk {
		cK = cI
		goto ag
	}
	cJ = cI
	gl = gk
	goto af
bQ:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto dl
	}
	lH = m.G20
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gD, lI)
	a = m.M
	if lJ == 0 {
		cN = aq
		cO = h
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	gE = Fn9213(m, cL)
	a = m.M
	if gE == 0 {
		cN = aq
		cO = h
		goto u
	}
	E = gE
	goto ah
bR:
	lN = m.Env.PyObject_GetAttr(m, E, gF)
	a = m.M
	p = lN
	goto bS
X:
	hs = 108
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[315])))
	ac = Fn9198(m, mf)
	a = m.M
	if ac == 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mh = m.G32
	if mg == mh {
		goto dm
	}
	as = ac
	bF = 0
	hx = b + 48 | 4
	hy = -2147483644
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	mi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	mn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[305])))
	if ak == 0 {
		hF = as
		hG = bF
		goto do
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz + 1
dp:
	a9 = m.Env.PyObject_Vectorcall(m, as, hx, hy, ak)
	a = m.M
	Fn9174(m, bF)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hA {
		goto a4
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hB
	if hB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto a5
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	if a9 != 0 {
		goto dq
	}
	hE = 0
	hF = hE
	hG = hE
do:
	hM = hF
	hN = 108
	hO = 0
	hP = hG
	goto V
bC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gV {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gV + 1
dr:
	gW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gW {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gW + 1
ds:
	gX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	gZ = b + 48
	cS = cR
	a7 = cQ
	g0 = 2
	goto bD
bE:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto bF
	}
	G = g3
	H = 104
	I = v
	goto c
bG:
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < g9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = g9 + 1
dt:
	ha = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ha {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ha + 1
du:
	hb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	bE = cU
	ar = cT
	hd = b + 48
	he = 5
	goto bH
bK:
	hn = Fn9372(m, l0, a8, b+76)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ho {
		goto a8
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hp
	if hp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a8:
	if hn == 1 {
		goto dv
	}
	if hn != 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hq {
		goto d
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hr
	if hr != 0 {
		goto d
	}
	hQ = cV
	goto U
dv:
	Fn9228(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	b3 = b
	goto o
dm:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ht {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ht + 1
dw:
	hu = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hu {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hu + 1
dx:
	hv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hv {
		goto a9
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hw
	if hw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	as = cW
	bF = cX
	hx = b + 48
	hy = 5
	goto dn
dq:
	hH = Fn9372(m, l0, a9, b+76)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ba:
	if hH == 1 {
		goto dy
	}
	if hH != 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hK {
		goto d
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hL
	if hL == 0 {
		hQ = cY
		goto U
	}
	goto d
dy:
	Fn9228(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	b3 = b
	goto o
by:
	hV = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if 0 <= hV {
		hW = hV
		goto bz
	}
	d = l0
	f = l1
	e = b
	g = 95
	goto a
bA:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[317])))
	x = Fn9198(m, mL)
	a = m.M
	if x != 0 {
		goto dz
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
bB:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[316])))
	ad = Fn9198(m, my)
	a = m.M
	if ad == 0 {
		goto L
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mA = m.G32
	if mz == mA {
		goto dA
	}
	h1 = b + 52
	bb = ad
	c1 = 0
	h2 = -2147483646
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	bc = Fn9199(m, bb, h1, h2)
	a = m.M
	Fn9174(m, c1)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h3 {
		goto bb
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h4
	if h4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bb:
	if bc == 0 {
		goto L
	}
	mD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mE = m.G32
	if mD == mE {
		goto dC
	}
	bd = F
	c4 = 0
	h9 = b + 52
	ia = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	mF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	w = Fn9199(m, bd, h9, ia)
	a = m.M
	Fn9174(m, c4)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ib {
		goto bc
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ic
	if ic != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	id = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	if w != 0 {
		goto dE
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
dA:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hX {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = hX + 1
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hY {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hY + 1
dG:
	hZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
be:
	h1 = b + 48
	bb = cZ
	c1 = c0
	h2 = 3
	goto dB
dC:
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h5 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = h5 + 1
dH:
	h6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < h6 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = h6 + 1
dI:
	h7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h7 {
		goto bf
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h8
	if h8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	bd = c2
	c4 = c3
	h9 = b + 48
	ia = 3
	goto dD
dE:
	mG = m.G26
	if w == mG {
		goto bg
	}
	mH = m.G14
	if w == mH {
		goto bg
	}
	mI = m.G5
	if w != mI {
		goto dJ
	}
bg:
	mJ = m.G26
	iO = base.B2i32(w == mJ)
	goto M
dJ:
	ig = 0
	ih = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if ig <= ih {
		iO = ih
		goto M
	}
	G = ig
	H = 96
	I = w
	goto c
dz:
	ii = 100
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[316])))
	ae = Fn9198(m, mN)
	a = m.M
	if ae == 0 {
		dc = ii
		dd = x
		goto r
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mP = m.G32
	if mO == mP {
		goto dK
	}
	c7 = 0
	in = b + 52
	be = ae
	io = -2147483646
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	bf = Fn9199(m, be, in, io)
	a = m.M
	Fn9174(m, c7)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ip {
		goto bh
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iq
	if iq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bh:
	if bf == 0 {
		dc = ii
		dd = x
		goto r
	}
	mS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mT = m.G32
	if mS == mT {
		goto dM
	}
	iv = b + 52
	da = 0
	bg = x
	iw = -2147483646
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	mU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	y = Fn9199(m, bg, iv, iw)
	a = m.M
	Fn9174(m, da)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	iz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bj:
	if y != 0 {
		goto dO
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
dK:
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ij {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ij + 1
dP:
	ik = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ik {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ik + 1
dQ:
	il = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < il {
		goto bk
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = im
	if im != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	c7 = c6
	in = b + 48
	be = c5
	io = 3
	goto dL
dM:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ir + 1
dR:
	is = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < is {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = is + 1
dS:
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bl:
	iv = b + 48
	da = c9
	bg = c8
	iw = 3
	goto dN
dO:
	mV = m.G26
	if y == mV {
		goto bm
	}
	mW = m.G14
	if y == mW {
		goto bm
	}
	mX = m.G5
	if y != mX {
		goto dT
	}
bm:
	mY = m.G26
	iI = base.B2i32(y == mY)
	goto O
dT:
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if iB <= iC {
		iI = iC
		goto O
	}
	G = iB
	H = 100
	I = y
	goto c
bt:
	i3 = 107136
	goto bu
}
func Fn10159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, iF, b, iG, b1, b2, dc, b3, iH, iI, Y, bo, iJ, iK, iL, bp int32
	var dd, j, b4, iM, de, iN, df, iO, bq, iP, iQ, iR, dg, dh, iS, k int32
	var b5, di, dj, dk, dl, iT, b6, iU, aM, dm, dn, iV, iW, iX, do, l int32
	var dp, iY, iZ, ao, b7, dq, dr, ds, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var dt, du, i8, ap, aq, dv, dw, i9, ja, ar, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, jb, dG, jc, jd, b8, je, jf, dH, jg, dI, jh, ji, jj int32
	var jk, f, dJ, dK, P, br, aN, dL, as, dM, jl, b9, jm, aO, dN, dO int32
	var jn, jo, jp, dP, ca, aP, dQ, dR, dS, dT, dU, dV, dW, cb, aQ, jq int32
	var jr, Q, js, jt, cc, cd, dX, dY, dZ, d0, d1, aR, ce, d2, ju, jv int32
	var d3, at, d4, d5, au, d6, d7, jw, d8, jx, d9, jy, jz, Z, ea, eb int32
	var jA, jB, ec, ed, ee, cf, av, ef, cg, jC, eg, bs, ch, jD, jE, jF int32
	var eh, ei, jG, jH, aw, ej, ek, el, ci, em, en, jI, cj, aS, jJ, jK int32
	var R, jL, jM, ck, cl, eo, ep, eq, er, es, aT, cm, et, jN, jO, eu int32
	var ax, ev, ew, ay, ex, ey, cn, aU, jP, co, aa, jQ, ez, cp, eA, cq int32
	var eB, jR, ab, o, s, eC, t, eD, jS, eE, jT, jU, jV, jW, aV, jX int32
	var jY, jZ, j0, eF, eG, j1, j2, j3, eH, v, eI, j4, cr, F, eJ, j5 int32
	var eK, w, eL, eM, eN, eO, j6, j7, eP, j8, j9, cs, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, ka, kb, kc, kd, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, ke, bt, ac, S, kf, e8, kg, kh, ki, kj, kk, ct, e9, cu int32
	var fa, kl, fb, cv, fc, km, kn, cw, fd, ad, ko, cx, ae, kp, fe, cy int32
	var ff, cz, fg, kq, af, p, u, fh, x, fi, kr, fj, ks, kt, ku, kv int32
	var aW, kw, kx, ky, kz, fk, fl, kA, kB, kC, fm, y, fn, kD, fo, G int32
	var fp, fq, fr, fs, kE, kF, kG, cA, ft, kH, kI, aX, fu, fv, fw, fx int32
	var fy, fz, fA, kJ, kK, kL, kM, fB, fC, fD, fE, fF, fG, fH, aY, kN int32
	var ag, T, kO, fI, kP, kQ, kR, kS, kT, cB, fJ, cC, fK, kU, fL, cD int32
	var fM, kV, kW, cE, kX, bu, fN, bv, fO, fP, kY, cF, fQ, kZ, k0, aZ int32
	var fR, bw, fS, fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, by, f3 int32
	var f4, z, f5, bz, f6, f7, f8, f9, a0, ga, gb, gc, bA, gd, ge, gf int32
	var B, C, D, bB, gg, gh, gi, bC, gj, gk, gl, bD, gm, gn, gp, bE int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, c, d, n, e, q, k1 int32
	var gA, k2, k3, k4, k5, k6, cG, k7, k8, k9, la, gB, gC, gD, cH, lb int32
	var lc, a1, gE, gF, gG, gH, bF, ld, le, H, cI, lf, lg, az, a2, gI int32
	var gJ, cJ, cK, gK, gL, a3, ah, bG, bH, gM, aA, gN, gO, cL, bI, gP int32
	var gQ, bJ, lh, cM, ai, li, gR, cN, gS, cO, gT, lj, aB, I, J, gU int32
	var lk, ll, lm, ln, lo, gV, cP, i, gW, gX, lp, lq, gY, gZ, g0, lr int32
	var ls, g1, g2, g3, g4, g5, g6, g7, g8, lt, lu, lv, cQ, g9, ha, lw int32
	var cR, lx, a4, hb, hc, ly, lz, lA, cS, cT, hd, lB, cU, he, lC, cV int32
	var hf, lD, cW, U, lE, lF, aC, aD, hg, hh, cX, cY, hi, hj, V, aj int32
	var bK, bL, hk, aE, hl, hm, hn, ho, hp, cZ, hq, hr, hs, ak, al, bM int32
	var ht, hu, hv, hw, hx, A, E, hy, bN, hz, hA, hB, bO, hC, hD, hE int32
	var hF, lG, am, W, lH, hG, lI, lJ, lK, lL, lM, c0, hH, hI, c1, lN int32
	var hJ, c2, hK, lO, lP, c3, bP, lQ, c4, lR, a5, hL, hM, lS, lT, lU int32
	var hN, K, lV, lW, a6, a7, hO, hP, c5, c6, hQ, hR, X, an, bQ, bR int32
	var hS, a8, hT, hU, hV, hW, bS, c7, hX, hY, r, hZ, bT, h0, h1, h2 int32
	var h3, a9, h4, h5, ba, bb, bc, h6, h7, h8, h9, ia, bd, be, bf, aF int32
	var bg, c8, g, h, c9, ib, ic, id, ie, ig, bU, bV, bW, da, L, N int32
	var O, aG, aH, aI, aJ, aK, bX, ih, ii, bY, ij, ik, il, im, bZ, in int32
	var io, ip, iq, ir, bh, aL, bi, bj, bk, bl, is, it, iu, iv, iw, ix int32
	var iy, iz, b0, iA, iB, iC, bm, bn int32
	var lX, lY, lZ, iD, iE int64
	var l4 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iL, iR, jW, j0, j3, kd, kv, kz, kC, kM, k4, lm, lv
	db = 0
	iF = m.G0
	b = iF - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = db
	iG = m.G1
	lX = *(*int64)(unsafe.Add(a, uint32(iG)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lX
	if l3 == db {
		goto ao
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto d
	}
	if b1 == 0 {
		goto ao
	}
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq + 15062
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq + 107136
	iP = m.G16
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, bq+106516, b+176)
	a = m.M
d:
	iC = m.G1
	Fn10030(m, iC+15037, 305, iC+1036)
	a = m.M
	bm = 0
	bn = b
k:
	m.G0 = bn + 256
	return bm
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	b5 = 0
	di = 306
	if k != 0 {
		goto bb
	}
	dj = 0
	bU = dj
	bV = dj
	bW = b5
s:
	da = 0
	L = bU
	N = bV
	O = b
	aG = da
	aH = bW
	aI = da
	aJ = di
	aK = da
h:
	bX = *(*int32)(unsafe.Add(a, uint32(O)+252))
	if bX == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)+248))
	if bY == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	if L == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+244))
	if bZ == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ip {
		goto x
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iq
	if iq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	ir = m.G1
	Fn10030(m, ir+15037, aJ, ir+1036)
	a = m.M
	bh = 0
	aL = O
	bi = aG
	bj = aH
	bk = aI
	bl = aK
bc:
	if bl == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	if bk == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iw {
		goto A
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ix
	if ix != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bj == 0 {
		goto B
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iy {
		goto B
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iz
	if iz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)+228))
	if b0 == 0 {
		bm = bh
		bn = aL
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		bm = bh
		bn = aL
		goto k
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		bm = bh
		bn = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bm = bh
	bn = aL
	goto k
bd:
	iS = m.Env.PyObject_GetAttr(m, j, de)
	a = m.M
	k = iS
	goto aq
be:
	if Y == 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
C:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	iM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[319])))
	iN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if df == b4 {
		goto bd
	}
	iO = m.T0[df].(func(*base.Module, int32, int32) int32)(m, j, de)
	a = m.M
	k = iO
	goto aq
ao:
	if l2 != 1 {
		goto ba
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bp
	j = bp
	goto C
ap:
	b3 = 0
	iH = m.G1
	iI = Fn10131(m, l3, l1+l2<<2, b+232, b3, b+228, l2, b1, iH+15062, b3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if iI < b3 {
		goto be
	}
	if l2 != 0 {
		j = Y
		goto C
	}
	if Y != 0 {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bo + 15062
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo + 107136
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bo+106516, b+208)
	a = m.M
	goto d
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	goto ap
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dk + 1
bh:
	dl = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[320])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[321])))
	iU = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iT, b6, iU)
	a = m.M
	if aM == 0 {
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		l = aM
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm + 1
	l = aM
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iY = m.G27
	iZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[322])))
	if dp != iY {
		goto bj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b7&1 == 0 {
		goto bk
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		aq = ao
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
	aq = ao
as:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	ar = m.Env.PyObject_VectorcallMethod(m, ja, b+232, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto au
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dD
	if ar != 0 {
		goto bl
	}
	dE = 0
	bU = dE
	bV = dD
	bW = dE
	goto s
ax:
	bU = k
	bV = 0
	bW = b5
	goto s
bi:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bm
	}
	iV = m.G20
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dn, iW)
	a = m.M
	if iX == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	do = Fn10033(m, b6)
	a = m.M
	if do == 0 {
		goto ax
	}
	l = do
	goto ar
i:
	if ap == 0 {
		bU = k
		bV = l
		bW = b5
		goto s
	}
	aq = ap
	goto as
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dr != 0 {
		goto bo
	}
	du = dt
bp:
	i8 = m.Env.PyLong_FromLong(m, du+1)
	a = m.M
	ap = i8
	goto i
bj:
	i5 = m.G25
	if dp != i5 {
		goto bq
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	i6 = m.Env.PyFloat_FromDouble(m, base.F64_add(l4, float64(1)))
	a = m.M
	ap = i6
	goto i
bk:
	dr = b7 & 2
	ds = int32(uint32(b7) >> 3)
	if ds == 1 {
		goto bn
	}
	if ds != 2 {
		goto br
	}
	lY = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	lZ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iD = lY<<30 | lZ
	if dr != 0 {
		goto bs
	}
	iE = iD
bt:
	i0 = m.Env.PyLong_FromLongLong(m, iE+1)
	a = m.M
	ap = i0
	goto i
br:
	i1 = m.G27
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	ap = i4
	goto i
bs:
	iE = 0 - iD
	goto bt
bq:
	i7 = m.Env.PyNumber_Add(m, l, ao)
	a = m.M
	ap = i7
	goto i
bo:
	du = 0 - dt
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dF = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jb
	dG = b + 236
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[325])))
	jd = m.G33
	b8 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if jc != b8 {
		goto bu
	}
	dH = 24
bv:
	jg = m.G33
	dI = *(*int32)(unsafe.Add(a, uint32(jg+dH)))
	if dI == 0 {
		goto ay
	}
	jh = m.G33
	ji = m.T0[dI].(func(*base.Module, int32, int32, int32, int32) int32)(m, jh, dG, -2147483646, 0)
	a = m.M
	f = ji
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	if f == P {
		L = P
		N = P
		O = b
		aG = P
		aH = P
		aI = P
		aJ = di
		aK = P
		goto h
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = br
	aN = 307
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dL == -1 {
		g = br
		h = aN
		goto a
	}
	as = m.Env.PyLong_FromSsize_t(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as == 0 {
		g = br
		h = aN
		goto a
	}
	dM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[320])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[321])))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b9, jm)
	a = m.M
	if aO == 0 {
		goto bx
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = aO
bz:
	dQ = 0
	dR = Fn10152(m, as, aP)
	a = m.M
	if dR < dQ {
		g = dQ
		h = aN
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dS {
		goto aA
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dT
	if dT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dW
	if dR == dW {
		goto bA
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cb
	aQ = 308
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[326])))
	Q = Fn10011(m, jr)
	a = m.M
	if Q == cb {
		g = cb
		h = aQ
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jt = m.G32
	if js == jt {
		goto bB
	}
	d1 = b + 236
	aR = Q
	ce = 0
	d2 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ce
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jv
	d3 = 0
	at = Fn10014(m, aR, d1, d2, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	Fn9997(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	if at == 0 {
		c8 = aQ
		goto D
	}
	au = 0
	Fn10067(m, at, au, au, au)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d6 {
		aF = au
		bg = aQ
		goto l
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d7
	if d7 != 0 {
		aF = au
		bg = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aF = au
	bg = aQ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	g = aF
	h = bg
a:
	c9 = 0
	ib = c9
	ic = g
	id = c9
	ie = c9
	ig = h
bD:
	L = ib
	N = ic
	O = b
	aG = id
	aH = ie
	aI = 0
	aJ = ig
	aK = f
	goto h
ay:
	jj = m.G33
	jk = m.Env.PyObject_VectorcallDict(m, jj, dG, int32(-2147483646), int32(0))
	a = m.M
	f = jk
	goto bw
bu:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+85)))
	if je&8 == 0 {
		goto ay
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	dH = jf
	goto bv
bx:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aD
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dO, jo)
	a = m.M
	if jp != 0 {
		goto bE
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dP
	g = dP
	h = aN
	goto a
aD:
	ca = Fn10033(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	if ca == 0 {
		g = br
		h = aN
		goto a
	}
	aP = ca
	goto bz
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
D:
	g = 0
	h = c8
	goto a
bA:
	jw = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[328])))
	jx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d9 == 0 {
		goto bF
	}
	jy = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, j, d8)
	a = m.M
	Z = jy
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	ea = 309
	if Z == 0 {
		c8 = ea
		goto D
	}
	eb = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[329])))
	ec = Fn10160(m, Z, jB)
	a = m.M
	if ec < eb {
		g = eb
		h = ea
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ed {
		goto aE
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ee
	if ee != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	if ec == cf {
		goto aF
	}
	av = m.Env.PyObject_Repr(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = av
	ef = 310
	if av == 0 {
		g = cf
		h = ef
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	cg = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jC
	eg = b + 236
	bs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[331])))
	ch = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[325])))
	if ch != jD {
		goto bH
	}
	eh = 24
bI:
	ei = *(*int32)(unsafe.Add(a, uint32(bs+eh)))
	if ei == 0 {
		goto aG
	}
	jG = m.T0[ei].(func(*base.Module, int32, int32, int32, int32) int32)(m, bs, eg, -2147483646, 0)
	a = m.M
	aw = jG
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aw
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	if aw != 0 {
		goto bK
	}
	ci = 0
	ib = ci
	ic = ci
	id = el
	ie = ci
	ig = ef
	goto bD
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dX + 1
bL:
	dY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dY + 1
bM:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	d1 = b + 232
	aR = cc
	ce = cd
	d2 = 2
	goto bC
bF:
	jz = m.Env.PyObject_GetAttr(m, j, d8)
	a = m.M
	Z = jz
	goto bG
aF:
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jI != 0 {
		goto bN
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cj
	aS = 314
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[332])))
	R = Fn10011(m, jK)
	a = m.M
	if R == cj {
		g = cj
		h = aS
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jM = m.G32
	if jL == jM {
		goto bO
	}
	es = b + 236
	aT = R
	cm = 0
	et = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cm
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jO
	eu = 0
	ax = Fn10014(m, aT, es, et, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9997(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	if ax == 0 {
		c8 = aS
		goto D
	}
	ay = 0
	Fn10067(m, ax, ay, ay, ay)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ex {
		aF = ay
		bg = aS
		goto l
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	if ey != 0 {
		aF = ay
		bg = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = ay
	h = aS
	goto a
aG:
	jH = m.Env.PyObject_VectorcallDict(m, bs, eg, int32(-2147483646), int32(0))
	a = m.M
	aw = jH
	goto bJ
bH:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+85)))
	if jE&8 == 0 {
		goto aG
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	eh = jF
	goto bI
bK:
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < em {
		goto aK
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = en
	if en != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aF
bN:
	cn = b + 236
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	co = jP
bQ:
	aa = *(*int32)(unsafe.Add(a, uint32(co)))
	if aa == 0 {
		goto bR
	}
	jQ = m.G5
	if aa != jQ {
		goto bS
	}
bR:
	ez = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ez != 0 {
		co = ez
		goto bQ
	}
	cp = 0
	ab = cp
	o = cp
	s = cp
bT:
	eC = 0
	t = m.Env.PyUnicode_Split(m, f, eC, int32(2))
	a = m.M
	if t == eC {
		goto bU
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jS = m.G11
	if eD == jS {
		goto bV
	}
	eE = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE + 7995
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jT
	jU = m.G16
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eE+28825, b+160)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
G:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	ke = m.G34
	bt = 317
	if e7 == e6 {
		z = bt
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ke)))
	if ac == S {
		goto H
	}
	kf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kf)+84))
	if e8&67108864 == 0 {
		goto bW
	}
	kg = Fn10041(m, ac, S)
	a = m.M
	cw = kg
aL:
	if cw == 0 {
		z = bt
		goto c
	}
H:
	fd = m.G1
	Fn10030(m, fd+15037, 317, fd+1036)
	a = m.M
	Fn10132(m, aU, b+248, b+244, b+252)
	a = m.M
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	cx = ko
bX:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ae == 0 {
		goto bY
	}
	kp = m.G5
	if ae != kp {
		goto bZ
	}
bY:
	fe = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if fe != 0 {
		cx = fe
		goto bX
	}
	cy = 0
	af = cy
	p = cy
	u = cy
b0:
	fh = 0
	x = m.Env.PyUnicode_Split(m, f, fh, int32(1))
	a = m.M
	if x == fh {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = m.G11
	if fi == kr {
		goto b1
	}
	fj = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj + 7995
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ks
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, fj+28825, b+96)
	a = m.M
I:
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto j
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto j
	}
	fH = x
b2:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	kN = m.G34
	if aY == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	T = *(*int32)(unsafe.Add(a, uint32(kN)))
	if ag != T {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = 0
	bv = aY
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fO {
		goto J
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fP
	if fP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	kY = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[334])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fQ {
		aZ = cF
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fQ + 1
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[334])))
	aZ = k0
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = af
	if bw == 0 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fS {
		goto K
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fT
	if fT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	if p == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	fW = 0
	if u != 0 {
		goto b6
	}
	B = 0
	C = fW
	D = aZ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bB == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	bC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bC == gi {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
N:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gl
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bD == gl {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	gp = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = ab
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if bE == gq {
		goto P
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gt {
		goto Q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gu
	if gu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if s == 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gx = B
	gy = C
	gz = D
b7:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = b
	d = gx
	n = gy
	e = gz
	q = f
f:
	k1 = m.G5
	if e != k1 {
		goto b8
	}
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA + 56220
	k2 = m.G4
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gA+106776, c)
	a = m.M
	k5 = m.G5
	bd = 0
	be = k5
	bf = 325
n:
	L = 0
	N = bd
	O = c
	aG = d
	aH = n
	aI = be
	aJ = bf
	aK = q
	goto h
bO:
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eo {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo + 1
b9:
	ep = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ep + 1
ca:
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	es = b + 232
	aT = ck
	cm = cl
	et = 2
	goto bP
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eB + 1
cc:
	jR = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	o = cq
	s = jR
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto F
bV:
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aV == 3 {
		goto cd
	}
	if aV < 4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	jX = m.G1
	jY = m.G34
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, jX+106600, b+128)
	a = m.M
	goto E
cd:
	eH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		cr = eH
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eI + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = j4
cf:
	F = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		eK = cr
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eK = j5
cg:
	w = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eL + 1
ch:
	eM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G33
	if eO == j6 {
		goto ci
	}
	j7 = m.G5
	if v != j7 {
		eW = eO
		goto aO
	}
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j8 = m.G33
	if eP == j8 {
		goto cj
	}
	j9 = m.G5
	if w != j9 {
		eW = eP
		goto aO
	}
cj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cs
	if o == cs {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if ab == 0 {
		goto S
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	if s == 0 {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV == 0 {
		gx = F
		gy = w
		gz = v
		goto b7
	}
	c = b
	d = F
	n = w
	e = v
	q = f
	goto f
ce:
	if aV < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	eF = m.G1
	if aV == 1 {
		goto ck
	}
	eG = 29060
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF + eG
	j1 = m.G34
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, eF+55638, b+144)
	a = m.M
	goto E
ck:
	eG = 107136
	goto cl
aO:
	eX = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ka
	kb = m.G16
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+28825, b+112)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aQ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto G
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto G
aR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = gd
	C = ge
	D = gf
	goto e
cm:
	gc = fX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gc
	bA = 0
	if gc != 0 {
		B = bA
		C = bA
		D = aZ
		goto e
	}
	gd = bA
	ge = bA
	gf = aZ
	goto aR
c:
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ab
	if bz == 0 {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f6 {
		goto T
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f7
	if f7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f8 {
		goto U
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	a0 = 0
	if s == a0 {
		g = a0
		h = z
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ga {
		g = a0
		h = z
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gb
	if gb != 0 {
		g = a0
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = a0
	h = z
	goto a
bW:
	kh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+84))
	if -1 < ki {
		goto o
	}
	if -1 < e8 {
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if kj&1073741824 == 0 {
		goto o
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if kk&64 == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if e9 < 1 {
		z = bt
		goto c
	}
	cu = ct + 16
	fa = e9
co:
	kl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if kl == S {
		goto H
	}
	fb = fa + -1
	if fb == 0 {
		z = bt
		goto c
	}
	cu = cu + 4
	fa = fb
	goto co
o:
	kn = m.Env.PyErr_GivenExceptionMatches(m, ac, S)
	a = m.M
	cw = kn
	goto aL
cn:
	cv = ac
cp:
	if cv == 0 {
		goto cq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fc != S {
		cv = fc
		goto cp
	}
	goto H
cq:
	km = m.G23
	cw = base.B2i32(S == km)
	goto aL
bZ:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ff + 1
cr:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cs:
	kq = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	p = cz
	u = kq
	goto b0
b1:
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aW == 2 {
		goto ct
	}
	if aW < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kw = m.G1
	kx = m.G34
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+106600, b+64)
	a = m.M
	goto I
ct:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		fo = fm
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fn + 1
	kD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = kD
cv:
	G = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fp {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fp + 1
cw:
	fq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fq {
		goto aS
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kE = m.G33
	if fs == kE {
		goto cx
	}
	kF = m.G5
	if y != kF {
		goto cy
	}
cx:
	kG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[334])))
	ft = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ft {
		aX = cA
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ft + 1
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[334])))
	aX = kI
cz:
	if p == 0 {
		goto V
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		goto V
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if af == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if u == 0 {
		B = G
		C = aX
		D = y
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		B = G
		C = aX
		D = y
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz == 0 {
		gd = G
		ge = aX
		gf = y
		goto aR
	}
	B = G
	C = aX
	D = y
	goto e
cu:
	if aW < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	fk = m.G1
	if aW == 1 {
		goto cA
	}
	fl = 29060
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk + fl
	kA = m.G34
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, fk+55638, b+80)
	a = m.M
	goto I
cA:
	fl = 107136
	goto cB
cy:
	fA = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kJ
	kK = m.G16
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, fA+28825, b+48)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fB {
		goto aT
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fC
	if fC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto j
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto j
	}
	fH = y
	goto b2
m:
	fY = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = af
	if bx == 0 {
		goto X
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto X
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	by = 320
	if u == 0 {
		z = by
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f3 {
		z = by
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f4
	if f4 != 0 {
		z = by
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = by
	goto c
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if fI&67108864 == 0 {
		goto cC
	}
	kP = Fn10041(m, ag, T)
	a = m.M
	cE = kP
aU:
	if cE == 0 {
		goto m
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	bu = kX
aV:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = fN
	if bu == fN {
		goto J
	}
	bv = bu
	goto b4
cC:
	kQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+84))
	if -1 < kR {
		goto p
	}
	if -1 < fI {
		goto p
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if kS&1073741824 == 0 {
		goto p
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if kT&64 == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cB == 0 {
		goto cD
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if fJ < 1 {
		goto m
	}
	cC = cB + 16
	fK = fJ
cE:
	kU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if kU == T {
		bu = aY
		goto aV
	}
	fL = fK + -1
	if fL == 0 {
		goto m
	}
	cC = cC + 4
	fK = fL
	goto cE
p:
	kW = m.Env.PyErr_GivenExceptionMatches(m, ag, T)
	a = m.M
	cE = kW
	goto aU
cD:
	cD = ag
cF:
	if cD == 0 {
		goto cG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if fM != T {
		cD = fM
		goto cF
	}
	bu = aY
	goto aV
cG:
	kV = m.G23
	cE = base.B2i32(T == kV)
	goto aU
b6:
	fX = *(*int32)(unsafe.Add(a, uint32(u)))
	if fX <= 1073741823 {
		goto cm
	}
	B = 0
	C = fW
	D = aZ
	goto e
b8:
	k6 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[335])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+87)))
	if k8&4 == 0 {
		goto cH
	}
	k9 = Fn10161(m, e, cG)
	a = m.M
	gB = k9
cI:
	gC = 0
	switch gB + 1 {
	case 0:
		L = gC
		N = gC
		O = c
		aG = d
		aH = n
		aI = e
		aJ = 325
		aK = q
		goto h
	case 1:
		goto cJ
	default:
	}
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cM = lh
cK:
	ai = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ai == 0 {
		goto cL
	}
	li = m.G5
	if ai != li {
		goto cM
	}
cL:
	gR = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gR != 0 {
		cM = gR
		goto cK
	}
	cN = 0
	aB = cN
	I = cN
	J = cN
cN:
	if d != 0 {
		goto cO
	}
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gU + 15068
	lk = m.G43
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, gU+10539, c+16)
	a = m.M
	ak = 331
	al = 0
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if bM == 0 {
		A = ak
		E = al
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ht {
		A = ak
		E = al
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hu
	if hu != 0 {
		A = ak
		E = al
		goto g
	}
	hv = bM
	hw = ak
	hx = al
cP:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	A = hw
	E = hx
g:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if bN == hy {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = hB
	bO = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if bO == hB {
		goto ab
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hC {
		goto ab
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hD
	if hD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lG = m.G34
	if hF == hE {
		r = A
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	W = *(*int32)(unsafe.Add(a, uint32(lG)))
	if am == W {
		goto ac
	}
	lH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	if hG&67108864 == 0 {
		goto cQ
	}
	lI = Fn10041(m, am, W)
	a = m.M
	c3 = lI
aW:
	if c3 == 0 {
		r = A
		goto b
	}
ac:
	bP = m.G1
	Fn10030(m, bP+15037, A, bP+1036)
	a = m.M
	Fn10132(m, bJ, c+252, c+244, c+248)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[320])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[336])))
	lR = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c4, lR)
	a = m.M
	if a5 == 0 {
		goto cR
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hL {
		K = a5
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hL + 1
	K = a5
aX:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cS
	}
	X = 0
	an = K
	bQ = -2147483647
	bR = cn
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = X
	hS = 0
	a8 = Fn10014(m, an, bR, bQ, hS)
	a = m.M
	if X == hS {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	hV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hV {
		goto aY
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hW
	if hW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	bS = 335
	if a8 == 0 {
		r = bS
		goto b
	}
	c7 = 0
	Fn10067(m, a8, c7, c7, c7)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hX {
		r = bS
		goto b
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hY
	if hY != 0 {
		r = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	r = bS
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aB
	if bT == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
af:
	if J == 0 {
		goto ag
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto ag
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	a9 = 0
	if I == a9 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h4 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h5
	if h5 != 0 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ba = a9
	bb = r
	bc = E
q:
	h6 = 0
	h7 = ba
	h8 = n
	h9 = bb
	ia = bc
cT:
	L = h6
	N = h7
	O = c
	aG = ia
	aH = h8
	aI = e
	aJ = h9
	aK = q
	goto h
cH:
	la = m.Env.PyUnicode_Tailmatch(m, e, cG, int32(0), int32(2147483647), int32(-1))
	a = m.M
	gB = la
	goto cI
cJ:
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gD + 1
cU:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = cH
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j
	a1 = m.Env.PyObject_VectorcallMethod(m, lc, c+232, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = a1
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	if a1 == 0 {
		bd = cH
		be = e
		bf = 326
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bF
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[336])))
	H = Fn10011(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = H
	cI = 327
	if H == bF {
		bd = bF
		be = e
		bf = cI
		goto n
	}
	lf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lg = m.G32
	if lf == lg {
		goto cV
	}
	a3 = 0
	ah = H
	bG = -2147483647
	bH = cn
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = a3
	gM = 0
	aA = Fn10014(m, ah, bH, bG, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aA
	Fn9997(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cL
	if aA == cL {
		bd = cL
		be = e
		bf = cI
		goto n
	}
	bI = 0
	Fn10067(m, aA, bI, bI, bI)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	bd = bI
	be = e
	bf = cI
	goto n
cV:
	az = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gI {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gI + 1
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gJ + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = az
	cJ = 2
	cK = c + 232
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a3 = a2
	ah = az
	bG = cJ
	bH = cK
	goto ah
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gS + 1
cY:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
cZ:
	lj = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aB = ai
	I = lj
	J = cO
	goto cN
cO:
	ln = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lo = m.G27
	if ln != lo {
		goto c0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gV + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	i = d
c2:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[338])))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = gY
	gZ = 332
	g0 = Fn10162(m, i, lq)
	a = m.M
	if g0 < gY {
		ak = gZ
		al = i
		goto Z
	}
	if g0 != 0 {
		goto a4
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[339])))
	g1 = Fn10160(m, i, ls)
	a = m.M
	if g1 < 0 {
		ak = gZ
		al = i
		goto Z
	}
	if g1 != 0 {
		goto a4
	}
	if J == 0 {
		goto ai
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g2 {
		goto ai
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g3
	if g3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aB == 0 {
		goto aj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g4 {
		goto aj
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g5
	if g5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	if I == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if n != 0 {
		goto c3
	}
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g8 + 47733
	lt = m.G43
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, g8+10539, c+32)
	a = m.M
	cQ = 0
	h6 = cQ
	h7 = cQ
	h8 = cQ
	h9 = 336
	ia = i
	goto cT
c0:
	cP = m.Env.PyNumber_Long(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cP
	if cP != 0 {
		i = cP
		goto c2
	}
	A = 331
	E = d
	goto g
al:
	ak = 333
	al = i
	goto Z
a5:
	lE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lF = m.G32
	if lE == lF {
		goto c4
	}
	V = 0
	aj = U
	bK = -2147483647
	bL = cn
am:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = V
	hk = 0
	aE = Fn10014(m, aj, bL, bK, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aE
	if V == hk {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hp
	if aE == hp {
		goto al
	}
	cZ = 0
	Fn10067(m, aE, cZ, cZ, cZ)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if hq <= 1073741823 {
		goto c5
	}
	A = 333
	E = i
	goto g
c3:
	cT = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cT
	if cT != 0 {
		goto c6
	}
	ba = 0
	bb = 336
	bc = i
	goto q
a4:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = g9
	ha = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[320])))
	cR = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[336])))
	lx = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cR, lx)
	a = m.M
	if a4 == g9 {
		goto c7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = a4
	U = a4
	goto a5
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a7
	}
	ly = m.G20
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, hc, lz)
	a = m.M
	if lA != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	goto al
a7:
	cS = Fn10033(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = cS
	if cS != 0 {
		U = cS
		goto a5
	}
	goto al
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		cU = cT
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hd + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cU = lB
da:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = e
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		cV = cU
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
	lC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cV = lC
db:
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = i
	hf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hf {
		cW = cV
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hf + 1
	lD = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cW = lD
dc:
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	bh = cW
	aL = c
	bi = i
	bj = n
	bk = e
	bl = q
	goto bc
c4:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg + 1
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hh {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hh + 1
de:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = aD
	cX = 2
	cY = c + 232
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	aj = aD
	bK = cX
	bL = cY
	goto am
c5:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hr
	hs = 333
	if hr != 0 {
		A = hs
		E = i
		goto g
	}
	hv = aE
	hw = hs
	hx = i
	goto cP
cQ:
	lJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+84))
	if -1 < lK {
		goto r
	}
	if -1 < hG {
		goto r
	}
	lL = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if lL&1073741824 == 0 {
		goto r
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if lM&64 == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if c0 == 0 {
		goto df
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if hH < 1 {
		r = A
		goto b
	}
	hI = hH
	c1 = c0 + 16
dg:
	lN = *(*int32)(unsafe.Add(a, uint32(c1)))
	if lN == W {
		goto ac
	}
	hJ = hI + -1
	if hJ == 0 {
		r = A
		goto b
	}
	hI = hJ
	c1 = c1 + 4
	goto dg
r:
	lP = m.Env.PyErr_GivenExceptionMatches(m, am, W)
	a = m.M
	c3 = lP
	goto aW
df:
	c2 = am
dh:
	if c2 == 0 {
		goto di
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if hK != W {
		c2 = hK
		goto dh
	}
	goto ac
di:
	lO = m.G23
	c3 = base.B2i32(W == lO)
	goto aW
cR:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto a8
	}
	lS = m.G20
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, hM, lT)
	a = m.M
	if lU != 0 {
		goto dj
	}
	r = 335
	goto b
a8:
	hN = Fn10033(m, c4)
	a = m.M
	if hN != 0 {
		K = hN
		goto aX
	}
	r = 335
	goto b
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cS:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hO {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hO + 1
dk:
	hP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hP {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hP + 1
dl:
	c5 = 2
	c6 = c + 232
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hQ {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hR
	if hR != 0 {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	X = a7
	an = a6
	bQ = c5
	bR = c6
	goto ad
}
