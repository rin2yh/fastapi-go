//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p60"
	"unsafe"
)

func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, gV, b, gW, bi, bj, ce, gX, gY, J, bk, cf, bl, cg, K, gZ int32
	var ch, ci, g0, g1, g2, cj, ck, bm, cl, bn, aK, af, L, aL, cm, g3 int32
	var bo, g4, ag, cn, co, g5, g6, g7, cp, v, g8, cq, g9, cr, ha, hb int32
	var w, cs, ct, hc, cu, hd, cv, he, hf, l, cw, cx, hg, hh, hi, hj int32
	var cy, cz, cA, cB, cC, bp, hk, hl, j, cD, cE, hm, bq, hn, ah, cF int32
	var cG, ho, hp, hq, cH, N, br, hr, hs, ht, aM, cI, cJ, cK, cL, cM int32
	var cN, c, cO, hu, bs, hv, ai, cP, cQ, hw, hx, hy, cR, x, hz, cS int32
	var hA, cT, hB, hC, y, cU, cV, hD, cW, hE, cX, hF, hG, n, bt, cY int32
	var cZ, hH, hI, hJ, hK, c0, c1, c2, c3, c4, hL, bu, c5, hM, hN, hO int32
	var hP, hQ, hR, c6, c7, c8, hS, c9, hT, bv, hU, aj, da, db, hV, hW int32
	var hX, dc, z, hY, hZ, bw, bx, dd, de, df, dg, ak, dh, O, di, dj int32
	var dk, dl, dm, dn, do, dp, h0, by, h1, al, dq, dr, h2, h3, h4, ds int32
	var o, dt, h5, bz, h6, am, du, dv, h7, h8, h9, dw, P, ia, ib, bA int32
	var bB, dx, dy, dz, dA, an, dB, Q, dC, i, dD, dE, dF, dG, dH, dI int32
	var aN, A, ic, bC, H, id, dJ, bD, dK, bE, dL, ie, dM, dN, ig, bF int32
	var ih, ao, dO, dP, ii, ij, ik, dQ, k, dR, il, bG, im, ap, dS, dT int32
	var in, io, ip, dU, R, iq, ir, bH, bI, dV, dW, dX, dY, aq, S, dZ int32
	var d0, is, it, aO, d1, d2, d3, d4, d5, d6, d7, d8, aP, d9, ea, eb int32
	var aQ, ec, ed, ee, aR, ef, eg, eh, ei, F, ej, ar, ek, as, el, q int32
	var g, em, iu, bJ, iv, at, en, eo, iw, ix, iy, ep, h, iz, iA, iB int32
	var iC, eq, iD, er, bK, es, bL, bM, et, eu, bN, ev, iE, au, ew, bO int32
	var bP, ex, iF, ey, bQ, T, iG, iH, iI, aS, bR, ez, bS, eA, iJ, eB int32
	var bT, eC, iK, eD, av, bU, iL, aT, eE, eF, iM, iN, aU, eG, eH, eI int32
	var eJ, eK, eL, bV, aV, eM, eN, eO, eP, aW, iO, aX, aY, eQ, eR, eS int32
	var eT, eU, eV, eW, iP, bW, iQ, aw, eX, eY, iR, iS, iT, eZ, B, iU int32
	var iV, ax, ay, e0, e1, bX, bY, e2, e3, G, I, aZ, a0, e4, a1, e5 int32
	var e6, e7, e8, e9, iW, bZ, iX, az, fa, fb, iY, iZ, i0, fc, r, fd int32
	var i1, b0, i2, aA, fe, ff, i3, i4, i5, fg, U, i6, i7, b1, b2, fh int32
	var fi, fj, fk, aB, V, fl, fm, a2, fn, fo, fp, fq, fr, fs, ft, fu int32
	var b3, fv, fw, fx, fy, i8, i9, ja, aC, aD, fz, aE, W, a3, fA, fB int32
	var fC, fD, fE, fF, fG, C, b4, jb, fH, fI, b5, fJ, aF, fK, b6, fL int32
	var D, E, b7, fM, jc, b8, jd, aG, fN, fO, je, jf, jg, fP, p, fQ int32
	var jh, b9, ji, aH, fR, fS, jj, jk, jl, fT, X, jm, jn, ca, cb, fU int32
	var fV, fW, fX, aI, Y, fY, fZ, a4, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, a5, f9, ga, gb, gc, gd, ge, Z, a6, a7, jo, jp, a8, gf, gg int32
	var gh, gi, gj, gk, cc, aa, gl, a9, gm, gn, gp, gq, gr, gs, ba, gt int32
	var gu, gv, bb, gw, gx, gy, bc, gz, gA, gB, bd, gC, gD, ab, be, bf int32
	var gE, gF, gG, bg, gH, gI, gJ, ac, ad, ae, gK, gL, gM, d, e, f int32
	var gN, s, t, u, gO, gP, gQ, gR, bh, gS, gT, gU, aJ int32
	var jq int64
	_, _, _ = g2, iN, jp
	cd = 0
	gV = m.G0
	b = gV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	gW = m.G1
	jq = *(*int64)(unsafe.Add(a, uint32(gW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jq
	if l3 == cd {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi <= -1 {
		goto d
	}
	if bi == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 55907
	gZ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gZ
	if -1 < l2 {
		goto bg
	}
	ch = K + 7219
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if -1 < l2 {
		goto bi
	}
	ci = K + 27635
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci
	g0 = m.G15
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, K+124861, b)
	a = m.M
d:
	gU = m.G1
	Fn249(m, gU+55900, 651, gU+3523)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 64
	return aJ
af:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	cm = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1])))
	bo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[2])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bo, g4)
	a = m.M
	if ag == aL {
		goto bk
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		v = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cn + 1
	v = ag
ag:
	g8 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[3])))
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if cr == 0 {
		goto bl
	}
	ha = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, v, cq)
	a = m.M
	w = ha
bm:
	if w != 0 {
		goto bn
	}
	ac = v
	ad = 0
	ae = 655
k:
	gK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gK <= 1073741823 {
		goto bo
	}
	d = ad
	e = 0
	f = ae
a:
	gN = m.G1
	Fn249(m, gN+55900, f, gN+3523)
	a = m.M
	s = 0
	t = d
	u = e
b:
	if t == 0 {
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto l
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gP
	if gP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gQ {
		goto m
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gR
	if gR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bh == 0 {
		aJ = s
		goto h
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gS {
		aJ = s
		goto h
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT
	if gT != 0 {
		aJ = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aJ = s
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	L = af
	goto af
n:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
	af = aK
	goto i
bp:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cl {
		af = bm
		goto i
	}
	bn = cl
	aK = bm
	goto n
bq:
	if J == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
ad:
	switch l2 {
	case 0:
		goto br
	case 1:
		goto bp
	default:
		goto bf
	}
ae:
	gX = m.G1
	gY = Fn346(m, l3, l1+l2<<2, b+32, b+28, l2, bi, gX+55907)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gY < 0 {
		goto bq
	}
	if J != 0 {
		L = J
		goto af
	}
	bk = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cf < 1073741824 {
		bn = cf
		aK = bk
		goto n
	}
	af = bk
	goto i
be:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	goto ae
br:
	bl = m.G18
	cg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cg < 1073741824 {
		bn = cg
		aK = bl
		goto n
	}
	af = bl
	goto i
bg:
	ch = K + 6745
	goto bh
bi:
	ci = K + 125320
	goto bj
ah:
	gM = 0
	d = gM
	e = gM
	f = 655
	goto a
bk:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bt
	}
	g5 = m.G22
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, co, g6)
	a = m.M
	if g7 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cp = Fn269(m, bo)
	a = m.M
	if cp == 0 {
		goto ah
	}
	v = cp
	goto ag
bl:
	hb = m.Env.PyObject_GetAttr(m, v, cq)
	a = m.M
	w = hb
	goto bm
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	hc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[4])))
	hd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if cv == 0 {
		goto bu
	}
	he = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, w, cu)
	a = m.M
	l = he
bv:
	if l != 0 {
		goto bw
	}
	gG = 0
	bg = w
	gH = 655
bx:
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		goto aj
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gJ
	if gJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	d = gG
	e = 0
	f = gH
	goto a
bu:
	hf = m.Env.PyObject_GetAttr(m, w, cu)
	a = m.M
	l = hf
	goto bv
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	hg = m.G18
	if l == hg {
		goto al
	}
	hh = m.G17
	if l == hh {
		goto al
	}
	hi = m.G5
	if l != hi {
		goto by
	}
al:
	hj = m.G18
	cA = base.B2i32(l == hj)
bz:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if cA != 0 {
		goto bA
	}
	c = 0
o:
	cO = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	bs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[2])))
	hv = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bs, hv)
	a = m.M
	if ai == 0 {
		goto bB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		x = ai
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP + 1
	x = ai
an:
	hz = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[3])))
	hA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if cT == 0 {
		goto bC
	}
	hB = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, x, cS)
	a = m.M
	y = hB
bD:
	if y != 0 {
		goto bE
	}
	ac = x
	ad = c
	ae = 661
	goto k
by:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cy <= cz {
		cA = cz
		goto bz
	}
	ac = l
	ad = cy
	ae = 655
	goto k
ao:
	gG = j
	bg = j
	gH = 660
	goto bx
bA:
	bp = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[5])))
	j = Fn242(m, hl, bp, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j == 0 {
		d = 0
		e = bp
		f = 656
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cD + 1
bF:
	cE = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[6])))
	hn = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bq, hn)
	a = m.M
	if ah == 0 {
		goto bG
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		N = ah
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF + 1
	N = ah
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	br = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	aM = m.Env.PyObject_VectorcallMethod(m, ht, b+32, int32(-2147483644), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto aq
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	if aM != 0 {
		goto bH
	}
	d = j
	e = 0
	f = 657
	goto a
bG:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bI
	}
	ho = m.G22
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cG, hp)
	a = m.M
	if hq == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cH = Fn269(m, bq)
	a = m.M
	if cH == 0 {
		goto ao
	}
	N = cH
	goto ap
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cM {
		c = j
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN
	if cN != 0 {
		c = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	c = j
	goto o
as:
	d = c
	e = 0
	f = 661
	goto a
bB:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bJ
	}
	hw = m.G22
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, cQ, hx)
	a = m.M
	if hy == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cR = Fn269(m, bs)
	a = m.M
	if cR == 0 {
		goto as
	}
	x = cR
	goto an
bC:
	hC = m.Env.PyObject_GetAttr(m, x, cS)
	a = m.M
	y = hC
	goto bD
bE:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	hD = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[10])))
	hE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cX == 0 {
		goto bK
	}
	hF = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, y, cW)
	a = m.M
	n = hF
bL:
	bt = 0
	if n != 0 {
		goto bM
	}
	ab = y
	be = 661
	bf = bt
p:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	d = c
	e = bf
	f = be
	goto a
bK:
	hG = m.Env.PyObject_GetAttr(m, y, cW)
	a = m.M
	n = hG
	goto bL
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	hH = m.G18
	if n == hH {
		goto aw
	}
	hI = m.G17
	if n == hI {
		goto aw
	}
	hJ = m.G5
	if n != hJ {
		goto bN
	}
aw:
	hK = m.G18
	c1 = base.B2i32(n == hK)
bO:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto ax
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if c1 == 0 {
		goto bP
	}
	c4 = 0
	hL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[11])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c5 {
		s = bu
		t = c
		u = c4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c5 + 1
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[11])))
	s = hN
	t = c
	u = c4
	goto b
bN:
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= c0 {
		c1 = c0
		goto bO
	}
	ac = n
	ad = c
	ae = 661
	goto k
bP:
	hO = m.G18
	if L == hO {
		goto ay
	}
	hP = m.G17
	if L == hP {
		goto ay
	}
	hQ = m.G5
	if L != hQ {
		goto bQ
	}
ay:
	hR = m.G18
	c8 = base.B2i32(L == hR)
bR:
	hS = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	if c8 != 0 {
		goto bS
	}
	hT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[12])))
	hU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, c9, bv, hU)
	a = m.M
	if aj == 0 {
		goto bT
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		z = aj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	z = aj
az:
	hY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hZ = m.G12
	if hY == hZ {
		goto bU
	}
	ak = z
	dh = b + 36
	O = 0
	di = -2147483648
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	dk = Fn253(m, ak, dh, di)
	a = m.M
	if O == dj {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	dp = 0
	if dk != 0 {
		s = dk
		t = c
		u = dp
		goto b
	}
	d = c
	e = dp
	f = 665
	goto a
bQ:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto bR
	}
	d = c
	e = c6
	f = 664
	goto a
aB:
	d = c
	e = 0
	f = 665
	goto a
bS:
	h0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[13])))
	h1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, c9, by, h1)
	a = m.M
	if al == 0 {
		goto bW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dq {
		o = al
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dq + 1
	o = al
aC:
	dt = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[14])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bz, h6)
	a = m.M
	if am == 0 {
		goto bX
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		P = am
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = du + 1
	P = am
aD:
	ia = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ib = m.G12
	if ia == ib {
		goto bY
	}
	an = o
	dB = b + 36
	Q = 0
	dC = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	i = Fn253(m, an, dB, dC)
	a = m.M
	if Q == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto aE
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto aF
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	if i == 0 {
		goto s
	}
	aN = b + 36
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bC = ic
b0:
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	if H == 0 {
		goto b1
	}
	id = m.G5
	if H != id {
		goto b2
	}
b1:
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dJ != 0 {
		bC = dJ
		goto b0
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	dM = bD
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	dN = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[13])))
	ih = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bF, ih)
	a = m.M
	if ao == 0 {
		goto b4
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		k = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
	k = ao
aG:
	dR = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	bG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[14])))
	im = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, il, bG, im)
	a = m.M
	if ap == 0 {
		goto b5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dS {
		R = ap
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS + 1
	R = ap
aH:
	iq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ir = m.G12
	if iq == ir {
		goto b6
	}
	aq = k
	S = 0
	dZ = aN
	d0 = -2147483646
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = it
	aO = Fn253(m, aq, dZ, d0)
	a = m.M
	if S == 0 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d1 {
		goto t
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d5 {
		goto aJ
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d6
	if d6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	if aO == 0 {
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == eb {
		goto v
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto v
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == ee {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
j:
	eW = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	bW = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[12])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bW, iQ)
	a = m.M
	if aw == 0 {
		goto b8
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		B = aw
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eX + 1
	B = aw
aL:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G12
	if iU == iV {
		goto b9
	}
	G = 0
	I = B
	aZ = -2147483648
	a0 = aN
x:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	a1 = Fn253(m, I, a0, aZ)
	a = m.M
	if G == e4 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto aM
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	if a1 == 0 {
		goto z
	}
	e9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[13])))
	iX = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bZ, iX)
	a = m.M
	if az == 0 {
		goto ca
	}
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fa {
		r = az
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fa + 1
	r = az
aN:
	fd = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	b0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[14])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b0, i2)
	a = m.M
	if aA == 0 {
		goto cb
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fe {
		U = aA
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe + 1
	U = aA
aO:
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i7 = m.G12
	if i6 == i7 {
		goto cc
	}
	aB = r
	V = 0
	fl = -2147483646
	fm = aN
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	a2 = Fn253(m, aB, fm, fl)
	a = m.M
	if V == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	fp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fp {
		goto aP
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fq
	if fq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto aQ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	if a2 != 0 {
		goto ce
	}
	d = c
	e = i
	f = 675
	goto a
bT:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cf
	}
	hV = m.G22
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, db, hW)
	a = m.M
	if hX == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	dc = Fn269(m, bv)
	a = m.M
	if dc == 0 {
		goto aB
	}
	z = dc
	goto az
bU:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dd {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dd + 1
cg:
	de = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < de {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = de + 1
ch:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto aR
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	ak = bw
	dh = b + 32
	O = bx
	di = 1
	goto bV
s:
	d = c
	e = 0
	f = 667
	goto a
bW:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ci
	}
	h2 = m.G22
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dr, h3)
	a = m.M
	if h4 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ds = Fn269(m, by)
	a = m.M
	if ds == 0 {
		goto s
	}
	o = ds
	goto aC
bX:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aS
	}
	h7 = m.G22
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dv, h8)
	a = m.M
	if h9 != 0 {
		goto cj
	}
	ab = o
	be = 667
	bf = bt
	goto p
