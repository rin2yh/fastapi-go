//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p65"
	"unsafe"
)

func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, fA, b, b0, bx, by, b1, bz, b2, bA, fB, fC, b3, fD, b4, fE int32
	var b5, bb, fF, bB, fG, bC, b6, bD, b7, fH, b8, fI, b9, bc, fJ, fK int32
	var fL, W, E, ca, f, fM, fN, fO, cb, fP, fQ, cc, cd, ce, cf, cg int32
	var d, g, ch, fR, bE, fS, au, ci, cj, fT, fU, fV, ck, y, cl, bF int32
	var X, cm, fW, fX, cn, fY, co, fZ, f0, an, f1, f2, bG, bH, cp, cq int32
	var cr, cs, av, ct, ao, cu, cv, n, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, f3, f4, cF, cG, cH, cI, cJ, bd, f5, cK, f6, be, bI, bf, bg int32
	var cL, e, bh, aw, f7, f8, f9, cM, h, N, ga, gb, cN, gc, bJ, cO int32
	var bK, cP, bL, cQ, bM, cR, cS, gd, ge, gf, cT, cU, gg, gh, cV, cW int32
	var Y, gi, cX, bi, gj, gk, gl, cY, G, cZ, c0, gm, gn, c1, c2, O int32
	var gp, bN, bj, gq, gr, gs, c3, P, c4, c5, c6, gt, gu, c7, gv, gw int32
	var c8, c9, da, db, dc, ax, bO, bP, dd, de, df, dg, dh, gx, gy, ay int32
	var di, dj, dk, bQ, dl, dm, dn, c, bR, do, dp, i, dq, dr, gz, ds int32
	var gA, dt, gB, gC, Z, du, dv, dw, dx, dy, dz, gD, gE, dA, dB, gF int32
	var dC, gG, dD, gH, gI, j, gJ, az, gK, gL, bS, gM, gN, gO, dE, H int32
	var gP, gQ, gR, gS, gT, bT, dF, dG, gU, aA, dH, dI, gV, gW, dJ, dK int32
	var dL, bk, gX, bl, dM, gY, gZ, dN, dO, g0, dP, g1, dQ, g2, g3, k int32
	var g4, dR, g5, dS, g6, g7, aa, ap, dT, dU, dV, dW, bU, g8, aB, dX int32
	var aC, dY, dZ, g9, aq, d0, d1, d2, d3, ha, d4, d5, d6, d7, d8, hb int32
	var d9, ea, eb, hc, hd, he, hf, hg, Q, hh, aD, bm, hi, hj, hk, ec int32
	var R, ed, ee, ef, hl, hm, hn, eg, aE, eh, ei, bV, ho, hp, aF, ej int32
	var ek, aG, el, em, en, eo, ab, hq, S, bn, hr, hs, ht, ep, F, eq int32
	var er, hu, hv, es, et, eu, T, hw, bo, hx, hy, hz, ev, U, ew, ex int32
	var hA, hB, ey, hC, hD, ez, eA, eB, eC, eD, aH, ar, as, eE, eF, eG int32
	var eH, eI, bW, hE, hF, aI, eJ, eK, at, eL, eM, eN, eO, ac, ad, ae int32
	var af, eP, eQ, eR, eS, eT, eU, aJ, aK, aL, eV, eW, eX, I, J, K int32
	var L, eY, z, A, B, C, eZ, l, o, p, q, r, s, e0, e1, aM int32
	var aN, aO, aP, aQ, e2, e3, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, e4, e5, ag, ah, ai, aj, ak, al, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, t, u, v, w, x, fe, a5, a6, a7, bp, a8, ff int32
	var fg, fh, fi, bX, bY, fj, V, D, am, fk, fl, bq, fm, fn, br, fo int32
	var fp, bs, fq, fr, fs, bt, hG, hH, hI, bu, ft, fu, bv, fv, fw, bw int32
	var fx, fy, fz, a9, ba int32
	var hJ, hK int64
	_, _, _ = fL, hg, hI
	bZ = 0
	fA = m.G0
	b = fA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	b0 = m.G1
	hJ = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hK
	if l3 == bZ {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto o
	}
	if bx == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 35851
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 21106
	fJ = m.G13
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, bc+104387, b+16)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv == 0 {
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fv {
		goto p
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fw
	if fw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw == 0 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fx {
		goto q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fy
	if fy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	fz = m.G1
	Fn225(m, fz+35794, 479, fz+2828)
	a = m.M
	a9 = 0
	ba = b
f:
	m.G0 = ba + 112
	return a9
o:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bu == 0 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ft {
		goto e
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fu
	if fu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 35851
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 21106
	hG = m.G13
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, bt+104387, b+48)
	a = m.M
	goto o
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ca + 1
aL:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[2])))
	fO = m.Env.PyObject_HasAttrWithError(m, E, fN)
	a = m.M
	switch fO + 1 {
	case 0:
		bX = 487
		bY = E
		goto I
	case 1:
		goto aM
	default:
		d = E
	}
aN:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aO
	}
	bX = 489
	bY = d
I:
	fj = m.G1
	Fn225(m, fj+35794, bX, fj+2828)
	a = m.M
	V = 0
	D = b
	am = bY
h:
	fk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fk {
		goto J
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fl
	if fl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if bq == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	br = *(*int32)(unsafe.Add(a, uint32(D)+76))
	if br == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+80))
	if bs == 0 {
		a9 = V
		ba = D
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fq {
		a9 = V
		ba = D
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fr
	if fr != 0 {
		a9 = V
		ba = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	a9 = V
	ba = D
	goto f
E:
	if l2 != 2 {
		goto aK
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = b6 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < b7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = b7 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	fH = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < b8 {
		goto aR
	}
	fI = m.G11
	*(*int32)(unsafe.Add(a, uint32(fI))) = b8 + 1
aR:
	b9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	W = b9
	goto g
F:
	bA = 0
	fB = m.G1
	fC = Fn351(m, l3, l1+l2<<2, b+96, bA, b+72, l2, bx, fB+35851, bA)
	a = m.M
	if fC < bA {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 != 0 {
		bb = b3
		goto aS
	}
	fD = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b4 {
		goto aT
	}
	fE = m.G11
	*(*int32)(unsafe.Add(a, uint32(fE))) = b4 + 1
aT:
	b5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	bb = b5
aS:
	if 1 < uint32(l2) {
		W = bb
		goto g
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if fF == 0 {
		fs = l2
		goto H
	}
	bB = l2 + 1
	if bB == 2 {
		W = bb
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+72+bB<<2)))
	if fG == 0 {
		fs = bB
		goto H
	}
	W = bb
	goto g
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto F
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = b1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	goto G
aM:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cc = m.Env.PyObject_VectorcallMethod(m, fQ, b+96, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if cc == 0 {
		bX = 488
		bY = E
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto L
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	d = cc
	goto aN
aO:
	ch = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[3])))
	bE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[4])))
	fS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bE, fS)
	a = m.M
	if au == 0 {
		goto aX
	}
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		y = au
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ci + 1
	y = au
M:
	cl = 490
	bF = 0
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X == bF {
		eV = y
		eW = bF
		eX = cl
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
aY:
	fW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(fW))) = d
	fX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[5])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if co == 0 {
		goto aZ
	}
	fZ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d, cn)
	a = m.M
	an = fZ
a0:
	if an == 0 {
		z = y
		A = bF
		B = cl
		C = X
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f2 = m.G22
	if f1 == f2 {
		goto a1
	}
	av = y
	ct = b + 100
	ao = 0
	cu = -2147483646
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cv = 0
	n = Fn236(m, av, ct, cu, cv)
	a = m.M
	if ao == cv {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto O
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	cC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cC {
		goto Q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	if n == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f3 = m.G37
	if cE == f3 {
		goto a3
	}
	f4 = m.G32
	if cE != f4 {
		goto a4
	}
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if cF <= 1073741823 {
		goto a5
	}
	e = n
	bh = 0
	aw = 0
v:
	f7 = m.G5
	f8 = m.G11
	f9 = m.G12
	cM = base.B2i32(W == f9)
	h = 0
	N = bh
R:
	if aw != 0 {
		goto a6
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = m.G37
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga != gb {
		goto a7
	}
	if cN <= N {
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gc+N<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cO < 1073741824 {
		bL = bJ
		cQ = cO
		goto S
	}
	bM = bJ
T:
	c = bM
	bR = N + 1
a8:
	if h == 0 {
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto w
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = 0
	dq = 491
	dr = Fn443(m, c, f)
	a = m.M
	if dr < i {
		z = e
		A = c
		B = dq
		C = i
		goto a
	}
	if dr != 0 {
		goto U
	}
	gz = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5])))
	gA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dt == 0 {
		goto a9
	}
	gB = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, f, ds)
	a = m.M
	Z = gB
ba:
	if Z == 0 {
		z = e
		A = c
		B = dq
		C = i
		goto a
	}
	du = m.Env.PySequence_Contains(m, Z, c)
	a = m.M
	if 0 <= du {
		goto bb
	}
	ac = e
	ad = Z
	ae = c
	af = 491
j:
	eP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eP {
		aJ = ac
		aK = ae
		aL = af
		goto x
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eQ
	if eQ != 0 {
		aJ = ac
		aK = ae
		aL = af
		goto x
	}
	eR = ac
	eS = ad
	eT = ae
	eU = af
bc:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aJ = eR
	aK = eT
	aL = eU
x:
	if aJ != 0 {
		eV = aJ
		eW = aK
		eX = aL
		goto N
	}
	t = aK
	u = b
	v = g
	w = d
	x = aL
b:
	fe = m.G1
	Fn225(m, fe+35794, x, fe+2828)
	a = m.M
	a5 = 0
	a6 = t
	a7 = u
	bp = v
	a8 = w
bd:
	ff = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	if a6 == 0 {
		V = a5
		D = a7
		am = a8
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fh {
		V = a5
		D = a7
		am = a8
		goto h
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fi
	if fi != 0 {
		V = a5
		D = a7
		am = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	V = a5
	D = a7
	am = a8
	goto h
u:
	t = 0
	u = b
	v = g
	w = d
	x = 490
	goto b
aX:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto be
	}
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cj, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ck = Fn244(m, bE)
	a = m.M
	if ck == 0 {
		goto u
	}
	y = ck
	goto M
W:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	t = e8
	u = e9
	v = fa
	w = fb
	x = fc
	goto b
k:
	if al != 0 {
		goto bf
	}
	t = ag
	u = ah
	v = ai
	w = aj
	x = ak
	goto b
y:
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e4 {
		ag = aY
		ah = aZ
		ai = a1
		aj = a2
		ak = a3
		al = a4
		goto k
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5
	if e5 != 0 {
		ag = aY
		ah = aZ
		ai = a1
		aj = a2
		ak = a3
		al = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ag = aY
	ah = aZ
	ai = a1
	aj = a2
	ak = a3
	al = a4
	goto k
l:
	if aT == 0 {
		ag = aR
		ah = aS
		ai = aU
		aj = aV
		ak = aW
		al = aX
		goto k
	}
	aY = aR
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	goto y
z:
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		aR = aM
		aS = b
		aT = aN
		aU = g
		aV = d
		aW = aO
		aX = aQ
		goto l
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3
	if e3 != 0 {
		aR = aM
		aS = b
		aT = aN
		aU = g
		aV = d
		aW = aO
		aX = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aR = aM
	aS = b
	aT = aN
	aU = g
	aV = d
	aW = aO
	aX = aQ
	goto l
c:
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto X
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if r == 0 {
		aR = o
		aS = b
		aT = p
		aU = g
		aV = d
		aW = q
		aX = s
		goto l
	}
	aM = o
	aN = p
	aO = q
	aP = r
	aQ = s
	goto z
a:
	eZ = 0
	l = z
	o = A
	p = eZ
	q = B
	r = C
	s = eZ
	goto c
d:
	eY = 0
	l = I
	o = J
	p = eY
	q = K
	r = eY
	s = L
	goto c
N:
	I = eV
	J = eW
	K = eX
	L = 0
	goto d
aZ:
	f0 = m.Env.PyObject_GetAttr(m, d, cn)
	a = m.M
	an = f0
	goto a0
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cp + 1
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cq + 1
bh:
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	av = bG
	ct = b + 96
	ao = bH
	cu = 3
	goto a2
Z:
	if 1073741823 < bI {
		e = be
		bh = bf
		aw = bg
		goto v
	}
	cL = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		e = be
		bh = bf
		aw = bg
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = be
	bh = bf
	aw = bg
	goto v
a4:
	cI = 490
	cJ = 0
	bd = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if bd != 0 {
		goto bi
	}
	ac = 0
	ad = n
	ae = cJ
	af = cI
	goto j
a5:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	cH = 0
	be = n
	bI = cG
	bf = cH
	bg = cH
	goto Z
bi:
	f5 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(f5)+112))
	if cK == 0 {
		ac = bd
		ad = n
		ae = cJ
		af = cI
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(n)))
	be = bd
	bI = f6
	bf = -1
	bg = cK
	goto Z
A:
	hq = m.G1
	S = 494
	bn = m.Env.PyObject_Repr(m, ab)
	a = m.M
	if bn == 0 {
		goto aa
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[6])))
	hs = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ht = m.G25
	if hs == ht {
		F = bn
		goto bj
	}
	ep = Fn375(m, bn, hr)
	a = m.M
	if ep == 0 {
		goto aa
	}
	F = ep
bj:
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = m.G25
	if hu != hv {
		goto bk
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		T = d
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = es + 1
	T = d
ac:
	hw = m.G1
	bo = m.Env.PyObject_Repr(m, T)
	a = m.M
	if bo != 0 {
		goto bl
	}
	ar = T
	as = 0
B:
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	if eE <= 1073741823 {
		goto bm
	}
	l = e
	o = c
	p = 0
	q = S
	r = ar
	s = as
	goto c
C:
	hh = m.G1
	aD = 496
	bm = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if bm != 0 {
		goto bn
	}
	l = e
	o = c
	p = Q
	q = aD
	r = i
	s = 0
	goto c
U:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ad
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	g0 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[7])))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dQ == 0 {
		goto bo
	}
	g2 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, f, dP)
	a = m.M
	k = g2
bp:
	if k != 0 {
		goto bq
	}
	t = c
	u = b
	v = g
	w = d
	x = 501
	goto b
br:
	aJ = e
	aK = c
	aL = 498
	goto x
i:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	gg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = m.G25
	if gg != gh {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		Y = f
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
	Y = f
af:
	gi = m.G1
	cX = 0
	bi = m.Env.PyObject_Repr(m, Y)
	a = m.M
	if bi == cX {
		goto ag
	}
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[6])))
	gk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gl = m.G25
	if gk == gl {
		G = bi
		goto bt
	}
	cY = Fn375(m, bi, gj)
	a = m.M
	if cY == 0 {
		goto ag
	}
	G = cY
bt:
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto ah
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G25
	if gm != gn {
		goto bu
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		O = d
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
	O = d
ai:
	gp = m.G1
	bN = 500
	bj = m.Env.PyObject_Repr(m, O)
	a = m.M
	if bj == 0 {
		bO = O
		bP = bN
		goto D
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[6])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gs = m.G25
	if gr == gs {
		P = bj
		goto bv
	}
	c3 = Fn375(m, bj, gq)
	a = m.M
	if c3 == 0 {
		bO = O
		bP = bN
		goto D
	}
	P = c3
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	c6 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	gv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c9 = 25
	da = 31
	db = 2
	dc = 7
	ax = Fn442(m, b+96, 4, gv+gw+28, c8<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c8)>>(uint(db)%32))&dc|(c7<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c7)>>(uint(db)%32))&dc))
	a = m.M
	if ax != 0 {
		goto bw
	}
	aM = h
	aN = 0
	aO = bN
	aP = G
	aQ = P
	goto z
a6:
	cR = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cR != 0 {
		c = cR
		bR = N
		goto a8
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto i
	}
	gd = m.G27
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = Fn263(m, cS, ge)
	a = m.M
	if gf != 0 {
		goto bx
	}
	I = e
	J = h
	K = 490
	L = 0
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cQ + 1
	bM = bL
	goto T
a7:
	if cN <= N {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+16+N<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cP {
		bM = bK
		goto T
	}
	bL = bK
	cQ = cP
	goto S
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bs:
	cW = m.Env.PyObject_Str(m, f)
	a = m.M
	if cW != 0 {
		Y = cW
		goto af
	}
	t = h
	u = b
	v = g
	w = d
	x = 500
	goto b
ag:
	aY = h
	aZ = b
	a0 = Y
	a1 = g
	a2 = d
	a3 = 500
	a4 = cX
	goto y
bw:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	gx = m.G26
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	ay = Fn236(m, gy, b+92, -2147483647, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	dk = 500
	if ay == 0 {
		t = h
		u = b
		v = g
		w = d
		x = dk
		goto b
	}
	bQ = 0
	Fn273(m, ay, bQ, bQ, bQ)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dl {
		t = h
		u = b
		v = g
		w = d
		x = dk
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dm
	dn = 500
	if dm == 0 {
		e8 = h
		e9 = b
		fa = g
		fb = d
		fc = dn
		fd = ay
		goto W
	}
	t = h
	u = b
	v = g
	w = d
	x = dn
	goto b
D:
	aM = h
	aN = bO
	aO = bP
	aP = G
	aQ = 0
	goto z
bu:
	c2 = m.Env.PyObject_Str(m, d)
	a = m.M
	if c2 != 0 {
		O = c2
		goto ai
	}
	bO = 0
	bP = 500
	goto D
a9:
	gC = m.Env.PyObject_GetAttr(m, f, ds)
	a = m.M
	Z = gC
	goto ba
bb:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto an
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	if du == 1 {
		goto U
	}
	if cM|(base.B2i32(W == f8)|base.B2i32(W == f7)) != 0 {
		dz = cM
		goto ao
	}
	dx = 0
	dy = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dx <= dy {
		dz = dy
		goto ao
	}
	I = e
	J = c
	K = 493
	L = dx
	goto d
ao:
	if dz != 0 {
		goto by
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G25
	if gD != gE {
		goto bz
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		ab = f
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
	ab = f
	goto A
by:
	gF = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dD == 0 {
		goto bA
	}
	gH = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	j = gH
bB:
	if j != 0 {
		goto bC
	}
	z = e
	A = c
	B = 495
	C = i
	goto a
bz:
	dB = m.Env.PyObject_Str(m, f)
	a = m.M
	if dB != 0 {
		ab = dB
		goto A
	}
	z = e
	A = c
	B = 494
	C = i
	goto a
bA:
	gI = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	j = gI
	goto bB
bC:
	gJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[11])))
	gK = m.G5
	if az != gK {
		goto bD
	}
	gL = m.G5
	if j != gL {
		goto m
	}
	aA = 1
n:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if aA == 0 {
		goto bE
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = m.G25
	if gV != gW {
		goto bF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		Q = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ + 1
	Q = d
	goto C
bG:
	gU = m.Env.PyUnicode_Equal(m, j, az)
	a = m.M
	aA = base.B2i32(gU != 0)
	goto n
m:
	dE = 495
	H = m.Env.PyObject_RichCompare(m, j, az, int32(2))
	a = m.M
	if H == 0 {
		ac = e
		ad = j
		ae = c
		af = dE
		goto j
	}
	gP = m.G12
	if H == gP {
		goto aq
	}
	gQ = m.G11
	if H == gQ {
		goto aq
	}
	gR = m.G5
	if H != gR {
		goto bH
	}
aq:
	gS = m.G12
	bT = base.B2i32(H == gS)
bI:
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	if bT < 0 {
		ac = e
		ad = j
		ae = c
		af = dE
		goto j
	}
	aA = bT
	goto n
bD:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gM = m.G23
	if bS == gM {
		goto m
	}
	gN = m.G24
	if bS != gN {
		goto bJ
	}
	if j != az {
		goto m
	}
	aA = 1
	goto n
bJ:
	gO = m.G25
	if bS != gO {
		goto m
	}
	if j != az {
		goto bG
	}
	aA = 1
	goto n
bH:
	gT = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bT = gT
	goto bI
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gX = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[11])))
	if dL <= bk {
		goto as
	}
	if bk <= dL>>1 {
		goto as
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dM + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	gY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+bk<<2))) = bl
	h = c
	N = bR
	goto R
bF:
	dK = m.Env.PyObject_Str(m, d)
	a = m.M
	if dK != 0 {
		Q = dK
		goto C
	}
	z = e
	A = c
	B = 496
	C = i
	goto a
as:
	gZ = m.Env.PyList_Append(m, g, bl)
	a = m.M
	if gZ != -1 {
		h = c
		N = bR
		goto R
	}
	goto br
bo:
	g3 = m.Env.PyObject_GetAttr(m, f, dP)
	a = m.M
	k = g3
	goto bp
bq:
	g4 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[7])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dS == 0 {
		goto bL
	}
	g6 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	aa = g6
bM:
	ap = 501
	if aa == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	dT = m.Env.PyObject_Size(m, aa)
	a = m.M
	if dT != -1 {
		goto bN
	}
	l = k
	o = c
	p = aa
	q = ap
	r = i
	s = 0
	goto c
bL:
	g7 = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	aa = g7
	goto bM
bN:
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto at
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	dW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dW)+56))
	if bU == 0 {
		goto au
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if g8 == 0 {
		goto au
	}
	aB = m.Env.PyLong_FromSsize_t(m, dT)
	a = m.M
	if aB == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	dX = m.G5
	aC = m.Env.PySlice_New(m, aB, dX, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	if aC == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aq = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, k, aC)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto aw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	if aq == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto ax
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	ha = m.Env.PyList_Extend(m, g, aq)
	a = m.M
	if ha != -1 {
		goto bO
	}
	aY = c
	aZ = b
	a0 = aq
	a1 = g
	a2 = d
	a3 = 501
	a4 = 0
	goto y
au:
	hc = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hc
	hd = m.G1
	he = m.G13
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+52717, b)
	a = m.M
	z = k
	A = c
	B = ap
	C = i
	goto a
bO:
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto ay
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d6 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d8
	hb = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	d9 = m.Env.PyObject_VectorcallMethod(m, hb, b+96, int32(-2147483644), int32(0))
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if d9 != 0 {
		a5 = d9
		a6 = c
		a7 = b
		bp = g
		a8 = d
		goto bd
	}
	t = c
	u = b
	v = g
	w = d
	x = 502
	goto b