aS:
	dw = Fn269(m, bz)
	a = m.M
	if dw != 0 {
		P = dw
		goto aD
	}
	ab = o
	be = 667
	bf = bt
	goto p
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bY:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dx {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dx + 1
ck:
	dy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dy {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dy + 1
cl:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto aT
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	an = bA
	dB = b + 32
	Q = bB
	dC = 2
	goto bZ
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dK + 1
cm:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	dL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dL + 1
cn:
	ie = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	dM = ie
	goto b3
aU:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	if aE == a3 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	fG = *(*int32)(unsafe.Add(a, uint32(W)+92))
	C = *(*int32)(unsafe.Add(a, uint32(fG)))
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(fG))) = b4
	if C == b4 {
		goto co
	}
	jb = m.G5
	if C != jb {
		goto cp
	}
co:
	if C == 0 {
		goto E
	}
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto E
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	fL = 0
	D = fL
	E = fL
	b7 = b4
cq:
	Fn250(m, W, b+52, b+56, b+60)
	a = m.M
	fM = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[13])))
	jd = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jc, b8, jd)
	a = m.M
	if aG == 0 {
		goto cr
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fN {
		p = aG
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN + 1
	p = aG
aV:
	fQ = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[14])))
	ji = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jh, b9, ji)
	a = m.M
	if aH == 0 {
		goto cs
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fR {
		X = aH
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fR + 1
	X = aH
aW:
	jm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jn = m.G12
	if jm == jn {
		goto ct
	}
	aI = p
	Y = 0
	fY = aN
	fZ = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	a4 = Fn253(m, aI, fY, fZ)
	a = m.M
	if Y == 0 {
		goto F
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f0 {
		goto F
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f1
	if f1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto aX
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	if a4 == 0 {
		goto G
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto aZ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f7
	if f7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aZ:
	f8 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = b7
	if a5 == 0 {
		goto H
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f9 {
		goto H
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga
	if ga != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto I
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gd {
		goto J
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ge
	if ge != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == 0 {
		goto a0
	}
	jo = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if jo == Z {
		goto a0
	}
	jp = m.Env.PyException_SetTraceback(m, a7, Z)
	a = m.M
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = a7
	if a8 == 0 {
		goto K
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gf {
		goto K
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gg
	if gg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
K:
	if a6 == 0 {
		goto L
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gh {
		goto L
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gi
	if gi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
L:
	if Z == 0 {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	d = c
	e = i
	f = fz
	goto a
a1:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn251(m, A, i8, i9, ja)
	a = m.M
	aC = fv
	aD = fw
	fz = fx
	aE = fy
	goto aU
c:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if F != 0 {
		goto cv
	}
	ej = 0
	q = ej
	g = ej
N:
	em = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[16])))
	iv = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iu, bJ, iv)
	a = m.M
	if at == 0 {
		goto cw
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		h = at
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
	h = at
a2:
	if g == h {
		aT = 1
		goto O
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+84))
	if -1 < iA {
		goto P
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iB&64 == 0 {
		goto P
	}
	iC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iC)+84))
	if -1 < eq {
		goto a3
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if iD&64 == 0 {
		goto a3
	}
	er = 1
	if g == h {
		au = er
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bK == 0 {
		goto cx
	}
	es = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= es {
		goto cy
	}
	ew = 0
cz:
	aT = ew
O:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto a4
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	iM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if iM == q {
		goto a5
	}
	iN = m.Env.PyException_SetTraceback(m, F, q)
	a = m.M
a5:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if aU == 0 {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if q == 0 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if aT != 0 {
		goto cA
	}
	bV = 0
	fv = bV
	fw = bV
	fx = 670
	fy = bV
	goto a1
b4:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cB
	}
	ii = m.G22
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, dP, ij)
	a = m.M
	if ik == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	dQ = Fn269(m, bF)
	a = m.M
	if dQ == 0 {
		goto c
	}
	k = dQ
	goto aG
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto c
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
b5:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto cC
	}
	in = m.G22
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, dT, io)
	a = m.M
	if ip == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	dU = Fn269(m, bG)
	a = m.M
	if dU == 0 {
		goto a6
	}
	R = dU
	goto aH
b6:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV + 1
cD:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cE:
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto a7
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a7:
	aq = bH
	S = bI
	dZ = b + 32
	d0 = 3
	goto b7
cv:
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ek {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ek + 1
cF:
	as = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if as == 0 {
		q = 0
		g = ar
		goto N
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		q = as
		g = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = el + 1
	q = as
	g = ar
	goto N
cw:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cG
	}
	iw = m.G22
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, eo, ix)
	a = m.M
	if iy == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	ep = Fn269(m, bJ)
	a = m.M
	if ep != 0 {
		h = ep
		goto a2
	}
cH:
	fv = q
	fw = F
	fx = 671
	fy = g
	goto a1
P:
	iL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aT = iL
	goto O
a3:
	if eq&67108864 == 0 {
		goto P
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bO {
		goto cI
	}
	bU = 0
a8:
	aT = bU
	goto O
e:
	ew = au
	goto cz
cx:
	bN = g
cJ:
	if bN == 0 {
		goto cK
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if ev != h {
		bN = ev
		goto cJ
	}
	au = er
	goto e
cy:
	bL = bK + 16
	bM = es + -1
cL:
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	eu = base.B2i32(et == h)
	if et == h {
		au = eu
		goto e
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cL
	}
	au = eu
	goto e
cK:
	iE = m.G24
	au = base.B2i32(h == iE)
	goto e
cI:
	bP = h + 16
	ex = bO
cM:
	iF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if g == iF {
		goto cN
	}
	ey = ex + -1
	if ey != 0 {
		bP = bP + 4
		ex = ey
		goto cM
	}
	bQ = 0
cO:
	T = *(*int32)(unsafe.Add(a, uint32(h+16+bQ<<2)))
	iG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if -1 < iH {
		goto f
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if iI&64 == 0 {
		goto f
	}
	aS = 1
	if g == T {
		av = aS
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bR == 0 {
		goto cP
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if ez < 1 {
		goto f
	}
	bS = bR + 16
	eA = ez
cQ:
	iJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if iJ == T {
		av = aS
		goto g
	}
	eB = eA + -1
	if eB == 0 {
		goto f
	}
	bS = bS + 4
	eA = eB
	goto cQ
cN:
	bU = 1
	goto a8
g:
	bU = av
	goto a8
cR:
	av = 0
	goto g
f:
	eD = bQ + 1
	if eD != bO {
		bQ = eD
		goto cO
	}
	goto cR
cP:
	bT = g
cS:
	if bT == 0 {
		goto cT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eC != T {
		bT = eC
		goto cS
	}
	av = aS
	goto g
cT:
	iK = m.G24
	if T == iK {
		av = aS
		goto g
	}
	goto f
cA:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eM
	if aV == eM {
		goto T
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	eP = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eP)))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(eP))) = iO
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == 0 {
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	if aY == 0 {
		goto V
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	if aX == 0 {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eU {
		goto j
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV
	if eV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto j
z:
	b3 = 0
	aC = b3
	aD = b3
	fz = 673
	aE = b3
	goto aU
b8:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cU
	}
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, eY, iS)
	a = m.M
	if iT == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eZ = Fn269(m, bW)
	a = m.M
	if eZ == 0 {
		goto z
	}
	B = eZ
	goto aL
b9:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e0 + 1
cV:
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e1 + 1
cW:
	bX = 1
	bY = b + 32
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		G = ay
		I = ax
		aZ = bX
		a0 = bY
		goto x
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e3
	if e3 != 0 {
		G = ay
		I = ax
		aZ = bX
		a0 = bY
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = ay
	I = ax
	aZ = bX
	a0 = bY
	goto x
ca:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a9
	}
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fb, iZ)
	a = m.M
	if i0 != 0 {
		goto cX
	}
	d = c
	e = i
	f = 675
	goto a
a9:
	fc = Fn269(m, bZ)
	a = m.M
	if fc != 0 {
		r = fc
		goto aN
	}
	d = c
	e = i
	f = 675
	goto a
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
ba:
	ab = r
	be = 675
	bf = i
	goto p
cb:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cY
	}
	i3 = m.G22
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ff, i4)
	a = m.M
	if i5 == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	fg = Fn269(m, b0)
	a = m.M
	if fg == 0 {
		goto ba
	}
	U = fg
	goto aO
cc:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fh {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fh + 1
cZ:
	fi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fi + 1
c0:
	fj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fj {
		goto bb
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fk
	if fk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	aB = b1
	V = b2
	fl = 3
	fm = b + 32
	goto cd
ce:
	ft = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ft {
		s = a1
		t = c
		u = i
		goto b
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fu
	if fu != 0 {
		s = a1
		t = c
		u = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	s = a1
	t = c
	u = i
	goto b
cp:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fJ {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fJ + 1
c1:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aF != 0 {
		goto c2
	}
	b6 = 0
bc:
	D = b6
	E = b5
	b7 = C
	goto cq
c2:
	fK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fK {
		b6 = aF
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fK + 1
	b6 = aF
	goto bc
W:
	gl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = b7
	if a9 == 0 {
		goto X
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gm {
		goto X
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gn
	if gn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	if E == 0 {
		goto Y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto Y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if D == 0 {
		goto Z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gt {
		goto aa
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gu
	if gu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gv
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == gv {
		goto ab
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto ab
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx
	if gx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gy
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == gy {
		goto ac
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gz {
		goto ac
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gA
	if gA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ac:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gB
	bd = 675
	if aa == gB {
		d = c
		e = i
		f = bd
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gC {
		d = c
		e = i
		f = bd
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gD
	if gD != 0 {
		d = c
		e = i
		f = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = c
	e = i
	f = bd
	goto a
G:
	aa = 0
	goto W
cr:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto c3
	}
	je = m.G22
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, fO, jf)
	a = m.M
	if jg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fP = Fn269(m, b8)
	a = m.M
	if fP == 0 {
		goto G
	}
	p = fP
	goto aV
cs:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto c4
	}
	jj = m.G22
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, fS, jk)
	a = m.M
	if jl == 0 {
		aa = p
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fT = Fn269(m, b9)
	a = m.M
	if fT == 0 {
		aa = p
		goto W
	}
	X = fT
	goto aW
ct:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fU {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fU + 1
c5:
	fV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fV {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fV + 1
c6:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto bd
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	aI = ca
	Y = cb
	fY = b + 32
	fZ = 3
	goto cu
bo:
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gL
	if gL != 0 {
		d = ad
		e = 0
		f = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
	e = 0
	f = ae
	goto a
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 40741
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27635
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 6745
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+124861, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn1491(m, gp+40565, 633, gp+4270)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 40741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27635
	is = m.G15
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+124861, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn1491(m, fX+40565, 643, fX+4270)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[21])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn1538(m, b0, b+64, be, b+140, gv+40741)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn1539(m, l3, b+64, b+96, l2, as, gy+40741, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[22])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[22])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 7219
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[23])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[24])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G12
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn1483(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[25])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 644
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn1491(m, fh+40565, e9, fh+4270)
	a = m.M
	Fn1546(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G18
	if l == im {
		goto ar
	}
	in = m.G17
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G18
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1547(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[25])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 645
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[26])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[27])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[28])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G12
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[29])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 650
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G18
	if k == hb {
		goto aC
	}
	hc = m.G17
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G18
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 644
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 650
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 655
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[30])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G12
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 652
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[27])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[32])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn1493(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G15
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+62604)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 650
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G12
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 645
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G16
	bG = Fn1483(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G16
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G22
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 652
	goto e
aQ:
	bK = Fn1493(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 652
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[33])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 655
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G14
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12782)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G20
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+51519)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12782)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G20
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+51519)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 66530
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27635
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 6745
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+124861, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn1491(m, gp+66358, 706, gp+4270)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 66530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27635
	is = m.G15
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+124861, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn1491(m, fX+66358, 716, fX+4270)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[21])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn1538(m, b0, b+64, be, b+140, gv+66530)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn1539(m, l3, b+64, b+96, l2, as, gy+66530, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[22])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[22])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 7219
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[23])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[24])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G12
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn1483(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[25])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 717
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn1491(m, fh+66358, e9, fh+4270)
	a = m.M
	Fn1546(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G18
	if l == im {
		goto ar
	}
	in = m.G17
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G18
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1547(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[25])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 718
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[35])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[27])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[28])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G12
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[29])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 723
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G18
	if k == hb {
		goto aC
	}
	hc = m.G17
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G18
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 717
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 723
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 728
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[30])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G12
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 725
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[27])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn1493(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G15
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+62604)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 723
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G12
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 718
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G16
	bG = Fn1483(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G16
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G22
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 725
	goto e
aQ:
	bK = Fn1493(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 725
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[33])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 728
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G14
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12782)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G20
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+51519)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12782)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G20
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+51519)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn1578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 40362
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27635
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 6745
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+124861, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn1491(m, gp+40170, 731, gp+4270)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 40362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27635
	is = m.G15
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+124861, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn1491(m, fX+40170, 741, fX+4270)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[21])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn1538(m, b0, b+64, be, b+140, gv+40362)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn1539(m, l3, b+64, b+96, l2, as, gy+40362, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[22])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[22])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 7219
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[23])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[24])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G12
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn1483(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[25])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 742
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn1491(m, fh+40170, e9, fh+4270)
	a = m.M
	Fn1546(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G18
	if l == im {
		goto ar
	}
	in = m.G17
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G18
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1547(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[25])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 743
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[37])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[27])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[28])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G12
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[29])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 748
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G18
	if k == hb {
		goto aC
	}
	hc = m.G17
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G18
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 742
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 748
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 753
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[30])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G12
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 750
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[27])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[38])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn1493(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G15
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+62604)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 748
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G12
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 743
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G16
	bG = Fn1483(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G16
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G22
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 750
	goto e
aQ:
	bK = Fn1493(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 750
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[33])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 753
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G14
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12782)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G20
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+51519)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12782)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G20
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+51519)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, gd, b, bW, a9, ba, bX, bb, bY, bc, bZ, bd, ge, gf, b0, gg int32
	var b1, gh, b2, ay, gi, be, gj, az, b3, bf, bg, b4, bh, b5, gk, b6 int32
	var gl, b7, ah, gm, b8, b9, gn, gp, gq, u, ai, bi, bj, ca, gr, bk int32
	var gs, aj, cb, cc, gt, gu, gv, bl, bm, cd, w, gw, gx, aA, bn, ce int32
	var cf, cg, ch, P, ak, ci, cj, ck, al, cl, cm, cn, co, cp, cq, cr int32
	var bo, cs, gy, bp, gz, am, ct, cu, gA, gB, gC, cv, v, gD, gE, aB int32
	var bq, cw, cx, cy, cz, cA, an, cB, cC, gF, gG, cD, gH, aC, cE, cF int32
	var cG, cH, cI, x, gI, cJ, cK, C, gJ, cL, cM, gK, gL, cN, c, cO int32
	var gM, cP, cQ, D, cR, cS, cT, aD, gN, E, cU, gO, aE, aF, cV, cW int32
	var cX, cY, ao, Q, cZ, c0, br, h, c1, c2, c3, c4, c5, c6, c7, bs int32
	var aG, gP, bt, F, gQ, c8, bu, c9, bv, da, gR, G, i, j, bw, gS int32
	var db, aH, bx, gT, gU, gV, dc, dd, gW, gX, r, by, gY, de, df, H int32
	var gZ, dg, dh, di, d, g0, dj, dk, I, dl, dm, dn, aI, g1, J, do int32
	var g2, aJ, bz, dp, dq, dr, ds, ap, dt, R, du, bA, k, dv, dw, dx int32
	var dy, dz, dA, dB, aK, g3, bB, K, g4, dC, bC, dD, bD, dE, g5, L int32
	var s, t, bE, dF, g6, bF, g7, aq, dG, dH, g8, g9, ha, bG, y, hb int32
	var hc, S, T, dI, dJ, bH, bI, dK, dL, N, aL, z, aM, dM, ar, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, hd, d1, he int32
	var d2, hf, aN, d3, d4, aO, d5, d6, d7, bJ, bK, bL, U, hg, d8, hh int32
	var hi, hj, d9, hk, hl, hm, hn, o, ea, eb, ec, ed, ho, hp, hq, hr int32
	var hs, bM, ee, ef, ht, bN, eg, aP, eh, ei, ej, ek, el, em, hu, hv int32
	var en, hw, hx, hy, hz, V, eo, ep, eq, er, hA, hB, bO, es, et, bP int32
	var eu, ev, ew, ex, ey, ez, hC, eA, hD, eB, hE, hF, hG, l, aQ, eC int32
	var eD, n, aR, eE, eF, aS, eG, eH, eI, W, X, Y, Z, hH, eJ, hI int32
	var hJ, hK, eK, hL, hM, hN, hO, p, eL, eM, eN, eO, hP, hQ, hR, hS int32
	var hT, bQ, eP, eQ, hU, bR, eR, aT, eS, eT, eU, eV, aU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, aV, e7, e8, e9, fa, fb, fc, fd int32
	var hV, hW, fe, hX, hY, hZ, h0, aa, ff, fg, fh, fi, fj, fk, h1, h2 int32
	var fl, fm, q, h3, h4, h5, h6, fn, fo, fp, fq, h7, bS, h8, as, fr int32
	var fs, h9, ia, ib, bT, A, ic, ft, id, fu, ie, ig, ab, fv, ih, ii int32
	var ac, ad, fw, fx, bU, bV, fy, fz, B, O, aW, aX, fA, at, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, e, f, g, aY, fO int32
	var fP, au, av, aw, aZ, fQ, fR, a0, fS, fT, fU, ae, af, ag, fV, fW int32
	var fX, fY, a1, fZ, f0, a2, f1, f2, a3, f3, f4, f5, a4, ij, ik, il int32
	var a5, f6, f7, a6, f8, f9, a7, ga, gb, gc, ax int32
	var im, in int64
	_, _, _ = gm, gq, il
	a8 = 0
	gd = m.G0
	b = gd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bW = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == a8 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto k
	}
	if a9 == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 65533
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27635
	gm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	b8 = ah + 6745
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	if l2 < 2 {
		goto a1
	}
	b9 = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, ah+124861, b)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto l
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ga {
		goto m
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gb
	if gb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
m:
	gc = m.G1
	Fn3457(m, gc+65520, 1337, gc+4472)
	a = m.M
	ax = 0
h:
	m.G0 = b + 112
	return ax
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 65533
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 27635
	ij = m.G15
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, a4+124861, b+32)
	a = m.M
	goto k
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
	bk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bk, gs)
	a = m.M
	if aj == bj {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	w = aj
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G12
	if gw == gx {
		goto a6
	}
	P = 0
	ak = w
	ci = b + 68
	cj = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ck = 0
	al = Fn3468(m, ak, ci, cj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if P == ck {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if al != 0 {
		goto a8
	}
	e = 1338
	f = cp
	g = 0
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		au = e
		av = f
		aw = g
		goto i
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	au = e
	av = f
	aw = g
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto o
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto p
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fS {
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fT
	if fT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	fU = m.G1
	Fn3457(m, fU+65520, au, fU+4472)
	a = m.M
	ae = 0
	af = av
	ag = aw
ae:
	if ag == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a2 == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 == 0 {
		ax = ae
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f3 {
		ax = ae
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f4
	if f4 != 0 {
		ax = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = ae
	goto h
Y:
	switch l2 + -2 {
	case 0:
		bf = a8
		goto af
	case 1:
		goto a9
	default:
		goto aY
	}
Z:
	bd = 0
	ge = m.G1
	gf = Fn3584(m, l3, l1+l2<<2, b+64, bd, b+88, l2, a9, ge+65533, bd)
	a = m.M
	if gf < bd {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		ay = b0
		goto ba
	}
	gg = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b1 {
		goto bb
	}
	gh = m.G17
	*(*int32)(unsafe.Add(a, uint32(gh))) = b1 + 1
bb:
	b2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	ay = b2
ba:
	if 1 < uint32(l2) {
		u = ay
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gi == 0 {
		f5 = l2
		goto ac
	}
	be = l2 + 1
	if be == 2 {
		u = ay
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+88+be<<2)))
	if gj == 0 {
		f5 = be
		goto ac
	}
	u = ay
	goto e
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	goto aa
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto ab
af:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b4 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	if bf != 0 {
		u = bf
		goto e
	}
	gk = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < b6 {
		goto bh
	}
	gl = m.G17
	*(*int32)(unsafe.Add(a, uint32(gl))) = b6 + 1
bh:
	b7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	u = b7
	goto e
a9:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	bf = az
	goto af
aZ:
	b8 = ah + 7219
	goto a0
a1:
	b9 = 2
	goto a2
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ag
	}
	gt = m.G22
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cc, gu)
	a = m.M
	if gv != 0 {
		goto bj
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	e = 1338
	f = bl
	g = bl
	goto a
ag:
	bm = Fn3476(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		w = bm
		goto a5
	}
	cd = 0
	e = 1338
	f = cd
	g = cd
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a6:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ce + 1
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto ah
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = bn
	ak = aA
	ci = b + 64
	cj = 3
	goto a7
a8:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	cs = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[41])))
	bp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[43])))
	gz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bp, gz)
	a = m.M
	if am == bo {
		goto bm
	}
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		v = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ct + 1
	v = am
aj:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gE = m.G12
	if gD == gE {
		goto bn
	}
	cA = 0
	an = v
	cB = b + 68
	cC = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	cD = 0
	gH = Fn3468(m, an, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == cD {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x != 0 {
		goto bp
	}
	au = 1339
	av = 0
	aw = cG
	goto i
j:
	fN = 0
	e = 1339
	f = fN
	g = fN
	goto a
bm:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bq
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cu, gB)
	a = m.M
	if gC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cv = Fn3476(m, bp)
	a = m.M
	if cv == 0 {
		goto j
	}
	v = cv
	goto aj
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bs:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	cA = aB
	an = bq
	cB = b + 64
	cC = 3
	goto bo
bp:
	gI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[45])))
	C = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if C == 0 {
		goto bt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+136))
	if cL != 0 {
		goto bu
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		c = C
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cM + 1
	c = C
am:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	gM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[46])))
	D = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if D == cO {
		goto bv
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+136))
	if cS != 0 {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = D
	cU = cR
by:
	gO = m.G12
	if cU == gO {
		goto bz
	}
	ao = E
	Q = 0
	cZ = b + 68
	c0 = -2147483648
bA:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	h = Fn3468(m, ao, cZ, c0, br)
	a = m.M
	if Q == br {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if h == c5 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	bs = b + 68
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bt = gP
bB:
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	if F == 0 {
		goto bC
	}
	gQ = m.G5
	if F != gQ {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if c8 != 0 {
		bt = c8
		goto bB
	}
	bu = 0
	G = bu
	i = bu
	j = bu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bw = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gS
	db = b + 68
	aH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[48])))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[49])))
	if bx != gT {
		goto bF
	}
	dc = 24
bG:
	dd = *(*int32)(unsafe.Add(a, uint32(aH+dc)))
	if dd == 0 {
		goto ap
	}
	gW = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, db, -2147483646, 0)
	a = m.M
	r = gW
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == by {
		n = by
		goto f
	}
	gY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[45])))
	H = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if H == 0 {
		goto bI
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gZ)+136))
	if dg != 0 {
		goto bJ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		d = H
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dh + 1
	d = H
aq:
	g0 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[46])))
	I = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if I == 0 {
		goto bK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = I
	do = dl
bN:
	g2 = m.G12
	if do == g2 {
		goto bO
	}
	ap = J
	dt = bs
	R = 0
	du = -2147483648
bP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	k = Fn3468(m, ap, dt, du, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if R == bA {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	if k == dz {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bB = g3
bQ:
	K = *(*int32)(unsafe.Add(a, uint32(bB)))
	if K == 0 {
		goto bR
	}
	g4 = m.G5
	if K != g4 {
		goto bS
	}
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dC != 0 {
		bB = dC
		goto bQ
	}
	bC = 0
	L = bC
	s = bC
	t = bC
bT:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	dF = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[41])))
	bF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[50])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bF, g7)
	a = m.M
	if aq == bE {
		goto bU
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	y = aq
bW:
	hb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hc = m.G12
	if hb == hc {
		goto bX
	}
	N = y
	aL = bs
	z = 0
	aM = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	dM = 0
	ar = Fn3468(m, N, aL, aM, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if z == dM {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	if ar == dR {
		goto bY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	if s == dU {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	hd = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[51])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if d2 != 0 {
		goto bZ
	}
	hf = m.Env.PyObject_Call(m, d, d1, int32(0))
	a = m.M
	V = hf
av:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aw
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ep
	if ep != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if V == 0 {
		l = k
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eu {
		goto F
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	if ev != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto G
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ey {
		goto H
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	hC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[51])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hD)+64))
	if eB != 0 {
		goto b0
	}
	hE = m.Env.PyObject_Call(m, c, eA, int32(0))
	a = m.M
	aa = hE
ax:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	if aa != 0 {
		goto b1
	}
	e = 1339
	f = k
	g = h
	goto a
bu:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, C, x, cJ)
	a = m.M
	if cN == 0 {
		goto j
	}
	c = cN
	goto am
bt:
	gK = m.G4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetObject(m, gL, cK)
	a = m.M
	goto j
c:
	h3 = m.G18
	if u == h3 {
		goto az
	}
	h4 = m.G17
	if u == h4 {
		goto az
	}
	h5 = m.G5
	if u != h5 {
		goto b2
	}
az:
	h6 = m.G18
	fo = base.B2i32(u == h6)
b3:
	if fo == 0 {
		goto b4
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[41])))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[52])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bS, h8)
	a = m.M
	if as == fp {
		goto b5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	A = as
b7:
	ic = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[53])))
	id = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if fu == 0 {
		goto b8
	}
	ie = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, ai, ft)
	a = m.M
	ab = ie