bn:
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[6])))
	hj = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hk = m.G25
	if hj == hk {
		R = bm
		goto aA
	}
	ec = Fn375(m, bm, hi)
	a = m.M
	if ec != 0 {
		R = ec
		goto aA
	}
	l = e
	o = c
	p = Q
	q = aD
	r = i
	s = 0
	goto c
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	ef = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	hn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aE = Fn442(m, b+96, 3, hn+33, eg<<25>>31+int32(uint32(eg)>>2)&7)
	a = m.M
	if aE == 0 {
		l = e
		o = c
		p = 0
		q = aD
		r = i
		s = R
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eh {
		goto aC
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ei
	if ei != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	ho = m.G26
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aF = Fn236(m, hp, b+92, -2147483647, bV)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	if aF == 0 {
		I = e
		J = c
		K = aD
		L = bV
		goto d
	}
	aG = 0
	Fn273(m, aF, aG, aG, aG)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		I = e
		J = c
		K = aD
		L = aG
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	en = 496
	eo = 0
	if em != 0 {
		l = e
		o = c
		p = eo
		q = en
		r = eo
		s = aG
		goto c
	}
	eR = e
	eS = aF
	eT = c
	eU = en
	goto bc
aa:
	eO = 0
	l = e
	o = c
	p = eO
	q = S
	r = ab
	s = eO
	goto c
bm:
	eN = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eN
	if eN == 0 {
		goto bQ
	}
	l = e
	o = c
	p = 0
	q = S
	r = ar
	s = as
	goto c
bR:
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aF:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	hE = m.G26
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	aI = Fn236(m, hF, b+92, -2147483647, bW)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	if aI == 0 {
		I = e
		J = c
		K = S
		L = bW
		goto d
	}
	at = 0
	Fn273(m, aI, at, at, at)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		I = e
		J = c
		K = S
		L = at
		goto d
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		I = e
		J = c
		K = S
		L = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	I = e
	J = c
	K = S
	L = at
	goto d
bk:
	et = m.Env.PyObject_Str(m, d)
	a = m.M
	if et != 0 {
		T = et
		goto ac
	}
	eu = 0
	ar = eu
	as = eu
	goto B
bl:
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[6])))
	hy = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hz = m.G25
	if hy == hz {
		U = bo
		goto aH
	}
	ev = Fn375(m, bo, hx)
	a = m.M
	if ev != 0 {
		U = ev
		goto aH
	}
	ar = T
	as = 0
	goto B
aH:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aI
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	ey = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	hC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eA = 25
	eB = 31
	eC = 2
	eD = 7
	aH = Fn442(m, b+96, 3, hC+hD+26, ez<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ez)>>(uint(eC)%32))&eD|(ey<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ey)>>(uint(eC)%32))&eD))
	a = m.M
	if aH != 0 {
		goto bR
	}
	ar = 0
	as = U
	goto B
bQ:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = e
	o = c
	p = 0
	q = S
	r = ar
	s = as
	goto c
bf:
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(e6 <= 1073741823) {
		t = ag
		u = ah
		v = ai
		w = aj
		x = ak
		goto b
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		t = ag
		u = ah
		v = ai
		w = aj
		x = ak
		goto b
	}
	e8 = ag
	e9 = ah
	fa = ai
	fb = aj
	fc = ak
	fd = al
	goto W
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, gU, b, cM, ce, cf, cN, cg, cO, ch, gV, gW, cP, gX, cQ, gY int32
	var cR, bp, gZ, ci, g0, cj, cS, ck, cT, g1, cU, g2, cV, bq, g3, g4 int32
	var g5, D, z, cW, k, cX, ad, g6, g7, g8, cY, g9, ha, cZ, c0, c1 int32
	var c2, c3, c4, f, hb, hc, c5, hd, c6, he, hf, ae, hg, c7, hh, cl int32
	var hi, a0, c8, c9, hj, hk, hl, hm, hn, da, aI, db, dc, dd, de, ho int32
	var hp, aJ, df, hq, dg, hr, dh, hs, e, ht, di, hu, dj, hv, hw, A int32
	var hx, cm, dk, dl, dm, dn, hy, hz, hA, hB, d, aK, do, dp, hC, dq int32
	var hD, dr, hE, hF, B, hG, cn, ds, dt, du, dv, hH, hI, hJ, hK, c int32
	var dw, dx, dy, hL, hM, hN, hO, dz, dA, dB, br, hP, hQ, dC, hR, hS int32
	var a1, bs, dD, dE, dF, a2, dG, aL, dH, dI, dJ, dK, co, dL, dM, hT int32
	var dN, hU, dO, hV, hW, x, hX, hY, hZ, h0, dP, dQ, bt, dR, dS, dT int32
	var dU, dV, dW, dX, cp, bu, dY, h1, cq, h2, a3, dZ, d0, h3, h4, h5 int32
	var d1, y, h6, d2, h7, d3, h8, h9, E, d4, d5, cr, ia, d6, ib, d7 int32
	var ic, id, aM, bv, d8, d9, ie, ig, cs, ct, ea, eb, ec, ed, ee, aN int32
	var ef, a4, eg, h, eh, ei, ej, ek, el, em, en, eo, bw, cu, ih, ii int32
	var ij, ep, eq, ik, il, v, er, im, in, es, et, eu, bx, io, ev, ew int32
	var ex, ip, cv, by, bz, bA, ey, bB, g, a5, cw, j, af, l, n, iq int32
	var ir, ez, is, cx, eA, cy, eB, cz, eC, cA, eD, eE, it, iu, iv, eF int32
	var eG, eH, eI, eJ, i, eK, eL, iw, ix, eM, eN, bC, eO, iy, eP, cB int32
	var eQ, eR, a6, iz, iA, iB, iC, eS, eT, eU, iD, iE, iF, bD, eV, cC int32
	var eW, eX, cD, eY, a7, a8, eZ, e0, w, e1, e2, iG, cE, Q, a9, iH int32
	var iI, e3, e4, e5, e6, e7, F, G, e8, e9, fa, fb, fc, iJ, iK, o int32
	var fd, fe, ff, fg, fh, fi, iL, iM, ba, bb, fj, fk, cF, cG, fl, fm int32
	var bE, R, bF, ag, fn, bc, fo, fp, fq, fr, fs, ft, fu, iN, iO, fv int32
	var iP, fw, iQ, fx, iR, iS, cH, fy, fz, fA, fB, cI, iT, fC, fD, iU int32
	var iV, iW, H, I, J, K, L, N, O, P, fE, fF, bG, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, cJ, fO, fP, fQ, fR, fS, fT, aO, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, S, T, U, V, W, X, Y, Z, aa, ab, ac, f8, f9, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, bT, bU, bV, bW, gn, p, q, r, s, t int32
	var u, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, gp, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var gq, gr, aC, aD, C, aY, aE, aF, aZ, aG, aH, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, b7, gG, gH, b8, gI, gJ, b9 int32
	var gK, gL, gM, ca, iX, iY, iZ, cb, gN, gO, cc, gP, gQ, cd, gR, gS int32
	var gT, bn, bo int32
	var i0, i1 int64
	_, _, _, _, _ = g5, iC, iF, iW, iZ
	cL = 0
	gU = m.G0
	b = gU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cM = m.G1
	i0 = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i1
	if l3 == cL {
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce < 0 {
		goto m
	}
	if ce == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 43012
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 21106
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bq+104387, b+48)
	a = m.M
f:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cc == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
n:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cd == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gR {
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gS
	if gS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
o:
	gT = m.G1
	Fn225(m, gT+42980, 564, gT+2828)
	a = m.M
	bn = b
	bo = 0
g:
	m.G0 = bn + 144
	return bo
m:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cb == 0 {
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gN {
		goto f
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gO
	if gO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca + 43012
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca + 21106
	iX = m.G13
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, ca+104387, b+80)
	a = m.M
	goto m
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cW + 1
aI:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cX + 1
aJ:
	ad = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[2])))
	g8 = m.Env.PyObject_HasAttrWithError(m, z, g7)
	a = m.M
	switch g8 + 1 {
	case 0:
		aP = ad
		aQ = ad
		aR = z
		aS = ad
		aT = ad
		aU = D
		aV = 571
		aW = ad
		aX = ad
		goto e
	case 1:
		goto aK
	default:
		f = z
	}
aL:
	hb = m.G5
	if D != hb {
		e = D
		goto i
	}
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[19])))
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if c6 == 0 {
		goto aM
	}
	he = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, k, c5)
	a = m.M
	ae = he
aN:
	hg = m.G5
	if ae != 0 {
		goto aO
	}
	bT = f
	bU = hg
	bV = 574
	bW = 0
p:
	gn = 0
	p = gn
	q = gn
	r = bT
	s = bU
	t = bV
	u = bW
a:
	cK = 0
	aP = p
	aQ = q
	aR = r
	aS = cK
	aT = cK
	aU = s
	aV = t
	aW = u
	aX = cK
e:
	gp = m.G1
	Fn225(m, gp+42980, aV, gp+2828)
	a = m.M
	bd = aP
	be = aQ
	bf = b
	bg = aR
	bh = aS
	bi = aT
	bj = aU
	bk = ad
	bl = aW
	bm = aX
q:
	if bl == 0 {
		aC = bd
		aD = be
		C = bf
		aY = bg
		aE = bh
		aF = bi
		aZ = bj
		aG = bk
		aH = bm
		goto r
	}
	bX = bd
	bY = be
	bZ = bf
	b0 = bg
	b1 = bh
	b2 = bi
	b3 = bj
	b4 = bk
	b5 = bl
	b6 = bm
aP:
	gq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gq {
		aC = bX
		aD = bY
		C = bZ
		aY = b0
		aE = b1
		aF = b2
		aZ = b3
		aG = b4
		aH = b6
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gr
	if gr != 0 {
		aC = bX
		aD = bY
		C = bZ
		aY = b0
		aE = b1
		aF = b2
		aZ = b3
		aG = b4
		aH = b6
		goto r
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	aC = bX
	aD = bY
	C = bZ
	aY = b0
	aE = b1
	aF = b2
	aZ = b3
	aG = b4
	aH = b6
r:
	if aC == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aD == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto u
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gy {
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gz
	if gz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto w
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gC {
		goto L
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gD
	if gD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
L:
	gE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if b7 == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gG {
		goto x
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH
	if gH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if b8 == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+136))
	if b9 == 0 {
		bn = C
		bo = aG
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gK {
		bn = C
		bo = aG
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gL
	if gL != 0 {
		bn = C
		bo = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bn = C
	bo = aG
	goto g
H:
	if l2 != 2 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < cS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = cS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = cT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	g1 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < cU {
		goto aS
	}
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g2))) = cU + 1
aS:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	D = cV
	goto h
I:
	ch = 0
	gV = m.G1
	gW = Fn351(m, l3, l1+l2<<2, b+112, ch, b+128, l2, ce, gV+43012, ch)
	a = m.M
	if gW < ch {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cP != 0 {
		bp = cP
		goto aT
	}
	gX = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < cQ {
		goto aU
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = cQ + 1
aU:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cR
	bp = cR
aT:
	if 1 < uint32(l2) {
		D = bp
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if gZ == 0 {
		gM = l2
		goto K
	}
	ci = l2 + 1
	if ci == 2 {
		D = bp
		goto h
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b+128+ci<<2)))
	if g0 == 0 {
		gM = ci
		goto K
	}
	D = bp
	goto h
J:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < cO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = cO + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	goto I
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = cN + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	goto J
aK:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	cZ = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, ha, b+112, int32(-2147483646), cZ)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if c0 == 0 {
		bT = z
		bU = D
		bV = 572
		bW = cZ
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto O
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	f = c0
	goto aL
P:
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	aP = ge
	aQ = gf
	aR = f
	aS = gg
	aT = gh
	aU = gi
	aV = gj
	aW = gk
	aX = gl
	goto e
j:
	if aB == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aA == 0 {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gc {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd
	if gd != 0 {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	ge = as
	gf = at
	gg = au
	gh = av
	gi = aw
	gj = ax
	gk = ay
	gl = az
	gm = aA
	goto P
b:
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f8 {
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ac
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f9
	if f9 != 0 {
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	as = S
	at = T
	au = U
	av = V
	aw = W
	ax = X
	ay = Y
	az = Z
	aA = aa
	aB = ac
	goto j
c:
	if aq == 0 {
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = ar
		goto j
	}
	S = ah
	T = ai
	U = aj
	V = ak
	W = al
	X = am
	Y = an
	Z = ao
	aa = ap
	ab = aq
	ac = ar
	goto b
Q:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	ah = fW
	ai = fY
	aj = fZ
	ak = f0
	al = f1
	am = f2
	an = f3
	ao = f4
	ap = f5
	aq = f6
	ar = f7
	goto c
R:
	fU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fU {
		ah = bH
		ai = bJ
		aj = bK
		ak = bL
		al = bM
		am = bN
		an = bO
		ao = bP
		ap = bQ
		aq = bR
		ar = bS
		goto c
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fV
	if fV != 0 {
		ah = bH
		ai = bJ
		aj = bK
		ak = bL
		al = bM
		am = bN
		an = bO
		ao = bP
		ap = bQ
		aq = bR
		ar = bS
		goto c
	}
	fW = bH
	fX = bI
	fY = bJ
	fZ = bK
	f0 = bL
	f1 = bM
	f2 = bN
	f3 = bO
	f4 = bP
	f5 = bQ
	f6 = bR
	f7 = bS
	goto Q
S:
	aO = 0
	bH = fO
	bI = fP
	bJ = fQ
	bK = aO
	bL = aO
	bM = fR
	bN = fS
	bO = fT
	bP = aO
	bQ = aO
	bR = aO
	bS = aO
	goto R
T:
	cJ = 0
	fO = cJ
	fP = ae
	fQ = cJ
	fR = fN
	fS = 574
	fT = cJ
	goto S
i:
	ht = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[20])))
	hu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if dj == 0 {
		goto aY
	}
	hv = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, k, di)
	a = m.M
	A = hv
aZ:
	if A != 0 {
		goto a0
	}
	bT = f
	bU = e
	bV = 575
	bW = 0
	goto p
aM:
	hf = m.Env.PyObject_GetAttr(m, k, c5)
	a = m.M
	ae = hf
	goto aN
aO:
	c7 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[3])))
	cl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[21])))
	hi = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hh, cl, hi)
	a = m.M
	if a0 == 0 {
		goto a1
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		aI = a0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
	aI = a0
U:
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	dd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	ho = m.G11
	hp = m.G12
	if ae == aI {
		goto a2
	}
	aJ = ho
a3:
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < df {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = df + 1
a4:
	hq = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < dg {
		e = aJ
		goto i
	}
	hr = m.G5
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = dh
	if dh != 0 {
		e = aJ
		goto i
	}
	hs = m.G5
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	e = aJ
	goto i
a1:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto a5
	}
	hj = m.G17
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.G5
	hm = m.Env.PyErr_GivenExceptionMatches(m, c9, hk)
	a = m.M
	if hm == 0 {
		fN = hl
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	hn = m.G5
	da = Fn244(m, cl)
	a = m.M
	if da == 0 {
		fN = hn
		goto T
	}
	aI = da
	goto U
a2:
	aJ = hp
	goto a3
aY:
	hw = m.Env.PyObject_GetAttr(m, k, di)
	a = m.M
	A = hw
	goto aZ
a0:
	hx = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[22])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	if dm == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto X
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, A, cm)
	a = m.M
	d = hy
Y:
	if d != 0 {
		goto a6
	}
	aK = 0
	H = aK
	I = A
	J = aK
	K = aK
	L = aK
	N = 575
	O = aK
	P = aK
d:
	fE = *(*int32)(unsafe.Add(a, uint32(I)))
	if fE <= 1073741823 {
		goto a7
	}
	ah = H
	ai = J
	aj = K
	ak = L
	al = e
	am = N
	an = d
	ao = O
	ap = 0
	aq = P
	ar = 0
	goto c
X:
	if dl == 0 {
		goto a8
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if hz != 0 {
		hA = Fn364(m, A, cm)
		a = m.M
		d = hA
		goto Y
	}
a8:
	hB = Fn365(m, A, cm)
	a = m.M
	d = hB
	goto Y
Z:
	p = c
	q = aL
	r = f
	s = e
	t = 583
	u = d
	goto a
aa:
	fM = 0
	S = c
	T = fG
	U = fH
	V = fI
	W = e
	X = fJ
	Y = d
	Z = fK
	aa = fM
	ab = fL
	ac = fM
	goto b
a6:
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto ab
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	hC = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[20])))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if dr == 0 {
		goto a9
	}
	hE = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, f, dq)
	a = m.M
	B = hE
ba:
	if B != 0 {
		goto bb
	}
	bT = f
	bU = e
	bV = 576
	bW = d
	goto p
a9:
	hF = m.Env.PyObject_GetAttr(m, f, dq)
	a = m.M
	B = hF
	goto ba
bb:
	hG = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[22])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if du == 0 {
		goto ac
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto ac
	}
	hH = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, B, cn)
	a = m.M
	c = hH
ad:
	if c != 0 {
		goto bc
	}
	dw = 0
	fO = dw
	fP = B
	fQ = dw
	fR = e
	fS = 576
	fT = d
	goto S
ac:
	if dt == 0 {
		goto bd
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if hI != 0 {
		hJ = Fn364(m, B, cn)
		a = m.M
		c = hJ
		goto ad
	}
bd:
	hK = Fn365(m, B, cn)
	a = m.M
	c = hK
	goto ad
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	hL = m.G12
	if c == hL {
		goto af
	}
	hM = m.G11
	if c == hM {
		goto af
	}
	hN = m.G5
	if c != hN {
		goto be
	}
af:
	hO = m.G12
	dB = base.B2i32(c == hO)
bf:
	if dB != 0 {
		goto bg
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hQ
	dC = 578
	hR = m.G26
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	a1 = Fn236(m, hS, b+116, -2147483647, br)
	a = m.M
	if a1 == br {
		p = c
		q = br
		r = f
		s = e
		t = dC
		u = d
		goto a
	}
	bs = 0
	Fn273(m, a1, bs, bs, bs)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		p = c
		q = bs
		r = f
		s = e
		t = dC
		u = d
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	dF = 578
	a2 = 0
	if dE != 0 {
		p = c
		q = a2
		r = f
		s = e
		t = dF
		u = d
		goto a
	}
	ge = c
	gf = a2
	gg = a2
	gh = a2
	gi = e
	gj = dF
	gk = d
	gl = a2
	gm = a1
	goto P
be:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bf
	}
	p = c
	q = dz
	r = f
	s = e
	t = 577
	u = d
	goto a
bg:
	dG = 579
	aL = 0
	dH = m.Env.PyObject_Size(m, d)
	a = m.M
	if dH == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = dG
		u = d
		goto a
	}
	dI = m.Env.PyObject_Size(m, c)
	a = m.M
	if dI == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = dG
		u = d
		goto a
	}
	if dI <= dH {
		goto bh
	}
	dJ = m.G11
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK < 1073741824 {
		dW = dK
		goto ag
	}
	cp = dJ
ah:
	bu = 0
	bX = c
	bY = bu
	bZ = b
	b0 = f
	b1 = bu
	b2 = bu
	b3 = e
	b4 = cp
	b5 = d
	b6 = bu
	goto aP
ai:
	dY = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[24])))
	h2 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, h1, cq, h2)
	a = m.M
	if a3 == 0 {
		goto bi
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dZ {
		y = a3
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dZ + 1
	y = a3
aj:
	h6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[19])))
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if d3 == 0 {
		goto bj
	}
	h8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, k, d2)
	a = m.M
	E = h8
bk:
	d4 = 583
	d5 = 0
	if E != 0 {
		goto bl
	}
	cr = 0
	fG = d5
	fH = cr
	fI = cr
	fJ = d4
	fK = cr
	fL = y
	goto aa
ag:
	dX = m.G11
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW + 1
	cp = dX
	goto ah
bh:
	co = 581
	dL = m.Env.PyObject_Size(m, d)
	a = m.M
	if dL == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	dM = m.Env.PyObject_Size(m, c)
	a = m.M
	if dM == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	if dL <= dM {
		goto ai
	}
	hT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[25])))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dO == 0 {
		goto bm
	}
	hV = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, f, dN)
	a = m.M
	x = hV
bn:
	if x == 0 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	hX = m.G12
	if x == hX {
		goto ak
	}
	hY = m.G11
	if x == hY {
		goto ak
	}
	hZ = m.G5
	if x != hZ {
		goto bo
	}
ak:
	h0 = m.G12
	dR = base.B2i32(x == h0)
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		goto al
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	if dR == 0 {
		goto ai
	}
	dU = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= dV {
		cp = dU
		goto ah
	}
	dW = dV
	goto ag
bm:
	hW = m.Env.PyObject_GetAttr(m, f, dN)
	a = m.M
	x = hW
	goto bn
bo:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bp
	}
	bt = 0
	H = c
	I = x
	J = bt
	K = bt
	L = bt
	N = 581
	O = bt
	P = dP
	goto d
bi:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bq
	}
	h3 = m.G17
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, d0, h4)
	a = m.M
	if h5 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	d1 = Fn244(m, cq)
	a = m.M
	if d1 == 0 {
		goto Z
	}
	y = d1
	goto aj
bj:
	h9 = m.Env.PyObject_GetAttr(m, k, d2)
	a = m.M
	E = h9
	goto bk
bl:
	ia = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[26])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if d7 == 0 {
		goto br
	}
	ic = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, E, d6)
	a = m.M
	aM = ic
bs:
	if aM != 0 {
		goto bt
	}
	bv = 0
	S = c
	T = d5
	U = bv
	V = bv
	W = e
	X = d4
	Y = d
	Z = bv
	aa = bv
	ab = y
	ac = E
	goto b
br:
	id = m.Env.PyObject_GetAttr(m, E, d6)
	a = m.M
	aM = id
	goto bs
bt:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto am
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	ie = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G22
	if ie == ig {
		goto bu
	}
	ee = b + 116
	aN = 0
	ef = -2147483646
	a4 = y
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	eg = 0
	h = Fn236(m, a4, ee, ef, eg)
	a = m.M
	if aN == eg {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	el = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < el {
		goto ao
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = em
	if em != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	if h != 0 {
		goto bw
	}
	p = c
	q = 0
	r = f
	s = e
	t = 583
	u = d
	goto a
bu:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ea {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ea + 1
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eb + 1
by:
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	ee = b + 112
	aN = ct
	ef = 3
	a4 = cs
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	en = b + 116
	eo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[27])))
	cu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[28])))
	if cu != ih {
		goto bz
	}
	ep = 24
bA:
	eq = *(*int32)(unsafe.Add(a, uint32(bw+ep)))
	if eq == 0 {
		goto aq
	}
	ik = m.T0[eq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bw, en, -2147483646, 0)
	a = m.M
	v = ik
bB:
	if v != 0 {
		goto bC
	}
	p = c
	q = h
	r = f
	s = e
	t = 584
	u = d
	goto a
aq:
	il = m.Env.PyObject_VectorcallDict(m, bw, en, int32(-2147483646), int32(0))
	a = m.M
	v = il
	goto bB
bz:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+85)))
	if ii&8 == 0 {
		goto aq
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+28))
	ep = ij
	goto bA
bC:
	er = *(*int32)(unsafe.Add(a, uint32(v)+4))
	im = m.G37
	if er == im {
		goto bD
	}
	in = m.G32
	if er != in {
		goto bE
	}
bD:
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if es <= 1073741823 {
		goto bF
	}
	bB = 0
	g = v
	a5 = 0
B:
	cw = 0
	j = cw
	af = bB
	l = cw
	n = cw
bG:
	if a5 != 0 {
		goto bH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ir = m.G37
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iq != ir {
		goto bI
	}
	if ez <= af {
		goto k
	}
	is = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(is+af<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if eA < 1073741824 {
		cz = cx
		eC = eA
		goto ar
	}
	cA = cx
as:
	i = cA
	eK = af + 1
bJ:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iw = m.G32
	if eL == iw {
		goto bK
	}
	ix = m.G37
	if eL != ix {
		goto bL
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eM != 2 {
		a6 = eM
		goto at
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eO {
		eP = eN
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO + 1
	iy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eP = iy
bM:
	cB = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if eQ <= 1073741823 {
		eX = eQ
		cD = cB
		eY = bC
		goto au
	}
	a7 = cB
	a8 = bC
av:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		F = a7
		G = a8
		goto l
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 == 0 {
		e5 = i
		e6 = a7
		e7 = a8
		goto aw
	}
	F = a7
	G = a8
l:
	if n == 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e9
	if e9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto D
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fc + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	o = m.Env.PyObject_VectorcallMethod(m, iK, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto ax
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	if o != 0 {
		goto bO
	}
	ff = 0
	S = c
	T = h
	U = G
	V = F
	W = e
	X = 585
	Y = d
	Z = j
	aa = ff
	ab = g
	ac = ff
	goto b
ay:
	if 1073741823 < cv {
		bB = by
		g = bz
		a5 = bA
		goto B
	}
	ey = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	if ey != 0 {
		bB = by
		g = bz
		a5 = bA
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bB = by
	g = bz
	a5 = bA
	goto B
bE:
	bx = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bx != 0 {
		goto bP
	}
	ew = 0
bQ:
	ex = 0
	H = c
	I = v
	J = h
	K = ex
	L = ex
	N = 584
	O = 0
	P = ew
	goto d
bF:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = et
	eu = 0
	cv = et
	by = eu
	bz = v
	bA = eu
	goto ay
bR:
	ip = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = ip
	by = -1
	bz = bx
	bA = ev
	goto ay
bP:
	io = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(io)+112))
	if ev != 0 {
		goto bR
	}
	ew = bx
	goto bQ
az:
	fz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fz {
		goto aA
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fA
	if fA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	fB = 584
	cI = 0
	iT = Fn420(m)
	a = m.M
	if iT == cI {
		goto bS
	}
	S = c
	T = h
	U = n
	V = l
	W = e
	X = fB
	Y = d
	Z = j
	aa = Q
	ab = g
	ac = cI
	goto b
bT:
	iO = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < fv {
		goto bU
	}
	iP = m.G11
	*(*int32)(unsafe.Add(a, uint32(iP))) = fv + 1
bU:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	iQ = m.G11
	if 1073741823 < fw {
		cH = iQ
		goto aB
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	iR = m.G11
	if fx != 0 {
		cH = iR
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	iS = m.G11
	cH = iS
aB:
	bd = c
	be = h
	bf = b
	bg = f
	bh = G
	bi = F
	bj = e
	bk = cH
	bl = d
	bm = o
	goto q
k:
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	eH = m.G12
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		bd = c
		be = h
		bf = b
		bg = f
		bh = n
		bi = l
		bj = e
		bk = eH
		bl = d
		bm = j
		goto q
	}
	eJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	bd = c
	be = h
	bf = b
	bg = f
	bh = n
	bi = l
	bj = e
	bk = eJ
	bl = d
	bm = j
	goto q
bH:
	eD = m.T0[a5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if eD != 0 {
		i = eD
		eK = af
		goto bJ
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto k
	}
	it = m.G27
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = Fn263(m, eE, iu)
	a = m.M
	if iv != 0 {
		goto bV
	}
	fG = h
	fH = n
	fI = l
	fJ = 584
	fK = j
	fL = g
	goto aa
ar:
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
	cA = cz
	goto as
bI:
	if ez <= af {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g+16+af<<2)))
	eB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eB {
		cA = cy
		goto as
	}
	cz = cy
	eC = eB
	goto ar
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aw:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	F = e6
	G = e7
	goto l
bL:
	w = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if w != 0 {
		goto bW
	}
	H = c
	I = i
	J = h
	K = n
	L = l
	N = 584
	O = j
	P = g
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(cD))) = eX + 1
	a7 = cD
	a8 = eY
	goto av
bX:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eV {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eV + 1
bY:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= eW {
		a7 = cC
		a8 = bD
		goto av
	}
	eX = eW
	cD = cC
	eY = bD
	goto au
at:
	if a6 < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iz = m.G1
	iA = m.G26
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+104471, b)
	a = m.M
	H = c
	I = i
	J = h
	K = n
	L = l
	N = 584
	O = j
	P = g
	goto d
bK:
	eR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eR == 2 {
		goto bX
	}
	a6 = eR
	goto at
bZ:
	eS = 584
	if a6 < 0 {
		H = c
		I = i
		J = h
		K = n
		L = l
		N = eS
		O = j
		P = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	eT = m.G1
	if a6 == 1 {
		goto b0
	}
	eU = 21106
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eT + eU
	iD = m.G26
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, eT+41674, b+16)
	a = m.M
	H = c
	I = i
	J = h
	K = n
	L = l
	N = eS
	O = j
	P = g
	goto d
b0:
	eU = 104795
	goto b1
bW:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	iG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	Q = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Q == 0 {
		fy = 0
		goto az
	}
	a9 = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if a9 == 0 {
		fy = 1
		goto az
	}
	iH = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	iI = Fn419(m, iH, 2)
	a = m.M
	if !(0 <= iI) {
		bH = c
		bI = a9
		bJ = h
		bK = n
		bL = l
		bM = e
		bN = 584
		bO = d
		bP = j
		bQ = Q
		bR = g
		bS = w
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e3 {
		F = a9
		G = Q
		goto l
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e4
	if e4 != 0 {
		F = a9
		G = Q
		goto l
	}
	e5 = w
	e6 = a9
	e7 = Q
	goto aw
bO:
	if j == 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto E
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fi + 1
b2:
	iL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iM = m.G22
	if iL == iM {
		goto b3
	}
	bE = -2147483647
	R = 0
	bF = b + 116
	ag = o
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	fn = 0
	bc = Fn236(m, ag, bF, bE, fn)
	a = m.M
	if R == fn {
		goto G
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fo {
		goto G
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fq {
		goto aE
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	if fr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	if bc != 0 {
		goto b4
	}
	fs = 0
	ah = c
	ai = h
	aj = G
	ak = F
	al = e
	am = 586
	an = d
	ao = o
	ap = fs
	aq = g
	ar = fs
	goto c
b3:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fj {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj + 1
b5:
	fk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fk + 1
b6:
	cF = 2
	cG = b + 112
	fl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fl {
		bE = cF
		R = bb
		bF = cG
		ag = ba
		goto F
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fm
	if fm != 0 {
		bE = cF
		R = bb
		bF = cG
		ag = ba
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bE = cF
	R = bb
	bF = cG
	ag = ba
	goto F
b4:
	ft = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ft {
		goto aF
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fu
	if fu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aF:
	iN = m.G5
	if bc != iN {
		j = o
		af = eK
		l = F
		n = G
		goto bG
	}
	goto bT
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fC = m.G1
	if Q != 0 {
		goto b7
	}
	fD = 21106
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC + fD
	iU = m.G26
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, fC+41674, b+32)
	a = m.M
	S = c
	T = h
	U = n
	V = l
	W = e
	X = fB
	Y = d
	Z = j
	aa = Q
	ab = g
	ac = cI
	goto b
b7:
	fD = 104795
	goto b8
a7:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fF
	bG = 0
	if fF != 0 {
		ah = H
		ai = J
		aj = K
		ak = L
		al = e
		am = N
		an = d
		ao = O
		ap = bG
		aq = P
		ar = bG
		goto c
	}
	fW = H
	fX = I
	fY = J
	fZ = K
	f0 = L
	f1 = e
	f2 = N
	f3 = d
	f4 = O
	f5 = bG
	f6 = P
	f7 = bG
	goto Q
}
func Fn954(m *base.Module, l0 int32) int32 {
	Fn948(m, l0)
	return 0
}
func Fn2790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bT, fr, az, bU, a0, bV, a1, bW, fs, ft, a2, bX, a3, bY int32
	var aA, fu, fv, fw, fx, fy, bZ, a4, a5, b0, fz, b1, b2, a6, J, K int32
	var fA, fB, fC, fD, b3, b4, d, c, fE, a7, fF, W, b5, b6, fG, fH int32
	var fI, b7, t, fJ, fK, a8, a9, b8, b9, ca, cb, X, cc, L, cd, h int32
	var ce, cf, cg, ch, ci, cj, fL, fM, fN, fO, ck, cl, cm, cn, co, fP int32
	var cp, fQ, ba, fR, Y, cq, cr, fS, fT, fU, cs, j, fV, ct, fW, cu int32
	var fX, fY, u, cv, cw, fZ, cx, f0, cy, f1, f2, v, cz, cA, cB, f3 int32
	var cC, f4, cD, f5, f6, k, cE, cF, cG, cH, f7, f8, f9, ga, l, bb int32
	var bc, cI, cJ, gb, gc, bd, be, cK, cL, cM, cN, Z, N, cO, cP, aa int32
	var cQ, cR, cS, cT, bf, gd, ge, bg, bh, cU, cV, cW, cX, O, cY, cZ int32
	var ab, c0, c1, c2, c3, c4, c5, c6, c7, c8, gf, bi, gg, ac, c9, da int32
	var gh, gi, gj, db, w, gk, gl, bj, bk, dc, dd, de, df, P, ad, dg int32
	var dh, e, di, dj, dk, dl, dm, bl, gm, dn, gn, gp, bm, gq, gr, do int32
	var bn, dp, dq, dr, gs, ds, gt, dt, gu, gv, gw, bo, gx, gy, du, aB int32
	var dv, dw, gz, gA, dx, gB, dy, gC, f, dz, gD, bp, gE, ae, dA, dB int32
	var gF, gG, gH, dC, x, gI, dD, dE, bq, dF, Q, gJ, gK, br, bs, dG int32
	var dH, dI, dJ, af, R, dK, dL, z, dM, dN, dO, dP, dQ, dR, gL, dS int32
	var gM, bt, gN, ag, dT, dU, gO, gP, gQ, dV, n, gR, dW, gS, dX, gT int32
	var gU, S, dY, gV, gW, bu, bv, dZ, d0, d1, d2, T, d3, d4, ah, g int32
	var d5, d6, d7, d8, d9, ea, gX, gY, gZ, g0, eb, bw, ec, ed, ee, A int32
	var ef, eg, g1, g2, aC, eh, ei, ej, ek, B, el, g3, bx, g4, ai, em int32
	var en, g5, g6, g7, eo, i, g8, ep, g9, eq, ha, hb, y, er, hc, es int32
	var hd, et, he, hf, U, eu, ev, ew, hg, hh, by, bz, ex, ey, ez, eA int32
	var aj, V, eB, eC, ak, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aD, aE int32
	var eM, eN, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aF, bK, bL, bM int32
	var eO, eP, aG, aH, aI, aJ, aK, aL, aM, aN, eQ, eR, al, am, an, ao int32
	var ap, aq, ar, aO, aP, aQ, aR, aS, aT, aU, eS, eT, D, E, F, G int32
	var H, I, eU, eV, eW, eX, eY, eZ, e0, e1, bN, bO, bP, bQ, bR, bS int32
	var e2, e3, e4, e5, e6, e7, o, p, q, r, s, e8, as, at, au, av int32
	var aw, e9, fa, fb, fc, fd, fe, ff, fg, C, aV, fh, fi, aW, fj, fk int32
	var ax, aX, hi, hj, hk, aY, fl, fm, aZ, fn, fo, fp, ay int32
	var hl int64
	_, _ = fw, hk
	fq = m.G0
	b = fq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bT = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	hl = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	if l3 == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto d
	}
	if az == 0 {
		goto B
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto C
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 67736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 21106
	fu = m.G13
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aA+104387, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto k
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
k:
	fp = m.G1
	Fn2460(m, fp+67685, 834, fp+2690)
	a = m.M
	ay = 0
f:
	m.G0 = b + 80
	return ay
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aY == 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fl {
		goto e
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fm
	if fm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 67736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21106
	hi = m.G13
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, aX+104387, b+32)
	a = m.M
	goto d
aI:
	ax = J + 2
	goto b
aJ:
	ax = J + 3
	goto b
g:
	b4 = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[32])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33])))
	fF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a7, fF)
	a = m.M
	if W == 0 {
		goto aK
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		t = W
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b5 + 1
	t = W
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fK = m.G22
	if fJ == fK {
		goto aL
	}
	X = t
	cc = b + 68
	L = 0
	cd = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	h = Fn2447(m, X, cc, cd)
	a = m.M
	if L == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto E
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	ci = 858
	cj = 0
	if h == cj {
		bS = ci
		goto m
	}
	fL = m.G12
	if h == fL {
		goto F
	}
	fM = m.G11
	if h == fM {
		goto F
	}
	fN = m.G5
	if h != fN {
		goto aN
	}
F:
	fO = m.G12
	cm = base.B2i32(h == fO)
aO:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	fP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[32])))
	if cm == 0 {
		goto aP
	}
	fQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[34])))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ba, fR)
	a = m.M
	if Y == 0 {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		j = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq + 1
	j = Y
H:
	fV = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[35])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cu == 0 {
		goto aR
	}
	fX = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	u = fX
aS:
	cv = 0
	if u != 0 {
		goto aT
	}
	cw = 0
	bb = cw
	bc = cw
I:
	bA = 0
	bB = bb
	bC = cv
	bD = bc
J:
	bE = 0
	bF = bA
	bG = bE
	bH = bB
	bI = bE
	bJ = 860
	aF = j
	bK = bC
	bL = bD
	bM = bE
aU:
	eO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if bF == 0 {
		al = bG
		am = bH
		an = bI
		ao = bJ
		ap = bK
		aq = bL
		ar = bM
		goto n
	}
	aG = bF
	aH = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
aV:
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eQ {
		al = aH
		am = aI
		an = aJ
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eR
	if eR != 0 {
		al = aH
		am = aI
		an = aJ
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	al = aH
	am = aI
	an = aJ
	ao = aK
	ap = aL
	aq = aM
	ar = aN
n:
	if aq == 0 {
		D = al
		E = am
		F = an
		G = ao
		H = ap
		I = ar
		goto o
	}
	aO = al
	aP = am
	aQ = an
	aR = ao
	aS = ap
	aT = aq
	aU = ar
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		D = aO
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aU
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		D = aO
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aU
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	D = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	I = aU
o:
	if E == 0 {
		bN = D
		bO = F
		bP = G
		bQ = H
		bR = I
		goto L
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eU {
		bN = D
		bO = F
		bP = G
		bQ = H
		bR = I
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eV
	if eV != 0 {
		o = I
		p = F
		q = D
		r = H
		s = G
		goto a
	}
	eW = D
	eX = E
	eY = F
	eZ = G
	e0 = H
	e1 = I
aX:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	bN = eW
	bO = eY
	bP = eZ
	bQ = e0
	bR = e1
L:
	o = bR
	p = bO
	q = bN
	r = bQ
	s = bP
a:
	e8 = m.G1
	Fn2460(m, e8+67685, s, e8+2690)
	a = m.M
	as = o
	at = 0
	au = p
	av = q
	aw = r
aY:
	if au == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if as == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if aw == 0 {
		C = at
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ff {
		C = at
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fg
	if fg != 0 {
		C = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	C = at
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aV == 0 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == 0 {
		ay = C
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		ay = C
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		ay = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ay = C
	goto f
M:
	bZ = (2 - l2) & 3
	if bZ == 0 {
		a6 = l2
		goto aZ
	}
	a4 = l2
	a5 = b + 56 + l2<<2
	b0 = bZ
a0:
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fz == 0 {
		ax = a4
		goto b
	}
	b1 = a4 + 1
	b2 = b0 + -1
	if b2 != 0 {
		a4 = b1
		a5 = a5 + 4
		b0 = b2
		goto a0
	}
	a6 = b1
aZ:
	if uint32(l2+1) < 3 {
		goto g
	}
	J = a6
	K = b + 56 + a6<<2
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(K)))
	if fA == 0 {
		ax = J
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fB != 0 {
		goto a2
	}
	ax = J + 1
	goto b
aF:
	fx = m.G1
	fy = Fn2662(m, l3, bU, b+64, b+56, l2, az, fx+67736)
	a = m.M
	if fy < 0 {
		goto d
	}
	goto M
B:
	if l2 != 2 {
		goto aH
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bX {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bX + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bY {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bY + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	fs = m.G1
	ft = Fn2662(m, l3, bU, b+64, b+56, l2, az, fs+67736)
	a = m.M
	if ft < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto M
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bV {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bV + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	goto C
a2:
	fC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fC == 0 {
		goto aI
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fD == 0 {
		goto aJ
	}
	b3 = J + 4
	if b3 != 2 {
		J = b3
		K = K + 16
		goto a1
	}
	goto g
N:
	e7 = 0
	o = e4
	p = e5
	q = e7
	r = e7
	s = e6
	goto a
O:
	e3 = 0
	e4 = e3
	e5 = e3
	e6 = e2
	goto N
P:
	e2 = 858
	goto O
aK:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a7
	}
	fG = m.G17
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, b6, fH)
	a = m.M
	if fI == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	b7 = Fn2463(m, a7)
	a = m.M
	if b7 == 0 {
		goto P
	}
	t = b7
	goto D
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8 + 1
a8:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
a9:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	X = a8
	cc = b + 64
	L = a9
	cd = 2
	goto aM
m:
	e4 = cj
	e5 = 0
	e6 = bS
	goto N
R:
	bS = 859
	goto m
S:
	bS = 863
	goto m
T:
	o = f
	p = e
	q = eM
	r = 0
	s = eN
	goto a
U:
	eM = dm
	eN = 874
	goto T
i:
	o = f
	p = e
	q = z
	r = aD
	s = aE
	goto a
t:
	aD = 0
	aE = 876
	goto i
c:
	el = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[32])))
	bx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[34])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ai == 0 {
		goto ba
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		i = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = em + 1
	i = ai
V:
	g8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[35])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if eq == 0 {
		goto bb
	}
	ha = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	y = ha
bc:
	if y != 0 {
		goto bd
	}
	er = 0
	aG = i
	aH = z
	aI = er
	aJ = e
	aK = 880
	aL = B
	aM = er
	aN = f
	goto aV
W:
	if ef == 0 {
		B = g
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, g2, b+64, int32(-2147483645), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aC != 0 {
		goto bf
	}
	aD = g
	aE = 878
	goto i
bg:
	bw = 0
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		o = bw
		p = ck
		q = bw
		r = bw
		s = ci
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	ee = 858
	A = 0
	if ed != 0 {
		o = A
		p = A
		q = A
		r = A
		s = ee
		goto a
	}
	eW = A
	eX = h
	eY = A
	eZ = ee
	e0 = A
	e1 = A
	goto aX
aN:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cl < ck {
		goto bg
	}
	cm = cl
	goto aO
aP:
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[37])))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, cp, bi, gg)
	a = m.M
	if ac == 0 {
		goto bh
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		w = ac
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	w = ac
Y:
	gk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gl = m.G22
	if gk == gl {
		goto bi
	}
	P = 0
	ad = w
	dg = b + 68
	dh = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	e = Fn2447(m, ad, dg, dh)
	a = m.M
	if P == 0 {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dj
	if dj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Z:
	dm = 0
	if e != 0 {
		goto bk
	}
	bl = 0
	o = bl
	p = bl
	q = dm
	r = bl
	s = 863
	goto a
aQ:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bl
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cr, fT)
	a = m.M
	if fU == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cs = Fn2463(m, ba)
	a = m.M
	if cs == 0 {
		goto R
	}
	j = cs
	goto H
aR:
	fY = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	u = fY
	goto aS
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	gb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gc = m.G22
	if gb == gc {
		goto bn
	}
	Z = l
	N = 0
	cO = b + 68
	cP = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	aa = Fn2447(m, Z, cO, cP)
	a = m.M
	if N == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	if aa != 0 {
		goto bp
	}
	bf = 0
	bA = bf
	bB = bf
	bC = bf
	bD = v
	goto J
aT:
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[38])))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cy == 0 {
		goto bq
	}
	f1 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, u, cx)
	a = m.M
	v = f1
br:
	if v != 0 {
		goto bs
	}
	cz = 0
	bA = u
	bB = cz
	bC = cv
	bD = cz
	goto J
bq:
	f2 = m.Env.PyObject_GetAttr(m, u, cx)
	a = m.M
	v = f2
	goto br
bs:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	f3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[39])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cD == 0 {
		goto bt
	}
	f5 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	k = f5
bu:
	if k != 0 {
		goto bv
	}
	bb = 0
	bc = v
	goto I
bt:
	f6 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	k = f6
	goto bu
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+52))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+56))
	if cG == 0 {
		goto ad
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH == 0 {
		goto ad
	}
	f7 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	l = f7
ae:
	if l != 0 {
		goto bm
	}
	bb = k
	bc = v
	goto I
ad:
	if cF == 0 {
		goto bw
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if f8 != 0 {
		f9 = Fn2464(m, k, d)
		a = m.M
		l = f9
		goto ae
	}
bw:
	ga = Fn2465(m, k, d)
	a = m.M
	l = ga
	goto ae
bn:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	Z = bd
	N = be
	cO = b + 64
	cP = 3
	goto bo
bp:
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ge = m.G22
	if gd == ge {
		goto bz
	}
	O = 0
	cY = -2147483645
	cZ = b + 64 | 4
	ab = j
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c0 = Fn2447(m, ab, cZ, cY)
	a = m.M
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	if c0 != 0 {
		C = c0
		goto h
	}
	e2 = 859
	goto O
bz:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cU + 1
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cV + 1
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	O = bh
	cY = 4
	cZ = b + 64
	ab = bg
	goto bA
bh:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bD
	}
	gh = m.G17
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, da, gi)
	a = m.M
	if gj == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	db = Fn2463(m, bi)
	a = m.M
	if db == 0 {
		goto S
	}
	w = db
	goto Y
bi:
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dd + 1
bF:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	P = bk
	ad = bj
	dg = b + 64
	dh = 2
	goto bj
bk:
	gm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < dn {
		goto bG
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = dn + 1
bG:
	gp = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != gp {
		bo = bm
		goto al
	}
	if 1073741823 < bm {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	do = 0
	bn = m.Env.PyObject_VectorcallMethod(m, gr, b+64, int32(-2147483645), do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dr = m.G5
	if bn != 0 {
		goto bI
	}
	o = dr
	p = dr
	q = 0
	r = do
	s = 868
	goto a
j:
	dz = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[32])))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[41])))
	gE = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bp, gE)
	a = m.M
	if ae == 0 {
		goto bJ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dA {
		x = ae
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA + 1
	x = ae
an:
	gI = m.G5
	if e == gI {
		goto bK
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if dD < 1073741824 {
		bq = e
		dF = dD
		goto ao
	}
	Q = e
ap:
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gK = m.G22
	if gJ == gK {
		goto bL
	}
	af = x
	R = 0
	dK = b + 68
	dL = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	z = Fn2447(m, af, dK, dL)
	a = m.M
	if R == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	if z != 0 {
		goto bN
	}
	eM = 0
	eN = 874
	goto T
al:
	if 1073741823 < bo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	du = 0
	aB = m.Env.PyObject_VectorcallMethod(m, gy, b+64, int32(-2147483645), du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	gz = m.G5
	if aB != 0 {
		goto bP
	}
	o = gz
	p = e
	q = 0
	r = du
	s = 871
	goto a
bI:
	gs = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < ds {
		goto at
	}
	gt = m.G5
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = dt
	if dt != 0 {
		goto at
	}
	gu = m.G5
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
at:
	gv = m.G5
	if bn != gv {
		f = bn
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = gw
	goto al
bP:
	gA = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < dx {
		f = aB
		goto j
	}
	gB = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = dy
	if dy != 0 {
		f = aB
		goto j
	}
	gC = m.G5
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	f = aB
	goto j
bJ:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bQ
	}
	gF = m.G17
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, dB, gG)
	a = m.M
	if gH == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dC = Fn2463(m, bp)
	a = m.M
	if dC == 0 {
		goto U
	}
	x = dC
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dF + 1
	Q = bq
	goto ap
bK:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		Q = d
		goto ap
	}
	bq = d
	dF = dE
	goto ao
bL:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dG + 1
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	af = br
	R = bs
	dK = b + 64
	dL = 2
	goto bM
bN:
	gL = m.G5
	if z == gL {
		B = 0
		goto c
	}
	dS = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[32])))
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[43])))
	gN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bt, gN)
	a = m.M
	if ag == 0 {
		goto bT
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		n = ag
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT + 1
	n = ag
av:
	gR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[44])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dX == 0 {
		goto bU
	}
	gT = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	S = gT