b9:
	fv = 1343
	if ab == 0 {
		e = fv
		f = q
		g = h
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G12
	if ih == ii {
		goto ca
	}
	B = 0
	O = A
	aW = -2147483646
	aX = bs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fA = 0
	at = Fn3468(m, O, aX, aW, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	if B == fA {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto J
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fC
	if fC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if at == fH {
		e = fv
		f = q
		g = h
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fI {
		goto aC
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fJ
	if fJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
b4:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		ae = fK
		af = q
		ag = h
		goto ae
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	ae = fM
	af = q
	ag = h
	goto ae
w:
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aD
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	e = 1339
	f = 0
	g = 0
	goto a
bv:
	h1 = m.G4
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetObject(m, h2, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto w
bw:
	aD = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, D, x, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	if aD == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	E = aD
	cU = gN
	goto by
bz:
	aE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV + 1
cb:
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto aE
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	ao = aF
	Q = aE
	cZ = b + 64
	c0 = 1
	goto bA
bD:
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
cd:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < da {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = da + 1
ce:
	gR = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = gR
	j = bv
	goto bE
ap:
	gX = m.Env.PyObject_VectorcallDict(m, aH, db, int32(-2147483646), int32(0))
	a = m.M
	r = gX
	goto bH
bF:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+85)))
	if gU&8 == 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	dc = gV
	goto bG
aF:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	q = fj
	goto c
b0:
	hV = m.G1
	hW = m.Env.Py_EnterRecursiveCall(m, hV+12782)
	a = m.M
	if hW != 0 {
		goto aG
	}
	fe = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fe != 0 {
		aa = fe
		goto ax
	}
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto aG
	}
	hY = m.G1
	hZ = m.G20
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+51519)
	a = m.M
aG:
	aa = 0
	goto ax
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
L:
	eI = m.G1
	Fn3457(m, eI+65520, 1340, eI+4472)
	a = m.M
	Fn3458(m, aG, b+100, b+108, b+104)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Z == 0 {
		goto M
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if eJ != 0 {
		goto cf
	}
	hI = m.Env.PyObject_Call(m, c, Z, int32(0))
	a = m.M
	p = hI
aH:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	if p == 0 {
		goto M
	}
	hP = m.G18
	if p == hP {
		goto aK
	}
	hQ = m.G17
	if p == hQ {
		goto aK
	}
	hR = m.G5
	if p != hR {
		goto cg
	}
aK:
	hS = m.G18
	bQ = base.B2i32(p == hS)
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aL
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if bQ < 0 {
		goto M
	}
	if bQ != 0 {
		goto ci
	}
	hU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3496(m, hU, W, X, Y)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
M:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = G
	if aT == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = 1339
	if i == 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		e = aU
		f = n
		g = h
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aU
	f = n
	g = h
	goto a
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		n = l
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		n = l
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD
	if eD != 0 {
		n = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	n = l
	goto f
aM:
	l = 0
	goto b
bI:
	hF = m.G4
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetObject(m, hG, df)
	a = m.M
	goto aM
bJ:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, H, r, de)
	a = m.M
	if di == 0 {
		goto aM
	}
	d = di
	goto aq
cj:
	Fn3438(m, bJ)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn3438(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn3438(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	Fn3459(m, aK, s, L, t)
	a = m.M
	goto E
y:
	bO = 0
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		l = bO
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		l = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bO
	goto b
bK:
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetObject(m, hB, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto y
bL:
	aI = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, I, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == 0 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = aI
	do = g1
	goto bN
bO:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
ck:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto aN
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	ap = aJ
	dt = b + 64
	R = bz
	du = 1
	goto bP
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dD + 1
cm:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dE + 1
cn:
	g5 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	s = bD
	t = g5
	goto bT
bZ:
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+12782)
	a = m.M
	if hv != 0 {
		goto aO
	}
	en = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, d, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if en != 0 {
		V = en
		goto av
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto aO
	}
	hx = m.G1
	hy = m.G20
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+51519)
	a = m.M
aO:
	V = 0
	goto av
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto P
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	d7 = m.G1
	Fn3457(m, d7+65520, 1341, d7+4472)
	a = m.M
	Fn3458(m, aK, b+104, b+108, b+100)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == 0 {
		goto Q
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	if d8 != 0 {
		goto co
	}
	hh = m.Env.PyObject_Call(m, d, U, int32(0))
	a = m.M
	o = hh
aP:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto aQ
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aR
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	if o == 0 {
		goto Q
	}
	ho = m.G18
	if o == ho {
		goto aS
	}
	hp = m.G17
	if o == hp {
		goto aS
	}
	hq = m.G5
	if o != hq {
		goto cp
	}
aS:
	hr = m.G18
	bM = base.B2i32(o == hr)
cq:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aT
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	if bM < 0 {
		goto Q
	}
	if bM != 0 {
		goto cj
	}
	ht = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3496(m, ht, bJ, bK, bL)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
Q:
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = L
	if aP == 0 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto R
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	if t == 0 {
		l = k
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		l = k
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = k
	goto b
bU:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto cr
	}
	g8 = m.G22
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dH, g9)
	a = m.M
	if ha == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	bG = Fn3476(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	if bG == 0 {
		goto d
	}
	y = bG
	goto bW
bX:
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dI {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dI + 1
cs:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bH = 3
	bI = b + 64
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = T
	aL = bI
	z = S
	aM = bH
	goto z
bY:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
co:
	hi = m.G1
	hj = m.Env.Py_EnterRecursiveCall(m, hi+12782)
	a = m.M
	if hj != 0 {
		goto aU
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto aP
	}
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk != 0 {
		goto aU
	}
	hl = m.G1
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+51519)
	a = m.M
aU:
	o = 0
	goto aP
cp:
	hs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bM = hs
	goto cq
ci:
	if W == 0 {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	if X == e0 {
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e3
	if Y == e3 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = G
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	if aV == e7 {
		goto W
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e8 {
		goto W
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e9
	if e9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if i == 0 {
		q = n
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		q = n
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd == 0 {
		fj = n
		fk = i
		goto aF
	}
	q = n
	goto c
cf:
	hJ = m.G1
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+12782)
	a = m.M
	if hK != 0 {
		goto aV
	}
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eK != 0 {
		p = eK
		goto aH
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto aV
	}
	hM = m.G1
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+51519)
	a = m.M
aV:
	p = 0
	goto aH
cg:
	hT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bQ = hT
	goto ch
b1:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		q = k
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		q = k
		goto c
	}
	fj = k
	fk = aa
	goto aF
b2:
	fn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto b3
	}
	e = 1342
	f = q
	g = h
	goto a
b5:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, fs, ia)
	a = m.M
	if ib != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
cv:
	e = 1343
	f = q
	g = h
	goto a
aW:
	bT = Fn3476(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if bT != 0 {
		A = bT
		goto b7
	}
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
b8:
	ig = m.Env.PyObject_GetAttr(m, ai, ft)
	a = m.M
	ab = ig
	goto b9
ca:
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw + 1
cw:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fx + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	bU = 3
	bV = b + 64
	fy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fy {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fz
	if fz != 0 {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = ac
	O = ad
	aW = bU
	aX = bV
	goto I
}
func Fn4292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, aI, c5, R, aJ, ah, aK, ai, aL, c6, c7, aj, aM, ak, aN int32
	var S, c8, c9, da, db, dc, aO, al, am, aP, dd, aQ, aR, an, v, w int32
	var de, df, dg, dh, aS, di, dj, c, dk, dl, dm, dn, e, do, aT, dp int32
	var aU, dq, dr, i, x, T, ds, aV, dt, aW, du, dv, j, aX, aY, dw int32
	var U, dx, dy, dz, aZ, k, a0, a1, a2, dA, dB, dC, a3, C, a4, a5 int32
	var dD, dE, ao, ap, a6, a7, a8, a9, ba, bb, aq, D, E, bc, bd, be int32
	var bf, bg, ar, bh, bi, bj, dF, bk, dG, bl, dH, dI, s, dJ, dK, bm int32
	var bn, bo, bp, bq, dL, as, dM, F, br, bs, dN, dO, dP, bt, l, bu int32
	var dQ, at, dR, G, bv, bw, dS, dT, dU, bx, h, dV, by, dW, bz, dX int32
	var dY, y, H, dZ, d0, au, av, bA, bB, bC, bD, I, z, bE, bF, d1 int32
	var d2, n, bG, bH, bI, bJ, bK, bL, J, bM, K, bN, bO, bP, bQ, d3 int32
	var d4, V, bR, bS, bT, bU, bV, bW, d5, bX, d6, bY, d7, d8, t, d9 int32
	var ea, bZ, b0, b1, eb, b2, ec, b3, ed, ee, f, b4, b5, b6, ef, eg int32
	var W, b7, aw, b8, b9, ca, cb, cc, cd, eh, ei, X, ce, cf, cg, ch int32
	var ci, cj, ej, ax, ek, L, ck, cl, el, em, en, cm, A, eo, ep, Y int32
	var cn, co, cp, cq, cr, cs, eq, ct, er, cu, es, et, g, cv, cw, cx int32
	var eu, ev, Z, cy, ay, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, N int32
	var O, az, aA, aB, aC, aa, ab, cJ, cK, aD, aE, aF, cL, o, p, q int32
	var r, u, cM, cN, cO, cP, cQ, cR, cS, cT, aG, aH, d, cU, B, ac int32
	var cV, cW, ad, cX, cY, P, ae, ew, ex, ey, af, cZ, c0, ag, c1, c2 int32
	var c3, Q int32
	var ez int64
	_, _ = da, ey
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto u
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 45244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27635
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, S+124861, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	c3 = m.G1
	Fn4121(m, c3+45228, 503, c3+3506)
	a = m.M
	Q = 0
g:
	m.G0 = b + 96
	return Q
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 45244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27635
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ae+124861, b+32)
	a = m.M
	goto e
ae:
	P = v + 2
	goto b
af:
	P = v + 3
	goto b
h:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[56])))
	dl = m.Env.PyObject_HasAttrWithError(m, c, dk)
	a = m.M
	switch dl + 1 {
	case 0:
		d = 507
		goto a
	case 1:
		goto ag
	default:
	}
	dF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[57])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bl == 0 {
		goto ah
	}
	dH = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	s = dH
ai:
	if s != 0 {
		goto aj
	}
	d = 510
a:
	cU = m.G1
	Fn4121(m, cU+45228, d, cU+3506)
	a = m.M
	B = 0
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		Q = B
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		Q = B
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		Q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	Q = B
	goto g
x:
	aO = (2 - l2) & 3
	if aO == 0 {
		an = l2
		goto ak
	}
	al = l2
	am = b + 64 + l2<<2
	aP = aO
al:
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if dd == 0 {
		P = al
		goto b
	}
	aQ = al + 1
	aR = aP + -1
	if aR != 0 {
		al = aQ
		am = am + 4
		aP = aR
		goto al
	}
	an = aQ
ak:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = an
	w = b + 64 + an<<2
am:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if de == 0 {
		P = v
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if df != 0 {
		goto an
	}
	P = v + 1
	goto b
ab:
	db = m.G1
	dc = Fn4214(m, l3, aJ, b+80, b+64, l2, R, db+45244)
	a = m.M
	if dc < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c6 = m.G1
	c7 = Fn4214(m, l3, aJ, b+80, b+64, l2, R, c6+45244)
	a = m.M
	if c7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto v
an:
	dg = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dg == 0 {
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dh == 0 {
		goto af
	}
	aS = v + 4
	if aS != 2 {
		v = aS
		w = w + 16
		goto am
	}
	goto h
l:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aG
	goto a
c:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if q == 0 {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if p == 0 {
		d = o
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		d = o
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		d = o
		goto a
	}
	aG = o
	aH = p
	goto l
o:
	cL = 0
	o = aD
	p = aE
	q = cL
	r = cL
	u = aF
	goto c
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		d = aa
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK == 0 {
		aG = aa
		aH = ab
		goto l
	}
	d = aa
	goto a
A:
	aD = 511
	aE = 0
	aF = c
	goto o
p:
	o = az
	p = aA
	q = 0
	r = aB
	u = aC
	goto c
ag:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[58])))
	e = Fn4118(m, dn)
	a = m.M
	if e == 0 {
		d = 508
		goto a
	}
	do = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[59])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if aU == 0 {
		goto as
	}
	dq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	i = dq
at:
	x = 0
	T = 509
	if i == x {
		aD = T
		aE = x
		aF = e
		goto o
	}
	ds = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[60])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aW == 0 {
		goto au
	}
	du = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	j = du
av:
	if j != 0 {
		goto aw
	}
	o = T
	p = x
	q = i
	r = 0
	u = e
	goto c
as:
	dr = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	i = dr
	goto at
au:
	dv = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	j = dv
	goto av
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	dw = m.G1
	U = m.Env.PyObject_Str(m, j)
	a = m.M
	if U == 0 {
		az = T
		aA = x
		aB = j
		aC = e
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[61])))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dz = m.G27
	if dy == dz {
		k = U
		goto ax
	}
	aZ = Fn4257(m, U, dx)
	a = m.M
	if aZ == 0 {
		az = T
		aA = x
		aB = j
		aC = e
		goto p
	}
	k = aZ
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a2 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	C = Fn4261(m, b+80, 3, dC+48, a3<<25>>31+int32(uint32(a3)>>2)&7)
	a = m.M
	if C == 0 {
		o = 508
		p = x
		q = k
		r = 0
		u = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = m.G12
	if dD == dE {
		goto ay
	}
	ba = -2147483647
	bb = b + 76
	aq = 0
	D = e
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn4130(m, D, bb, ba)
	a = m.M
	Fn4106(m, aq)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bg = 508
	if E == 0 {
		d = bg
		goto a
	}
	ar = 0
	Fn4169(m, E, ar, ar, ar)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		d = bg
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	bj = 508
	if bi == 0 {
		aG = bj
		aH = E
		goto l
	}
	d = bj
	goto a
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	ba = 2
	bb = b + 72
	aq = ap
	D = ao
	goto az
ah:
	dI = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	s = dI
	goto ai
aj:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[64])))
	bm = Fn4293(m, s, dK)
	a = m.M
	if !(0 <= bm) {
		aa = 510
		ab = s
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if bm == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aC:
	bq = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[65])))
	as = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[66])))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dL, as, dM)
	a = m.M
	if F == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		l = F
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
	l = F
I:
	bu = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65])))
	at = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[67])))
	dR = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, at, dR)
	a = m.M
	if G == 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		h = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + 1
	h = G
J:
	dV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[57])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bz == 0 {
		goto aF
	}
	dX = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	y = dX
aG:
	H = 511
	if y != 0 {
		goto aH
	}
	o = H
	p = h
	q = 0
	r = l
	u = c
	goto c
d:
	az = N
	aA = O
	aB = l
	aC = c
	goto p
K:
	N = 511
	O = 0
	goto d
L:
	aD = 515
	aE = 0
	aF = c
	goto o
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		N = H
		O = J
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		N = H
		O = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	N = H
	O = J
	goto d
i:
	d5 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[57])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bY == 0 {
		goto aJ
	}
	d7 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	t = d7
aK:
	if t != 0 {
		goto aL
	}
	d = 512
	goto a
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aM
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bs, dO)
	a = m.M
	if dP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bt = Fn4134(m, as)
	a = m.M
	if bt == 0 {
		goto A
	}
	l = bt
	goto I
aE:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aN
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bw, dT)
	a = m.M
	if dU == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bx = Fn4134(m, at)
	a = m.M
	if bx == 0 {
		goto K
	}
	h = bx
	goto J
aF:
	dY = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	y = dY
	goto aG
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G12
	if dZ == d0 {
		goto aO
	}
	I = h
	z = 0
	bE = b + 84
	bF = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	n = Fn4130(m, I, bE, bF)
	a = m.M
	if z == 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	J = 0
	if n == J {
		N = H
		O = J
		goto d
	}
	bM = 0
	K = Fn4233(m, l, n, bM)
	a = m.M
	if K == bM {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	V = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	if V != 0 {
		goto aQ
	}
	d = 511
	goto a
aO:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	I = au
	z = av
	bE = b + 80
	bF = 3
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
aJ:
	d8 = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	t = d8
	goto aK
aL:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[70])))
	bZ = Fn4293(m, t, ea)
	a = m.M
	if !(0 <= bZ) {
		aa = 512
		ab = t
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if bZ == 0 {
		goto r
	}
	eb = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[71])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if b3 == 0 {
		goto aT
	}
	ed = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	f = ed
aU:
	b4 = 513
	if f == 0 {
		d = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aV:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	W = m.Env.PyObject_VectorcallMethod(m, eg, b+80, int32(-2147483647), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto s
	}
	aw = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		b9 = aw
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8
aW:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if W == 0 {
		d = b4
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	X = m.Env.PyObject_VectorcallMethod(m, ei, b+80, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if X != 0 {
		goto aY
	}
	d = 514
	goto a
aT:
	ee = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	f = ee
	goto aU
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aZ:
	cj = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[65])))
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ej, ax, ek)
	a = m.M
	if L == 0 {
		goto a0
	}
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		A = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ck + 1
	A = L
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if Y != 0 {
		goto a1
	}
	d = 515
	goto a
a0:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a2
	}
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cl, em)
	a = m.M
	if en == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cm = Fn4134(m, ax)
	a = m.M
	if cm == 0 {
		goto L
	}
	A = cm
	goto W
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	eq = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[71])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cu == 0 {
		goto a3
	}
	es = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	g = es