bV:
	if S != 0 {
		goto bW
	}
	dY = 0
	aO = z
	aP = dY
	aQ = e
	aR = 876
	aS = dY
	aT = n
	aU = f
	goto aW
bT:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bX
	}
	gO = m.G17
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dU, gP)
	a = m.M
	if gQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn2463(m, bt)
	a = m.M
	if dV == 0 {
		goto t
	}
	n = dV
	goto av
bU:
	gU = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	S = gU
	goto bV
bW:
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G22
	if gV == gW {
		goto bY
	}
	T = 0
	d3 = b + 68
	d4 = -2147483646
	ah = n
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	g = Fn2447(m, ah, d3, d4)
	a = m.M
	if T == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto aw
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	if g == 0 {
		goto t
	}
	gX = m.G12
	if g == gX {
		goto ay
	}
	gY = m.G11
	if g == gY {
		goto ay
	}
	gZ = m.G5
	if g != gZ {
		goto b0
	}
ay:
	g0 = m.G12
	ef = base.B2i32(g == g0)
	goto W
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dZ + 1
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0 + 1
b2:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	T = bv
	d3 = b + 64
	d4 = 3
	ah = bu
	goto bZ
b0:
	eb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= eb {
		ef = eb
		goto W
	}
	aD = g
	aE = 877
	goto i
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		B = g
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		B = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	B = g
	goto c
z:
	aD = B
	aE = 880
	goto i
ba:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b3
	}
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, en, g6)
	a = m.M
	if g7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	eo = Fn2463(m, bx)
	a = m.M
	if eo == 0 {
		goto z
	}
	i = eo
	goto V
bb:
	hb = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	y = hb
	goto bc
bd:
	hc = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[38])))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if et == 0 {
		goto b4
	}
	he = m.T0[et].(func(*base.Module, int32, int32) int32)(m, y, es)
	a = m.M
	U = he
b5:
	if U != 0 {
		goto b6
	}
	eu = 0
	bF = i
	bG = z
	bH = eu
	bI = e
	bJ = 880
	aF = y
	bK = B
	bL = eu
	bM = f
	goto aU
b4:
	hf = m.Env.PyObject_GetAttr(m, y, es)
	a = m.M
	U = hf
	goto b5
b6:
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aA
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	hg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hh = m.G22
	if hg == hh {
		goto b7
	}
	aj = i
	V = 0
	eB = b + 64 | 4
	eC = -2147483645
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	ak = Fn2447(m, aj, eB, eC)
	a = m.M
	if V == 0 {
		goto A
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	eF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	if ak == 0 {
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eL + 1
b9:
	as = ak
	at = ak
	au = e
	av = z
	aw = B
	goto aY
b7:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ex {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ex + 1
ca:
	ey = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ey {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ey + 1
cb:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	aj = by
	V = bz
	eB = b + 64
	eC = 4
	goto b8
}
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, fB, b, b2, aT, b3, bm, b4, bn, b5, bo, b6, fC, fD, bp, b7 int32
	var bq, b8, br, b9, aU, fE, fF, fG, fH, fI, ca, cb, bs, bt, fJ, bu int32
	var bv, S, T, fK, fL, fM, fN, cc, e, cd, fO, f, fP, fQ, ao, ap int32
	var ce, cf, bw, bx, cg, ch, r, A, aV, aW, U, ci, cj, ck, cl, fR int32
	var cm, fS, cn, fT, fU, B, co, cp, fV, by, fW, aq, cq, cr, fX, fY int32
	var fZ, cs, V, ct, cu, cv, cw, cx, cy, cz, cA, f0, cB, f1, cC, f2 int32
	var f3, W, cD, f4, f5, cE, cF, cG, cH, cI, cJ, cK, d, cL, f6, bz int32
	var f7, ar, cM, cN, f8, f9, ga, cO, h, gb, cP, gc, cQ, gd, ge, C int32
	var bA, gf, gg, bB, bC, cR, cS, cT, cU, D, X, cV, cW, bD, gh, gi int32
	var E, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5, bE, c6, c7, c8, bF int32
	var gj, gk, gl, gm, c9, da, db, dc, gn, aX, gp, j, dd, de, gq, gr int32
	var gs, df, g, dg, gt, bG, gu, as, dh, di, gv, gw, gx, dj, k, gy int32
	var dk, gz, dl, gA, gB, F, dm, dn, do, gC, dp, gD, dq, gE, gF, Y int32
	var bH, gG, gH, bI, bJ, dr, ds, dt, du, at, Z, dv, dw, G, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, gI, bK, gJ, au, dG, dH, gK, gL, gM int32
	var dI, dJ, dK, gN, gO, gP, dL, i, dM, gQ, bL, gR, av, dN, dO, gS int32
	var gT, gU, dP, l, gV, dQ, gW, dR, gX, gY, H, dS, dT, dU, gZ, dV int32
	var g0, dW, g1, g2, aa, dX, g3, g4, bM, bN, dY, dZ, d0, d1, aw, ab int32
	var d2, d3, I, d4, d5, d6, d7, d8, d9, ea, eb, ec, g5, bO, g6, ax int32
	var ed, ee, g7, g8, g9, ef, n, ha, eg, hb, eh, hc, hd, o, ei, ej int32
	var he, hf, bP, bQ, ek, el, em, en, J, eo, ep, ac, hg, K, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, p, hh, eE, hi int32
	var eF, hj, hk, q, eG, eH, eI, hl, hm, bR, bS, eJ, eK, eL, eM, ad int32
	var L, eN, eO, hn, N, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, bT, bU, bV, bW, bX, bY, bZ, aY, aZ, a0, a1, a2, a3, a4, e1 int32
	var e2, ae, af, ag, ah, ai, aj, ay, az, aA, ak, al, am, an, e3, e4 int32
	var e5, e6, e7, e8, b0, s, t, u, v, w, x, y, e9, fa, aB, aC int32
	var aD, aE, aF, aG, a5, a6, a7, a8, a9, ba, fb, fc, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, fd, fe, bb, bc, bd, be, ff, O, P, Q int32
	var R, fg, fh, fi, fj, fk, fl, fm, fn, z, bf, fo, fp, bg, fq, fr int32
	var bh, fs, ft, aR, bi, ho, hp, hq, bj, fu, fv, bk, fw, fx, bl, fy int32
	var fz, fA, aS int32
	var hr, hs int64
	_, _ = fG, hq
	b1 = 0
	fB = m.G0
	b = fB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = m.G1
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hs
	if l3 == b1 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto G
	}
	b3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 21106
	fE = m.G13
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+104387, b)
	a = m.M
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bl == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	fA = m.G1
	Fn5325(m, fA+90386, 127, fA+878)
	a = m.M
	aS = 0
f:
	m.G0 = b + 96
	return aS
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		goto e
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fv
	if fv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 21106
	ho = m.G13
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+104387, b+32)
	a = m.M
	goto d
aF:
	aR = T + 2
	goto b
aG:
	aR = T + 3
	goto b
aH:
	aR = l2 + bt
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = m.G22
	if fP == fQ {
		goto aJ
	}
	r = 0
	A = e
	aV = b + 84
	aW = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	U = Fn5318(m, A, aV, aW)
	a = m.M
	if r == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if U == 0 {
		goto aK
	}
	fR = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[47])))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cn == 0 {
		goto aL
	}
	fT = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, f, cm)
	a = m.M
	B = fT
aM:
	if B != 0 {
		goto aN
	}
	co = 0
	ay = 131
	az = co
	aA = co
h:
	ak = ay
	al = az
	am = 0
	an = aA
c:
	e3 = m.G1
	Fn5325(m, e3+90386, ak, e3+878)
	a = m.M
	O = al
	P = am
	Q = 0
	R = an
r:
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	if R == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if P == 0 {
		z = Q
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		z = Q
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		z = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = Q
i:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bf == 0 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fo {
		goto u
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fp
	if fp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fq {
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fr
	if fr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == 0 {
		aS = z
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		aS = z
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
		aS = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aS = z
	goto f
L:
	ca = 3
	cb = l2 & ca
	if cb == ca {
		bv = l2
		goto aO
	}
	bs = b + 64 + l2<<2
	bt = 0
aP:
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fJ == 0 {
		goto aH
	}
	bu = bt + 1
	if cb^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aP
	}
	bv = l2 + bu
aO:
	if uint32(l2) < 3 {
		goto g
	}
	S = b + 64 + bv<<2
	T = bv
aQ:
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if fK == 0 {
		aR = T
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fL != 0 {
		goto aR
	}
	aR = T + 1
	goto b
aC:
	fH = m.G1
	fI = Fn5429(m, l3, b3, b+80, b+64, l2, aT, fH+91764)
	a = m.M
	if fI < 0 {
		goto d
	}
	goto L
G:
	if l2 != 3 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto g
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	fC = m.G1
	fD = Fn5429(m, l3, b3, b+80, b+64, l2, aT, fC+91764)
	a = m.M
	if fD < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto L
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	goto H
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	goto I
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fM == 0 {
		goto aF
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fN == 0 {
		goto aG
	}
	cc = T + 4
	if cc != 3 {
		S = S + 16
		T = cc
		goto aQ
	}
	goto g
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf + 1
aZ:
	bw = 2
	bx = b + 80
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ap
	A = ao
	aV = bx
	aW = bw
	goto p
j:
	ff = m.G1
	Fn5325(m, ff+90386, be, ff+878)
	a = m.M
	O = bb
	P = bc
	Q = 0
	R = bd
	goto r
w:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fd {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fe
	if fe != 0 {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bb = aN
	bc = aO
	bd = aP
	be = aQ
	goto j
k:
	if aH == 0 {
		bb = aI
		bc = aJ
		bd = aK
		be = aL
		goto j
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	goto w
M:
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fb {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fc
	if fc != 0 {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aH = a5
	aI = a7
	aJ = a8
	aK = a9
	aL = ba
	goto k
l:
	if aC == 0 {
		aH = aB
		aI = aD
		aJ = aE
		aK = aF
		aL = aG
		goto k
	}
	a5 = aB
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
	goto M
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aB = t
	aC = u
	aD = v
	aE = w
	aF = x
	aG = y
	goto l
N:
	b0 = 0
	s = e5
	t = e6
	u = e7
	v = b0
	w = b0
	x = b0
	y = e8
	goto a
O:
	e4 = 0
	e5 = B
	e6 = e4
	e7 = e4
	e8 = 131
	goto N
x:
	cL = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bz, f7)
	a = m.M
	if ar == 0 {
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		h = ar
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
	h = ar
P:
	gb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[50])))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cQ == 0 {
		goto a1
	}
	gd = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, f, cP)
	a = m.M
	C = gd
a2:
	if C != 0 {
		goto a3
	}
	bA = 0
	a5 = bA
	a6 = h
	a7 = bA
	a8 = bA
	a9 = d
	ba = 135
	goto M
aK:
	cK = m.G1
	Fn5325(m, cK+90386, 128, cK+878)
	a = m.M
	z = 0
	goto i
aL:
	fU = m.Env.PyObject_GetAttr(m, f, cm)
	a = m.M
	B = fU
	goto aM
aN:
	cp = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[48])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[51])))
	fW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fV, by, fW)
	a = m.M
	if aq == 0 {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cq {
		V = aq
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq + 1
	V = aq
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if B != V {
		goto a5
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		d = cx
		goto x
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	d = cz
	goto x
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a6
	}
	fX = m.G17
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cs = Fn5328(m, by)
	a = m.M
	if cs == 0 {
		goto O
	}
	V = cs
	goto Q
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + 1
a7:
	f0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[47])))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cC == 0 {
		goto a8
	}
	f2 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, f, cB)
	a = m.M
	W = f2
a9:
	if W != 0 {
		goto ba
	}
	cD = 0
	e5 = e
	e6 = cD
	e7 = cD
	e8 = 132
	goto N
a8:
	f3 = m.Env.PyObject_GetAttr(m, f, cB)
	a = m.M
	W = f3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cE = m.Env.PyObject_VectorcallMethod(m, f5, b+80, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if cE != 0 {
		d = cE
		goto x
	}
	cJ = 0
	ay = 132
	az = cJ
	aA = cJ
	goto h
V:
	ay = 135
	az = 0
	aA = d
	goto h
a0:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bb
	}
	f8 = m.G17
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cN, f9)
	a = m.M
	if ga == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cO = Fn5328(m, bz)
	a = m.M
	if cO == 0 {
		goto V
	}
	h = cO
	goto P
a1:
	ge = m.Env.PyObject_GetAttr(m, f, cP)
	a = m.M
	C = ge
	goto a2
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G22
	if gf == gg {
		goto bc
	}
	D = 0
	X = h
	cV = b + 80 | 4
	cW = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	if E == 0 {
		c6 = C
		c7 = D
		c8 = X
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bf:
	c = m.Env.PyObject_Vectorcall(m, X, cV, cW, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto X
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if c != 0 {
		goto bg
	}
	bE = 0
	c6 = bE
	c7 = bE
	c8 = bE
be:
	bF = 0
	bT = c6
	bU = c7
	bV = bF
	bW = c8
	bX = bF
	bY = bF
	bZ = 135
bh:
	if bU == 0 {
		ae = bT
		af = bV
		ag = bW
		ah = bX
		ai = bY
		aj = bZ
		goto m
	}
	aY = bT
	aZ = bU
	a0 = bV
	a1 = bW
	a2 = bX
	a3 = bY
	a4 = bZ
bi:
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e2
	if e2 != 0 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ae = aY
	af = a0
	ag = a1
	ah = a2
	ai = a3
	aj = a4
m:
	if ae == 0 {
		aB = af
		aC = ag
		aD = ah
		aE = ai
		aF = d
		aG = aj
		goto l
	}
	s = ae
	t = af
	u = ag
	v = ah
	w = ai
	x = d
	y = aj
	goto a
bc:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cR + 1
bj:
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	D = bC
	X = bB
	cV = b + 80
	cW = 2
	goto bd
z:
	ay = 137
	az = c
	aA = d
	goto h
aa:
	aM = g
	aN = c
	aO = 0
	aP = d
	aQ = 137
	goto w
bg:
	gj = m.G12
	if c == gj {
		goto ab
	}
	gk = m.G11
	if c == gk {
		goto ab
	}
	gl = m.G5
	if c != gl {
		goto bl
	}
ab:
	gm = m.G12
	db = base.B2i32(c == gm)
bm:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[48])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[56])))
	gp = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gn, aX, gp)
	a = m.M
	if db == 0 {
		goto bn
	}
	if j == 0 {
		goto bo
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		g = j
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
	g = j
ac:
	dg = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[48])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[57])))
	gu = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bG, gu)
	a = m.M
	if as == 0 {
		goto bp
	}
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dh {
		k = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dh + 1
	k = as
ad:
	gy = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[58])))
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dl == 0 {
		goto bq
	}
	gA = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, k, dk)
	a = m.M
	F = gA
br:
	if F != 0 {
		goto bs
	}
	dm = 0
	s = k
	t = g
	u = dm
	v = c
	w = dm
	x = d
	y = 137
	goto a
bl:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bm
	}
	ak = 136
	al = c
	am = c9
	an = d
	goto c
A:
	hh = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[59])))
	hi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if eF == 0 {
		goto bt
	}
	hj = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, p, eE)
	a = m.M
	q = hj
bu:
	if q != 0 {
		goto bv
	}
	eG = 0
	s = p
	t = eG
	u = eG
	v = c
	w = G
	x = d
	y = 138
	goto a
bn:
	if j == 0 {
		goto bw
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dJ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ + 1
bx:
	i = j
by:
	dM = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[48])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[57])))
	gR = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bL, gR)
	a = m.M
	if av == 0 {
		goto bz
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		l = av
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dN + 1
	l = av
ae:
	gV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[60])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dR == 0 {
		goto bA
	}
	gX = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l, dQ)
	a = m.M
	H = gX
bB:
	dS = 144
	if H == 0 {
		eB = l
		eC = dS
		goto af
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	gZ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[50])))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dW == 0 {
		goto bC
	}
	g1 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, f, dV)
	a = m.M
	aa = g1
bD:
	if aa != 0 {
		goto bE
	}
	dX = 0
	s = i
	t = dX
	u = H
	v = c
	w = dX
	x = d
	y = dS
	goto a
bo:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bF
	}
	gq = m.G17
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	df = Fn5328(m, aX)
	a = m.M
	if df == 0 {
		goto z
	}
	g = df
	goto ac
bp:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bG
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, di, gw)
	a = m.M
	if gx == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dj = Fn5328(m, bG)
	a = m.M
	if dj == 0 {
		goto aa
	}
	k = dj
	goto ad
bq:
	gB = m.Env.PyObject_GetAttr(m, k, dk)
	a = m.M
	F = gB
	goto br
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	gC = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[50])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dq == 0 {
		goto bH
	}
	gE = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, f, dp)
	a = m.M
	Y = gE
bI:
	if Y != 0 {
		goto bJ
	}
	bH = 0
	aY = bH
	aZ = F
	a0 = g
	a1 = bH
	a2 = c
	a3 = bH
	a4 = 137
	goto bi
bH:
	gF = m.Env.PyObject_GetAttr(m, f, dp)
	a = m.M
	Y = gF
	goto bI
bJ:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G22
	if gG == gH {
		goto bK
	}
	at = g
	Z = 0
	dv = b + 84
	dw = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	G = Fn5318(m, at, dv, dw)
	a = m.M
	if Z == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	if G == 0 {
		goto z
	}
	dF = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[48])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[57])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bK, gJ)
	a = m.M
	if au == 0 {
		goto bM
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		p = au
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dG + 1
	p = au
	goto A
bK:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
bO:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	at = bI
	Z = bJ
	dv = b + 80
	dw = 3
	goto bL
bM:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto am
	}
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dH, gL)
	a = m.M
	if gM != 0 {
		goto bP
	}
	ak = 138
	al = c
	am = G
	an = d
	goto c
am:
	dI = Fn5328(m, bK)
	a = m.M
	if dI != 0 {
		p = dI
		goto A
	}
	ak = 138
	al = c
	am = G
	an = d
	goto c
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
C:
	ay = 144
	az = c
	aA = d
	goto h
bw:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bQ
	}
	gN = m.G17
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dK, gO)
	a = m.M
	if gP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dL = Fn5328(m, aX)
	a = m.M
	if dL == 0 {
		goto C
	}
	i = dL
	goto by
af:
	eD = 0
	s = i
	t = eB
	u = eD
	v = c
	w = eD
	x = d
	y = eC
	goto a
an:
	eB = 0
	eC = 144
	goto af
bz:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bR
	}
	gS = m.G17
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dO, gT)
	a = m.M
	if gU == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dP = Fn5328(m, bL)
	a = m.M
	if dP == 0 {
		goto an
	}
	l = dP
	goto ae
bA:
	gY = m.Env.PyObject_GetAttr(m, l, dQ)
	a = m.M
	H = gY
	goto bB
bC:
	g2 = m.Env.PyObject_GetAttr(m, f, dV)
	a = m.M
	aa = g2
	goto bD
bE:
	g3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g4 = m.G22
	if g3 == g4 {
		goto bS
	}
	aw = i
	ab = 0
	d2 = b + 84
	d3 = -2147483646
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	I = Fn5318(m, aw, d2, d3)
	a = m.M
	if ab == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	if I == 0 {
		goto C
	}
	ec = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[57])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if ax == 0 {
		goto bU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ed {
		n = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ed + 1
	n = ax
ar:
	ha = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[61])))
	hb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if eh == 0 {
		goto bV
	}
	hc = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, n, eg)
	a = m.M
	o = hc
bW:
	if o != 0 {
		goto bX
	}
	aM = n
	aN = c
	aO = I
	aP = d
	aQ = 145
	goto w
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dY + 1
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dZ + 1
bZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	aw = bM
	ab = bN
	d2 = b + 80
	d3 = 3
	goto bT
bU:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto at
	}
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, ee, g8)
	a = m.M
	if g9 != 0 {
		goto b0
	}
	ak = 145
	al = c
	am = I
	an = d
	goto c
at:
	ef = Fn5328(m, bO)
	a = m.M
	if ef != 0 {
		n = ef
		goto ar
	}
	ak = 145
	al = c
	am = I
	an = d
	goto c
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bV:
	hd = m.Env.PyObject_GetAttr(m, n, eg)
	a = m.M
	o = hd
	goto bW
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hf = m.G22
	if he == hf {
		goto b1
	}
	J = 0
	eo = b + 80 | 4
	ep = -2147483647
	ac = o
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	hg = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[62])))
	if K == 0 {
		ez = J
		eA = ac
		goto b3
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eq + 1
b4:
	er = m.Env.PyObject_Vectorcall(m, ac, eo, ep, K)
	a = m.M
	if J == 0 {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ew = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if er != 0 {
		O = c
		P = I
		Q = er
		R = d
		goto r
	}
	ey = 0
	ez = ey
	eA = ey
b3:
	ae = ez
	af = 0
	ag = eA
	ah = c
	ai = I
	aj = 145
	goto m
b1:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ek + 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = el + 1
b6:
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ax
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	J = bQ
	eo = b + 80
	ep = 2
	ac = bP
	goto b2
bt:
	hk = m.Env.PyObject_GetAttr(m, p, eE)
	a = m.M
	q = hk
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G22
	if hl == hm {
		goto b7
	}
	ad = q
	L = 0
	eN = b + 80 | 4
	eO = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hn = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[62])))
	if N == 0 {
		eY = ad
		eZ = L
		goto b9
	}
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eP + 1
ca:
	eQ = m.Env.PyObject_Vectorcall(m, ad, eN, eO, N)
	a = m.M
	if L == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aA
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if eQ != 0 {
		O = c
		P = G
		Q = eQ
		R = d
		goto r
	}
	eX = 0
	eY = eX
	eZ = eX
b9:
	e0 = 0
	bT = e0
	bU = eY
	bV = eZ
	bW = e0
	bX = c
	bY = G
	bZ = 138
	goto bh
b7:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eJ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ + 1
cb:
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
cc:
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	ad = bR
	L = bS
	eN = b + 80
	eO = 2
	goto b8
}
func Fn5441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, fB, b, b2, aT, b3, bm, b4, bn, b5, bo, b6, fC, fD, bp, b7 int32
	var bq, b8, br, b9, aU, fE, fF, fG, fH, fI, ca, cb, bs, bt, fJ, bu int32
	var bv, S, T, fK, fL, fM, fN, cc, e, cd, fO, f, fP, fQ, ao, ap int32
	var ce, cf, bw, bx, cg, ch, r, A, aV, aW, U, ci, cj, ck, cl, fR int32
	var cm, fS, cn, fT, fU, B, co, cp, fV, by, fW, aq, cq, cr, fX, fY int32
	var fZ, cs, V, ct, cu, cv, cw, cx, cy, cz, cA, f0, cB, f1, cC, f2 int32
	var f3, W, cD, f4, f5, cE, cF, cG, cH, cI, cJ, cK, d, cL, f6, bz int32
	var f7, ar, cM, cN, f8, f9, ga, cO, h, gb, cP, gc, cQ, gd, ge, C int32
	var bA, gf, gg, bB, bC, cR, cS, cT, cU, D, X, cV, cW, bD, gh, gi int32
	var E, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5, bE, c6, c7, c8, bF int32
	var gj, gk, gl, gm, c9, da, db, dc, gn, aX, gp, j, dd, de, gq, gr int32
	var gs, df, g, dg, gt, bG, gu, as, dh, di, gv, gw, gx, dj, k, gy int32
	var dk, gz, dl, gA, gB, F, dm, dn, do, gC, dp, gD, dq, gE, gF, Y int32
	var bH, gG, gH, bI, bJ, dr, ds, dt, du, at, Z, dv, dw, G, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, gI, bK, gJ, au, dG, dH, gK, gL, gM int32
	var dI, dJ, dK, gN, gO, gP, dL, i, dM, gQ, bL, gR, av, dN, dO, gS int32
	var gT, gU, dP, l, gV, dQ, gW, dR, gX, gY, H, dS, dT, dU, gZ, dV int32
	var g0, dW, g1, g2, aa, dX, g3, g4, bM, bN, dY, dZ, d0, d1, aw, ab int32
	var d2, d3, I, d4, d5, d6, d7, d8, d9, ea, eb, ec, g5, bO, g6, ax int32
	var ed, ee, g7, g8, g9, ef, n, ha, eg, hb, eh, hc, hd, o, ei, ej int32
	var he, hf, bP, bQ, ek, el, em, en, J, eo, ep, ac, hg, K, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, p, hh, eE, hi int32
	var eF, hj, hk, q, eG, eH, eI, hl, hm, bR, bS, eJ, eK, eL, eM, ad int32
	var L, eN, eO, hn, N, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, bT, bU, bV, bW, bX, bY, bZ, aY, aZ, a0, a1, a2, a3, a4, e1 int32
	var e2, ae, af, ag, ah, ai, aj, ay, az, aA, ak, al, am, an, e3, e4 int32
	var e5, e6, e7, e8, b0, s, t, u, v, w, x, y, e9, fa, aB, aC int32
	var aD, aE, aF, aG, a5, a6, a7, a8, a9, ba, fb, fc, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, fd, fe, bb, bc, bd, be, ff, O, P, Q int32
	var R, fg, fh, fi, fj, fk, fl, fm, fn, z, bf, fo, fp, bg, fq, fr int32
	var bh, fs, ft, aR, bi, ho, hp, hq, bj, fu, fv, bk, fw, fx, bl, fy int32
	var fz, fA, aS int32
	var hr, hs int64
	_, _ = fG, hq
	b1 = 0
	fB = m.G0
	b = fB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = m.G1
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hs
	if l3 == b1 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto G
	}
	b3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 21106
	fE = m.G13
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+104387, b)
	a = m.M
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bl == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	fA = m.G1
	Fn5325(m, fA+90237, 300, fA+878)
	a = m.M
	aS = 0
f:
	m.G0 = b + 96
	return aS
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		goto e
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fv
	if fv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 21106
	ho = m.G13
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+104387, b+32)
	a = m.M
	goto d
aF:
	aR = T + 2
	goto b
aG:
	aR = T + 3
	goto b
aH:
	aR = l2 + bt
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = m.G22
	if fP == fQ {
		goto aJ
	}
	r = 0
	A = e
	aV = b + 84
	aW = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	U = Fn5318(m, A, aV, aW)
	a = m.M
	if r == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if U == 0 {
		goto aK
	}
	fR = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[47])))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cn == 0 {
		goto aL
	}
	fT = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, f, cm)
	a = m.M
	B = fT
aM:
	if B != 0 {
		goto aN
	}
	co = 0
	ay = 304
	az = co
	aA = co
h:
	ak = ay
	al = az
	am = 0
	an = aA
c:
	e3 = m.G1
	Fn5325(m, e3+90237, ak, e3+878)
	a = m.M
	O = al
	P = am
	Q = 0
	R = an
r:
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	if R == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if P == 0 {
		z = Q
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		z = Q
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		z = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = Q
i:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bf == 0 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fo {
		goto u
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fp
	if fp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fq {
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fr
	if fr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == 0 {
		aS = z
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		aS = z
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
		aS = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aS = z
	goto f
L:
	ca = 3
	cb = l2 & ca
	if cb == ca {
		bv = l2
		goto aO
	}
	bs = b + 64 + l2<<2
	bt = 0
aP:
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fJ == 0 {
		goto aH
	}
	bu = bt + 1
	if cb^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aP
	}
	bv = l2 + bu
aO:
	if uint32(l2) < 3 {
		goto g
	}
	S = b + 64 + bv<<2
	T = bv
aQ:
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if fK == 0 {
		aR = T
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fL != 0 {
		goto aR
	}
	aR = T + 1
	goto b
aC:
	fH = m.G1
	fI = Fn5429(m, l3, b3, b+80, b+64, l2, aT, fH+91764)
	a = m.M
	if fI < 0 {
		goto d
	}
	goto L
G:
	if l2 != 3 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto g
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	fC = m.G1
	fD = Fn5429(m, l3, b3, b+80, b+64, l2, aT, fC+91764)
	a = m.M
	if fD < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto L
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	goto H
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	goto I
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fM == 0 {
		goto aF
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fN == 0 {
		goto aG
	}
	cc = T + 4
	if cc != 3 {
		S = S + 16
		T = cc
		goto aQ
	}
	goto g
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf + 1
aZ:
	bw = 2
	bx = b + 80
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ap
	A = ao
	aV = bx
	aW = bw
	goto p
j:
	ff = m.G1
	Fn5325(m, ff+90237, be, ff+878)
	a = m.M
	O = bb
	P = bc
	Q = 0
	R = bd
	goto r
w:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fd {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fe
	if fe != 0 {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bb = aN
	bc = aO
	bd = aP
	be = aQ
	goto j
k:
	if aH == 0 {
		bb = aI
		bc = aJ
		bd = aK
		be = aL
		goto j
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	goto w
M:
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fb {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fc
	if fc != 0 {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aH = a5
	aI = a7
	aJ = a8
	aK = a9
	aL = ba
	goto k
l:
	if aC == 0 {
		aH = aB
		aI = aD
		aJ = aE
		aK = aF
		aL = aG
		goto k
	}
	a5 = aB
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
	goto M
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aB = t
	aC = u
	aD = v
	aE = w
	aF = x
	aG = y
	goto l
N:
	b0 = 0
	s = e5
	t = e6
	u = e7
	v = b0
	w = b0
	x = b0
	y = e8
	goto a
O:
	e4 = 0
	e5 = B
	e6 = e4
	e7 = e4
	e8 = 304
	goto N
x:
	cL = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bz, f7)
	a = m.M
	if ar == 0 {
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		h = ar
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
	h = ar
P:
	gb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[50])))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cQ == 0 {
		goto a1
	}
	gd = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, f, cP)
	a = m.M
	C = gd
a2:
	if C != 0 {
		goto a3
	}
	bA = 0
	a5 = bA
	a6 = h
	a7 = bA
	a8 = bA
	a9 = d
	ba = 308
	goto M
aK:
	cK = m.G1
	Fn5325(m, cK+90237, 301, cK+878)
	a = m.M
	z = 0
	goto i
aL:
	fU = m.Env.PyObject_GetAttr(m, f, cm)
	a = m.M
	B = fU
	goto aM
aN:
	cp = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[48])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[51])))
	fW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fV, by, fW)
	a = m.M
	if aq == 0 {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cq {
		V = aq
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq + 1
	V = aq
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if B != V {
		goto a5
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		d = cx
		goto x
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	d = cz
	goto x
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a6
	}
	fX = m.G17
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cs = Fn5328(m, by)
	a = m.M
	if cs == 0 {
		goto O
	}
	V = cs
	goto Q
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + 1
a7:
	f0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[47])))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cC == 0 {
		goto a8
	}
	f2 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, f, cB)
	a = m.M
	W = f2
a9:
	if W != 0 {
		goto ba
	}
	cD = 0
	e5 = e
	e6 = cD
	e7 = cD
	e8 = 305
	goto N
a8:
	f3 = m.Env.PyObject_GetAttr(m, f, cB)
	a = m.M
	W = f3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cE = m.Env.PyObject_VectorcallMethod(m, f5, b+80, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if cE != 0 {
		d = cE
		goto x
	}
	cJ = 0
	ay = 305
	az = cJ
	aA = cJ
	goto h
V:
	ay = 308
	az = 0
	aA = d
	goto h
a0:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bb
	}
	f8 = m.G17
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cN, f9)
	a = m.M
	if ga == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cO = Fn5328(m, bz)
	a = m.M
	if cO == 0 {
		goto V
	}
	h = cO
	goto P
a1:
	ge = m.Env.PyObject_GetAttr(m, f, cP)
	a = m.M
	C = ge
	goto a2
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G22
	if gf == gg {
		goto bc
	}
	D = 0
	X = h
	cV = b + 80 | 4
	cW = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	if E == 0 {
		c6 = C
		c7 = D
		c8 = X
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bf:
	c = m.Env.PyObject_Vectorcall(m, X, cV, cW, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto X
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if c != 0 {
		goto bg
	}
	bE = 0
	c6 = bE
	c7 = bE
	c8 = bE
be:
	bF = 0
	bT = c6
	bU = c7
	bV = bF
	bW = c8
	bX = bF
	bY = bF
	bZ = 308
bh:
	if bU == 0 {
		ae = bT
		af = bV
		ag = bW
		ah = bX
		ai = bY
		aj = bZ
		goto m
	}
	aY = bT
	aZ = bU
	a0 = bV
	a1 = bW
	a2 = bX
	a3 = bY
	a4 = bZ
bi:
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e2
	if e2 != 0 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ae = aY
	af = a0
	ag = a1
	ah = a2
	ai = a3
	aj = a4
m:
	if ae == 0 {
		aB = af
		aC = ag
		aD = ah
		aE = ai
		aF = d
		aG = aj
		goto l
	}
	s = ae
	t = af
	u = ag
	v = ah
	w = ai
	x = d
	y = aj
	goto a
bc:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cR + 1
bj:
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	D = bC
	X = bB
	cV = b + 80
	cW = 2
	goto bd
z:
	ay = 310
	az = c
	aA = d
	goto h
aa:
	aM = g
	aN = c
	aO = 0
	aP = d
	aQ = 310
	goto w
bg:
	gj = m.G12
	if c == gj {
		goto ab
	}
	gk = m.G11
	if c == gk {
		goto ab
	}
	gl = m.G5
	if c != gl {
		goto bl
	}
ab:
	gm = m.G12
	db = base.B2i32(c == gm)
bm:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[48])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[56])))
	gp = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gn, aX, gp)
	a = m.M
	if db == 0 {
		goto bn
	}
	if j == 0 {
		goto bo
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		g = j
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
	g = j
ac:
	dg = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[48])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[57])))
	gu = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bG, gu)
	a = m.M
	if as == 0 {
		goto bp
	}
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dh {
		k = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dh + 1
	k = as
ad:
	gy = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[64])))
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dl == 0 {
		goto bq
	}
	gA = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, k, dk)
	a = m.M
	F = gA
br:
	if F != 0 {
		goto bs
	}
	dm = 0
	s = k
	t = g
	u = dm
	v = c
	w = dm
	x = d
	y = 310
	goto a
bl:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bm
	}
	ak = 309
	al = c
	am = c9
	an = d
	goto c
A:
	hh = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[65])))
	hi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if eF == 0 {
		goto bt
	}
	hj = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, p, eE)
	a = m.M
	q = hj
bu:
	if q != 0 {
		goto bv
	}
	eG = 0
	s = p
	t = eG
	u = eG
	v = c
	w = G
	x = d
	y = 311
	goto a
bn:
	if j == 0 {
		goto bw
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dJ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ + 1
bx:
	i = j
by:
	dM = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[48])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[57])))
	gR = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bL, gR)
	a = m.M
	if av == 0 {
		goto bz
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		l = av
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dN + 1
	l = av
ae:
	gV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[66])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dR == 0 {
		goto bA
	}
	gX = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l, dQ)
	a = m.M
	H = gX
bB:
	dS = 317
	if H == 0 {
		eB = l
		eC = dS
		goto af
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	gZ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[50])))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dW == 0 {
		goto bC
	}
	g1 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, f, dV)
	a = m.M
	aa = g1
bD:
	if aa != 0 {
		goto bE
	}
	dX = 0
	s = i
	t = dX
	u = H
	v = c
	w = dX
	x = d
	y = dS
	goto a
bo:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bF
	}
	gq = m.G17
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	df = Fn5328(m, aX)
	a = m.M
	if df == 0 {
		goto z
	}
	g = df
	goto ac
bp:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bG
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, di, gw)
	a = m.M
	if gx == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dj = Fn5328(m, bG)
	a = m.M
	if dj == 0 {
		goto aa
	}
	k = dj
	goto ad
bq:
	gB = m.Env.PyObject_GetAttr(m, k, dk)
	a = m.M
	F = gB
	goto br
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	gC = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[50])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dq == 0 {
		goto bH
	}
	gE = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, f, dp)
	a = m.M
	Y = gE
bI:
	if Y != 0 {
		goto bJ
	}
	bH = 0
	aY = bH
	aZ = F
	a0 = g
	a1 = bH
	a2 = c
	a3 = bH
	a4 = 310
	goto bi
bH:
	gF = m.Env.PyObject_GetAttr(m, f, dp)
	a = m.M
	Y = gF
	goto bI
bJ:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G22
	if gG == gH {
		goto bK
	}
	at = g
	Z = 0
	dv = b + 84
	dw = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	G = Fn5318(m, at, dv, dw)
	a = m.M
	if Z == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	if G == 0 {
		goto z
	}
	dF = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[48])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[57])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bK, gJ)
	a = m.M
	if au == 0 {
		goto bM
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		p = au
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dG + 1
	p = au
	goto A
bK:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
bO:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	at = bI
	Z = bJ
	dv = b + 80
	dw = 3
	goto bL
bM:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto am
	}
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dH, gL)
	a = m.M
	if gM != 0 {
		goto bP
	}
	ak = 311
	al = c
	am = G
	an = d
	goto c
am:
	dI = Fn5328(m, bK)
	a = m.M
	if dI != 0 {
		p = dI
		goto A
	}
	ak = 311
	al = c
	am = G
	an = d
	goto c
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
C:
	ay = 317
	az = c
	aA = d
	goto h
bw:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bQ
	}
	gN = m.G17
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dK, gO)
	a = m.M
	if gP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dL = Fn5328(m, aX)
	a = m.M
	if dL == 0 {
		goto C
	}
	i = dL
	goto by
af:
	eD = 0
	s = i
	t = eB
	u = eD
	v = c
	w = eD
	x = d
	y = eC
	goto a
an:
	eB = 0
	eC = 317
	goto af
bz:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bR
	}
	gS = m.G17
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dO, gT)
	a = m.M
	if gU == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dP = Fn5328(m, bL)
	a = m.M
	if dP == 0 {
		goto an
	}
	l = dP
	goto ae
bA:
	gY = m.Env.PyObject_GetAttr(m, l, dQ)
	a = m.M
	H = gY
	goto bB
bC:
	g2 = m.Env.PyObject_GetAttr(m, f, dV)
	a = m.M
	aa = g2
	goto bD
bE:
	g3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g4 = m.G22
	if g3 == g4 {
		goto bS
	}
	aw = i
	ab = 0
	d2 = b + 84
	d3 = -2147483646
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	I = Fn5318(m, aw, d2, d3)
	a = m.M
	if ab == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	if I == 0 {
		goto C
	}
	ec = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[57])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if ax == 0 {
		goto bU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ed {
		n = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ed + 1
	n = ax
ar:
	ha = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[67])))
	hb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if eh == 0 {
		goto bV
	}
	hc = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, n, eg)
	a = m.M
	o = hc
bW:
	if o != 0 {
		goto bX
	}
	aM = n
	aN = c
	aO = I
	aP = d
	aQ = 318
	goto w
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dY + 1
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dZ + 1
bZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	aw = bM
	ab = bN
	d2 = b + 80
	d3 = 3
	goto bT
bU:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto at
	}
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, ee, g8)
	a = m.M
	if g9 != 0 {
		goto b0
	}
	ak = 318
	al = c
	am = I
	an = d
	goto c
at:
	ef = Fn5328(m, bO)
	a = m.M
	if ef != 0 {
		n = ef
		goto ar
	}
	ak = 318
	al = c
	am = I
	an = d
	goto c
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bV:
	hd = m.Env.PyObject_GetAttr(m, n, eg)
	a = m.M
	o = hd
	goto bW
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hf = m.G22
	if he == hf {
		goto b1
	}
	J = 0
	eo = b + 80 | 4
	ep = -2147483647
	ac = o
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	hg = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[62])))
	if K == 0 {
		ez = J
		eA = ac
		goto b3
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eq + 1
b4:
	er = m.Env.PyObject_Vectorcall(m, ac, eo, ep, K)
	a = m.M
	if J == 0 {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ew = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if er != 0 {
		O = c
		P = I
		Q = er
		R = d
		goto r
	}
	ey = 0
	ez = ey
	eA = ey
b3:
	ae = ez
	af = 0
	ag = eA
	ah = c
	ai = I
	aj = 318
	goto m
b1:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ek + 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = el + 1
b6:
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ax
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	J = bQ
	eo = b + 80
	ep = 2
	ac = bP
	goto b2
bt:
	hk = m.Env.PyObject_GetAttr(m, p, eE)
	a = m.M
	q = hk
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G22
	if hl == hm {
		goto b7
	}
	ad = q
	L = 0
	eN = b + 80 | 4
	eO = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hn = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[62])))
	if N == 0 {
		eY = ad
		eZ = L
		goto b9
	}
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eP + 1
ca:
	eQ = m.Env.PyObject_Vectorcall(m, ad, eN, eO, N)
	a = m.M
	if L == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aA
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if eQ != 0 {
		O = c
		P = G
		Q = eQ
		R = d
		goto r
	}
	eX = 0
	eY = eX
	eZ = eX
b9:
	e0 = 0
	bT = e0
	bU = eY
	bV = eZ
	bW = e0
	bX = c
	bY = G
	bZ = 311
	goto bh
b7:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eJ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ + 1
cb:
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
cc:
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	ad = bR
	L = bS
	eN = b + 80
	eO = 2
	goto b8
}
func Fn6382(m *base.Module) int32 {
	a := m.M
	var bg, b, i, bh, bi, bj, bk, G, h, bl, bm, bn, bo, bp, H, d int32
	var bq, br, bs, bt, bu, bv, bw, bx, I, J, by, K, L, bz, N, p int32
	var bA, bB, O, j, bC, bD, bE, P, q, bF, bG, Q, bH, R, bI, S int32
	var r, bJ, bK, T, s, bL, bM, U, t, bN, bO, V, u, bP, bQ, W int32
	var v, bR, bS, X, w, bT, bU, Y, x, bV, bW, Z, y, bX, bY, aa int32
	var k, bZ, b0, b1, ab, l, b2, b3, b4, ac, ad, b5, ae, n, b6, b7 int32
	var b8, af, ag, b9, ah, ai, ca, aj, ak, al, cb, am, an, o, cc, cd int32
	var ce, ao, z, cf, cg, ap, A, ch, ci, aq, ar, cj, as, at, au, ck int32
	var av, aw, cl, ax, ay, az, aA, cm, aB, B, cn, co, aC, f, cp, cq int32
	var cr, cs, ct, cu, aD, g, cv, cw, cx, cy, cz, cA, aE, aF, cB, aG int32
	var aH, cC, aI, C, cD, cE, aJ, aK, cF, aL, aM, cG, aN, aO, cH, aP int32
	var e, cI, cJ, cK, cL, cM, cN, cO, aQ, D, cP, cQ, aR, E, cR, cS int32
	var aS, c, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aT, aU, dN, aV, aW, dO int32
	var aX, aY, dP, aZ, a0, dQ, a1, a2, dR, a3, a4, dS, a5, dT, a6, dU int32
	var a7, a8, a9, ba, dV, bb, F, dW, dX, bc, bd, be, bf int32
	var dY, dZ, d0, d1, d2, d3, d4 int64
	bg = m.G0
	b = bg - 256
	m.G0 = b
	i = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	H = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	I = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94]))) = Q
	if Q == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	R = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = U
	if U == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103]))) = V
	if V == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106]))) = W
	if W == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109]))) = X
	if X == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112]))) = Y
	if Y == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115]))) = Z
	if Z == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117]))) = aa
	if aa == 0 {
		goto a
	}
	k = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	ab = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120]))) = ab
	if ab == 0 {
		goto a
	}
	l = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	ac = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[124]))) = ae
	if ae == 0 {
		goto a
	}
	n = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	af = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[130]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	aj = m.G5
	ak = m.Env.PySlice_New(m, aj, ca, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	am = m.G5
	an = m.Env.PySlice_New(m, cb, am, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134]))) = an
	if an == 0 {
		goto a
	}
	o = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = ao
	if ao == 0 {
		goto a
	}
	z = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aq = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[141]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[142])))
	as = m.G5
	at = m.Env.PySlice_New(m, as, cj, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[144]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[145]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	dY = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(dY, int64(32))
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[147]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[149]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[152]))) = aC
	if aC == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	aD = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	aE = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165]))) = aE
	if aE == 0 {
		goto a
	}
	aF = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	aG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[167]))) = aG
	if aG == 0 {
		goto a
	}
	aH = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	aI = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[169]))) = aI
	if aI == 0 {
		goto a
	}
	C = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	aJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[174]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[175]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[177]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	aQ = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))) = aQ
	if aQ == 0 {
		goto a
	}
	D = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181]))) = aR
	if aR == 0 {
		goto a
	}
	E = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	aS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[183]))) = aS
	if aS == 0 {
		goto a
	}
	c = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	dd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dM
	aT = m.Env.PyTuple_FromArray(m, b, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[246]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	aX = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[248]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	aZ = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[250]))) = aZ
	if aZ == 0 {
		goto a
	}
	a0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	a1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[252]))) = a1
	if a1 == 0 {
		goto a
	}
	a2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a3 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[253]))) = a3
	if a3 == 0 {
		goto a
	}
	a4 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a5 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[255]))) = a5
	if a5 == 0 {
		goto a
	}
	dT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	a6 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	a7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[257]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = m.G1
	d3 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[259]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dV
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[261]))) = bb
	if bb == 0 {
		goto a
	}
	F = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	bc = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262]))) = bc
	if bc == 0 {
		goto a
	}
	bd = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	be = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[264]))) = be
	if be != 0 {
		bf = 0
		goto b
	}