a4:
	cv = 516
	if g == 0 {
		d = cv
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cw + 1
a5:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cx
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	Z = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto t
	}
	ay = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		cA = ay
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz
a6:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if Z == 0 {
		d = cv
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		B = cE
		goto w
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	B = cG
	goto w
a3:
	et = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	g = et
	goto a4
}
func Fn8477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i6, c, bO, dX, i7, i8, i9, dY, dZ, i, d0, d1, d2, E, bP, cD int32
	var ja, jb, n, d3, cE, d4, d5, d6, jc, d7, jd, d8, je, jf, x, d9 int32
	var ea, eb, jg, jh, bo, bQ, ec, cF, ed, ee, ef, eg, eh, ei, ji, cG int32
	var jj, bp, ej, ek, jk, jl, jm, el, I, jn, jo, jp, em, en, al, bR int32
	var cH, cI, eo, ep, jq, bq, eq, aO, f, b, y, o, br, s, aP, F int32
	var ag, am, jr, js, jt, cJ, j, er, es, et, ju, eu, jv, ev, jw, jx int32
	var z, ew, ex, ey, jy, jz, k, ez, cK, eA, eB, eC, eD, eE, eF, an int32
	var jA, cL, ao, jB, eG, cM, eH, cN, eI, jC, ap, t, r, eJ, eK, jD int32
	var jE, d, eL, eM, eN, eO, jF, jG, eP, jH, jI, e, eQ, eR, eS, jJ int32
	var jK, jL, jM, jN, cO, eT, jO, jP, jQ, jR, jS, jT, jU, jV, eU, eV int32
	var jW, eW, J, jX, jY, jZ, j0, j1, eX, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, eY, eZ, ke, e0, kf, e1, kg, cP, kh, bs, e2 int32
	var e3, ki, kj, kk, e4, kl, km, kn, ko, u, e5, kp, cQ, kq, bt, e6 int32
	var e7, kr, ks, kt, e8, aQ, ku, kv, cR, cS, e9, fa, fb, fc, bu, fd int32
	var fe, aR, kw, kx, ff, bS, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, cT, fu, fv, aS, fw, fx, l, g, h, bv, ky, aq int32
	var ah, kz, fy, kA, kB, kC, kD, kE, cU, fz, cV, fA, kF, fB, cW, fC int32
	var kG, kH, cX, kI, bT, fD, bU, fE, fF, fG, bV, fH, fI, fJ, fK, fL int32
	var fM, fN, bW, fO, fP, fQ, fR, fS, fT, fU, cY, fV, fW, bw, bx, K int32
	var L, bX, fX, fY, kJ, fZ, kK, f0, kL, kM, v, f1, f2, f3, kN, kO int32
	var f4, f5, bY, kP, f6, A, cZ, f7, f8, N, kQ, kR, f9, aT, kS, c0 int32
	var ga, c1, gb, c2, gc, kT, c3, c4, gd, ge, kU, kV, kW, gf, gg, kX int32
	var kY, ar, gh, gi, gj, kZ, bZ, k0, by, gk, gl, k1, k2, k3, k4, k5 int32
	var k6, gm, gn, gp, k7, k8, k9, la, lb, as, gq, gr, gs, gt, lc, ld int32
	var B, O, c5, G, C, ai, p, P, Q, R, S, gu, b0, gv, gw, gx int32
	var le, c6, lf, bz, gy, gz, lg, lh, li, gA, H, at, lj, gB, lk, gC int32
	var c7, c8, ll, lm, gD, ln, lo, lp, lq, gE, w, gF, gG, gH, gI, gJ int32
	var gK, lr, aU, ls, c9, lt, gL, lu, da, lv, lw, lx, ly, lz, lA, lB int32
	var lC, bA, lD, gM, gN, lE, lF, lG, lH, gO, gP, lI, gQ, D, au, db int32
	var gR, gS, lJ, gT, lK, gU, lL, lM, gV, gW, gX, gY, gZ, g0, dc, b1 int32
	var b2, g1, g2, bB, bC, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, dd, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aV, aJ, hJ, hK, lN int32
	var lO, hL, lP, de, lQ, bD, hM, hN, lR, lS, lT, hO, bE, hP, hQ, q int32
	var hR, lU, df, lV, bF, hS, hT, hU, lW, lX, lY, dg, lZ, dh, bG, hV int32
	var l3, hW, l4, hX, l5, l6, hY, hZ, h0, l7, h1, aj, ak, l8, l9, di int32
	var h2, ma, b3, dj, h3, mb, b4, h4, h5, h6, h7, mc, aK, h8, h9, ia int32
	var aW, ib, aX, md, me, mf, aL, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, aY, ci, cj, ic, id, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, ie, ig, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, bH, a7, a8, a9, ba, bb, ih, bc, bd, be, bI, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var dz, iC, iD, iE, iF, iG, iH, mg, dA, dB, dC, dD, dE, dF, dG, cz int32
	var dH, dI, dJ, dK, dL, dM, cA, iI, dN, dO, bf, dP, dQ, dR, bg, dS int32
	var dT, dU, dV, dW, bh, iJ, iK, iL, iM, iN, iO, cB, cC, iP, bJ, bK int32
	var bL, bM, bN, bi, bj, bk, bl, bm, bn, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, aM, aN int32
	_, _, _ = ka, k6, lb
	i6 = m.G0
	c = i6 - 48
	m.G0 = c
	if l2 == 0 {
		goto Z
	}
	bO = 0
	dX = m.Env.PyDict_Size(m, l2)
	a = m.M
	if dX < bO {
		aM = c
		aN = bO
		goto c
	}
	if dX == 0 {
		goto Z
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if i8&4 != 0 {
		goto a6
	}
	i9 = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if i9 == 0 {
		aM = c
		aN = bO
		goto c
	}
a6:
	dY = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if dY == 0 {
		aM = c
		aN = bO
		goto c
	}
	i = dY
a7:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d0 + 1
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	d2 = 0
	switch d1 + 1 {
	case 0:
		cB = 761
		cC = d2
		goto p
	default:
	case 2:
		goto a9
	}
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR != 0 {
		goto ba
	}
	cB = 776
	cC = 0
p:
	iP = m.G1
	Fn8325(m, iP+18951, cB, iP+2515)
	a = m.M
	bJ = 0
	bK = l1
	bL = c
	bM = d2
	bN = i
	bi = cC
	bj = bJ
	bk = bJ
	bl = bJ
	bm = bJ
	bn = bJ
aa:
	if bi == 0 {
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iQ {
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iR
	if iR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
q:
	if bj == 0 {
		goto r
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iS {
		goto r
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iT
	if iT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	if bk == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bm == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	if bn == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	i2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i2 {
		goto ab
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = i3
	if i3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	i4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i4 {
		aM = bL
		aN = bM
		goto c
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i5
	if i5 != 0 {
		aM = bL
		aN = bM
		goto c
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	aM = bL
	aN = bM
c:
	m.G0 = aM + 48
	return aN
Z:
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ != 0 {
		i = dZ
		goto a7
	}
	aM = c
	aN = 0
	goto c
w:
	if bh == 0 {
		goto x
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iJ {
		goto x
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iK
	if iK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	if bf == 0 {
		goto y
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iL {
		goto y
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iM
	if iM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	if bg == 0 {
		goto z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iN {
		goto z
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iO
	if iO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	bK = dN
	bL = dO
	bM = dR
	bN = dP
	bi = dQ
	bj = dS
	bk = dT
	bl = dU
	bm = dV
	bn = dW
	goto aa
A:
	if 1073741823 < cA {
		goto ac
	}
	iI = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI
	if iI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ac:
	dN = dA
	dO = dC
	bf = dE
	dP = dF
	dQ = dG
	dR = dD
	bg = dH
	dS = dI
	dT = dJ
	dU = dM
	dV = dL
	dW = dK
	bh = dB
	goto w
ad:
	mg = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = iw
	dB = ix
	dC = iy
	dD = 0
	dE = iz
	dF = iA
	dG = iB
	cz = dz
	dH = iC
	dI = iD
	dJ = iE
	dK = iF
	dL = iG
	dM = iH
	cA = mg
	goto A
ae:
	iu = m.G1
	Fn8325(m, iu+18951, il, iu+2515)
	a = m.M
	iv = 0
	iw = ii
	ix = ij
	iy = ik
	iz = iv
	iA = im
	iB = in
	dz = io
	iC = iv
	iD = ip
	iE = iq
	iF = ir
	iG = is
	iH = it
	goto ad
d:
	bI = 0
	ii = l1
	ij = bc
	ik = c
	il = bd
	im = i
	in = be
	io = n
	ip = bI
	iq = bI
	ir = bI
	is = bI
	it = bI
	goto ae
af:
	bc = 0
	bd = 766
	be = bo
	goto d
ag:
	bc = aJ
	bd = 768
	be = bo
	goto d
f:
	ih = m.G1
	Fn8325(m, ih+18951, bH, ih+2515)
	a = m.M
	if a5 == 0 {
		goto bb
	}
	iw = aZ
	ix = a0
	iy = a1
	iz = a2
	iA = a3
	iB = a4
	dz = a5
	iC = a6
	iD = a7
	iE = a8
	iF = bb
	iG = ba
	iH = a9
	goto ad
ah:
	ie = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ie {
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		a3 = co
		a4 = cp
		a5 = cq
		a6 = cr
		bH = cs
		a7 = ct
		a8 = cu
		a9 = cv
		ba = cw
		bb = cx
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ig
	if ig != 0 {
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		a3 = co
		a4 = cp
		a5 = cq
		a6 = cr
		bH = cs
		a7 = ct
		a8 = cu
		a9 = cv
		ba = cw
		bb = cx
		goto f
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	aZ = ck
	a0 = cl
	a1 = cm
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	bH = cs
	a7 = ct
	a8 = cu
	a9 = cv
	ba = cw
	bb = cx
	goto f
ai:
	if dy == 0 {
		aZ = dk
		a0 = dl
		a1 = dm
		a2 = dn
		a3 = do
		a4 = dp
		a5 = dq
		a6 = dr
		bH = ds
		a7 = dt
		a8 = du
		a9 = dv
		ba = dw
		bb = dx
		goto f
	}
	ck = dk
	cl = dl
	cm = dm
	cn = dn
	co = do
	cp = dp
	cq = dq
	cr = dr
	cs = ds
	ct = dt
	cu = du
	cv = dv
	cw = dw
	cx = dx
	cy = dy
	goto ah
k:
	ic = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ic {
		goto aj
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = id
	if id != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	dk = b5
	dl = ci
	dm = b6
	dn = b7
	do = b8
	dp = b9
	dq = ca
	dr = cb
	ds = cc
	dt = cd
	du = ce
	dv = cf
	dw = cg
	dx = ch
	dy = cj
	goto ai
ak:
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hK
	if hK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[76])))
	if aJ == lO {
		goto bc
	}
	q = aJ
B:
	hR = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[77])))
	df = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[78])))
	lV = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, lU, df, lV)
	a = m.M
	if bF == 0 {
		goto bd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hS < 1073741824 {
		goto be
	}
	if q != bF {
		goto C
	}
D:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h0
	l7 = m.Env.PyDict_Size(m, i)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h1 + 1
bf:
	aj = 0
	ak = h0
bg:
	l8 = m.Env.PyDict_Size(m, i)
	a = m.M
	if l7 != l8 {
		goto bh
	}
	l9 = m.Env.PyDict_Next(m, i, c+40, c+28, c+44)
	a = m.M
	if l9 == 0 {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h2 {
		b3 = di
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h2 + 1
	ma = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = ma
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h3 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h3 {
		b4 = dj
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h3 + 1
	mb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b4 = mb
bk:
	if aj == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if ak == 0 {
		goto F
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h6 {
		goto F
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h7
	if h7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	mc = m.Env.PyObject_SetAttr(m, n, b3, b4)
	a = m.M
	if mc != -1 {
		aj = b3
		ak = b4
		goto bg
	}
	aK = 0
	b5 = l1
	b6 = c
	b7 = b3
	b8 = i
	b9 = aK
	ca = n
	cb = b4
	cc = 773
	cd = aK
	ce = aK
	cf = aK
	cg = aK
	ch = aK
	aY = i
	ci = q
	cj = aK
	goto k
b:
	aV = 0
	if ae != 0 {
		b5 = T
		b6 = U
		b7 = aV
		b8 = V
		b9 = W
		ca = X
		cb = aV
		cc = Y
		cd = Z
		ce = aa
		cf = ab
		cg = ac
		ch = ad
		aY = ae
		ci = aV
		cj = af
		goto k
	}
	dk = T
	dl = aV
	dm = U
	dn = aV
	do = V
	dp = W
	dq = X
	dr = aV
	ds = Y
	dt = Z
	du = aa
	dv = ab
	dw = ac
	dx = ad
	dy = af
	goto ai
am:
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	T = hv
	U = hw
	V = hy
	W = hz
	X = hA
	Y = hB
	Z = hC
	aa = hD
	ab = hE
	ac = hF
	ad = hG
	ae = hH
	af = hI
	goto b
g:
	ht = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ht {
		T = av
		U = aw
		V = ay
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		goto b
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hu
	if hu != 0 {
		T = av
		U = aw
		V = ay
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		goto b
	}
	hv = av
	hw = aw
	hx = ax
	hy = ay
	hz = az
	hA = aA
	hB = aB
	hC = aC
	hD = aD
	hE = aE
	hF = aF
	hG = aG
	hH = aH
	hI = aI
	goto am
an:
	av = hg
	aw = hh
	ax = hi
	ay = hj
	az = hk
	aA = hl
	aB = hm
	aC = hn
	aD = ho
	aE = hp
	aF = hq
	aG = hr
	aH = hs
	aI = 0
	goto g
a9:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bP + 1
	if bP == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bP + 2
ao:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cD
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	n = m.Env.PyObject_VectorcallMethod(m, jb, c+28, int32(-2147483647), cD)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto G
	}
	cE = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		d5 = cE
		goto bl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto G
	}
	d5 = d4
bl:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	if d6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if n == 0 {
		cB = 763
		cC = cD
		goto p
	}
	jc = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[80])))
	jd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if d8 == 0 {
		goto bm
	}
	je = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, n, d7)
	a = m.M
	x = je
bn:
	d9 = 764
	if x != 0 {
		goto bo
	}
	ea = 0
	bc = ea
	bd = d9
	be = ea
	goto d
bm:
	jf = m.Env.PyObject_GetAttr(m, n, d7)
	a = m.M
	x = jf
	goto bn
bo:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	bo = 0
	bQ = m.Env.PyObject_VectorcallMethod(m, jh, c+28, int32(-2147483646), bo)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto H
	}
	cF = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		ee = cF
		goto bq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed
bq:
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bQ == 0 {
		bc = 0
		bd = d9
		be = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eg {
		goto ap
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eh
	if eh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ap:
	ei = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[77])))
	cG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[78])))
	jj = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cG, jj)
	a = m.M
	if bp == 0 {
		goto br
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ej {
		I = bp
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej + 1
	I = bp
aq:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[82])))
	jp = m.Env.PyDict_Pop(m, i, jo, c+28)
	a = m.M
	if jp != 0 {
		goto bs
	}
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = em + 1
bt:
	aJ = I
	goto ak
br:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto bu
	}
	jk = m.G22
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, ek, jl)
	a = m.M
	if jm == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	el = Fn8328(m, cG)
	a = m.M
	if el == 0 {
		goto af
	}
	I = el
	goto aq
bs:
	en = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if en != 0 {
		aJ = en
		goto ak
	}
	al = 0
	hg = l1
	hh = c
	hi = I
	hj = i
	hk = al
	hl = n
	hm = 766
	hn = al
	ho = al
	hp = al
	hq = al
	hr = al
	hs = al
	goto an
ba:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		cB = 777
		cC = bR
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cI {
		ep = cI
		goto bv
	}
	eo = cI + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eo
	ep = eo
bv:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= jq {
		goto bw
	}
	bq = 0
	B = l1
	O = c
	c5 = ep
	G = i
	C = bR
	ai = bq
	p = cH
	P = bq
	Q = bq
	R = bq
	S = bq
bx:
	if 1073741823 < c5 {
		goto ar
	}
	gu = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gu
	if gu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	b0 = Fn8458(m, C, G)
	a = m.M
	if b0 != 0 {
		goto by
	}
	g1 = 813
bz:
	g2 = 0
	aZ = B
	a0 = 0
	a1 = O
	a2 = g2
	a3 = G
	a4 = C
	a5 = ai
	a6 = g2
	bH = g1
	a7 = p
	a8 = P
	a9 = S
	ba = R
	bb = Q
	goto f
as:
	dd = 0
	b5 = g3
	b6 = g4
	b7 = dd
	b8 = g5
	b9 = g6
	ca = g7
	cb = dd
	cc = g8
	cd = g9
	ce = ha
	cf = hb
	cg = hc
	ch = hd
	aY = he
	ci = dd
	cj = hf
	goto k
at:
	g3 = f
	g4 = b
	g5 = y
	g6 = o
	g7 = j
	g8 = 779
	g9 = s
	ha = aP
	hb = am
	hc = ag
	hd = F
	he = f
	hf = ew
	goto as
h:
	av = f
	aw = b
	ax = A
	ay = y
	az = o
	aA = j
	aB = bB
	aC = s
	aD = k
	aE = L
	aF = K
	aG = ar
	aH = f
	aI = bC
	goto g
bw:
	eq = c + 32
	aO = 0
	f = l1
	b = c
	y = i
	o = bR
	br = aO
	s = cH
	aP = aO
	F = aO
	ag = aO
	am = aO
	jr = eq
	js = l1 + 16
	jt = eq
	cJ = aO
bA:
	j = *(*int32)(unsafe.Add(a, uint32(js+cJ<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
bB:
	if br == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	ju = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[80])))
	jv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ev == 0 {
		goto bC
	}
	jw = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	z = jw
bD:
	ew = 0
	if z == ew {
		goto at
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ex {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ex + 1
bE:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	k = m.Env.PyObject_VectorcallMethod(m, jz, b+28, int32(-2147483647), ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto J
	}
	cK = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		eB = cK
		goto bF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA
bF:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if k == 0 {
		goto at
	}
	if aP == 0 {
		goto K
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto K
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	eF = cJ + 1
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cL = jA
bG:
	ao = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ao == 0 {
		goto bH
	}
	jB = m.G5
	if ao != jB {
		goto bI
	}
bH:
	eG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if eG != 0 {
		cL = eG
		goto bG
	}
	cM = 0
	ap = cM
	t = cM
	r = cM
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ + 1
bK:
	eK = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = m.Env.PyObject_VectorcallMethod(m, jE, b+28, int32(-2147483646), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if d != 0 {
		goto bL
	}
	l = 782
	g = am
	h = ag
a:
	bv = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ky = m.G36
	if bv == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ky)))
	if aq != ah {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	bU = bv
bN:
	fE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fE {
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fF
	if fF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	fG = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ap
	if bV == 0 {
		goto M
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fH {
		goto M
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fI
	if fI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto N
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if t == 0 {
		bw = g
		bx = h
		goto i
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		bw = g
		bx = h
		goto i
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM == 0 {
		fV = g
		fW = h
		goto av
	}
	K = h
	L = g
aw:
	bX = Fn8458(m, o, k)
	a = m.M
	if bX != 0 {
		goto bO
	}
	f2 = 807
bP:
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = f2
	Z = s
	aa = k
	ab = L
	ac = K
	ad = F
	ae = f
	af = 0
	goto b
bQ:
	bB = 811
	bC = gt
	goto h
bC:
	jx = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	z = jx
	goto bD
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eH + 1
bR:
	cN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eI + 1
bS:
	jC = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	t = jC
	r = cN
	goto bJ
i:
	K = bx
	L = bw
	goto aw
av:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bw = fV
	bx = fW
	goto i
bL:
	if am == 0 {
		goto O
	}
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[84])))
	eP = m.Env.PyDict_GetItemWithError(m, o, jG)
	a = m.M
	if eP != 0 {
		e = eP
		goto ax
	}
	jH = m.G5
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		e = jH
		goto ax
	}
	l = 783
	g = d
	h = ag
	goto a
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ + 1
bT:
	if ag == 0 {
		goto P
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eR {
		goto P
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eS
	if eS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	jJ = m.G5
	if e != jJ {
		goto bU
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[84])))
	jM = m.Env.PyDict_SetItem(m, o, jL, d)
	a = m.M
	jN = m.G5
	if !(0 <= jM) {
		l = 786
		g = d
		h = jN
		goto a
	}
bU:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+87)))
	if jO&32 == 0 {
		goto bV
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+87)))
	if jP&32 == 0 {
		e0 = cO
		goto ay
	}
	jQ = m.G5
	if e != jQ {
		goto bW
	}
	jR = m.G1
	jS = m.G15
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	m.Env.PyErr_SetString(m, jT, jR+62604)
	a = m.M
	jU = m.G5
	l = 790
	g = d
	h = jU
	goto a