a:
	bf = -1
b:
	m.G0 = b + 256
	return bf
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, e9, b, bE, aC, bF, aV, bG, aW, bH, aX, bI, fa, fb, aY, bJ int32
	var aZ, bK, a0, bL, aD, fc, fd, fe, ff, fg, bM, bN, a1, a2, fh, a3 int32
	var a4, D, E, fi, fj, fk, fl, bO, p, fm, c, d, bP, bQ, fn, a5 int32
	var fo, U, bR, bS, fp, fq, fr, bT, i, bU, fs, a6, ft, V, bV, bW int32
	var fu, fv, fw, bX, q, fx, bY, fy, bZ, fz, fA, w, aE, b0, b1, b2 int32
	var fB, b3, fC, b4, fD, fE, F, fF, fG, a7, a8, b5, b6, b7, b8, W int32
	var b9, G, ca, H, cb, cc, cd, ce, cf, cg, ch, ci, cj, fH, fI, fJ int32
	var ck, cl, cm, fK, a9, fL, X, cn, co, fM, fN, fO, cp, e, cq, fP int32
	var ba, fQ, Y, cr, cs, fR, fS, fT, ct, r, fU, cu, fV, cv, fW, fX int32
	var x, cw, cx, cy, fY, cz, fZ, cA, f0, f1, I, cB, f2, f3, bb, bc int32
	var cC, cD, cE, cF, Z, J, cG, cH, K, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, f4, f5, f6, cR, cS, cT, f7, bd, f8, aa, cU, cV, f9, ga int32
	var gb, cW, f, cX, gc, be, gd, ab, cY, cZ, ge, gf, gg, c0, s, gh int32
	var c1, gi, c2, gj, gk, y, c3, c4, c5, gl, c6, gm, c7, gn, gp, L int32
	var c8, gq, gr, bf, bg, c9, da, db, dc, ac, dd, N, de, O, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, gs, gt, gu, do, dp, dq, gv, bh, gw int32
	var ad, dr, ds, gx, gy, gz, dt, g, du, gA, bi, gB, ae, dv, dw, gC int32
	var gD, gE, dx, t, gF, dy, gG, dz, gH, gI, z, dA, dB, dC, gJ, dD int32
	var gK, dE, gL, gM, P, dF, gN, gO, bj, bk, dG, dH, dI, dJ, Q, dK int32
	var af, dL, R, dM, dN, dO, dP, dQ, dR, dS, dT, dU, gP, gQ, gR, dV int32
	var dW, dX, gS, bl, gT, ag, dY, dZ, gU, gV, gW, d0, u, gX, d1, gY int32
	var d2, gZ, g0, h, d3, d4, g1, d5, g2, d6, g3, g4, A, d7, S, d8 int32
	var d9, ea, eb, ec, ed, ee, g5, g6, bm, bn, ef, eg, eh, ei, T, ej int32
	var ek, ah, ai, el, em, en, eo, g7, g8, bo, bp, ep, eq, er, es, aj int32
	var et, bq, eu, ev, ew, ex, ey, ez, eA, eB, eC, br, aF, aG, bs, eD int32
	var eE, eF, ak, al, bt, bu, bv, eG, j, k, l, n, o, bw, bx, by int32
	var am, bz, bA, eH, eI, eJ, eK, bB, aH, aI, aJ, aK, aL, aM, eL, eM int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, eN, eO, B, C, ax, aN int32
	var eP, eQ, eR, eS, eT, bC, ay, az, eU, eV, v, aO, eW, eX, aP, eY int32
	var eZ, aQ, e0, e1, aA, aR, g9, ha, hb, aS, e2, e3, aT, e4, e5, aU int32
	var e6, e7, e8, aB int32
	var hc, hd int64
	_, _ = fe, hb
	bD = 0
	e9 = m.G0
	b = e9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	if l3 == bD {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto d
	}
	if aC == 0 {
		goto C
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 21106
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aD+104387, b)
	a = m.M
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aU == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
k:
	e8 = m.G1
	Fn6406(m, e8+91388, 1304, e8+1553)
	a = m.M
	aB = 0
f:
	m.G0 = b + 96
	return aB
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e2 {
		goto e
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e3
	if e3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 21106
	g9 = m.G13
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, aR+104387, b+32)
	a = m.M
	goto d
aH:
	aA = E + 2
	goto b
aI:
	aA = E + 3
	goto b
aJ:
	aA = l2 + a2
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aK
	}
	bP = m.G1
	Fn6406(m, bP+91388, 1306, bP+1553)
	a = m.M
	v = 0
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto l
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto m
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		aB = v
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e0 {
		aB = v
		goto f
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e1
	if e1 != 0 {
		aB = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aB = v
	goto f
F:
	bM = 3
	bN = l2 & bM
	if bN == bM {
		a4 = l2
		goto aL
	}
	a1 = b + 80 + l2<<2
	a2 = 0
aM:
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fh == 0 {
		goto aJ
	}
	a3 = a2 + 1
	if bN^a3 != 3 {
		a1 = a1 + 4
		a2 = a3
		goto aM
	}
	a4 = l2 + a3
aL:
	if uint32(l2) < 3 {
		goto g
	}
	D = b + 80 + a4<<2
	E = a4
aN:
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if fi == 0 {
		aA = E
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if fj != 0 {
		goto aO
	}
	aA = E + 1
	goto b
aE:
	ff = m.G1
	fg = Fn6510(m, l3, bF, b+64, b+80, l2, aC, ff+91764)
	a = m.M
	if fg < 0 {
		goto d
	}
	goto F
C:
	if l2 != 3 {
		goto aG
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bL + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	goto g
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	fa = m.G1
	fb = Fn6510(m, l3, bF, b+64, b+80, l2, aC, fa+91764)
	a = m.M
	if fb < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto F
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto D
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	goto E
aO:
	fk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if fk == 0 {
		goto aH
	}
	fl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if fl == 0 {
		goto aI
	}
	bO = E + 4
	if bO != 3 {
		D = D + 16
		E = bO
		goto aN
	}
	goto g
aK:
	bQ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[267])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[268])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if U == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		i = U
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bR + 1
	i = U
G:
	bU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[267])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[269])))
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fs, a6, ft)
	a = m.M
	if V == 0 {
		goto aW
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		q = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
	q = V
H:
	fx = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[270])))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bZ == 0 {
		goto aX
	}
	fz = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, q, bY)
	a = m.M
	w = fz
aY:
	aE = 1306
	if w != 0 {
		goto aZ
	}
	b0 = 0
	j = q
	k = i
	l = b0
	n = b0
	o = aE
a:
	bw = j
	bx = k
	by = l
	am = 0
	bz = n
	bA = o
a0:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if am == 0 {
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eJ {
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eK
	if eK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	bB = 0
	if bz == bB {
		an = bw
		ao = bx
		ap = by
		aq = bB
		ar = bA
		goto o
	}
	aH = bw
	aI = bx
	aJ = by
	aK = bB
	aL = bz
	aM = bA
a1:
	eL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eL {
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aM
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	if eM != 0 {
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aM
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	an = aH
	ao = aI
	ap = aJ
	aq = aK
	ar = aM
o:
	if ao == 0 {
		B = an
		C = ap
		ax = aq
		aN = ar
		goto p
	}
	as = an
	at = ao
	au = ap
	av = aq
	aw = ar
J:
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		B = as
		C = au
		ax = av
		aN = aw
		goto p
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		B = as
		C = au
		ax = av
		aN = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	B = as
	C = au
	ax = av
	aN = aw
p:
	if B == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	eT = m.G1
	Fn6406(m, eT+91388, aN, eT+1553)
	a = m.M
	bC = 0
	if ax == bC {
		v = bC
		goto h
	}
	ay = bC
	az = ax
K:
	eU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eU {
		v = ay
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eV
	if eV != 0 {
		v = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	v = ay
	goto h
s:
	eG = 0
	j = bt
	k = eG
	l = bu
	n = eG
	o = bv
	goto a
c:
	bt = 0
	bu = ak
	bv = al
	goto s
L:
	ak = 0
	al = 1306
	goto c
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto a2
	}
	fp = m.G17
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, bS, fq)
	a = m.M
	if fr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bT = Fn6409(m, a5)
	a = m.M
	if bT == 0 {
		goto L
	}
	i = bT
	goto G
M:
	eF = 0
	j = eF
	k = i
	l = eD
	n = eF
	o = eE
	goto a
N:
	eD = 0
	eE = 1306
	goto M
aW:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	fu = m.G17
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, bW, fv)
	a = m.M
	if fw == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn6409(m, a6)
	a = m.M
	if bX == 0 {
		goto N
	}
	q = bX
	goto H
aX:
	fA = m.Env.PyObject_GetAttr(m, q, bY)
	a = m.M
	w = fA
	goto aY
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	fB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[271])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b4 == 0 {
		goto a4
	}
	fD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	F = fD
a5:
	if F == 0 {
		eD = w
		eE = aE
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fG = m.G22
	if fF == fG {
		goto a6
	}
	W = i
	b9 = b + 68
	G = 0
	ca = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = Fn6392(m, W, b9, ca)
	a = m.M
	if G == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if H != 0 {
		goto a8
	}
	ak = 0
	al = aE
	goto c
a4:
	fE = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	F = fE
	goto a5
a6:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	W = a7
	b9 = b + 64
	G = a8
	ca = 3
	goto a7
a8:
	cj = 0
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[272])))
	fJ = m.Env.PyDict_SetItem(m, d, fI, H)
	a = m.M
	if fJ < cj {
		aF = cj
		aG = H
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cm = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[267])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[268])))
	fL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fK, a9, fL)
	a = m.M
	if X == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		e = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	e = X
U:
	cq = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[267])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[269])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fP, ba, fQ)
	a = m.M
	if Y == 0 {
		goto bc
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		r = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
	r = Y
V:
	fU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[270])))
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cv == 0 {
		goto bd
	}
	fW = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, r, cu)
	a = m.M
	x = fW
be:
	if x != 0 {
		goto bf
	}
	cw = 0
	j = e
	k = cw
	l = r
	n = cw
	o = 1307
	goto a
i:
	bs = 0
	bw = bs
	bx = bs
	by = aF
	am = aG
	bz = bs
	bA = aE
	goto a0
u:
	ak = 0
	al = 1307
	goto c
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bg
	}
	fM = m.G17
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, co, fN)
	a = m.M
	if fO == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cp = Fn6409(m, a9)
	a = m.M
	if cp == 0 {
		goto u
	}
	e = cp
	goto U
W:
	bt = e
	bu = 0
	bv = 1307
	goto s
bc:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bh
	}
	fR = m.G17
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cs, fS)
	a = m.M
	if fT == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ct = Fn6409(m, ba)
	a = m.M
	if ct == 0 {
		goto W
	}
	r = ct
	goto V
bd:
	fX = m.Env.PyObject_GetAttr(m, r, cu)
	a = m.M
	x = fX
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	fY = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[273])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cA == 0 {
		goto bi
	}
	f0 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	I = f0
bj:
	if I != 0 {
		goto bk
	}
	cB = 0
	j = e
	k = cB
	l = cB
	n = x
	o = 1307
	goto a
bi:
	f1 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	I = f1
	goto bj
bk:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f3 = m.G22
	if f2 == f3 {
		goto bl
	}
	Z = e
	J = 0
	cG = b + 68
	cH = -2147483646
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = Fn6392(m, Z, cG, cH)
	a = m.M
	if J == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto Z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if K == 0 {
		goto u
	}
	cQ = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[274])))
	f6 = m.Env.PyDict_SetItem(m, d, f5, K)
	a = m.M
	if f6 < cQ {
		aF = cQ
		aG = K
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	cT = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[267])))
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[268])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bd, f8)
	a = m.M
	if aa == 0 {
		goto bn
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		f = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU + 1
	f = aa
ac:
	cX = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[267])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[269])))
	gd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gc, be, gd)
	a = m.M
	if ab == 0 {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		s = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY + 1
	s = ab
ad:
	gh = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[270])))
	gi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if c2 == 0 {
		goto bp
	}
	gj = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	y = gj
bq:
	if y != 0 {
		goto br
	}
	c3 = 0
	j = c3
	k = c3
	l = f
	n = s
	o = 1308
	goto a
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cC + 1
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cD + 1
bt:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	Z = bb
	J = bc
	cG = b + 64
	cH = 3
	goto bm
w:
	ak = 0
	al = 1308
	goto c
bn:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bu
	}
	f9 = m.G17
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cV, ga)
	a = m.M
	if gb == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cW = Fn6409(m, bd)
	a = m.M
	if cW == 0 {
		goto w
	}
	f = cW
	goto ac
af:
	bt = 0
	bu = f
	bv = 1308
	goto s
bo:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bv
	}
	ge = m.G17
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cZ, gf)
	a = m.M
	if gg == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c0 = Fn6409(m, be)
	a = m.M
	if c0 == 0 {
		goto af
	}
	s = c0
	goto ad
bp:
	gk = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	y = gk
	goto bq
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	gl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[275])))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c7 == 0 {
		goto bw
	}
	gn = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	L = gn
bx:
	if L != 0 {
		goto by
	}
	c8 = 0
	j = c8
	k = y
	l = f
	n = c8
	o = 1308
	goto a
bw:
	gp = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	L = gp
	goto bx
by:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = m.G22
	if gq == gr {
		goto bz
	}
	ac = f
	dd = b + 68
	N = 0
	de = -2147483646
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = Fn6392(m, ac, dd, de)
	a = m.M
	if N == 0 {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto x
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto ai
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto aj
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if O == 0 {
		goto w
	}
	dn = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[276])))
	gu = m.Env.PyDict_SetItem(m, d, gt, O)
	a = m.M
	if gu < dn {
		aF = dn
		aG = O
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	dq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[267])))
	bh = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[268])))
	gw = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bh, gw)
	a = m.M
	if ad == 0 {
		goto bB
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		g = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dr + 1
	g = ad
al:
	du = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[267])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[269])))
	gB = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bi, gB)
	a = m.M
	if ae == 0 {
		goto bC
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dv {
		t = ae
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv + 1
	t = ae
am:
	gF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[270])))
	gG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dz == 0 {
		goto bD
	}
	gH = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, t, dy)
	a = m.M
	z = gH
bE:
	if z != 0 {
		goto bF
	}
	dA = 0
	j = dA
	k = t
	l = dA
	n = g
	o = 1309
	goto a
bz:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c9 + 1
bG:
	da = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	ac = bf
	dd = b + 64
	N = bg
	de = 3
	goto bA
y:
	ak = 0
	al = 1309
	goto c
bB:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bI
	}
	gx = m.G17
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, ds, gy)
	a = m.M
	if gz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dt = Fn6409(m, bh)
	a = m.M
	if dt == 0 {
		goto y
	}
	g = dt
	goto al
ao:
	br = 0
	j = br
	k = br
	l = br
	n = g
	o = 1309
	goto a
bC:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	gC = m.G17
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dw, gD)
	a = m.M
	if gE == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn6409(m, bi)
	a = m.M
	if dx == 0 {
		goto ao
	}
	t = dx
	goto am
bD:
	gI = m.Env.PyObject_GetAttr(m, t, dy)
	a = m.M
	z = gI
	goto bE
bF:
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	gJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[277])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dE == 0 {
		goto bK
	}
	gL = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	P = gL
bL:
	if P != 0 {
		goto bM
	}
	dF = 0
	j = z
	k = dF
	l = dF
	n = g
	o = 1309
	goto a
bK:
	gM = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	P = gM
	goto bL
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gO = m.G22
	if gN == gO {
		goto bN
	}
	Q = 0
	dK = b + 68
	af = g
	dL = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn6392(m, af, dK, dL)
	a = m.M
	if Q == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	if R == 0 {
		goto y
	}
	dU = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[278])))
	gR = m.Env.PyDict_SetItem(m, d, gQ, R)
	a = m.M
	if gR < dU {
		aF = dU
		aG = R
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dV {
		goto at
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	dX = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[267])))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[269])))
	gT = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bl, gT)
	a = m.M
	if ag == 0 {
		goto bP
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dY {
		u = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dY + 1
	u = ag
au:
	gX = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[279])))
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if d2 == 0 {
		goto bQ
	}
	gZ = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, u, d1)
	a = m.M
	h = gZ
bR:
	if h != 0 {
		goto bS
	}
	d8 = 0
	d9 = u
	ea = 1312
bT:
	eb = 0
	aH = eb
	aI = d8
	aJ = eb
	aK = d
	aL = d9
	aM = ea
	goto a1
bN:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dG {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dG + 1
bU:
	dH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dH + 1
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	Q = bk
	dK = b + 64
	af = bj
	dL = 3
	goto bO
A:
	eC = m.G1
	Fn6406(m, eC+91388, 1312, eC+1553)
	a = m.M
	ay = 0
	az = d
	goto K
bP:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bW
	}
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dZ, gV)
	a = m.M
	if gW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	d0 = Fn6409(m, bl)
	a = m.M
	if d0 == 0 {
		goto A
	}
	u = d0
	goto au
bQ:
	g0 = m.Env.PyObject_GetAttr(m, u, d1)
	a = m.M
	h = g0
	goto bR
bX:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ee + 1
bY:
	g5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g6 = m.G22
	if g5 == g6 {
		goto bZ
	}
	T = 0
	ej = b + 68
	ek = -2147483647
	ah = p
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	ai = Fn6392(m, ah, ej, ek)
	a = m.M
	if T == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	if ai != 0 {
		goto b1
	}
	as = S
	at = h
	au = 0
	av = d
	aw = 1314
	goto J
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	g1 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[280])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if d6 == 0 {
		goto b2
	}
	g3 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	A = g3
b3:
	if A != 0 {
		goto b4
	}
	d7 = 0
	as = d7
	at = h
	au = d7
	av = d
	aw = 1313
	goto J
b2:
	g4 = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	A = g4
	goto b3
b4:
	S = Fn6538(m, d, A)
	a = m.M
	if S != 0 {
		goto bX
	}
	d8 = h
	d9 = A
	ea = 1313
	goto bT
bZ:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ef {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ef + 1
b5:
	eg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eg {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eg + 1
b6:
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	T = bn
	ej = b + 64
	ek = 2
	ah = bm
	goto b0
b1:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = m.G22
	if g7 == g8 {
		goto b7
	}
	aj = h
	et = b + 68
	bq = 0
	eu = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	ev = Fn6392(m, aj, et, eu)
	a = m.M
	Fn6378(m, bq)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		goto aA
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	if ev != 0 {
		ay = ev
		az = d
		goto K
	}
	goto A
b7:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ep {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ep + 1
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eq + 1
ca:
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	aj = bo
	et = b + 64
	bq = bp
	eu = 3
	goto b8
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fM, b, bT, aJ, bU, a4, bV, a5, bW, a6, bX, fN, fO, a7, bY int32
	var a8, bZ, a9, b0, aK, fP, fQ, fR, fS, fT, b1, b2, ba, bb, fU, bc int32
	var bd, ad, ae, fV, fW, fX, fY, b3, b4, af, fZ, be, f0, ao, b5, b6 int32
	var f1, f2, f3, b7, i, f4, b8, f5, b9, f6, f7, c, j, ca, cb, f8 int32
	var cc, f9, cd, ga, gb, e, s, ce, gc, bf, gd, ap, cf, cg, ge, gf int32
	var gg, ch, k, gh, ci, gi, cj, gj, gk, d, aq, ck, cl, cm, gl, bg int32
	var gm, ar, cn, co, gn, gp, gq, cp, l, gr, cq, gs, cr, gt, gu, g int32
	var bh, cs, ct, cu, gv, cv, gw, cw, gx, gy, v, gz, gA, bi, bj, cx int32
	var cy, cz, cA, w, cB, ag, cC, gB, x, cD, as, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, bk, cM, cN, cO, cP, gC, bl, gD, at, cQ, cR, gE, gF int32
	var gG, cS, n, gH, cT, gI, cU, gJ, gK, o, cV, bm, cW, cX, gL, gM int32
	var bn, bo, cY, cZ, c0, c1, ah, c2, y, c3, c4, gN, z, c5, bp, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, A, dg, gO, gP, bq, br, dh int32
	var di, dj, dk, dl, dm, ai, B, bs, gQ, gR, C, dn, t, do, dp, dq int32
	var dr, ds, dt, du, dv, bt, dw, dx, dy, au, dz, gS, bu, gT, av, dA int32
	var dB, gU, gV, gW, dC, p, gX, dD, gY, dE, gZ, g0, f, aL, dF, dG int32
	var dH, g1, bv, g2, aw, dI, dJ, g3, g4, g5, dK, q, g6, dL, g7, dM int32
	var g8, g9, r, dN, dO, dP, dQ, ha, hb, bw, bx, dR, dS, dT, dU, D int32
	var dV, dW, aj, dX, hc, E, dY, ak, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, aM, hd, he, by, bz, d8, d9, ea, eb, ec, F, ed, al, hf, hg int32
	var G, ee, am, ef, eg, eh, ei, ej, ek, el, em, bA, en, eo, ep, eq int32
	var hh, hi, bB, bC, er, es, et, eu, ev, h, ew, an, hj, H, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bD int32
	var bE, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, ax, bF, bG, bH int32
	var bI, bJ, bK, bL, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, ay, bM, bN, bO, bP, bQ, bR, az, aA, aB, aC, aD, aE, aF int32
	var fd, I, J, K, L, u, N, O, P, Q, R, S, fe, ff, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, fg, fh, T, U, V, W, X, Y int32
	var Z, aa, ab, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, ac, fy, aG, aX, fz, fA, aY, fB, fC, aZ, fD, fE, aH int32
	var a0, hk, hl, hm, a1, fF, fG, a2, fH, fI, a3, fJ, fK, fL, aI int32
	var hn, ho int64
	_, _ = fR, hm
	bS = 0
	fM = m.G0
	b = fM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bT = m.G1
	hn = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ho
	if l3 == bS {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto C
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 21106
	fP = m.G13
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, aK+104387, b)
	a = m.M
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a2 == 0 {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fH {
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fI
	if fI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 0 {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fJ {
		goto j
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fK
	if fK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
j:
	fL = m.G1
	Fn6406(m, fL+91227, 2140, fL+1553)
	a = m.M
	aI = 0
f:
	m.G0 = b + 96
	return aI
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 == 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto e
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0 + 21106
	hk = m.G13
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, a0+104387, b+32)
	a = m.M
	goto d
aD:
	aH = ae + 2
	goto b
aE:
	aH = ae + 3
	goto b
aF:
	aH = l2 + bb
	goto b
g:
	b4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[267])))
	be = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[269])))
	f0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, be, f0)
	a = m.M
	if ao == 0 {
		goto aG
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b5 {
		i = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b5 + 1
	i = ao
F:
	f4 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[279])))
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if b9 == 0 {
		goto aH
	}
	f6 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, i, b8)
	a = m.M
	c = f6
aI:
	if c != 0 {
		goto aJ
	}
	j = 0
	I = j
	J = j
	K = j
	L = j
	u = i
	N = j
	O = j
	P = 2142
	Q = j
	R = j
	S = j
c:
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fe {
		goto G
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	if ff != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if Q == 0 {
		T = I
		U = J
		V = K
		W = L
		X = N
		Y = O
		Z = P
		aa = R
		ab = S
		goto k
	}
	aN = I
	aO = J
	aP = K
	aQ = L
	aR = N
	aS = O
	aT = P
	aU = Q
	aV = R
	aW = S
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fg {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = aS
		Z = aT
		aa = aV
		ab = aW
		goto k
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fh
	if fh != 0 {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = aS
		Z = aT
		aa = aV
		ab = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	T = aN
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	Z = aT
	aa = aV
	ab = aW
k:
	if ab == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fi {
		goto l
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	if fj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if aa == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fk {
		goto m
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	if fl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if X == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if V == 0 {
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fs {
		goto q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ft
	if ft != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if W == 0 {
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		goto r
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if Y == 0 {
		ac = Z
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fw {
		ac = Z
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fx
	if fx != 0 {
		ac = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ac = Z
a:
	fy = m.G1
	Fn6406(m, fy+91227, ac, fy+1553)
	a = m.M
	aG = 0
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fA
	if fA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto t
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fB {
		goto t
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fC
	if fC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		aI = aG
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fD {
		aI = aG
		goto f
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	if fE != 0 {
		aI = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aI = aG
	goto f
H:
	b1 = 3
	b2 = l2 & b1
	if b2 == b1 {
		bd = l2
		goto aM
	}
	ba = b + 64 + l2<<2
	bb = 0
aN:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fU == 0 {
		goto aF
	}
	bc = bb + 1
	if b2^bc != 3 {
		ba = ba + 4
		bb = bc
		goto aN
	}
	bd = l2 + bc
aM:
	if uint32(l2) < 3 {
		goto g
	}
	ad = b + 64 + bd<<2
	ae = bd
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fV == 0 {
		aH = ae
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if fW != 0 {
		goto aP
	}
	aH = ae + 1
	goto b
aA:
	fS = m.G1
	fT = Fn6510(m, l3, bU, b+80, b+64, l2, aJ, fS+91764)
	a = m.M
	if fT < 0 {
		goto d
	}
	goto H
C:
	if l2 != 3 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bY {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bZ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bZ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	goto g
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	fN = m.G1
	fO = Fn6510(m, l3, bU, b+80, b+64, l2, aJ, fN+91764)
	a = m.M
	if fO < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto H
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	goto D
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	goto E
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if fX == 0 {
		goto aD
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if fY == 0 {
		goto aE
	}
	b3 = ae + 4
	if b3 != 3 {
		ad = ad + 16
		ae = b3
		goto aO
	}
	goto g
aG:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto I
	}
	f1 = m.G17
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, b6, f2)
	a = m.M
	if f3 != 0 {
		goto aW
	}
	ac = 2142
	goto a
I:
	b7 = Fn6409(m, be)
	a = m.M
	if b7 != 0 {
		i = b7
		goto F
	}
	ac = 2142
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aH:
	f7 = m.Env.PyObject_GetAttr(m, i, b8)
	a = m.M
	c = f7
	goto aI
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	f8 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[283])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cd == 0 {
		goto aX
	}
	ga = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, af, cc)
	a = m.M
	e = ga
aY:
	if e != 0 {
		goto aZ
	}
	s = 0
	aN = s
	aO = s
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = 2143
	aU = c
	aV = s
	aW = s
	goto aK
aX:
	gb = m.Env.PyObject_GetAttr(m, af, cc)
	a = m.M
	e = gb
	goto aY
aZ:
	ce = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[267])))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[269])))
	gd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bf, gd)
	a = m.M
	if ap == 0 {
		goto a0
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		k = ap
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf + 1
	k = ap
K:
	gh = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[284])))
	gi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cj == 0 {
		goto a1
	}
	gj = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	d = gj
a2:
	if d != 0 {
		goto a3
	}
	aq = 0
	az = aq
	aA = k
	aB = aq
	aC = aq
	aD = aq
	aE = aq
	aF = 2144
h:
	fd = 0
	I = az
	J = aA
	K = aB
	L = aC
	u = e
	N = aD
	O = aE
	P = aF
	Q = c
	R = fd
	S = fd
	goto c
u:
	az = bM
	aA = 0
	aB = bN
	aC = bO
	aD = bP
	aE = bQ
	aF = bR
	goto h
L:
	ay = 0
	bM = ay
	bN = ay
	bO = ay
	bP = ay
	bQ = ay
	bR = 2144
	goto u
a0:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a4
	}
	ge = m.G17
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cg, gf)
	a = m.M
	if gg == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	ch = Fn6409(m, bf)
	a = m.M
	if ch == 0 {
		goto L
	}
	k = ch
	goto K
a1:
	gk = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	d = gk
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	cm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[267])))
	bg = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[269])))
	gm = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bg, gm)
	a = m.M
	if ar == 0 {
		goto a5
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		l = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cn + 1
	l = ar
N:
	gr = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[285])))
	gs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cr == 0 {
		goto a6
	}
	gt = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, l, cq)
	a = m.M
	g = gt
a7:
	bh = 2146
	if g != 0 {
		goto a8
	}
	cs = 0
	e9 = l
	fa = cs
	fb = cs
	fc = bh
a9:
	bM = 0
	bN = e9
	bO = fa
	bP = d
	bQ = fb
	bR = fc
	goto u
O:
	e9 = 0
	fa = e6
	fb = e7
	fc = e8
	goto a9
P:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = 2146
	goto O
a5:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto ba
	}
	gn = m.G17
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, co, gp)
	a = m.M
	if gq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cp = Fn6409(m, bg)
	a = m.M
	if cp == 0 {
		goto P
	}
	l = cp
	goto N
a6:
	gu = m.Env.PyObject_GetAttr(m, l, cq)
	a = m.M
	g = gu
	goto a7
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	gv = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[286])))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cw == 0 {
		goto bb
	}
	gx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, af, cv)
	a = m.M
	v = gx
bc:
	if v != 0 {
		goto bd
	}
	e6 = g
	e7 = 0
	e8 = bh
	goto O
bb:
	gy = m.Env.PyObject_GetAttr(m, af, cv)
	a = m.M
	v = gy
	goto bc
bd:
	gz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gA = m.G22
	if gz == gA {
		goto be
	}
	w = 0
	cB = b + 84
	ag = g
	cC = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	gB = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[144])))
	if x == 0 {
		cM = w
		cN = v
		cO = ag
		goto bg
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cD + 1
bh:
	as = m.Env.PyObject_Vectorcall(m, ag, cB, cC, x)
	a = m.M
	if w == 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto v
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	if as != 0 {
		goto bi
	}
	bk = 0
	cM = bk
	cN = bk
	cO = bk
bg:
	bM = cM
	bN = cN
	bO = cO
	bP = d
	bQ = 0
	bR = bh
	goto u
be:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	w = bj
	cB = b + 80
	ag = bi
	cC = 1
	goto bf
bi:
	cP = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[267])))
	bl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[269])))
	gD = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bl, gD)
	a = m.M
	if at == 0 {
		goto bl
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cQ {
		n = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cQ + 1
	n = at
V:
	gH = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[287])))
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cU == 0 {
		goto bm
	}
	gJ = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, n, cT)
	a = m.M
	o = gJ
bn:
	cV = 2147
	if o != 0 {
		goto bo
	}
	bm = 0
	az = bm
	aA = as
	aB = n
	aC = bm
	aD = d
	aE = bm
	aF = cV
	goto h
W:
	e4 = 0
	az = e4
	aA = as
	aB = e4
	aC = e1
	aD = d
	aE = e2
	aF = e3
	goto h
X:
	e0 = 0
	e1 = e0
	e2 = e0
	e3 = 2147
	goto W
bl:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bp
	}
	gE = m.G17
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cR, gF)
	a = m.M
	if gG == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cS = Fn6409(m, bl)
	a = m.M
	if cS == 0 {
		goto X
	}
	n = cS
	goto V
bm:
	gK = m.Env.PyObject_GetAttr(m, n, cT)
	a = m.M
	o = gK
	goto bn
bo:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	gL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gM = m.G22
	if gL == gM {
		goto bq
	}
	ah = o
	c2 = b + 84
	y = 0
	c3 = -2147483648
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	c4 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gN
	z = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[145])))
	if z == 0 {
		dd = ah
		de = y
		goto bs
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c5 + 1
bt:
	bp = m.Env.PyObject_Vectorcall(m, ah, c2, c3, z)
	a = m.M
	if y == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto Z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	da = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < da {
		goto aa
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = db
	if db != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aa:
	if bp != 0 {
		goto bu
	}
	dc = 0
	dd = dc
	de = dc
bs:
	df = 0
	az = dd
	aA = as
	aB = df
	aC = df
	aD = d
	aE = de
	aF = cV
	goto h
bq:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cY {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cY + 1
bv:
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cZ + 1
bw:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	ah = bn
	c2 = b + 80
	y = bo
	c3 = 1
	goto br
bu:
	A = m.Env.PyList_New(m, int32(2))
	a = m.M
	if A == 0 {
		e1 = bp
		e2 = 0
		e3 = 2145
		goto W
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(dg))) = as
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G22
	if gO == gP {
		goto bx
	}
	dl = b + 80 | 4
	dm = -2147483647
	ai = d
	B = 0
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bs = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gR
	C = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[147])))
	if C == 0 {
		dw = A
		dx = ai
		dy = B
		goto bz
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dn + 1
bA:
	t = m.Env.PyObject_Vectorcall(m, ai, dl, dm, C)
	a = m.M
	if B == 0 {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto ac
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if t != 0 {
		goto bB
	}
	bt = 0
	dw = bt
	dx = bt
	dy = bt
bz:
	au = 0
	I = dw
	J = au
	K = au
	L = au
	u = e
	N = dx
	O = au
	P = 2144
	Q = c
	R = dy
	S = au
	goto c
bx:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dh + 1
bC:
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < di {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto af
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	dl = b + 80
	dm = 2
	ai = bq
	B = br
	goto by
bB:
	dz = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[267])))
	bu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[269])))
	gT = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bu, gT)
	a = m.M
	if av == 0 {
		goto bE
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		p = av
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dA + 1
	p = av
ag:
	gX = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[289])))
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dE == 0 {
		goto bF
	}
	gZ = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, p, dD)
	a = m.M
	f = gZ
bG:
	if f != 0 {
		goto bH
	}
	aL = 0
	bF = p
	bG = aL
	bH = aL
	bI = aL
	bJ = aL
	bK = 2152
	bL = c
ah:
	eZ = 0
	I = bF
	J = eZ
	K = bG
	L = bH
	u = e
	N = bI
	O = bJ
	P = bK
	Q = bL
	R = eZ
	S = t
	goto c
ai:
	ax = 0
	bF = ax
	bG = ax
	bH = ax
	bI = ax
	bJ = ax
	bK = 2152
	bL = c
	goto ah
bE:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bI
	}
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dB, gV)
	a = m.M
	if gW == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dC = Fn6409(m, bu)
	a = m.M
	if dC == 0 {
		goto ai
	}
	p = dC
	goto ag
bF:
	g0 = m.Env.PyObject_GetAttr(m, p, dD)
	a = m.M
	f = g0
	goto bG
bH:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto aj
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	dH = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[267])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[269])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if aw == 0 {
		goto bJ
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dI {
		q = aw
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI + 1
	q = aw
ak:
	g6 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[287])))
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dM == 0 {
		goto bK
	}
	g8 = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, q, dL)
	a = m.M
	r = g8
bL:
	dN = 2153
	if r != 0 {
		goto bM
	}
	dO = 0
	eO = q
	eP = dO
	eQ = dO
	eR = dN
bN:
	eS = 0
	eT = eO
	eU = eP
	eV = eQ
	eW = eR
	eX = f
bO:
	eY = 0
	I = eS
	J = eY
	K = eT
	L = eU
	u = e
	N = eY
	O = eV
	P = eW
	Q = c
	R = eX
	S = t
	goto c
al:
	bE = 0
	eO = bE
	eP = bE
	eQ = bE
	eR = 2153
	goto bN
bJ:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bP
	}
	g3 = m.G17
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g4)
	a = m.M
	if g5 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dK = Fn6409(m, bv)
	a = m.M
	if dK == 0 {
		goto al
	}
	q = dK
	goto ak
bK:
	g9 = m.Env.PyObject_GetAttr(m, q, dL)
	a = m.M
	r = g9
	goto bL
bM:
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ha = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hb = m.G22
	if ha == hb {
		goto bQ
	}
	D = 0
	dV = b + 84
	dW = -2147483648
	aj = r
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	dX = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hc
	E = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[145])))
	if E == 0 {
		d6 = D
		d7 = aj
		goto bS
	}
	dY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dY + 1
bT:
	ak = m.Env.PyObject_Vectorcall(m, aj, dV, dW, E)
	a = m.M
	if D == 0 {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	if ak != 0 {
		goto bU
	}
	d5 = 0
	d6 = d5
	d7 = d5
bS:
	aM = 0
	I = aM
	J = d6
	K = aM
	L = aM
	u = e
	N = aM
	O = d7
	P = dN
	Q = c
	R = f
	S = t
	goto c
bQ:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dR + 1
bV:
	dS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dS + 1
bW:
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	D = bx
	dV = b + 80
	dW = 1
	aj = bw
	goto bR
bU:
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	he = m.G22
	if hd == he {
		goto bX
	}
	ec = b + 84
	F = 0
	ed = -2147483647
	al = f
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hf = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	hg = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[149])))
	if G == 0 {
		en = ak
		eo = F
		ep = al
		goto bZ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ee + 1
b0:
	am = m.Env.PyObject_Vectorcall(m, al, ec, ed, G)
	a = m.M
	if F == 0 {
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto aq
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ei
	if ei != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	el = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < el {
		goto as
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = em
	if em != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if am != 0 {
		goto b1
	}
	bA = 0
	en = bA
	eo = bA
	ep = bA
bZ:
	eq = 0
	eS = en
	eT = eq
	eU = eo
	eV = eq
	eW = 2152
	eX = ep
	goto bO
bX:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d8 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d8 + 1
b2:
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d9 + 1
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	ec = b + 80
	F = bz
	ed = 2
	al = by
	goto bY
b1:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = m.G22
	if hh == hi {
		goto b4
	}
	ev = b + 80 | 4
	h = 0
	ew = -2147483648
	an = c
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	hj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[91])))
	if H == 0 {
		goto b6
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ex + 1
b7:
	ey = m.Env.PyObject_Vectorcall(m, an, ev, ew, H)
	a = m.M
	if h == 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto A
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto au
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eD {
		goto av
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eE
	if eE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eF {
		goto aw
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eG
	if eG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	eJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	if ey != 0 {
		aG = ey
		goto aL
	}
	ac = 2142
	goto a
b4:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < er {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = er + 1
b8:
	es = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < es {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = es + 1
b9:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	ev = b + 80
	h = bC
	ew = 1
	an = bB
	goto b5
b6:
	eL = 0
	if h == eL {
		goto B
	}
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eM {
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eN
	if eN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bD = 0
	bF = bD
	bG = bD
	bH = bD
	bI = am
	bJ = eL
	bK = 2142
	bL = an
	goto ah
}
func Fn8261(m *base.Module) int32 {
	a := m.M
	var a7, b, ag, c, I, a8, a9, ba, bb, ah, J, bc, bd, be, bf, ai int32
	var K, bg, bh, bi, bj, aj, L, bk, bl, bm, bn, ak, N, bo, bp, bq int32
	var br, al, O, bs, bt, bu, bv, am, P, bw, bx, by, bz, an, Q, bA int32
	var bB, bC, bD, ao, R, bE, bF, bG, bH, ap, B, bI, bJ, bK, bL, bM int32
	var aq, y, bN, bO, bP, bQ, bR, bS, ar, r, bT, bU, bV, as, bW, bX int32
	var bY, bZ, b0, at, z, b1, b2, b3, b4, b5, b6, au, v, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, av, S, cf, cg, ch, ci, aw, d, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, ax, h, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, ay, T, cX, cY, cZ, c0, az, n, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, aA, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, aB, w, do, dp, dq, dr, ds, dt int32
	var aC, U, du, dv, dw, dx, aD, V, dy, dz, dA, dB, aE, C, dC, dD int32
	var dE, dF, dG, aF, j, dH, dI, dJ, dK, dL, dM, ab, Z, ac, dN, dO int32
	var dP, aG, p, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aH, k, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aI, s, eb, ec, ed, ee int32
	var aa, aJ, ef, eg, eh, aK, t, ei, ej, ek, el, em, en, eo, ep, eq int32
	var aL, g, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, aM, u, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, aN, e int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, aO, f, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, aP, x, fr, fs, ft, fu, fv, fw, fx, aQ int32
	var l, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, aR, q, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, aS, o, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, aT, D, f5, f6, f7, f8, f9, aU, A, ga int32
	var gb, ad, gc, gd, ge, aV, E, gf, gg, gh, gi, gj, aW, F, gk, gl int32
	var gm, gn, aX, W, gp, gq, gr, gs, aY, G, gt, gu, gv, gw, gx, aZ int32
	var X, gy, gz, gA, a0, H, gB, gC, gD, gE, gF, a1, a2, a3, ae, a4 int32
	var af, a5, a6, Y int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw int64
	a7 = m.G0
	b = a7 - 480
	m.G0 = b
	ag = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Y = ag
		goto b
	}
	I = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a8
	gG = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[292])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[293])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[294])))
	ah = Fn8288(m, b+360, b+368, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[295]))) = ah
	if ah == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bc
	gH = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[292])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[293])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	ai = Fn8288(m, b+352, b+368, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[299]))) = ai
	if ai == 0 {
		goto a
	}
	K = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gI
	bh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[292])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[301])))
	aj = Fn8288(m, b+344, b+368, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[302]))) = aj
	if aj == 0 {
		goto a
	}
	L = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bk
	gJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gJ
	bl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[292])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[293])))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[304])))
	ak = Fn8288(m, b+336, b+368, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[305]))) = ak
	if ak == 0 {
		goto a
	}
	N = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bo
	gK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gK
	bp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[292])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[293])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[308])))
	al = Fn8288(m, b+328, b+368, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[309]))) = al
	if al == 0 {
		goto a
	}
	O = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	gL = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gL
	bt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[292])))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[293])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[311])))
	am = Fn8288(m, b+320, b+368, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312]))) = am
	if am == 0 {
		goto a
	}
	P = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bw
	gM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gM
	bx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[292])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[315])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[316])))
	an = Fn8288(m, b+312, b+368, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[317]))) = an
	if an == 0 {
		goto a
	}
	Q = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bA
	gN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gN
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[292])))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[319])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[320])))
	ao = Fn8288(m, b+304, b+368, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[321]))) = ao
	if ao == 0 {
		goto a
	}
	R = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bE
	gO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gO
	bF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	ap = Fn8288(m, b+296, b+368, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[325]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bJ
	gP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gP
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[292])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[328])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[329])))
	aq = Fn8288(m, b+288, b+368, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330]))) = aq
	if aq == 0 {
		goto a
	}
	y = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bP
	gQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292])))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[334])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[335])))
	ar = Fn8288(m, b+280, b+368, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[336]))) = ar
	if ar == 0 {
		goto a
	}
	r = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bV
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = as
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bX
	gR = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gR
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[292])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[341])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[342])))
	at = Fn8288(m, b+272, b+368, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b3
	gS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[292])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[346])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[347])))
	au = Fn8288(m, b+264, b+368, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[348]))) = au
	if au == 0 {
		goto a
	}
	v = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cb
	gT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gT
	cc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[292])))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[354])))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[355])))
	av = Fn8288(m, b+256, b+368, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[356]))) = av
	if av == 0 {
		goto a
	}
	S = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cf
	gU = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gU
	cg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[358])))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[359])))
	aw = Fn8288(m, b+248, b+368, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[360]))) = aw
	if aw == 0 {
		goto a
	}
	d = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gV
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	gW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ax = Fn8288(m, b+240, b+368, cK, cJ, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389]))) = ax
	if ax == 0 {
		goto a
	}
	h = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cP
	gX = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = gX
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cT
	gY = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gY
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	ay = Fn8288(m, b+232, b+368, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398]))) = ay
	if ay == 0 {
		goto a
	}
	T = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cX
	gZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gZ
	cY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[292])))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[400])))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[401])))
	az = Fn8288(m, b+224, b+368, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[402]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[409])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[410])))
	g0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	aA = Fn8288(m, b+216, b+368, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[412]))) = aA
	if aA == 0 {
		goto a
	}
	i = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dk
	g1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g1
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[416])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[417])))
	aB = Fn8288(m, b+208, b+368, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[418]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dq
	g2 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g4
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[292])))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[423])))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[424])))
	aC = Fn8288(m, b+200, b+368, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[425]))) = aC
	if aC == 0 {
		goto a
	}
	U = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = du
	g5 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g5
	dv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[292])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[427])))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[428])))
	aD = Fn8288(m, b+192, b+368, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[429]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dy
	g6 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g6
	dz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[292])))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431])))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[432])))
	aE = Fn8288(m, b+184, b+368, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[433]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dD
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g7
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[292])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[436])))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[437])))
	aF = Fn8288(m, b+176, b+368, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[438]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dM
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ab
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ac
	g8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g8
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[292])))
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447])))
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[448])))
	aG = Fn8288(m, b+168, b+368, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[449]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dV
	g9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_rotl(g9, int64(32))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	dX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[454])))
	dY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[455])))
	ha = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	aH = Fn8288(m, b+160, b+368, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[457]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d7
	hb = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hb
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[461])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[462])))
	aI = Fn8288(m, b+152, b+368, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[463]))) = aI
	if aI == 0 {
		goto a
	}
	s = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ee
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aJ
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[466])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[467])))
	hc = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hc
	aK = Fn8288(m, b+144, b+368, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[469]))) = aK
	if aK == 0 {
		goto a
	}
	t = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = el
	em = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = em
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = en
	hd = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[292])))
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[474])))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[475])))
	aL = Fn8288(m, b+136, b+368, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[476]))) = aL
	if aL == 0 {
		goto a
	}
	g = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eE
	he = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = he
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[485])))
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[486])))
	aM = Fn8288(m, b+128, b+368, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[487]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eN
	hf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hf
	eO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[292])))
	eP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[490])))
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[491])))
	aN = Fn8288(m, b+120, b+368, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[492]))) = aN
	if aN == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e6
	hg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hg
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[497])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[498])))
	aO = Fn8288(m, b+112, b+368, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[499]))) = aO
	if aO == 0 {
		goto a
	}
	f = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fn
	hh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(hi, int64(32))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[506])))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[507])))
	aP = Fn8288(m, b+104, b+368, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[508]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fu
	hj = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hj
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292])))
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[512])))
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[513])))
	aQ = Fn8288(m, b+96, b+368, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[514]))) = aQ
	if aQ == 0 {
		goto a
	}
	l = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fG
	hk = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hk
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[517])))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[518])))
	aR = Fn8288(m, b+88, b+368, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[519]))) = aR
	if aR == 0 {
		goto a
	}
	q = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	fS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[520])))
	fT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[521])))
	hl = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[522])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	aS = Fn8288(m, b+80, b+368, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[523]))) = aS
	if aS == 0 {
		goto a
	}
	o = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[525])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[526])))
	hm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hm
	aT = Fn8288(m, b+72, b+368, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[528]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f6
	hn = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[292])))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[531])))
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[532])))
	aU = Fn8288(m, b+64, b+368, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[533]))) = aU
	if aU == 0 {
		goto a
	}
	A = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gb
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ad
	ho = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ho
	gc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[292])))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[535])))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[536])))
	aV = Fn8288(m, b+56, b+368, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[537]))) = aV
	if aV == 0 {
		goto a
	}
	E = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gg
	hp = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hp
	gh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[292])))
	gi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[341])))
	gj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[539])))
	aW = Fn8288(m, b+48, b+368, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[540]))) = aW
	if aW == 0 {
		goto a
	}
	F = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gk
	hq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
	gl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[292])))
	gm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[334])))
	gn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[542])))
	aX = Fn8288(m, b+40, b+368, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[543]))) = aX
	if aX == 0 {
		goto a
	}
	W = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gp
	hs = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hs
	gq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[292])))
	gr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[400])))
	gs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[401])))
	aY = Fn8288(m, b+32, b+368, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[545]))) = aY
	if aY == 0 {
		goto a
	}
	G = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gu
	ht = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ht
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[548])))
	gx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[549])))
	aZ = Fn8288(m, b+24, b+368, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[550]))) = aZ
	if aZ == 0 {
		goto a
	}
	X = m.G1
	hu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	gy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[292])))
	gz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[552])))
	gA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[553])))
	a0 = Fn8288(m, b+16, b+368, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[554]))) = a0
	if a0 == 0 {
		goto a
	}
	H = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gC
	hw = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hw
	gD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[292])))
	gE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[557])))
	gF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[558])))
	a1 = Fn8288(m, b+8, b+368, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[559]))) = a1
	if a1 == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		Y = 0
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	ae = 0
	if a3 == ae {
		a6 = ae
		goto c
	}
	Y = ae