m:
	fw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fw {
		l = aS
		g = d
		h = e
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fx
	if fx != 0 {
		l = aS
		g = d
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = aS
	g = d
	h = e
	goto a
az:
	cT = 798
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		l = cT
		g = d
		h = e
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		l = cT
		g = d
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = cT
	g = d
	h = e
	goto a
e:
	if r == 0 {
		goto Q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto Q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if ap == 0 {
		goto R
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto R
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	if t == 0 {
		bw = d
		bx = e
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		bw = d
		bx = e
		goto i
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		K = e
		L = d
		goto aw
	}
	fV = d
	fW = e
	goto av
S:
	e5 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
	cQ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[86])))
	kq = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cQ, kq)
	a = m.M
	if bt == 0 {
		goto bX
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e6 {
		aQ = bt
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = e6 + 1
	aQ = bt
aA:
	ku = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kv = m.G12
	if ku == kv {
		goto bY
	}
	bu = u
	fd = jr
	fe = -2147483646
	aR = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kx
	ff = 0
	bS = Fn8310(m, bu, fd, fe, ff)
	a = m.M
	if aR == ff {
		goto T
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fg {
		goto T
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fh
	if fh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	fi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fi {
		goto aB
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fj
	if fj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	fk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fk {
		goto aC
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl
	if fl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aC:
	if bS != 0 {
		goto b0
	}
	l = 794
	g = d
	h = e
	goto a
bV:
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if kl == 0 {
		goto e
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[84])))
	ko = m.Env.PyDict_SetItem(m, o, kn, d)
	a = m.M
	if 0 <= ko {
		goto e
	}
	l = 802
	g = d
	h = e
	goto a
ay:
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+64))
	if kf == 0 {
		goto e
	}
	e1 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[77])))
	cP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[88])))
	kh = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cP, kh)
	a = m.M
	if bs == 0 {
		goto b1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e2 {
		u = bs
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e2 + 1
	u = bs
	goto S
bW:
	jV = m.G16
	if eT != jV {
		goto b2
	}
	eU = m.Env.PyDict_Copy(m, e)
	a = m.M
	if eU != 0 {
		J = eU
		goto aD
	}
	l = 790
	g = d
	h = e
	goto a
aD:
	jX = m.G5
	if d != jX {
		goto b3
	}
	jY = m.G1
	jZ = m.G15
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+62604)
	a = m.M
	aS = 791
	goto m
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eV
	jW = m.G16
	eW = Fn8310(m, jW, jt, -2147483647, eV)
	a = m.M
	if eW != 0 {
		J = eW
		goto aD
	}
	l = 789
	g = d
	h = e
	goto a
b3:
	j1 = m.Env.PyDict_Update(m, J, d)
	a = m.M
	if -1 < j1 {
		goto b4
	}
	eX = 791
	j2 = m.G4
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_ExceptionMatches(m, j3)
	a = m.M
	if j4 == 0 {
		aS = eX
		goto m
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j6
	j7 = m.G1
	j8 = m.G15
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+55495, b+16)
	a = m.M
	aS = eX
	goto m
b4:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[84])))
	kd = m.Env.PyDict_SetItem(m, o, kc, J)
	a = m.M
	if !(0 <= kd) {
		aS = 789
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = ke
	goto ay
b1:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aF
	}
	ki = m.G22
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, e3, kj)
	a = m.M
	if kk != 0 {
		goto b5
	}
	l = 794
	g = d
	h = e
	goto a
aF:
	e4 = Fn8328(m, cP)
	a = m.M
	if e4 != 0 {
		u = e4
		goto S
	}
	l = 794
	g = d
	h = e
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bX:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto b6
	}
	kr = m.G22
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, e7, ks)
	a = m.M
	if kt == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	e8 = Fn8328(m, cQ)
	a = m.M
	if e8 == 0 {
		goto az
	}
	aQ = e8
	goto aA
bY:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < e9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = e9 + 1
b7:
	fa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fa {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fa + 1
b8:
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	bu = cR
	fd = b + 28
	fe = 3
	aR = cS
	goto bZ
b0:
	fm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fm {
		goto e
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fn
	if fn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
l:
	fN = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ap
	if bW == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
U:
	if r == 0 {
		goto V
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fQ {
		goto V
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fR
	if fR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	fS = 0
	if t != 0 {
		goto b9
	}
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = l
	Z = s
	aa = k
	ab = g
	ac = h
	ad = F
	ae = f
	af = fS
	goto b
bM:
	kz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kz)+84))
	if fy&67108864 == 0 {
		goto ca
	}
	kA = Fn8478(m, aq, ah)
	a = m.M
	cX = kA
aH:
	if cX == 0 {
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(an)+88))
	bT = kI
aI:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = fD
	if bT == fD {
		goto L
	}
	bU = bT
	goto bN
ca:
	kB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if -1 < kC {
		goto n
	}
	if -1 < fy {
		goto n
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if kD&1073741824 == 0 {
		goto n
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if kE&64 == 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cU == 0 {
		goto cb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if fz < 1 {
		goto l
	}
	cV = cU + 16
	fA = fz
cc:
	kF = *(*int32)(unsafe.Add(a, uint32(cV)))
	if kF == ah {
		bT = bv
		goto aI
	}
	fB = fA + -1
	if fB == 0 {
		goto l
	}
	cV = cV + 4
	fA = fB
	goto cc
n:
	kH = m.Env.PyErr_GivenExceptionMatches(m, aq, ah)
	a = m.M
	cX = kH
	goto aH
cb:
	cW = aq
cd:
	if cW == 0 {
		goto ce
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if fC != ah {
		cW = fC
		goto cd
	}
	bT = bv
	goto aI
ce:
	kG = m.G24
	cX = base.B2i32(ah == kG)
	goto aH
b9:
	fT = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(fT <= 1073741823) {
		T = f
		U = b
		V = y
		W = o
		X = j
		Y = l
		Z = s
		aa = k
		ab = g
		ac = h
		ad = F
		ae = f
		af = fS
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fU
	cY = 0
	if fU == cY {
		hv = f
		hw = b
		hx = t
		hy = y
		hz = o
		hA = j
		hB = l
		hC = s
		hD = k
		hE = g
		hF = h
		hG = F
		hH = f
		hI = cY
		goto am
	}
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = l
	Z = s
	aa = k
	ab = g
	ac = h
	ad = F
	ae = f
	af = cY
	goto b
cf:
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kN = m.G14
	if f3 == kN {
		goto cg
	}
	kO = m.G13
	if f3 != kO {
		goto ch
	}
cg:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
ci:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	A = v
	cZ = f5
cj:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f7 {
		goto aJ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f8
	if f8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	N = F
aK:
	if cZ != 0 {
		goto ck
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kR = m.G14
	f9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kQ != kR {
		goto cl
	}
	if f9 <= aT {
		goto o
	}
	kS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(kS+aT<<2)))
	ga = *(*int32)(unsafe.Add(a, uint32(c0)))
	if ga < 1073741824 {
		c2 = c0
		gc = ga
		goto aL
	}
	c3 = aT
	c4 = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c3 + 1
	ar = c4
cm:
	if N == 0 {
		goto W
	}
	gh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gh {
		goto W
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gi
	if gi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	gj = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[77])))
	bZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[89])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, bZ, k0)
	a = m.M
	if by == 0 {
		goto cn
	}
	gk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gk {
		as = by
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gk + 1
	as = by
aN:
	gq = m.Env.PyObject_IsInstance(m, ar, as)
	a = m.M
	if gq != -1 {
		goto co
	}
	bB = 810
	bC = as
	goto h
bO:
	fX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	kJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[90])))
	kK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if f0 == 0 {
		goto cp
	}
	kL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, j, fZ)
	a = m.M
	v = kL
cq:
	f1 = 809
	if v != 0 {
		goto cf
	}
	f2 = f1
	goto bP
cp:
	kM = m.Env.PyObject_GetAttr(m, j, fZ)
	a = m.M
	v = kM
	goto cq
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	bY = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bY == 0 {
		T = f
		U = b
		V = y
		W = o
		X = j
		Y = f1
		Z = s
		aa = k
		ab = L
		ac = K
		ad = F
		ae = f
		af = v
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kP)+112))
	if f6 != 0 {
		A = bY
		cZ = f6
		goto cj
	}
	av = f
	aw = b
	ax = bY
	ay = y
	az = o
	aA = j
	aB = 809
	aC = s
	aD = k
	aE = L
	aF = K
	aG = F
	aH = f
	aI = v
	goto g
o:
	gf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gf {
		goto aP
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gg
	if gg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eF < kX {
		br = j
		aP = k
		F = N
		ag = K
		am = L
		cJ = eF
		goto bA
	}
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	B = f
	O = b
	c5 = kY
	G = y
	C = o
	ai = j
	p = s
	P = k
	Q = N
	R = K
	S = L
	goto bx
ck:
	gd = m.T0[cZ].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if gd != 0 {
		ar = gd
		goto cm
	}
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto o
	}
	kU = m.G25
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn8348(m, ge, kV)
	a = m.M
	if kW != 0 {
		goto cr
	}
	av = f
	aw = b
	ax = A
	ay = y
	az = o
	aA = j
	aB = 809
	aC = s
	aD = k
	aE = L
	aF = K
	aG = N
	aH = f
	aI = 0
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gc + 1
	kT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = kT
	c4 = c2
	goto aM
cl:
	if f9 <= aT {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A+16+aT<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gb {
		c3 = aT
		c4 = c1
		goto aM
	}
	c2 = c1
	gc = gb
	goto aL
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cn:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto aQ
	}
	k1 = m.G22
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gl, k2)
	a = m.M
	if k3 != 0 {
		goto cs
	}
	bB = 810
	bC = 0
	goto h
aQ:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[91])))
	k6 = m.Env.PyObject_GetOptionalAttr(m, k5, bZ, b+28)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gm != 0 {
		as = gm
		goto aN
	}
	gn = 0
	gp = 810
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		bB = gp
		bC = gn
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	k8 = m.G1
	k9 = m.G11
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+71504, b)
	a = m.M
	bB = gp
	bC = gn
	goto h
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
co:
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	if gq != 0 {
		N = ar
		goto aK
	}
	gt = 0
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ld = m.Env.PyDict_SetItem(m, s, lc, ar)
	a = m.M
	if gt <= ld {
		N = ar
		goto aK
	}
	goto bQ
by:
	gv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aS:
	gx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[77])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[89])))
	lf = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, le, c6, lf)
	a = m.M
	if bz == 0 {
		goto ct
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gy {
		H = bz
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gy + 1
	H = bz
aT:
	at = m.Env.PyDict_Copy(m, C)
	a = m.M
	if at != 0 {
		goto cu
	}
	g3 = B
	g4 = O
	g5 = G
	g6 = C
	g7 = ai
	g8 = 814
	g9 = p
	ha = P
	hb = S
	hc = R
	hd = Q
	he = H
	hf = 0
	goto as
aU:
	g1 = 814
	goto bz
ct:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cv
	}
	lg = m.G22
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, gz, lh)
	a = m.M
	if li == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	gA = Fn8328(m, c6)
	a = m.M
	if gA == 0 {
		goto aU
	}
	H = gA
	goto aT
cu:
	lj = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[92])))
	lk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lk)+64))
	if gC == 0 {
		goto cw
	}
	c7 = 0
	c8 = 814
	ll = m.G1
	lm = m.Env.Py_EnterRecursiveCall(m, ll+12782)
	a = m.M
	if lm != 0 {
		b1 = c8
		b2 = c7
		goto X
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, H, gB, at)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		w = gD
		goto aV
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		b1 = c8
		b2 = c7
		goto X
	}
	lo = m.G1
	lp = m.G20
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+51519)
	a = m.M
	b1 = c8
	b2 = c7
X:
	av = B
	aw = O
	ax = at
	ay = G
	az = C
	aA = ai
	aB = b1
	aC = p
	aD = P
	aE = S
	aF = R
	aG = Q
	aH = H
	aI = b2
	goto g
aV:
	gF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	if ai == 0 {
		goto Y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto Y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	lr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[93])))
	if aU == 0 {
		goto aY
	}
	ls = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[94])))
	if c9 == 4 {
		goto cx
	}
	switch c9 + -128 {
	case 0:
		goto cy
	case 1:
		goto aY
	case 2:
		goto cz
	default:
	}
	switch c9 + -1 {
	case 0:
		goto cA
	default:
	case 2:
		goto cB
	}
aY:
	lC = m.G0
	bA = lC - 16
	m.G0 = bA
	lD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[95])))
	if gM != 0 {
		gO = gM
		goto cC
	}
	gN = 0
	lE = m.G1
	lF = Fn8464(m, lE+1028736)
	a = m.M
	if lF < gN {
		gQ = gN
		goto cD
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[95])))
	gO = lH
cC:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = p
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = gP
	lI = Fn8310(m, gO, bA+12, -2147483647, gP)
	a = m.M
	gQ = lI
cD:
	m.G0 = bA + 16
	D = gQ
j:
	if D != 0 {
		goto cE
	}
	ii = B
	ij = 0
	ik = O
	il = 815
	im = G
	in = C
	io = w
	ip = p
	iq = P
	ir = Q
	is = R
	it = S
	goto ae
cw:
	gE = m.Env.PyObject_Call(m, H, gB, at)
	a = m.M
	if gE != 0 {
		w = gE
		goto aV
	}
	b1 = 814
	b2 = 0
	goto X
cA:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[92])))
	lB = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, lA)
	a = m.M
	D = lB
	goto j
cB:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[92])))
	ly = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, p, lx, 0)
	a = m.M
	D = ly
	goto j
cz:
	da = 0
	lv = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, da, da, da)
	a = m.M
	D = lv
	goto j
cy:
	gL = 0
	lu = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, p, gL, gL)
	a = m.M
	D = lu
	goto j
cx:
	lt = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	D = lt
	goto j
cE:
	au = m.Env.PySequence_List(m, D)
	a = m.M
	if au == 0 {
		db = 0
		ck = B
		cl = db
		cm = O
		cn = db
		co = G
		cp = C
		cq = w
		cr = db
		cs = 815
		ct = p
		cu = P
		cv = S
		cw = R
		cx = Q
		cy = D
		goto ah
	}
	gR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gR {
		goto aZ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gS
	if gS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	lJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[90])))
	lK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if gU == 0 {
		goto cF
	}
	lL = m.T0[gU].(func(*base.Module, int32, int32, int32) int32)(m, w, gT, au)
	a = m.M
	gV = lL
cG:
	gW = 0
	if gW <= gV {
		goto cH
	}
	hg = B
	hh = O
	hi = au
	hj = G
	hk = C
	hl = w
	hm = 815
	hn = p
	ho = P
	hp = S
	hq = R
	hr = Q
	hs = gW
	goto an
cF:
	lM = m.Env.PyObject_SetAttr(m, w, gT, au)
	a = m.M
	gV = lM
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gX {
		goto a0
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gY
	if gY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a0:
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(gZ <= 1073741823) {
		bK = B
		bL = O
		bM = w
		bN = G
		bi = C
		bj = p
		bk = P
		bl = S
		bm = R
		bn = Q
		goto aa
	}
	g0 = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	dc = 0
	dA = B
	dB = dc
	dC = O
	dD = w
	dE = dc
	dF = G
	dG = C
	cz = w
	dH = dc
	dI = p
	dJ = P
	dK = Q
	dL = R
	dM = S
	cA = g0
	goto A
bc:
	hL = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[77])))
	de = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[78])))
	lQ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, lP, de, lQ)
	a = m.M
	if bD == 0 {
		goto cI
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		bE = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hM + 1
	bE = bD
a1:
	hP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hP {
		q = bE
		goto B
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hQ
	if hQ != 0 {
		q = bE
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	q = bE
	goto B
cI:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cJ
	}
	lR = m.G22
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, hN, lS)
	a = m.M
	if lT == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	hO = Fn8328(m, de)
	a = m.M
	if hO == 0 {
		goto ag
	}
	bE = hO
	goto a1
a2:
	bc = q
	bd = 769
	be = bo
	goto d
C:
	l3 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[82])))
	l4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(l4)+76))
	if hX == 0 {
		goto cK
	}
	l5 = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, n, hW, q)
	a = m.M
	hY = l5
cL:
	hZ = 0
	if hZ <= hY {
		goto D
	}
	bc = q
	bd = 770
	be = hZ
	goto d
a3:
	if 1073741823 < dh {
		goto a4
	}
	hV = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hV
	if hV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	if q == bG {
		goto D
	}
	goto C
bd:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto cM
	}
	lW = m.G22
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, hU, lX)
	a = m.M
	if lY == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	dg = Fn8328(m, df)
	a = m.M
	if dg == 0 {
		goto a2
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = lZ
	bG = dg
	goto a3
be:
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hT
	dh = hT
	bG = bF
	goto a3
a4:
	if q == bG {
		goto D
	}
	goto C
cK:
	l6 = m.Env.PyObject_SetAttr(m, n, hW, q)
	a = m.M
	hY = l6
	goto cL
bh:
	md = m.G1
	me = m.G6
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	m.Env.PyErr_SetString(m, mf, md+48711)
	a = m.M
	aL = 0
	b5 = l1
	b6 = c
	b7 = aj
	b8 = i
	b9 = aL
	ca = n
	cb = ak
	cc = 772
	cd = aL
	ce = aL
	cf = aL
	cg = aL
	ch = aL
	aY = i
	ci = q
	cj = aL
	goto k
bi:
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h8 {
		goto a5
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h9
	if h9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	ia = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ia <= 1073741823) {
		aW = 0
		dN = l1
		dO = c
		bf = aj
		dP = i
		dQ = aW
		dR = n
		bg = ak
		dS = aW
		dT = aW
		dU = aW
		dV = aW
		dW = aW
		bh = q
		goto w
	}
	ib = ia + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ib
	aX = 0
	dA = l1
	dB = q
	dC = c
	dD = n
	dE = aj
	dF = i
	dG = aX
	cz = n
	dH = ak
	dI = aX
	dJ = aX
	dK = aX
	dL = aX
	dM = aX
	cA = ib
	goto A
bb:
	dN = aZ
	dO = a1
	bf = a2
	dP = a3
	dQ = a4
	dR = 0
	bg = a6
	dS = a7
	dT = a8
	dU = a9
	dV = ba
	dW = bb
	bh = a0
	goto w
}
func Fn9463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, fS, b, bX, fT, a8, fU, aq, bY, bZ, fV, fW, fX, b0, a9, N int32
	var fY, b1, fZ, b2, f0, f1, y, b3, b4, b5, f2, f3, ba, bb, b6, b7 int32
	var b8, b9, U, ar, ca, cb, f4, f5, f6, cc, cd, ce, cf, cg, c, ch int32
	var f7, bc, f8, as, ci, cj, f9, ga, gb, ck, bd, z, gc, gd, ge, gf int32
	var cl, cm, cn, co, cp, at, gg, be, cq, cr, gh, au, gi, gj, bf, gk int32
	var gl, gm, gn, cs, A, gp, gq, gr, gs, gt, bg, ct, cu, cv, cw, gu int32
	var cx, gv, gw, gx, gy, av, bh, cy, cz, gz, cA, gA, gB, gC, gD, gE int32
	var cB, gF, cC, gG, aw, cD, gH, cE, gI, cF, cG, gJ, cH, gK, V, bi int32
	var gL, gM, gN, gO, bj, cI, B, gP, gQ, gR, gS, gT, bk, cJ, cK, cL int32
	var ax, cM, cN, gU, gV, W, cO, cP, cQ, gW, X, cR, cS, gX, gY, gZ int32
	var cT, cU, bl, cV, g0, g1, g2, g3, ay, g4, g5, C, g6, g7, Y, cW int32
	var g8, g9, bm, bn, cX, cY, cZ, c0, c1, c2, Z, aJ, ha, I, c3, l int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, hb, hc, de, df, dg, dh int32
	var aK, di, dj, hd, dk, he, bo, aL, aM, aN, dl, aO, e, az, dm, n int32
	var s, hf, hg, dn, hh, bp, do, bq, dp, dq, br, aP, bs, dr, hi, hj int32
	var hk, ds, dt, du, hl, hm, hn, ho, d, aA, dv, dw, dx, hp, dy, hq int32
	var dz, hr, hs, O, bt, dA, ht, bu, hu, aB, dB, dC, hv, hw, hx, dD int32
	var bv, aC, bw, dE, dF, dG, dH, dI, hy, hz, dJ, hA, dK, hB, aQ, hC int32
	var P, dL, dM, hD, hE, aa, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aD int32
	var dW, dX, hF, hG, Q, dY, dZ, d0, hH, hI, ab, hJ, d1, hK, d2, hL int32
	var hM, R, hN, d3, d4, d5, d6, d7, d8, aR, hO, hP, hQ, aE, hR, hS int32
	var d9, hT, ea, hU, hV, hW, hX, hY, eb, k, ec, bx, hZ, h0, J, aS int32
	var h1, ed, h2, ee, h3, h4, f, aF, ef, eg, h5, eh, h6, ei, h7, h8 int32
	var D, by, h9, ej, ia, ek, ib, ic, g, el, em, bz, id, en, eo, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, aT, ep, bA, bB, bC, bD int32
	var bE, eq, iq, aU, bF, er, j, ir, es, is, et, it, iu, h, bG, iv int32
	var eu, ev, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, aV, bH, iH int32
	var bI, aW, ew, o, iI, aX, iJ, iK, iL, ex, K, ey, iM, iN, ez, iO int32
	var iP, iQ, eA, bJ, bK, bL, bM, eB, ac, eC, eD, eE, eF, eG, eH, eI int32
	var iR, iS, bN, bO, eJ, eK, eL, eM, eN, ad, eO, aY, eP, iT, S, eQ int32
	var aZ, eR, eS, eT, eU, eV, eW, bP, eX, eY, eZ, bQ, e0, e1, e2, e3 int32
	var iU, bR, iV, iW, iX, iY, iZ, aG, i0, i1, L, i2, e4, i3, e5, i4 int32
	var i5, t, e6, e7, e8, i6, i7, a0, a1, e9, fa, fb, fc, fd, aH, bS int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, ae, af, ag, ah int32
	var ai, aj, ak, a2, al, fq, fr, i8, i9, ja, jb, jc, jd, am, fs, je int32
	var jf, jg, u, v, w, x, a3, E, jh, ji, jj, ft, jk, jl, jm, jn int32
	var jo, jp, jq, fu, jr, js, jt, ju, fv, aI, fw, fx, fy, fz, fA, fB int32
	var jv, bT, fC, fD, fE, jw, jx, fF, p, q, r, a4, fG, fH, F, G int32
	var H, a5, fI, fJ, a6, fK, fL, fM, bU, bV, bW, an, ao, ap, fN, fO int32
	var a7, T, fP, fQ, fR int32
	i = 0
	fS = m.G0
	b = fS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[96])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[97])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if aq == i {
		goto aM
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	N = aq
aO:
	fY = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[98])))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if b2 == 0 {
		goto aP
	}
	f0 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, N, b1)
	a = m.M
	y = f0
aQ:
	if y == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f3 = m.G12
	if f2 == f3 {
		goto aR
	}
	U = b5
	ar = y
	ca = -2147483647
	cb = b + 52
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f5
	f6 = Fn9444(m, ar, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f6
	if U == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	cg = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c != 0 {
		goto aT
	}
	F = 0
	G = 28
	H = cg
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fI {
		goto p
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fJ
	if fJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	fM = m.G1
	Fn9424(m, fM+19690, G, fM+2880)
	a = m.M
	bU = 0
	bV = F
	bW = H
aU:
	if bV == 0 {
		a7 = bU
		T = bW
		goto r
	}
	an = bU
	ao = bV
	ap = bW
s:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fN {
		a7 = an
		T = ap
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fO
	if fO != 0 {
		a7 = an
		T = ap
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	a7 = an
	T = ap
r:
	if T == 0 {
		goto t
	}
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto t
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fQ
	if fQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	m.G0 = b + 96
	return a7
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a4 == 0 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fG {
		goto u
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fH
	if fH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	F = p
	G = r
	H = q
	goto c
y:
	fF = 0
	p = fF
	q = fF
	r = 28
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE + 1
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[100])))
	an = jx
	ao = c
	ap = at
	goto s
C:
	jv = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[100])))
	fC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741824 <= fC {
		an = bT
		ao = c
		ap = at
		goto s
	}
	fD = bT
	fE = fC
	goto B
d:
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto D
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	p = fx
	q = fy
	r = fz
	goto a
aM:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto F
	}
	fV = m.G22
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, bZ, fW)
	a = m.M
	if fX != 0 {
		goto aV
	}
	b0 = 0
	fw = b + 88
	fx = b0
	fy = b0
	fz = 28
	goto E
F:
	a9 = Fn9425(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	if a9 == 0 {
		goto y
	}
	N = a9
	goto aO
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aP:
	f1 = m.Env.PyObject_GetAttr(m, N, b1)
	a = m.M
	y = f1
	goto aQ
aR:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b6 + 1
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b7 + 1
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	U = bb
	ar = ba
	ca = 2
	cb = b + 48
	goto aS
aT:
	ch = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[96])))
	bc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[101])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bc, f8)
	a = m.M
	if as == 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ci + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	z = as
a0:
	gc = m.G18
	if z == gc {
		goto H
	}
	gd = m.G17
	if z == gd {
		goto H
	}
	ge = m.G5
	if z != ge {
		goto a1
	}
H:
	gf = m.G18
	cn = base.B2i32(z == gf)
a2:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	if cn == at {
		goto a3
	}
	gg = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[100])))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cq {
		an = be
		ao = c
		ap = at
		goto s
	}
	fD = be
	fE = cq
	goto B
aY:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto J
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cj, ga)
	a = m.M
	if gb != 0 {
		goto a4
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	F = c
	G = 30
	H = ck
	goto c
J:
	bd = Fn9425(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	if bd != 0 {
		z = bd
		goto a0
	}
	F = c
	G = 30
	H = cg
	goto c
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
a1:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if cl <= cm {
		cn = cm
		goto a2
	}
	p = c
	q = cl
	r = 30
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[102])))
	gi = m.G5
	if au != gi {
		goto a6
	}
	gj = m.G5
	if c != gj {
		goto f
	}
	goto d
K:
	if cw != 0 {
		goto d
	}
	gu = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[103])))
	if c == cx {
		goto d
	}
	gv = m.G5
	if c == gv {
		goto a7
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G27
	if gw != gx {
		goto a8
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gy != 1 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = av & 32
	cy = int32(uint32(av)>>2) & 7
	if cy == 1 {
		goto a9
	}
	if cy != 2 {
		goto ba
	}
	if bh == 0 {
		goto bb
	}
	if av&64 != 0 {
		goto bc
	}
	cz = 28
bd:
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c+cz))))
	aw = gz
g:
	if aw == 49 {
		goto d
	}
L:
	gI = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[104])))
	cG = m.G5
	if cF == cG {
		bj = cG
		goto v
	}
	V = cF
be:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G10
	if bi == gL {
		goto M
	}
	gM = m.G26
	if bi != gM {
		goto bf
	}
	if c != V {
		bj = V
		goto v
	}
	ax = 1
h:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto N
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if ax != 0 {
		goto C
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[105])))
	W = Fn9422(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	if W != 0 {
		goto bg
	}
	F = c
	G = 35
	H = 0
	goto c
f:
	cs = 33
	A = m.Env.PyObject_RichCompare(m, c, au, int32(2))
	a = m.M
	if A != 0 {
		goto bh
	}
	p = c
	q = 0
	r = cs
	goto a
a6:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = m.G10
	if bf == gk {
		goto f
	}
	gl = m.G26
	if bf != gl {
		goto bi
	}
	if c == au {
		goto d
	}
	goto f
bi:
	gm = m.G27
	if bf != gm {
		goto f
	}
	if c == au {
		goto d
	}
	gn = m.Env.PyUnicode_Equal(m, c, au)
	a = m.M
	cw = base.B2i32(gn != 0)
	goto K
bh:
	gp = m.G18
	if A == gp {
		goto O
	}
	gq = m.G17
	if A == gq {
		goto O
	}
	gr = m.G5
	if A != gr {
		goto bj
	}
O:
	gs = m.G18
	bg = base.B2i32(A == gs)
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cv = 0
	if bg < cv {
		p = c
		q = cv
		r = cs
		goto a
	}
	cw = bg
	goto K
bj:
	gt = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bg = gt
	goto bk
v:
	cI = 33
	B = m.Env.PyObject_RichCompare(m, c, bj, int32(2))
	a = m.M
	if B != 0 {
		goto bl
	}
	p = c
	q = 0
	r = cI
	goto a
a7:
	gJ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[104])))
	gK = m.G5
	if cH != gK {
		V = cH
		goto be
	}
	ax = 1
	goto h
a8:
	cD = 0
	gH = m.Env.PyObject_RichCompare(m, c, cx, int32(2))
	a = m.M
	cE = Fn9464(m, gH)
	a = m.M
	if cD <= cE {
		goto bm
	}
	p = c
	q = cD
	r = 33
	goto a
ba:
	if bh == 0 {
		goto bn
	}
	if av&64 != 0 {
		goto bo
	}
	cB = 28
bp:
	cC = c + cB
bq:
	gG = *(*int32)(unsafe.Add(a, uint32(cC)))
	aw = gG
	goto g
bb:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(gD))))
	aw = gE
	goto g
a9:
	if bh == 0 {
		goto br
	}
	if av&64 != 0 {
		goto bs
	}
	cA = 28
bt:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(c+cA))))
	aw = gA
	goto g
bc:
	cz = 20
	goto bd
br:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	aw = gC
	goto g
bs:
	cA = 20
	goto bt
bn:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = gF
	goto bq
bo:
	cB = 20
	goto bp
bm:
	if cE != 0 {
		goto d
	}
	goto L
M:
	bj = V
	goto v
bf:
	gN = m.G27
	if bi != gN {
		goto M
	}
	if c == V {
		ax = 1
		goto h
	}
	gO = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	ax = base.B2i32(gO != 0)
	goto h
bl:
	gP = m.G18
	if B == gP {
		goto Q
	}
	gQ = m.G17
	if B == gQ {
		goto Q
	}
	gR = m.G5
	if B != gR {
		goto bu
	}