b:
	m.G0 = b + 480
	return Y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = a6
	goto b
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		Y = ag
		goto b
	}
	af = -1
	a5 = a4 + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		Y = af
		goto b
	}
	a6 = af
	goto c
}
func Fn8864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ev, b, az, aA, aB, bn, aC, bo, aD, bp, aE, bq, aF, br, aG int32
	var ew, ex, bs, ey, bt, ez, bu, C, eA, aH, eB, aI, eC, aJ, eD, V int32
	var bv, aK, aL, bw, aM, bx, aN, by, aO, bz, eE, bA, eF, bB, I, eG int32
	var bC, bD, eH, eI, eJ, g, D, h, J, w, bE, eK, eL, eM, bF, bG int32
	var bH, eN, eO, eP, eQ, bI, bJ, bK, eR, W, eS, bL, eT, eU, k, bM int32
	var bN, bO, aP, eV, eW, bP, bQ, aQ, bR, bS, bT, bU, eX, bV, eY, eZ int32
	var l, bW, bX, e0, e1, bY, bZ, aR, b0, b1, b2, f, e2, b3, aS, e3 int32
	var e4, e, b4, b5, e5, e6, b6, e7, b7, e8, b8, b9, ca, e9, cb, cc int32
	var fa, fb, cd, fc, ce, cf, fd, cg, ch, fe, ci, ff, cj, fg, ck, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, K, aT, aU, fr, aV, X, cl int32
	var L, cm, cn, c, fs, ft, fu, fv, co, cp, cq, cr, aW, fw, fx, d int32
	var cs, ct, cu, fy, Y, fz, fA, fB, cv, fC, cw, cx, fD, fE, fF, fG int32
	var cy, cz, fH, cA, cB, fI, cC, fJ, cD, fK, cE, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, aX, fV, cF, cG, fW, cH, cI, fX, fY, fZ, cJ int32
	var f0, cK, cL, f1, f2, cM, f3, f4, f5, cN, cO, f6, cP, f7, cQ, f8 int32
	var cR, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, q, aY, A, cS, cT int32
	var cU, cV, j, gj, gk, gl, gm, cW, cX, cY, cZ, s, c0, gn, c1, gp int32
	var gq, gr, c2, gs, gt, c3, gu, c4, c5, c6, c7, B, c8, c9, da, gv int32
	var gw, aZ, a0, db, dc, gx, Z, aa, N, a1, a2, E, dd, de, a3, x int32
	var y, gy, O, df, dg, P, dh, di, a4, dj, gz, a5, gA, Q, dk, dl int32
	var gB, gC, gD, dm, t, gE, dn, gF, do, gG, gH, u, dp, dq, gI, gJ int32
	var ab, a6, dr, ds, dt, du, dv, R, dw, dx, dy, gK, ac, dz, dA, dB int32
	var dC, a7, v, gL, gM, gN, gO, dD, dE, dF, dG, dH, gP, dI, dJ, ad int32
	var dK, dL, dM, dN, z, dO, dP, a8, a9, F, G, dQ, dR, dS, dT, ba int32
	var bb, bc, bd, ae, be, bf, bg, bh, dU, dV, af, ag, ah, ai, dW, dX int32
	var dY, n, o, p, aj, dZ, d0, H, S, bi, ak, d1, d2, d3, d4, d5 int32
	var gQ, al, bj, bk, d6, r, i, am, d7, d8, an, d9, ea, ao, eb, ec int32
	var ap, ed, ee, aq, ef, eg, ar, as, gR, gS, gT, at, eh, ei, au, ej int32
	var ek, av, el, em, aw, en, eo, ax, ep, eq, er, T, U int32
	var es, gU, gV, gW int64
	var gX, gY, et, bl, gZ, eu, bm, g0 float64
	_, _, _, _, _, _, _ = eG, eJ, fp, fT, gh, gr, gT
	ay = 0
	ev = m.G0
	b = ev - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	az = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gW
	if l3 == ay {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto p
	}
	if aA == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 9239
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21106
	eG = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aL
	}
	bC = I + 4536
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if l2 < 4 {
		goto aN
	}
	bD = 5
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	eH = m.G13
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, I+104387, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if au == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < el {
		goto r
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = em
	if em != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw == 0 {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < en {
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eo
	if eo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ax == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	er = m.G1
	Fn8637(m, er+9212, 901, er+2181)
	a = m.M
	T = 0
	U = b
g:
	m.G0 = U + 192
	return T
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if at == 0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eh {
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ei
	if ei != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as + 9239
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 21106
	gR = m.G13
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, as+104387, b+96)
	a = m.M
	goto p
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	w = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	eK = m.G5
	if w != eK {
		goto u
	}
	eL = m.G5
	if h != eL {
		goto u
	}
	eM = m.G11
	if D != eM {
		goto u
	}
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		r = bF
		i = b
		goto d
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	r = bH
	i = b
d:
	am = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if am == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d7 {
		goto v
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d8
	if d8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if an == 0 {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d9 {
		goto w
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	if ea != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if ao == 0 {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eb {
		goto x
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	if ec != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ap == 0 {
		goto y
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aq == 0 {
		T = r
		U = i
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		T = r
		U = i
		goto g
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		T = r
		U = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	T = r
	U = i
	goto g
V:
	switch l2 + -4 {
	case 0:
		aK = ay
		goto ab
	case 1:
		goto aP
	default:
		goto aK
	}
W:
	aG = 0
	ew = m.G1
	ex = Fn8768(m, l3, l1+l2<<2, b+128, aG, b+160, l2, aA, ew+9239, aG)
	a = m.M
	if ex < aG {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bs != 0 {
		C = bs
		goto aQ
	}
	ey = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bt {
		goto aR
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bt + 1
aR:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	C = bu
aQ:
	if 3 < uint32(l2) {
		g = C
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if eA != 0 {
		goto aS
	}
	ar = l2
	goto h
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < br {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = br + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	goto W
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	goto X
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bp {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	goto Y
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	goto Z
aJ:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bn + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	goto aa
aS:
	aH = l2 + 1
	if aH == 4 {
		g = C
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+160+aH<<2)))
	if eB == 0 {
		ar = aH
		goto h
	}
	aI = l2 + 2
	if aI == 4 {
		g = C
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b+160+aI<<2)))
	if eC == 0 {
		ar = aI
		goto h
	}
	aJ = l2 + 3
	if aJ == 4 {
		g = C
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+160+aJ<<2)))
	if eD == 0 {
		ar = aJ
		goto h
	}
	g = C
	goto c
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = by + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aO
	if aK != 0 {
		g = aK
		goto c
	}
	eE = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bA {
		goto a2
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bA + 1
a2:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	g = bB
	goto c
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	aK = V
	goto ab
aL:
	bC = I + 5039
	goto aM
aN:
	bD = 4
	goto aO
u:
	eN = m.G12
	if D == eN {
		goto ac
	}
	eO = m.G11
	if D == eO {
		goto ac
	}
	eP = m.G5
	if D != eP {
		goto a4
	}
ac:
	eQ = m.G12
	bK = base.B2i32(D == eQ)
a5:
	eR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	W = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if bK == 0 {
		goto a6
	}
	eS = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[563])))
	if W == 0 {
		goto a7
	}
	eT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, J, bL)
	a = m.M
	k = eT
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k
	bM = 913
	if k != 0 {
		goto a9
	}
	bN = 0
	H = bN
	S = bN
	bi = bM
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak == 0 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto A
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	d5 = m.G1
	Fn8637(m, d5+9212, bi, d5+2181)
	a = m.M
	if S != 0 {
		goto ba
	}
	r = 0
	i = b
	goto d
ae:
	if 1073741823 < bj {
		r = al
		i = b
		goto d
	}
	d6 = bj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d6
	if d6 != 0 {
		r = al
		i = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	r = al
	i = b
	goto d
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aj == 0 {
		goto B
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto B
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	H = n
	S = o
	bi = p
	goto ad
a4:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto a5
	}
	n = bI
	o = 0
	p = 912
	goto a
af:
	dY = 0
	n = dY
	o = dY
	p = 915
	goto a
ag:
	e2 = m.G5
	if w == e2 {
		c = f
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b3 + 1
bb:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	e = m.Env.PyObject_VectorcallMethod(m, e4, b+128, int32(-2147483647), aS)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto ai
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	if e != 0 {
		goto bc
	}
	n = aS
	o = f
	p = 918
	goto a
a6:
	eX = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[565])))
	if W == 0 {
		goto bd
	}
	eY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, J, bV)
	a = m.M
	l = eY
be:
	if l == 0 {
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
bf:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	bY = m.Env.PyObject_VectorcallMethod(m, e1, b+128, int32(-2147483647), bX)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bZ < 1073741824 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
C:
	if bY == 0 {
		goto af
	}
	f = bY
	goto ag
a7:
	eU = m.Env.PyObject_GetAttr(m, J, bL)
	a = m.M
	k = eU
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
bh:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	bP = m.Env.PyObject_VectorcallMethod(m, eW, b+128, int32(-2147483647), aP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto D
	}
	aQ = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		bS = aQ
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR
bi:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	if bP != 0 {
		f = bP
		goto ag
	}
	H = bU
	S = aP
	bi = bM
	goto ad
bd:
	eZ = m.Env.PyObject_GetAttr(m, J, bV)
	a = m.M
	l = eZ
	goto be
bg:
	aR = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	b1 = aR
bk:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto C
bj:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0
	goto bk
aj:
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dW {
		n = af
		o = ah
		p = ai
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dX
	if dX != 0 {
		n = af
		o = ah
		p = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	n = af
	o = ah
	p = ai
	goto a
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	if bf == 0 {
		n = be
		o = bg
		p = bh
		goto a
	}
	af = be
	ag = bf
	ah = bg
	ai = bh
	goto aj
E:
	ae = ba
	be = 0
	bf = bb
	bg = bc
	bh = bd
	goto ak
ah:
	fs = m.G12
	if g == fs {
		goto am
	}
	ft = m.G11
	if g == ft {
		goto am
	}
	fu = m.G5
	if g != fu {
		goto bl
	}
am:
	fv = m.G12
	cq = base.B2i32(g == fv)
bm:
	if cq != 0 {
		goto bn
	}
	j = c
F:
	gj = m.G12
	if h == gj {
		goto an
	}
	gk = m.G11
	if h == gk {
		goto an
	}
	gl = m.G5
	if h != gl {
		goto bo
	}
an:
	gm = m.G12
	cY = base.B2i32(h == gm)
bp:
	if cY != 0 {
		goto bq
	}
	z = j
G:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if dO <= 1073741823 {
		goto br
	}
	r = z
	i = b
	goto d
bc:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = m.G24
	if e5 != e6 {
		goto bs
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G24
	if b6 != e7 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b7) {
		goto bt
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = e8 * (1 - b7&3)
	if b8 != 0 {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		aU = f
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	aU = f
ao:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = fr
	X = aU
bv:
	if 1073741823 < aV {
		L = X
		goto i
	}
	cl = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		L = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = X
i:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto ap
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	c = L
	goto ah
aq:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aV = aT
	X = e
	goto bv
ar:
	ba = e
	bb = 0
	bc = f
	bd = 918
	goto E
j:
	if K != 0 {
		aU = K
		goto ao
	}
	goto ar
bs:
	fq = m.Env.PyNumber_InPlaceAnd(m, f, e)
	a = m.M
	K = fq
	goto j
H:
	cg = *(*int32)(unsafe.Add(a, uint32(b6)+48))
	if cg == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	if ch == 0 {
		goto k
	}
	fe = m.G34
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fe != ci {
		K = ci
		goto j
	}
	ff = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < cj {
		goto k
	}
	fg = m.G34
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ck
	if ck != 0 {
		goto k
	}
	fh = m.G34
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15654
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fj
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	fn = m.G13
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+104640, b+80)
	a = m.M
	goto ar
as:
	fc = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	if ce == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	if cf == 0 {
		goto H
	}
	fd = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	K = fd
	goto j
bt:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fb&1 == 0 {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd <= 1073741823 {
		goto bw
	}
	L = e
	goto i
bu:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ca) {
		goto as
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = e9 * (1 - ca&3)
	if cb != 0 {
		goto bx
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc <= 1073741823 {
		goto by
	}
	L = e
	goto i
bx:
	fa = m.Env.PyLong_FromSsize_t(m, cb&b8)
	a = m.M
	K = fa
	goto j
by:
	aT = cc + 1
	goto aq
bw:
	aT = cd + 1
	goto aq
bl:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if co <= cp {
		cq = cp
		goto bm
	}
	n = co
	o = c
	p = 920
	goto a
e:
	af = 0
	ag = d
	ah = c
	ai = 921
	goto aj
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
bz:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	d = m.Env.PyObject_VectorcallMethod(m, fx, b+128, int32(-2147483647), aW)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto at
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	if d == 0 {
		n = aW
		o = c
		p = 921
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G23
	if cu != fy {
		goto bA
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = m.G23
	if Y != fz {
		goto bB
	}
	gX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fA = m.Env.PyFloat_FromDouble(m, base.F64_sub(gX, gY))
	a = m.M
	q = fA
b:
	if q == 0 {
		goto e
	}
	A = q
l:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto au
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		j = A
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		j = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = A
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
	A = c
	goto l
bA:
	fU = m.G24
	if cu != fU {
		goto bC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = m.G24
	if aX != fV {
		goto bD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cF) {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto av
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = fW * (1 - cG&3)
	if cH != 0 {
		goto bF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cI {
		A = c
		goto l
	}
	aY = cI
	goto I
bB:
	fB = m.G24
	if Y != fB {
		goto bG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cv) {
		goto bH
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = fC * (1 - cv&3)
	if cw != 0 {
		goto bI
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx < 1073741824 {
		aY = cx
		goto I
	}
	A = c
	goto l
bG:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if fF&1 == 0 {
		goto J
	}
	fG = m.G23
	cy = *(*int32)(unsafe.Add(a, uint32(fG)+48))
	if cy == 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto J
	}
	fH = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	q = fH
	goto b
K:
	gZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fE = m.Env.PyFloat_FromDouble(m, base.F64_sub(gZ, bl))
	a = m.M
	q = fE
	goto b
bI:
	bl = base.F64_convert_i32_s(cw)
	goto K
bH:
	et = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(et, float64(-1)) != 0 {
		bl = et
		goto K
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		bl = float64(-1)
		goto K
	}
	goto e
J:
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if cA == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto m
	}
	fI = m.G34
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if fI != cC {
		q = cC
		goto b
	}
	fJ = m.G34
	cD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < cD {
		goto m
	}
	fK = m.G34
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = cE
	if cE != 0 {
		goto m
	}
	fL = m.G34
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fN
	fQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	fR = m.G13
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+104640, b+48)
	a = m.M
	goto e
bC:
	gi = m.Env.PyNumber_InPlaceSubtract(m, c, d)
	a = m.M
	q = gi
	goto b
L:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+48))
	if cN == 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cO == 0 {
		goto n
	}
	f6 = m.G34
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if f6 != cP {
		q = cP
		goto b
	}
	f7 = m.G34
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cQ {
		goto n
	}
	f8 = m.G34
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cR
	if cR != 0 {
		goto n
	}
	f9 = m.G34
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gb
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	gf = m.G13
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+104640, b+64)
	a = m.M
	goto e
bD:
	f2 = m.G23
	if aX != f2 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bJ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = base.F64_convert_i32_s(f3 * (1 - cM&3))
aw:
	g0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bm, g0))
	a = m.M
	q = f5
	goto b
av:
	f0 = m.G24
	cK = *(*int32)(unsafe.Add(a, uint32(f0)+48))
	if cK == 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto L
	}
	f1 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	q = f1
	goto b
bE:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fZ&1 == 0 {
		goto av
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cJ < 1073741824 {
		aY = cJ
		goto I
	}
	A = c
	goto l
bF:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fY = m.Env.PyLong_FromSsize_t(m, fX*(1-cF&3)-cH)
	a = m.M
	q = fY
	goto b
bJ:
	eu = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eu, float64(-1)) != 0 {
		bm = eu
		goto aw
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto e
	}
	bm = float64(-1)
	goto aw
bo:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cW <= cX {
		cY = cX
		goto bp
	}
	n = cW
	o = j
	p = 923
	goto a
ax:
	ba = s
	bb = 0
	bc = j
	bd = 924
	goto E
M:
	if G == 0 {
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if F == 0 {
		goto O
	}
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	ae = s
	be = a9
	bf = E
	bg = j
	bh = 924
	goto ak
P:
	a9 = a8
	F = P
	G = O
	goto M
Q:
	a8 = 0
	goto P
bq:
	cZ = 0
	s = m.Env.PySet_New(m, cZ)
	a = m.M
	if s == 0 {
		n = cZ
		o = j
		p = 924
		goto a
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c0
	gn = m.G5
	if h != gn {
		goto bK
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1 + 14935
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, c1+104551, b+32)
	a = m.M
	c9 = c0
bL:
	ba = s
	bb = c9
	bc = j
	bd = 924
	goto E
ay:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	x = a3
	y = a3
az:
	gy = Fn8780(m, E, de, b+184, b+188, b+180, dd)
	a = m.M
	switch gy + 1 {
	case 0:
		a9 = 0
		F = x
		G = y
		goto M
	case 1:
		goto bM
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if y == 0 {
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if x == 0 {
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dj = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[567])))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[568])))
	gA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, gz, a5, gA)
	a = m.M
	if Q == a4 {
		goto bN
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		t = Q
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk + 1
	t = Q
aA:
	gE = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[569])))
	gF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if do == 0 {
		goto bO
	}
	gG = m.T0[do].(func(*base.Module, int32, int32) int32)(m, t, dn)
	a = m.M
	u = gG
bP:
	if u == 0 {
		a8 = t
		goto P
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto aB
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	gI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gJ = m.G22
	if gI == gJ {
		goto bQ
	}
	dv = -2147483647
	R = u
	dw = 0
	dx = b + 132
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	dy = 0
	gK = Fn8623(m, R, dx, dv, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gK
	ac = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ac == dy {
		goto T
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto T
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dB {
		goto aC
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dC
	if dC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	a7 = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if v == a7 {
		a8 = a7
		goto P
	}
	gL = m.G12
	if v == gL {
		goto aD
	}
	gM = m.G11
	if v == gM {
		goto aD
	}
	gN = m.G5
	if v != gN {
		goto bS
	}
aD:
	gO = m.G12
	dE = base.B2i32(v == gO)
bT:
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto aE
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dH
	if dE == dH {
		x = P
		y = O
		goto az
	}
	gP = m.Env.PySet_Add(m, s, O)
	a = m.M
	if gP == 0 {
		x = P
		y = O
		goto az
	}
	a9 = a7
	F = P
	G = O
	goto M
aF:
	E = B
	dd = c7
	de = 0
	goto ay
U:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	if N != 0 {
		E = N
		dd = a1
		de = a2
		goto ay
	}
	goto ax
o:
	N = Z
	a1 = 0
	a2 = aa
	goto U
bU:
	gx = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = gx
	aa = 0
	goto o
bV:
	da = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gv = m.G32
	if da == gv {
		goto aF
	}
	gw = m.G37
	if da == gw {
		goto aF
	}
	aZ = m.Env.PyObject_GetIter(m, B)
	a = m.M
	a0 = 0
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		Z = aZ
		aa = a0
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dc
	if dc != 0 {
		Z = aZ
		aa = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Z = aZ
	aa = a0
	goto o
bK:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gs = m.G10
	gt = m.G1
	if c2 == gs {
		goto bW
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[570])))
	gu = m.G38
	if c2 != gu {
		goto bX
	}
bW:
	c4 = m.Env.PyDict_Size(m, h)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		N = h
		a1 = 1
		a2 = c4
		goto U
	}
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5 + c6
	N = h
	a1 = c6
	a2 = c4
	goto U
bX:
	if c3 == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	c7 = 0
	B = m.Env.PyObject_VectorcallMethod(m, c3, b+128, int32(-2147483647), c7)
	a = m.M
	if B != 0 {
		goto bV
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c8
	c9 = c8
	goto bL
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto aG
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	Fn8603(m, y)
	a = m.M
	Fn8603(m, x)
	a = m.M
	ad = m.Env.PyNumber_InPlaceSubtract(m, j, s)
	a = m.M
	if ad == 0 {
		goto ax
	}
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		z = ad
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		z = ad
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = ad
	goto G
bN:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bY
	}
	gB = m.G17
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dl, gC)
	a = m.M
	if gD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn8640(m, a5)
	a = m.M
	if dm == 0 {
		goto Q
	}
	t = dm
	goto aA
bO:
	gH = m.Env.PyObject_GetAttr(m, t, dn)
	a = m.M
	u = gH
	goto bP
bQ:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr + 1
bZ:
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ds + 1
b0:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto aI
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	dv = 2
	R = a6
	dw = ab
	dx = b + 128
	goto bR
bS:
	dD = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dD < 0 {
		goto Q
	}
	dE = dD
	goto bT
br:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	al = z
	bj = dP
	bk = z
	goto ae
ba:
	gQ = *(*int32)(unsafe.Add(a, uint32(S)))
	al = 0
	bj = gQ
	bk = S
	goto ae
}