Q:
	gS = m.G18
	bk = base.B2i32(B == gS)
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cL = 0
	if bk < cL {
		p = c
		q = cL
		r = cI
		goto a
	}
	ax = bk
	goto h
bu:
	gT = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bk = gT
	goto bv
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	gW = m.G5
	if W != gW {
		aG = cQ
		goto T
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		goto bw
	}
	F = c
	G = 36
	H = 0
	goto c
b:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	jh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9414(m, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn9414(m, w)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9414(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	Fn9414(m, x)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9414(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	Fn9472(m, a3, b+24, b+28, b+32)
	a = m.M
	Fn9468(m, a3, b+72, b+76, b+80)
	a = m.M
	ft = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[96])))
	jl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[101])))
	jm = m.G17
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9471(m, a3, jo, jp, jq)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if -1 < jn {
		goto bx
	}
	Fn9414(m, fu)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9414(m, jr)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9414(m, js)
	a = m.M
	fv = 54
by:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	fw = b + 32
	fx = c
	fy = u
	fz = fv
	goto E
U:
	je = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9471(m, aD, je, jf, jg)
	a = m.M
	u = d
	v = fs
	w = e
	x = 0
	goto b
e:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	Fn9414(m, ak)
	a = m.M
	Fn9414(m, af)
	a = m.M
	Fn9414(m, ag)
	a = m.M
	Fn9414(m, ae)
	a = m.M
	Fn9414(m, aj)
	a = m.M
	Fn9414(m, ai)
	a = m.M
	Fn9472(m, a2, b+32, b+28, b+24)
	a = m.M
	Fn9468(m, a2, b+44, b+40, b+36)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto V
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fr
	if fr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9471(m, a2, i8, i9, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9473(m, a2, jb, jc, jd)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	fs = ah
	goto U
W:
	fp = 0
	ae = fp
	af = fl
	ag = f
	ah = fm
	ai = fn
	aj = fo
	ak = fp
	goto e
X:
	fk = 0
	fl = fj
	fm = 49
	fn = fk
	fo = fk
	goto W
Y:
	fl = j
	fm = 50
	fn = 0
	fo = o
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[105])))
	L = Fn9422(m, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	if L != 0 {
		goto bz
	}
	p = c
	q = aG
	r = 56
	goto a
bw:
	cR = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[96])))
	gY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[105])))
	gZ = m.Env.PyDict_SetItem(m, gX, gY, X)
	a = m.M
	if !(cR <= gZ) {
		p = c
		q = cR
		r = 36
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	cV = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[96])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[101])))
	g2 = m.G18
	g3 = m.Env.PyDict_SetItem(m, g0, g1, g2)
	a = m.M
	if !(bl <= g3) {
		F = c
		G = 38
		H = bl
		goto c
	}
	ay = 40
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[106])))
	C = Fn9422(m, g5)
	a = m.M
	if C != 0 {
		goto bA
	}
	di = 0
bB:
	dj = 0
	u = dj
	v = ay
	w = dj
	x = di
	goto b
i:
	fR = 16
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	n = dm
	s = aO
j:
	if az != 0 {
		goto bC
	}
	hf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = m.G14
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hf != hg {
		goto bD
	}
	if dn <= s {
		goto k
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(hh+s<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if do < 1073741824 {
		dq = do
		br = bp
		goto aa
	}
	aP = bp
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	d = aP
	aA = s + 1
bE:
	if n == 0 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	hp = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[107])))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dz == dx {
		goto bF
	}
	hr = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, d, dy)
	a = m.M
	O = hr
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	bt = 0
	if O == bt {
		aQ = bt
		goto l
	}
	dA = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[96])))
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[105])))
	hu = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ht, bu, hu)
	a = m.M
	if aB == 0 {
		goto bH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = aB
bJ:
	bw = 0
	dE = m.Env.PySequence_Contains(m, aC, O)
	a = m.M
	if dE < bw {
		aQ = bw
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if dE == 1 {
		n = d
		s = aA
		goto j
	}
	hy = m.G5
	if c == hy {
		goto ae
	}
	hz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[108])))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dK == 0 {
		goto bK
	}
	hB = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	P = hB
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	if P != 0 {
		goto bM
	}
	u = d
	v = 43
	w = e
	x = bw
	goto b
af:
	if 1073741823 < bo {
		aO = aL
		e = aM
		az = aN
		goto i
	}
	dl = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		aO = aL
		e = aM
		az = aN
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aO = aL
	e = aM
	az = aN
	goto i
bN:
	hd = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hd)+112))
	if dk != 0 {
		goto bO
	}
	u = 0
	v = ay
	w = aK
	x = dh
	goto b
bA:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[109])))
	Y = Fn9422(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if Y == 0 {
		cW = 0
		u = cW
		v = ay
		w = C
		x = cW
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g9 = m.G12
	if g8 == g9 {
		goto bP
	}
	c1 = b + 52
	c2 = -2147483648
	Z = C
	aJ = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	ha = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if I == 0 {
		db = Z
		dc = aJ
		goto bR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c3 + 1
bS:
	l = m.Env.PyObject_Vectorcall(m, Z, c1, c2, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	Fn9414(m, aJ)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	if l != 0 {
		goto bT
	}
	da = 0
	db = da
	dc = da
bR:
	u = 0
	v = ay
	w = db
	x = dc
	goto b
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cX + 1
bU:
	cY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cY {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cY + 1
bV:
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	c1 = b + 48
	c2 = 1
	Z = bm
	aJ = bn
	goto bQ
bT:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hb = m.G14
	if dd == hb {
		goto bW
	}
	hc = m.G13
	if dd != hc {
		goto bX
	}
bW:
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if de <= 1073741823 {
		goto bY
	}
	aO = 0
	e = l
	az = 0
	goto i
bX:
	dh = 0
	aK = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aK != 0 {
		goto bN
	}
	di = dh
	goto bB
bY:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = df
	dg = 0
	bo = df
	aL = dg
	aM = l
	aN = dg
	goto af
bO:
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = he
	aL = -1
	aM = aK
	aN = dk
	goto af
k:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	du = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[96])))
	hm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
	hn = m.G17
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if 0 <= ho {
		aG = n
		goto T
	}
	p = c
	q = n
	r = 54
	goto a
bC:
	bs = m.T0[az].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs != 0 {
		d = bs
		aA = s
		goto bE
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto k
	}
	hi = m.G25
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn9465(m, dr, hj)
	a = m.M
	if hk != 0 {
		goto bZ
	}
	u = n
	v = ay
	w = e
	x = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(br))) = dq + 1
	aP = br
	goto ab
bD:
	if dn <= s {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+fR+s<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		aP = bq
		goto ab
	}
	dq = dp
	br = bq
	goto aa
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bF:
	hs = m.Env.PyObject_GetAttr(m, d, dy)
	a = m.M
	O = hs
	goto bG
ae:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9466(m, aD, b+80, b+76, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dW + 1
b0:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, hG, b+12, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto al
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	if Q == d0 {
		goto m
	}
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[105])))
	ab = Fn9422(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if ab == 0 {
		goto m
	}
	hJ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[107])))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if d2 == 0 {
		goto b1
	}
	hL = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, d, d1)
	a = m.M
	R = hL
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R == 0 {
		goto m
	}
	hN = m.Env.PyObject_SetItem(m, ab, R, Q)
	a = m.M
	if hN < 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	hO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9414(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	hP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9414(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9414(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	n = d
	s = aA
	goto j
bK:
	hC = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	P = hC
	goto bL
l:
	u = d
	v = 41
	w = e
	x = aQ
	goto b
bH:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ap
	}
	hv = m.G22
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, dC, hw)
	a = m.M
	if hx != 0 {
		goto b3
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	aQ = dD
	goto l
ap:
	bv = Fn9425(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	if bv == 0 {
		aQ = bt
		goto l
	}
	aC = bv
	goto bJ
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
b4:
	dM = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, hE, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	if aa == 0 {
		u = d
		v = 43
		w = e
		x = dP
		goto b
	}
	dQ = 0
	dR = m.Env.PySequence_Contains(m, aa, P)
	a = m.M
	if !(dQ <= dR) {
		u = d
		v = 43
		w = e
		x = dQ
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto as
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if dR == 1 {
		n = d
		s = aA
		goto j
	}
	goto ae
m:
	Fn9414(m, Q)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	hR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9414(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9414(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	if d9 == aE {
		ea = aE
		goto b5
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = hT
b5:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.G3
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = Fn9467(m, ea, hX, hV)
	a = m.M
	if hY != 0 {
		goto b6
	}
	fs = 46
	goto U
b1:
	hM = m.Env.PyObject_GetAttr(m, d, d1)
	a = m.M
	R = hM
	goto b2
b6:
	eb = m.G1
	Fn9424(m, eb+19690, 46, eb+2880)
	a = m.M
	Fn9468(m, aD, b+92, b+88, b+84)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
b7:
	bx = 48
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[114])))
	J = Fn9422(m, h0)
	a = m.M
	if J != 0 {
		goto b8
	}
	aS = 0
	bA = aS
	bB = aS
	bC = bx
	bD = aS
	bE = aS
at:
	eq = 0
	ae = bA
	af = eq
	ag = bB
	ah = bC
	ai = bD
	aj = bE
	ak = eq
	goto e
n:
	ir = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[108])))
	is = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if et == 0 {
		goto b9
	}
	it = m.T0[et].(func(*base.Module, int32, int32) int32)(m, d, es)
	a = m.M
	h = it
ca:
	if h == 0 {
		fj = j
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iv = m.G27
	if bG != iv {
		goto cb
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu <= 1073741823 {
		goto cc
	}
	o = h
x:
	iI = m.G1
	aX = m.Env.PyObject_Repr(m, k)
	a = m.M
	if aX == 0 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[115])))
	iK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	iL = m.G27
	if iK == iL {
		K = aX
		goto cd
	}
	ex = Fn9469(m, aX, iJ)
	a = m.M
	if ex == 0 {
		goto Y
	}
	K = ex
cd:
	ey = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	iO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bJ = 25
	bK = 31
	bL = 2
	bM = 7
	eB = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ac = Fn9470(m, b+48, iO+iP+iQ+75, eA<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(eA)>>(uint(bL)%32))&bM|(ez<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(ez)>>(uint(bL)%32))&bM)|(eB<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(eB)>>(uint(bL)%32))&bM))
	a = m.M
	if ac != 0 {
		goto ce
	}
	eC = 0
	ae = K
	af = j
	ag = f
	ah = 49
	ai = eC
	aj = o
	ak = eC
	goto e
au:
	if 1073741823 < bF {
		j = aU
		goto n
	}
	er = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		j = aU
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = aU
	goto n
cf:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = aT
	bF = iq
	goto au
b8:
	h1 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[118])))
	h2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if ee == 0 {
		goto cg
	}
	h3 = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, J, ed)
	a = m.M
	f = h3
ch:
	if f != 0 {
		goto ci
	}
	aF = 0
	ae = aF
	af = J
	ag = aF
	ah = bx
	ai = aF
	aj = aF
	ak = aF
	goto e
cg:
	h4 = m.Env.PyObject_GetAttr(m, J, ed)
	a = m.M
	f = h4
	goto ch
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	h5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[119])))
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ei == 0 {
		goto cj
	}
	h7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, k, eh)
	a = m.M
	D = h7
ck:
	if D != 0 {
		goto cl
	}
	by = 0
	bA = by
	bB = f
	bC = 49
	bD = by
	bE = by
	goto at
cj:
	h8 = m.Env.PyObject_GetAttr(m, k, eh)
	a = m.M
	D = h8
	goto ck
cl:
	h9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[120])))
	ia = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if ek == 0 {
		goto cm
	}
	ib = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, D, ej)
	a = m.M
	g = ib
cn:
	if g == 0 {
		fj = D
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	id = m.G27
	if bz != id {
		goto co
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if en <= 1073741823 {
		goto cp
	}
	j = g
	goto n
cm:
	ic = m.Env.PyObject_GetAttr(m, D, ej)
	a = m.M
	g = ic
	goto cn
co:
	ie = m.G26
	if bz != ie {
		goto cq
	}
	ig = m.G26
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aT = ii
ax:
	if aT != 0 {
		goto cf
	}
	ep = 0
	bA = g
	bB = f
	bC = 49
	bD = ep
	bE = ep
	goto at
cp:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	aU = g
	bF = eo
	goto au
cq:
	ij = m.G10
	if bz == ij {
		ik = m.G10
		il = *(*int32)(unsafe.Add(a, uint32(ik)+44))
		im = m.T0[il].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aT = im
		goto ax
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[115])))
	ip = m.Env.PyObject_Format(m, g, io)
	a = m.M
	aT = ip
	goto ax
b9:
	iu = m.Env.PyObject_GetAttr(m, d, es)
	a = m.M
	h = iu
	goto ca
ay:
	if 1073741823 < bI {
		o = aW
		goto x
	}
	ew = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ew
	if ew != 0 {
		o = aW
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = aW
	goto x
cb:
	iw = m.G26
	if bG != iw {
		goto cr
	}
	ix = m.G26
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+44))
	iz = m.T0[iy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aV = iz
az:
	if aV != 0 {
		goto cs
	}
	bH = 0
	ae = h
	af = j
	ag = f
	ah = 49
	ai = bH
	aj = bH
	ak = bH
	goto e
cc:
	ev = eu + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	bI = ev
	aW = h
	goto ay
cr:
	iA = m.G10
	if bG == iA {
		iB = m.G10
		iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
		iD = m.T0[iC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aV = iD
		goto az
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[115])))
	iG = m.Env.PyObject_Format(m, h, iF)
	a = m.M
	aV = iG
	goto az
cs:
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = iH
	aW = aV
	goto ay
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eD {
		goto aA
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	iR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iS = m.G12
	if iR == iS {
		goto ct
	}
	eN = -2147483647
	ad = f
	eO = b + fR
	aY = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	eP = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iT
	S = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[122])))
	if S == 0 {
		eX = ad
		eY = ac
		eZ = aY
		goto cv
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ + 1
cw:
	aZ = m.Env.PyObject_Vectorcall(m, ad, eO, eN, S)
	a = m.M
	Fn9414(m, aY)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	if aZ != 0 {
		goto cx
	}
	bP = 0
	eX = bP
	eY = bP
	eZ = bP
cv:
	bQ = 0
	ae = bQ
	af = bQ
	ag = eX
	ah = bx
	ai = eY
	aj = bQ
	ak = eZ
	goto e
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eJ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eJ + 1
cy:
	eK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eK {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eK + 1
cz:
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	eN = 2
	ad = bN
	eO = b + 12
	aY = bO
	goto cu
cx:
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto aH
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aH:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9414(m, iU)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	iV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9414(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	iW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9414(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	iX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9471(m, aD, iX, iY, iZ)
	a = m.M
	n = d
	s = aA
	goto j
bz:
	i2 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[123])))
	i3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e5 == 0 {
		goto cA
	}
	i4 = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, L, e4)
	a = m.M
	t = i4
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	e6 = 56
	if t == 0 {
		F = c
		G = e6
		H = aG
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i7 = m.G12
	if i6 == i7 {
		goto cC
	}
	fd = b + 16
	aH = t
	bS = 0
	fe = -2147483648
cD:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	fg = Fn9444(m, aH, fd, fe)
	a = m.M
	Fn9414(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ff
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if fg != 0 {
		bU = fg
		bV = c
		bW = aG
		goto aU
	}
	F = c
	G = e6
	H = aG
	goto c
cA:
	i5 = m.Env.PyObject_GetAttr(m, L, e4)
	a = m.M
	t = i5
	goto cB
cC:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e9 + 1
cE:
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fa + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	fb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fd = b + 12
	aH = a1
	bS = a0
	fe = 1
	goto cD
bx:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9473(m, a3, fu, jt, ju)
	a = m.M
	fv = v
	goto by
}
