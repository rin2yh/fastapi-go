//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p71"
	"unsafe"
)

func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fy, b, fz, bn, bo, bZ, bp, fA, fB, x, aJ, fC, fD, fE, aK int32
	var b0, i, b1, b2, fF, bq, fG, Y, b3, aL, fH, fI, fJ, b4, b5, b6 int32
	var fK, fL, fM, b7, q, fN, fO, br, bs, b8, b9, ca, cb, Z, cc, H int32
	var cd, ce, c, cf, cg, ch, ci, cj, fP, bt, fQ, aa, ck, cl, fR, fS int32
	var fT, cm, r, fU, fV, bu, bv, cn, co, cp, cq, ab, cr, I, cs, g int32
	var ct, cu, cv, cw, cx, fW, fX, cy, cz, aM, cA, fY, cB, bw, cC, cD int32
	var ac, fZ, f0, f1, f2, bx, cE, cF, cG, f3, f4, f5, aN, cH, by, cI int32
	var bz, cJ, cK, ad, ae, cL, cM, k, cN, cO, f6, bA, w, af, cP, f7 int32
	var f8, cQ, cR, cS, cT, cU, d, e, cV, cW, f9, ga, cX, aO, cY, gb int32
	var gc, gd, ge, cZ, aP, c0, c1, gf, gg, gh, gi, c2, c3, c4, ag, f int32
	var gj, c5, gk, gl, gm, gn, ah, bB, c6, c7, gp, c8, gq, gr, gs, gt int32
	var gu, c9, gv, da, gw, ai, db, gx, dc, aQ, dd, de, gy, df, gz, dg int32
	var gA, gB, j, dh, gC, bC, gD, aj, di, dj, gE, gF, gG, dk, s, gH int32
	var dl, gI, dm, gJ, gK, t, bD, dn, do, gL, gM, bE, bF, dp, dq, dr int32
	var ds, ak, J, dt, du, gN, gO, n, dv, dw, dx, dy, gP, gQ, dz, aR int32
	var dA, gR, dB, gS, gT, gU, dC, aS, dD, dE, dF, dG, dH, dI, dJ, aT int32
	var dK, dL, dM, gV, bG, gW, al, dN, dO, gX, gY, gZ, dP, u, g0, dQ int32
	var g1, dR, bH, g2, g3, bI, dS, g4, g5, g6, g7, dT, dU, o, dV, dW int32
	var g8, g9, dX, aU, dY, ha, dZ, hb, hc, hd, bJ, aV, d0, d1, d2, d3 int32
	var d4, he, bK, hf, am, d5, d6, hg, hh, hi, d7, p, d8, d9, ea, hj int32
	var hk, hl, hm, hn, ho, hp, an, hq, hr, bL, bM, eb, ec, ed, ee, K int32
	var ef, eg, ao, h, eh, ei, ej, ek, el, em, en, hs, ht, eo, ep, aW int32
	var eq, hu, er, bN, es, et, ap, hv, hw, hx, hy, bO, eu, ev, ew, hz int32
	var hA, hB, aX, ex, bP, ey, ez, eA, bQ, aq, ar, eB, eC, l, eD, eE int32
	var hC, bR, y, as, eF, hD, hE, eG, eH, eI, eJ, eK, z, v, eL, eM int32
	var eN, eO, hF, aY, eP, eQ, eR, eS, eT, eU, hG, eV, eW, hH, hI, hJ int32
	var bS, bT, eX, aZ, a0, bU, bV, a1, a2, a3, L, eY, eZ, e0, hK, e1 int32
	var e2, hL, hM, hN, N, e3, at, au, av, aw, ax, ay, az, e4, e5, bW int32
	var bX, e6, aA, aB, aC, aD, aE, aF, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, O, P, Q, R, S, T, a4, a5, a6, a7, a8, a9, fh, fi int32
	var A, B, C, D, E, fj, fk, U, V, W, X, ba, bb, bc, bd, fl int32
	var fm, be, bf, bg, fn, bh, bi, bj, fo, aG, aH, F, fp, fq, fr, fs int32
	var bk, bl, ft, fu, G, bm, fv, fw, fx, aI int32
	var hO int64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f2, f5, hn, hy, hB, hJ, hN
	bY = 0
	fy = m.G0
	b = fy - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	fz = m.G1
	hO = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hO
	if l3 == bY {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 79517
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 106951
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aL+106331, b+112)
	a = m.M
a:
	fx = m.G1
	Fn780(m, fx+79490, 1686, fx+2244)
	a = m.M
	aI = 0
f:
	m.G0 = b + 176
	return aI
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bm == 0 {
		aI = G
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		aI = G
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		aI = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aI = G
	goto f
L:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		G = bl
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		G = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	G = bl
	goto g
h:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if F == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if aG == 0 {
		G = aH
		goto g
	}
	bk = aG
	bl = aH
	goto L
i:
	fo = m.G1
	Fn780(m, fo+79490, bj, fo+2244)
	a = m.M
	aG = bh
	aH = 0
	F = bi
	goto h
t:
	bh = i
	bi = 0
	bj = 1691
	goto i
j:
	fn = m.G1
	Fn780(m, fn+79490, bg, fn+2244)
	a = m.M
	aG = be
	aH = 0
	F = bf
	goto h
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	be = ba
	bf = bb
	bg = bd
	goto j
c:
	if W == 0 {
		be = U
		bf = V
		bg = X
		goto j
	}
	ba = U
	bb = V
	bc = W
	bd = X
	goto N
k:
	if B == 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = A
	V = C
	W = D
	X = E
	goto c
O:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a5
	B = a6
	C = a7
	D = a8
	E = a9
	goto k
d:
	if O == 0 {
		A = P
		B = Q
		C = R
		D = S
		E = T
		goto k
	}
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
	a9 = T
	goto O
P:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	O = fa
	P = fb
	Q = fc
	R = fe
	S = ff
	T = fg
	goto d
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = 0
		T = aF
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	e9 = 0
	if e8 != 0 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = e9
		T = aF
		goto d
	}
	fa = aA
	fb = aB
	fc = aC
	fd = aD
	fe = aE
	ff = e9
	fg = aF
	goto P
v:
	e6 = 0
	aA = e6
	aB = i
	aC = e6
	aD = g
	aE = bW
	aF = bX
	goto u
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e4 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e5
	if e5 != 0 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	fa = at
	fb = au
	fc = av
	fd = aw
	fe = ax
	ff = ay
	fg = az
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hK = Fn1035(m)
	a = m.M
	if hK != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eY
	e1 = m.G1
	if w != 0 {
		goto aS
	}
	e2 = 29040
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1 + e2
	hL = m.G34
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, e1+55460, b+96)
	a = m.M
aR:
	N = 0
	e3 = 1691
	if w == N {
		bh = i
		bi = N
		bj = e3
		goto i
	}
	at = N
	au = i
	av = N
	aw = w
	ax = N
	ay = N
	az = e3
	goto w
b:
	bh = d
	bi = e
	bj = L
	goto i
S:
	L = 1692
	goto b
l:
	aA = 0
	aB = d
	aC = a1
	aD = a2
	aE = e
	aF = a3
	goto u
x:
	a1 = bU
	a2 = j
	a3 = bV
	goto l
T:
	bU = 0
	bV = 1694
	goto x
aU:
	dM = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[3])))
	gW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bG, gW)
	a = m.M
	if al == 0 {
		goto aV
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dN {
		u = al
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dN + 1
	u = al
U:
	g0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[4])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if dR == 0 {
		goto aW
	}
	bH = 1697
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+14034)
	a = m.M
	if g3 == 0 {
		goto aX
	}
	aZ = 0
	a0 = bH
y:
	a4 = u
	a5 = d
	a6 = aZ
	a7 = e
	a8 = 0
	a9 = a0
	goto O
V:
	gy = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[5])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dg == 0 {
		goto aY
	}
	gA = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	j = gA
aZ:
	if j != 0 {
		goto a0
	}
	L = 1694
	goto b
m:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if aQ == 0 {
		goto aU
	}
	goto V
a1:
	db = 0
	gx = m.Env.PyObject_RichCompare(m, f, c5, int32(3))
	a = m.M
	dc = Fn963(m, gx)
	a = m.M
	if db <= dc {
		aQ = dc
		goto m
	}
	a1 = db
	a2 = f
	a3 = 1693
	goto l
z:
	aQ = 1
	goto m
e:
	if ai == 64 {
		aQ = ag
		goto m
	}
	goto z
a2:
	if bB == 0 {
		goto a3
	}
	if ah&64 != 0 {
		goto a4
	}
	c9 = 28
a5:
	da = f + c9
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(da)))
	ai = gw
	goto e
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
	ai = gu
	goto e
a8:
	if bB == 0 {
		goto a9
	}
	if ah&64 != 0 {
		goto ba
	}
	c8 = 28
bb:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f+c8))))
	ai = gq
	goto e
X:
	L = 1693
	goto b
Y:
	if c4 == 0 {
		goto V
	}
	ag = 0
	f = Fn948(m, d, ag, ag)
	a = m.M
	if f == ag {
		goto X
	}
	gj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[6])))
	if f == c5 {
		aQ = ag
		goto m
	}
	gk = m.G5
	if f == gk {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G33
	if gl != gm {
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gn != 1 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = ah & 32
	c6 = int32(uint32(ah)>>2) & 7
	if c6 == 1 {
		goto a8
	}
	if c6 != 2 {
		goto a2
	}
	if bB == 0 {
		goto a7
	}
	if ah&64 != 0 {
		goto bc
	}
	c7 = 28
bd:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(f+c7))))
	ai = gp
	goto e
A:
	c3 = m.G1
	Fn780(m, c3+79490, 1690, c3+2244)
	a = m.M
	bk = i
	bl = 0
	goto L
B:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G32
	if fN == fO {
		goto be
	}
	Z = q
	cc = b + 172
	H = 0
	cd = -2147483648
bf:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	c = Fn772(m, Z, cc, cd)
	a = m.M
	if H == ce {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	if c == 0 {
		goto A
	}
	cj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[7])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bt, fQ)
	a = m.M
	if aa == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		r = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	r = aa
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fV = m.G32
	if fU == fV {
		goto bh
	}
	ab = r
	cr = b + 172
	I = 0
	cs = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	g = Fn772(m, ab, cr, cs)
	a = m.M
	if I == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if g == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G13
	if cx == fW {
		goto bj
	}
	fX = m.G11
	if cx != fX {
		goto bk
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ac = cy
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		cB = cz
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fY
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cC <= 1073741823 {
		bz = bw
		cJ = cC
		cK = aM
		goto ad
	}
	ad = bw
	ae = aM
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		d = ad
		e = ae
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cS = ad
		cT = g
		cU = ae
		goto af
	}
	d = ad
	e = ae
n:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G11
	if f9 != ga {
		goto bm
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX <= aO {
		goto ah
	}
	if aO <= cX>>1 {
		goto ah
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aO<<2))) = e
o:
	gf = m.G26
	if d == gf {
		goto ai
	}
	gg = m.G14
	if d == gg {
		goto ai
	}
	gh = m.G5
	if d != gh {
		goto bo
	}
ai:
	gi = m.G26
	c4 = base.B2i32(d == gi)
	goto Y
bp:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bq
	}
	fK = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, b6, fL)
	a = m.M
	if fM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	b7 = Fn783(m, bq)
	a = m.M
	if b7 == 0 {
		goto A
	}
	q = b7
	goto B
br:
	if x == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
bs:
	b2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[2])))
	fG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bq, fG)
	a = m.M
	if Y == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		q = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3 + 1
	q = Y
	goto B
J:
	if l2 != 1 {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	i = aK
	goto E
K:
	bp = 0
	fA = m.G1
	fB = Fn927(m, l3, l1+l2<<2, b+168, bp, b+164, l2, bn, fA+79517, bp)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fB < bp {
		goto br
	}
	if l2 != 0 {
		i = x
		goto E
	}
	if x != 0 {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ + 79517
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ + 106951
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aJ+106331, b+144)
	a = m.M
	goto a
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	goto K
be:
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
bw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	Z = br
	cc = b + 168
	H = bs
	cd = 1
	goto bf
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bx
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cl, fS)
	a = m.M
	if fT == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cm = Fn783(m, bt)
	a = m.M
	if cm == 0 {
		goto t
	}
	r = cm
	goto aa
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
by:
	co = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = co + 1
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	ab = bu
	cr = b + 168
	I = bv
	cs = 2
	goto bi
af:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	d = cS
	e = cU
	goto n
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	w = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto bB
	}
	eY = 0
	goto Q
am:
	bW = 0
	bX = 1691
	goto v
bk:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bA
	}
	goto am
ad:
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
	ad = bz
	ae = cK
	goto ae
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cH + 1
bD:
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= cI {
		ad = by
		ae = aN
		goto ae
	}
	bz = by
	cJ = cI
	cK = aN
	goto ad
ac:
	if ac < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fZ = m.G1
	f0 = m.G34
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+106415, b+64)
	a = m.M
	goto am
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bC
	}
	ac = cD
	goto ac
bE:
	bx = 0
	cE = 1691
	if ac < bx {
		bW = bx
		bX = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cF = m.G1
	if ac == 1 {
		goto bF
	}
	cG = 29040
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF + cG
	f3 = m.G34
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, cF+55460, b+80)
	a = m.M
	bW = bx
	bX = cE
	goto v
bF:
	cG = 106951
	goto bG
bB:
	af = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if af == 0 {
		eY = 1
		goto Q
	}
	cP = 0
	f7 = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn1038(m, f7, 2)
	a = m.M
	if !(cP <= f8) {
		at = af
		au = i
		av = k
		aw = w
		ax = cP
		ay = 0
		az = 1691
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		d = af
		e = w
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		d = af
		e = w
		goto n
	}
	cS = af
	cT = k
	cU = w
	goto af
bm:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cZ = 0
	aP = m.Env.PyObject_VectorcallMethod(m, ge, b+168, int32(-2147483646), cZ)
	a = m.M
	if aP == cZ {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ah:
	gc = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= gc {
		goto o
	}
	goto S
bo:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c4 = c2
		goto Y
	}
	goto X
bc:
	c7 = 20
	goto bd
a9:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	ai = gs
	goto e
ba:
	c8 = 20
	goto bb
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	da = gv
	goto a6
a4:
	c9 = 20
	goto a5
aY:
	gB = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	j = gB
	goto aZ
a0:
	dh = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	bC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[9])))
	gD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bC, gD)
	a = m.M
	if aj == 0 {
		goto bH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		s = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = di + 1
	s = aj
an:
	gH = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[10])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dm == 0 {
		goto bI
	}
	gJ = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = gJ
bJ:
	bD = 1694
	if t == 0 {
		bU = s
		bV = bD
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gM = m.G32
	if gL == gM {
		goto bK
	}
	ak = t
	J = 0
	dt = b + 172
	du = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	n = Fn772(m, ak, dt, du)
	a = m.M
	if J == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	if n != 0 {
		goto bM
	}
	bU = 0
	bV = bD
	goto x
bH:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bN
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dj, gF)
	a = m.M
	if gG == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dk = Fn783(m, bC)
	a = m.M
	if dk == 0 {
		goto T
	}
	s = dk
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = gK
	goto bJ
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
bO:
	dq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dq {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dq + 1
bP:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	ak = bE
	J = bF
	dt = b + 168
	du = 2
	goto bL
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G11
	if gP != gQ {
		goto bQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dz <= aR {
		goto ar
	}
	if aR <= dz>>1 {
		goto ar
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dA + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gR+aR<<2))) = n
p:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aT != 0 {
		goto bS
	}
	L = 1696
	goto b
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
au:
	aA = n
	aB = d
	aC = dD
	aD = j
	aE = e
	aF = bD
	goto u
bQ:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	dC = 0
	aS = m.Env.PyObject_VectorcallMethod(m, gU, b+168, int32(-2147483646), dC)
	a = m.M
	if aS != 0 {
		goto bT
	}
	dD = dC
	goto au
ar:
	dB = 0
	gS = m.Env.PyList_Append(m, j, n)
	a = m.M
	if gS < dB {
		dD = dB
		goto au
	}
	goto p
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d
	aG = d
	aH = aT
	F = e
	goto h
av:
	L = 1697
	goto b
aV:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bW
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dO, gY)
	a = m.M
	if gZ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dP = Fn783(m, bG)
	a = m.M
	if dP == 0 {
		goto av
	}
	u = dP
	goto U
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G11
	if g8 != g9 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dX <= aU {
		goto ay
	}
	if aU <= dX>>1 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+aU<<2))) = o
q:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	d4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[12])))
	hf = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, he, bK, hf)
	a = m.M
	if am == 0 {
		goto bZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		p = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d5 + 1
	p = am
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if d9 == 0 {
		goto b0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea != 0 {
		goto b1
	}
b0:
	hj = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = m.G1
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+71358, b)
	a = m.M
b2:
	ba = d
	bb = e
	bc = p
	bd = 1698
	goto N
aW:
	dT = 0
	dU = m.Env.PyObject_Call(m, u, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto aw
	}
	aZ = dT
	a0 = 1697
	goto y
aX:
	bI = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, u, dQ, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto aw
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		aZ = bI
		a0 = bH
		goto y
	}
	g5 = m.G1
	g6 = m.G24
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+53150)
	a = m.M
	aZ = bI
	a0 = bH
	goto y
aB:
	a1 = eX
	a2 = o
	a3 = 1697
	goto l
bX:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, hd, b+168, int32(-2147483646), bJ)
	a = m.M
	if aV == bJ {
		eX = bJ
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto q
ay:
	dZ = 0
	hb = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dZ <= hb {
		goto q
	}
	eX = dZ
	goto aB
G:
	L = 1698
	goto b
bZ:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b3
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d6, hh)
	a = m.M
	if hi == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	d7 = Fn783(m, bK)
	a = m.M
	if d7 == 0 {
		goto G
	}
	p = d7
	goto aA
b4:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hr = m.G32
	if hq == hr {
		goto b5
	}
	K = 0
	ef = b + 172
	eg = -2147483647
	ao = p
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	h = Fn772(m, ao, ef, eg)
	a = m.M
	if K == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto aD
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = em
	if em != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	if h == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G13
	if en == hs {
		goto b7
	}
	ht = m.G11
	if en != ht {
		goto b8
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eo != 2 {
		ap = eo
		goto aE
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		er = ep
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eq + 1
	hu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = hu
b9:
	bN = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bN)))
	if es <= 1073741823 {
		ez = es
		eA = aW
		bQ = bN
		goto aF
	}
	aq = aW
	ar = bN
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		z = aq
		v = ar
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC == 0 {
		eI = h
		eJ = aq
		eK = ar
		goto aH
	}
	z = aq
	v = ar
r:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	hF = Fn1026(m, c, z)
	a = m.M
	if hF != -1 {
		goto ca
	}
	eR = 1699
cb:
	bh = v
	bi = z
	bj = eR
	goto i
b1:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[13])))
	an = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, hp)
	a = m.M
	if an != 0 {
		goto b4
	}
	goto b2
b5:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eb + 1
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto aK
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	K = bM
	ef = b + 168
	eg = 2
	ao = bL
	goto b6
I:
	a1 = bS
	a2 = h
	a3 = bT
	goto l
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	hG = Fn1035(m)
	a = m.M
	if hG != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eV = m.G1
	if y != 0 {
		goto cf
	}
	eW = 29040
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	hH = m.G34
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eV+55460, b+48)
	a = m.M
ce:
	U = d
	V = e
	W = y
	X = 1698
	goto c
aH:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = eJ
	v = eK
	goto r
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	y = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto ci
	}
	eS = 0
	goto aL
aO:
	bS = 0
	bT = 1698
	goto I
b8:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l != 0 {
		goto ch
	}
	goto aO
aF:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ez + 1
	aq = eA
	ar = bQ
	goto aG
cj:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
ck:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= ey {
		aq = aX
		ar = bP
		goto aG
	}
	ez = ey
	eA = aX
	bQ = bP
	goto aF
aE:
	if ap < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	hv = m.G1
	hw = m.G34
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+106415, b+16)
	a = m.M
	goto aO
b7:
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if et == 2 {
		goto cj
	}
	ap = et
	goto aE
cl:
	bO = 0
	eu = 1698
	if ap < bO {
		bS = bO
		bT = eu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	ev = m.G1
	if ap == 1 {
		goto cm
	}
	ew = 29040
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ev + ew
	hz = m.G34
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ev+55460, b+32)
	a = m.M
	bS = bO
	bT = eu
	goto I
cm:
	ew = 106951
	goto cn
ci:
	as = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if as == 0 {
		eS = 1
		goto aL
	}
	eF = 0
	hD = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hE = Fn1038(m, hD, 2)
	a = m.M
	if !(eF <= hE) {
		at = l
		au = d
		av = eF
		aw = as
		ax = e
		ay = y
		az = 1698
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eG {
		z = y
		v = as
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		z = y
		v = as
		goto r
	}
	eI = l
	eJ = y
	eK = as
	goto aH
ca:
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY == 0 {
		eR = 1700
		goto cb
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
co:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = v
	aG = v
	aH = aY
	F = z
	goto h
cf:
	eW = 106951
	goto cg
aS:
	e2 = 106951
	goto aT
}
func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, A, fs, ag, aX, aY, bL, aZ, bM, a0, bN, a1, bO, a2, bP int32
	var a3, bQ, a4, bR, a5, bS, a6, bT, a7, bU, a8, ft, fu, fv, fw, a9 int32
	var bV, bW, fx, ah, bX, ai, bY, fy, bZ, fz, b0, aj, b1, fA, b2, fB int32
	var b3, ak, b4, fC, b5, fD, b6, al, b7, fE, b8, fF, b9, am, ca, fG int32
	var cb, fH, cc, an, cd, fI, ce, fJ, cf, ao, fK, ba, fL, bb, cg, bc int32
	var ch, bd, ci, be, cj, bf, ck, bg, cl, bh, cm, bi, cn, bj, co, bk int32
	var cp, fM, fN, bl, cq, cr, fO, ap, cs, bm, ct, fP, cu, fQ, cv, bn int32
	var cw, fR, cx, fS, cy, bo, cz, fT, cA, fU, cB, bp, cC, fV, cD, fW int32
	var cE, bq, cF, fX, cG, fY, cH, br, cI, fZ, cJ, f0, cK, J, f1, cL int32
	var cM, f2, f3, f4, g, c, K, L, N, O, P, f5, f6, d, cN, cO int32
	var cP, f7, bs, f8, Q, cQ, cR, f9, ga, gb, cS, o, gc, gd, bt, bu int32
	var cT, cU, cV, cW, R, B, cX, cY, ge, gf, aq, cZ, c0, c1, c2, c3 int32
	var c4, c5, gg, bv, gh, S, c6, c7, gi, gj, gk, c8, p, gl, c9, gm int32
	var da, gn, gp, l, ar, db, dc, dd, gq, gr, h, de, bw, df, dg, dh int32
	var gs, di, gt, dj, gu, gv, f, dk, dl, dm, gw, bx, gx, T, dn, do int32
	var gy, gz, gA, dp, n, gB, dq, gC, dr, gD, gE, C, ds, gF, gG, by int32
	var bz, dt, du, dv, dw, dx, U, D, dy, e, dz, dA, dB, dC, dD, dE int32
	var dF, gH, gI, dG, dH, as, dI, gJ, dJ, bA, dK, dL, V, gK, gL, gM int32
	var gN, dM, dN, gO, gP, gQ, at, dO, bB, dP, dQ, bC, dR, W, X, dS int32
	var dT, i, dU, dV, gR, bD, r, Y, dW, gS, gT, dX, dY, dZ, d0, d1 int32
	var j, k, d2, d3, d4, gU, gV, au, d5, d6, d7, d8, d9, gW, ea, gX int32
	var x, eb, gY, gZ, av, ec, ed, ee, ef, eg, eh, ei, g0, g1, g2, ej int32
	var g3, bE, g4, Z, ek, el, g5, g6, g7, em, q, g8, g9, bF, bG, en int32
	var eo, ep, eq, aa, E, er, es, aw, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ax, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, bH, eV, ha, eW, eX, hb, hc, hd, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, eY, eZ, ab, ac, ad int32
	var aM, ae, y, e0, e1, e2, bI, e3, e4, e5, e6, F, G, H, I, e7 int32
	var s, t, u, v, w, e8, e9, aN, aO, z, aP, fa, fb, aQ, fc, aR int32
	var aS, fd, fe, ff, fg, fh, bJ, aT, fi, fj, fk, fl, aU, he, hf, hg int32
	var aV, bK, aW, fm, fn, fo, fp, fq int32
	var af, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = f1, f4, gN, gQ, hd, hg
	fr = m.G0
	b = fr - 208
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	A = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fs
	hh = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	if l3 == 0 {
		goto t
	}
	ag = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < ag {
		aV = ag
		goto g
	}
	if aX == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 9661
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29040
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cL = J + 7696
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if l2 < 2 {
		goto aB
	}
	cM = 10
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, J+106331, b)
	a = m.M
	aV = 0
g:
	bK = aV
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(b+160+bK)))
	if aW == 0 {
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
h:
	fo = bK + 4
	if fo != 40 {
		bK = fo
		goto aD
	}
	fp = m.G1
	Fn1659(m, fp+9640, 172, fp+2352)
	a = m.M
	fq = 0
aE:
	m.G0 = b + 208
	return fq
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU + 9661
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU + 29040
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, aU+106331, b+80)
	a = m.M
	aV = ag
	goto g
b:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
aG:
	cP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[22])))
	bs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[23])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bs, f8)
	a = m.M
	if Q == 0 {
		goto aH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		o = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ + 1
	o = Q
F:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gd = m.G32
	if gc == gd {
		goto aI
	}
	R = o
	B = 0
	cX = b + 112 | 4
	cY = -2147483644
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f5
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	aq = Fn1658(m, R, cX, cY)
	a = m.M
	if B == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if aq == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto H
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	c5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[22])))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[25])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if S == 0 {
		goto aK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		p = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	p = S
I:
	gl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[26])))
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if da == 0 {
		goto aL
	}
	gn = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	l = gn
aM:
	if l != 0 {
		goto aN
	}
	ar = 0
	eJ = g
	eK = c
	ax = p
	eL = ar
	eM = 177
	eN = ar
	eO = ar
	eP = ar
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ay = eK
	az = eN
	aA = eL
	aB = eO
	aC = eM
	aD = eJ
	aE = eP
K:
	if az == 0 {
		ab = ay
		ac = aA
		ad = aB
		aM = aC
		ae = aD
		y = aE
		goto k
	}
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aF
	ac = aH
	ad = aI
	aM = aJ
	ae = aK
	y = aL
k:
	if y == 0 {
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto l
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	e2 = m.G1
	Fn1659(m, e2+9640, aM, e2+2352)
	a = m.M
	bI = 0
	if ac == bI {
		aN = ab
		aO = bI
		z = ad
		aP = ae
		goto m
	}
	s = ab
	t = bI
	u = ac
	v = ad
	w = ae
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aN = s
	aO = t
	z = v
	aP = w
m:
	if z == 0 {
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto n
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aR = aP
	aS = aN
	fd = aO
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	bJ = 0
aR:
	aT = *(*int32)(unsafe.Add(a, uint32(b+160+bJ)))
	if aT == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	fk = bJ + 4
	if fk != 40 {
		bJ = fk
		goto aR
	}
	fq = fd
	goto aE
t:
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto aS
	default:
		goto ay
	}
u:
	a8 = 0
	ft = m.G1
	fu = Fn1705(m, l3, l1+l2<<2, b+112, a8, b+160, l2, aX, ft+9661, a8)
	a = m.M
	if fu < a8 {
		aV = ag
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fv != 0 {
		goto aT
	}
	fw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[20])))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW != 0 {
		ai = bW
		goto aV
	}
	fx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[21])))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bY != 0 {
		aj = bY
		goto aX
	}
	fy = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bZ {
		goto aY
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bZ + 1
aY:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aj = b0
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1 != 0 {
		ak = b1
		goto aZ
	}
	fA = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < b2 {
		goto a0
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = b2 + 1
a0:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b3
	ak = b3
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b4 != 0 {
		al = b4
		goto a1
	}
	fC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto a2
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
a2:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	al = b6
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 != 0 {
		am = b7
		goto a3
	}
	fE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < b8 {
		goto a4
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = b8 + 1
a4:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	am = b9
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ca != 0 {
		an = ca
		goto a5
	}
	fG = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cb {
		goto a6
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cb + 1
a6:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cc
	an = cc
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd != 0 {
		ao = cd
		goto a7
	}
	fI = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ce {
		goto a8
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ce + 1
a8:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	ao = cf
a7:
	if 1 < uint32(l2) {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if fK == 0 {
		fl = l2
		goto E
	}
	ba = l2 + 1
	if ba == 2 {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+160+ba<<2)))
	if fL == 0 {
		fl = ba
		goto E
	}
	g = ai
	c = aj
	K = ao
	L = ak
	N = al
	O = am
	P = an
	goto b
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto v
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto w
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto x
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto y
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bO + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	goto A
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a0
	goto B
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bM + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	goto C
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	goto D
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fM != 0 {
		goto bl
	}
	fN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[20])))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cr != 0 {
		bm = cr
		goto bn
	}
	fO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[21])))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bm = ap
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct != 0 {
		bn = ct
		goto bp
	}
	fP = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cu {
		goto bq
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cu + 1
bq:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	bn = cv
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cw != 0 {
		bo = cw
		goto br
	}
	fR = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cx {
		goto bs
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx + 1
bs:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	bo = cy
br:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cz != 0 {
		bp = cz
		goto bt
	}
	fT = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cA {
		goto bu
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA + 1
bu:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	bp = cB
bt:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cC != 0 {
		bq = cC
		goto bv
	}
	fV = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cD {
		goto bw
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cD + 1
bw:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	bq = cE
bv:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cF != 0 {
		br = cF
		goto bx
	}
	fX = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cG {
		goto by
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = cG + 1
by:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	br = cH
bx:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cI != 0 {
		g = bm
		c = bn
		K = cI
		L = bo
		N = bp
		O = bq
		P = br
		goto b
	}
	fZ = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cJ {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cK
	g = bm
	c = bn
	K = cK
	L = bo
	N = bp
	O = bq
	P = br
	goto b
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	goto N
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	goto O
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	goto P
R:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ck {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	goto Q
S:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	goto R
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ci {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ci + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	goto S
U:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ch {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	goto T
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	goto U
az:
	cL = J + 8377
	goto aA
aB:
	cM = 2
	goto aC
d:
	fc = m.G1
	Fn1659(m, fc+9640, aQ, fc+2352)
	a = m.M
	aR = g
	aS = c
	fd = 0
	goto aQ
j:
	aQ = 175
	goto d
aH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bI
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cR, ga)
	a = m.M
	if gb == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cS = Fn1665(m, bs)
	a = m.M
	if cS == 0 {
		goto j
	}
	o = cS
	goto F
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cT + 1
bJ:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cU + 1
bK:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = bt
	B = bu
	cX = b + 112
	cY = 5
	goto aJ
aK:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto W
	}
	gi = m.G20
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c7, gj)
	a = m.M
	if gk != 0 {
		goto bL
	}
	aQ = 177
	goto d
W:
	c8 = Fn1665(m, bv)
	a = m.M
	if c8 != 0 {
		p = c8
		goto I
	}
	aQ = 177
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aL:
	gp = m.Env.PyObject_GetAttr(m, p, c9)
	a = m.M
	l = gp
	goto aM
a:
	e7 = m.G1
	Fn1659(m, e7+9640, F, e7+2352)
	a = m.M
	s = G
	t = 0
	u = h
	v = H
	w = I
	goto c
X:
	F = 179
	G = c
	H = 0
	I = f
	goto a
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	e5 = m.G1
	Fn1659(m, e5+9640, 179, e5+2352)
	a = m.M
	e6 = 0
	s = c
	t = e6
	u = h
	v = e6
	w = f
	goto c
Z:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	bH = 0
	eV = 179
	ha = Fn1738(m)
	a = m.M
	if ha == bH {
		goto bM
	}
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
p:
	F = 183
	G = j
	H = k
	I = f
	goto a
aN:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = m.Env.PyObject_VectorcallMethod(m, gr, b+112, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto q
	}
	bw = de + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dg = bw
		goto bO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto q
	}
	dg = df
bO:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if h == 0 {
		aQ = 177
		goto d
	}
	gs = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[28])))
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dj == 0 {
		goto bP
	}
	gu = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	f = gu
bQ:
	if f != 0 {
		goto bR
	}
	F = 178
	G = c
	H = 0
	I = g
	goto a
bP:
	gv = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	f = gv
	goto bQ
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ac
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	dm = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[22])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[29])))
	gx = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bx, gx)
	a = m.M
	if T == 0 {
		goto bS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		n = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dn + 1
	n = T
ad:
	gB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[30])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dr == 0 {
		goto bT
	}
	gD = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, d, dq)
	a = m.M
	C = gD
bU:
	if C != 0 {
		goto bV
	}
	ds = 0
	aF = c
	aG = n
	aH = h
	aI = ds
	aJ = 179
	aK = f
	aL = ds
	goto aP
bS:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bW
	}
	gy = m.G20
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, do, gz)
	a = m.M
	if gA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dp = Fn1665(m, bx)
	a = m.M
	if dp == 0 {
		goto X
	}
	n = dp
	goto ad
bT:
	gE = m.Env.PyObject_GetAttr(m, d, dq)
	a = m.M
	C = gE
	goto bU
bV:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G32
	if gF == gG {
		goto bX
	}
	dx = b + 112 | 4
	U = n
	D = 0
	dy = -2147483644
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	e = Fn1658(m, U, dx, dy)
	a = m.M
	if D == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if e != 0 {
		goto bZ
	}
	F = 179
	G = c
	H = 0
	I = f
	goto a
bX:
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dt {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
b0:
	du = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	dx = b + 112
	U = by
	D = bz
	dy = 5
	goto bY
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G13
	if dF == gH {
		goto b2
	}
	gI = m.G11
	if dF != gI {
		goto b3
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dG != 2 {
		V = dG
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		dJ = dH
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = gJ
b4:
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dK <= 1073741823 {
		dQ = as
		bC = bA
		dR = dK
		goto ai
	}
	W = as
	X = bA
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		j = W
		k = X
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		dZ = e
		d0 = W
		d1 = X
		goto ak
	}
	j = W
	k = X
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	au = m.Env.PyObject_VectorcallMethod(m, gV, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if au != 0 {
		goto b6
	}
	F = 180
	G = j
	H = k
	I = f
	goto a
an:
	eJ = f
	eK = eD
	ax = eE
	eL = h
	eM = eF
	eN = eG
	eO = eH
	eP = eI
	goto aO
ak:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	j = d0
	k = d1
	goto f
b3:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	r = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r != 0 {
		goto b7
	}
	eS = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
	W = dQ
	X = bC
	goto aj
b8:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
b9:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dP {
		W = at
		X = bB
		goto aj
	}
	dQ = at
	bC = bB
	dR = dP
	goto ai
ah:
	if V < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gK = m.G1
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, gK+106415, b+32)
	a = m.M
	goto e
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dL == 2 {
		goto b8
	}
	V = dL
	goto ah
ca:
	if V < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	dM = m.G1
	if V == 1 {
		goto cb
	}
	dN = 29040
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM + dN
	gO = m.G34
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, dM+55460, b+48)
	a = m.M
	goto e
cb:
	dN = 106951
	goto cc
b7:
	Y = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		eS = 1
		goto Z
	}
	dW = 0
	gS = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gT = Fn1741(m, gS)
	a = m.M
	if !(dW <= gT) {
		eD = c
		eE = Y
		eF = 179
		eG = r
		eH = dW
		eI = i
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		j = r
		k = Y
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		j = r
		k = Y
		goto f
	}
	dZ = i
	d0 = r
	d1 = Y
	goto ak
b6:
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	gW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	ea = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	x = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[32])))
	if x == 0 {
		goto ce
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
cf:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[33])))
	av = m.Env.PyObject_VectorcallMethod(m, gZ, b+112, int32(-2147483645), x)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if av != 0 {
		goto cg
	}
	eg = m.G1
	Fn1659(m, eg+9640, 181, eg+2352)
	a = m.M
	s = j
	t = 0
	u = h
	v = k
	w = f
	goto c
ce:
	eC = 0
	eD = j
	eE = d
	eF = 181
	eG = eC
	eH = k
	eI = eC
	goto an
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[34])))
	g2 = m.Env.PyObject_SetItem(m, d, g1, j)
	a = m.M
	if !(0 <= g2) {
		F = 182
		G = j
		H = k
		I = f
		goto a
	}
	ej = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[22])))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[35])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if Z == 0 {
		goto ch
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		q = Z
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ek + 1
	q = Z
at:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G32
	if g8 == g9 {
		goto ci
	}
	aa = q
	E = 0
	er = -2147483643
	es = b + 112 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aw = Fn1658(m, aa, es, er)
	a = m.M
	if E == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	if aw == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA <= 1073741823 {
		goto ck
	}
	s = j
	t = ez
	u = h
	v = k
	w = f
	goto c
ch:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cl
	}
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, el, g6)
	a = m.M
	if g7 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	em = Fn1665(m, bE)
	a = m.M
	if em == 0 {
		goto p
	}
	q = em
	goto at
ci:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < en {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = en + 1
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eo + 1
cn:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	aa = bF
	E = bG
	er = 6
	es = b + 112
	goto cj
ck:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	s = j
	t = eB
	u = h
	v = k
	w = f
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if r != 0 {
		goto co
	}
	eX = 29040
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hb = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, eW+55460, b+64)
	a = m.M
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
co:
	eX = 106951
	goto cp
}
func Fn3196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ba, c, bb, C, D, L, bc, bd, o, v, be, bf, bg, w, N int32
	var b, O, x, bh, bi, bj, P, Q, E, R, bk, bl, g, S, T, U int32
	var bm, bn, bo, bp, V, W, X, Y, F, Z, bq, br, h, aa, ab, bs int32
	var bt, bu, bv, ac, ad, ae, af, ag, bw, G, ah, bx, by, i, ai, aj int32
	var ak, bz, bA, bB, bC, al, am, an, bD, bE, bF, bG, bH, bI, bJ, l int32
	var bK, ao, bL, ap, bM, bN, e, aq, ar, as, bO, at, bP, au, bQ, bR int32
	var av, bS, aw, ax, n, ay, az, bT, aA, bU, aB, bV, bW, f, aC, aD int32
	var bX, aE, bY, aF, bZ, b0, aG, b1, aH, aI, y, aJ, aK, aL, aM, b2 int32
	var b3, b4, k, H, aN, aO, aP, aQ, aR, I, aS, b5, b6, j, aT, aU int32
	var b7, b8, b9, ca, aV, p, q, aW, aX, aY, aZ, a0, cb, z, cc, a1 int32
	var a2, a3, cd, ce, cf, cg, ch, ci, cj, a4, a5, d, a6, J, a7, s int32
	var r, ck, A, t, B, a8, a9, u int32
	var cl int64
	_, _, _, _ = bg, bj, bH, ch
	K = 0
	ba = m.G0
	c = ba - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = K
	bb = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cl
	if l3 == K {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 62619
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 106951
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+106331, c+32)
	a = m.M
c:
	a9 = m.G1
	Fn3061(m, a9+62607, 360, a9+1860)
	a = m.M
	u = 0
f:
	m.G0 = c + 96
	return u
g:
	if 1073741823 < A {
		u = t
		goto f
	}
	a8 = A + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		u = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = t
	goto f
d:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	A = ck
	t = s
	B = r
	goto g
a:
	a6 = m.G1
	Fn3061(m, a6+62607, d, a6+1860)
	a = m.M
	J = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a7 == J {
		u = J
		goto f
	}
	s = J
	r = a7
	goto d
G:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if O < 2 {
		z = E
		goto k
	}
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
H:
	R = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	g = m.Env.PyObject_VectorcallMethod(m, bl, c+88, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	U = 363
	if g == 0 {
		d = U
		goto a
	}
	bm = m.G26
	if g == bm {
		goto m
	}
	bn = m.G14
	if g == bn {
		goto m
	}
	bo = m.G5
	if g != bo {
		goto I
	}
m:
	bp = m.G26
	W = base.B2i32(g == bp)
J:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		G = F
		goto K
	}
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
L:
	Z = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	h = m.Env.PyObject_VectorcallMethod(m, br, c+88, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if h == 0 {
		d = U
		goto a
	}
	bs = m.G26
	if h == bs {
		goto p
	}
	bt = m.G14
	if h == bt {
		goto p
	}
	bu = m.G5
	if h != bu {
		goto M
	}
p:
	bv = m.G26
	ae = base.B2i32(h == bv)
N:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ae != 0 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	G = bw
K:
	if 1073741823 < G {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
P:
	ah = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	i = m.Env.PyObject_VectorcallMethod(m, by, c+88, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	ak = 365
	if i == 0 {
		d = ak
		goto a
	}
	bz = m.G26
	if i == bz {
		goto s
	}
	bA = m.G14
	if i == bA {
		goto s
	}
	bB = m.G5
	if i != bB {
		goto Q
	}
s:
	bC = m.G26
	aP = base.B2i32(i == bC)
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP == 0 {
		z = I
		goto k
	}
	if 1073741823 < I {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
S:
	aS = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	j = m.Env.PyObject_VectorcallMethod(m, b6, c+88, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if j == 0 {
		d = ak
		goto a
	}
	b7 = m.G26
	if j == b7 {
		goto v
	}
	b8 = m.G14
	if j == b8 {
		goto v
	}
	b9 = m.G5
	if j != b9 {
		goto T
	}
v:
	ca = m.G26
	aY = base.B2i32(j == ca)
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if aY != 0 {
		goto V
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	z = cb
k:
	if z <= 1073741823 {
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	A = cc
	t = b
	B = b
	goto g
X:
	if o == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	O = m.Env.PyObject_Size(m, b)
	a = m.M
	if O != -1 {
		goto G
	}
	d = 362
	goto a
i:
	if l2 != 1 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = w
	b = w
	goto h
j:
	bc = m.G1
	bd = Fn3150(m, l3, l1+l2<<2, c+88, c+84, l2, C, bc+62619)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bd < 0 {
		goto X
	}
	if l2 != 0 {
		b = o
		goto h
	}
	if o != 0 {
		b = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v + 62619
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v + 106951
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+106331, c+64)
	a = m.M
	goto c
E:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D
	goto j
W:
	a5 = z + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	A = a5
	t = b
	B = b
	goto g
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a2 == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 != 0 {
		goto ab
	}
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	ce = m.G1
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ce+71358, c)
	a = m.M
	d = 366
	goto a
e:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		d = p
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = p
	goto a
b:
	H = 364
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		d = H
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = H
	goto a
x:
	b2 = m.G1
	b3 = m.G24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+53150)
	a = m.M
	k = aM
	goto b
Q:
	aL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aL {
		aP = aL
		goto R
	}
	p = 365
	q = i
	goto e
O:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if am == 0 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 0 {
		goto ad
	}
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bD
	bE = m.G1
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+71358, c+16)
	a = m.M
	d = 364
	goto a
y:
	p = 363
	q = ad
	goto e
I:
	V = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if V < 0 {
		ad = g
		goto y
	}
	W = V
	goto J
M:
	ac = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ac {
		ae = ac
		goto N
	}
	ad = h
	goto y
ad:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[42])))
	l = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, bJ)
	a = m.M
	if l == 0 {
		d = 364
		goto a
	}
	bK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ap == 0 {
		goto ae
	}
	bM = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	e = bM
af:
	aq = 364
	if e == 0 {
		p = aq
		q = l
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bO = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[44])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	if au == 0 {
		goto ag
	}
	bQ = m.G1
	bR = m.Env.Py_EnterRecursiveCall(m, bQ+14034)
	a = m.M
	if bR != 0 {
		k = e
		goto b
	}
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, e, at, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if av != 0 {
		n = av
		goto A
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		k = e
		goto b
	}
	aM = e
	goto x
ae:
	bN = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	e = bN
	goto af
A:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bT = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aB == 0 {
		goto ah
	}
	bV = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, aA)
	a = m.M
	f = bV
ai:
	if f == 0 {
		p = aq
		q = n
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bX = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[45])))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if aF == 0 {
		goto aj
	}
	bZ = m.G1
	b0 = m.Env.Py_EnterRecursiveCall(m, bZ+14034)
	a = m.M
	if b0 != 0 {
		k = f
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, f, aE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto D
	}
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		aM = f
		goto x
	}
	k = f
	goto b
ag:
	aw = 0
	ax = m.Env.PyObject_Call(m, e, at, aw)
	a = m.M
	if ax == aw {
		k = e
		goto b
	}
	n = ax
	goto A
ah:
	bW = m.Env.PyObject_GetAttr(m, n, aA)
	a = m.M
	f = bW
	goto ai
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		s = y
		r = b
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		s = y
		r = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = y
	r = b
	goto d
aj:
	aH = 0
	aI = m.Env.PyObject_Call(m, f, aE, aH)
	a = m.M
	if aI == aH {
		k = f
		goto b
	}
	y = aI
	goto D
T:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aY = aV
		goto U
	}
	p = 365
	q = j
	goto e
ab:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[42])))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, cj)
	a = m.M
	if a4 != 0 {
		s = a4
		r = b
		goto d
	}
	d = 366
	goto a
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gZ, b, cW, g0, bR, cX, g1, g2, c, cY, cZ, c0, g3, g4, g5, g6 int32
	var g7, c1, c2, bS, g8, g9, ha, hb, c3, c4, hc, bT, hd, aC, c5, c6 int32
	var he, hf, hg, c7, x, hh, c8, hi, c9, hj, hk, V, a9, da, db, dc int32
	var y, dd, de, df, dg, dh, hl, bU, hm, aD, di, dj, hn, ho, hp, dk int32
	var z, hq, hr, bV, bW, dl, dm, dn, do, au, dp, aE, dq, dr, w, ds int32
	var dt, du, dv, bX, hs, ht, hu, hv, dw, dx, T, ba, hw, hx, hy, dy int32
	var dz, dA, hz, dB, hA, dC, dD, dE, dF, e, dG, hB, bY, hC, aF, dH int32
	var dI, hD, hE, hF, dJ, A, hG, hH, bZ, b0, dK, dL, dM, dN, dO, aG int32
	var av, dP, dQ, f, dR, dS, dT, dU, b1, dV, dW, hI, hJ, dX, dY, bb int32
	var dZ, hK, d0, b2, d1, d2, aH, hL, hM, hN, hO, b3, d3, d4, d5, hP int32
	var hQ, hR, bc, d6, b4, d7, d8, b5, d9, aI, aJ, ea, eb, n, ec, ed int32
	var hS, b6, W, aK, ee, hT, hU, b7, ef, eg, eh, ei, ej, h, g, ek int32
	var hV, b8, hW, aL, el, em, hX, hY, hZ, en, B, h0, eo, h1, ep, h2 int32
	var h3, X, aw, eq, er, es, et, eu, bd, h4, h5, be, h6, h7, aM, ax int32
	var ev, ew, ex, h8, b9, h9, aN, ey, ez, ia, ib, ic, eA, C, id, ie int32
	var ca, cb, eB, eC, eD, eE, aO, ay, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, d, j, k, l, ig, ih, ii, eP, ij, eQ, ik, il, az, eR int32
	var im, in, eS, eT, io, ip, cc, iq, ir, eU, i, eV, is, cd, it, aP int32
	var eW, eX, iu, iv, iw, eY, D, ix, eZ, iy, e0, iz, iA, Y, ce, cf int32
	var cg, ch, ci, cj, ck, cl, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var cm, fb, fc, fd, fe, ff, iB, fg, iC, fh, iD, iE, p, iF, iG, iH int32
	var iI, fi, fj, fk, fl, fm, iJ, fn, iK, fo, iL, iM, Z, iN, fp, fq int32
	var fr, iO, cn, iP, aQ, fs, ft, iQ, iR, iS, fu, o, iT, fv, iU, fw int32
	var iV, iW, E, co, bf, iX, fx, iY, fy, iZ, i0, F, i1, fz, i2, fA int32
	var i3, i4, U, fB, fC, fD, i5, fE, i6, fF, i7, i8, aa, i9, ja, cp int32
	var cq, fG, fH, fI, fJ, ab, fK, aA, fL, jb, ac, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aB, f2, f3, f4, f5 int32
	var f6, f7, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f8, f9, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ga, gb, gc, cE, cF, gd int32
	var ge, gf, jc, gg, gh, jd, je, jf, cG, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, cH, cI, ad, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, gs, gt, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ae, gu, gv int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, gw, gx, af, ag, ah, ai, aj, ak, al, am, an, gy int32
	var gz, gA, gB, gC, gD, ao, ap, aq, ar, as, at, gE, gF, cT, cU, cV int32
	var gG, q, r, s, t, u, v, gH, a3, bN, a4, a5, a6, a7, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bO, gS, gT, bP, gU, gV, bQ, gW int32
	var gX, gY, a8 int32
	var jg int64
	_, _, _, _, _, _ = g7, hb, hy, hO, hR, jf
	gZ = m.G0
	b = gZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	jg = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jg
	if l3 == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto d
	}
	if bR == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cX = 0
	g1 = m.G1
	g2 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, cX, bR, g1+10954)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < cX {
		goto aN
	}
	if c != 0 {
		goto aO
	}
	cZ = b + 112
aP:
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0 + 10954
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, c0+96443, b+48)
	a = m.M
aN:
	if c == 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gW {
		goto k
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gX
	if gX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	gY = m.G1
	Fn4659(m, gY+10927, 171, gY+1823)
	a = m.M
	a8 = 0
f:
	m.G0 = b + 144
	return a8
H:
	if a6 == 0 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gI {
		goto l
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gJ
	if gJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gK {
		goto m
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gL
	if gL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gM {
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN
	if gN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a7 == 0 {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto o
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	gQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gQ {
		goto I
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR
	if gR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bO == 0 {
		goto p
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gS {
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gT
	if gT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP == 0 {
		a8 = a5
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		a8 = a5
		goto f
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gV
	if gV != 0 {
		a8 = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a8 = a5
	goto f
a:
	gH = m.G1
	Fn4659(m, gH+10927, t, gH+1823)
	a = m.M
	a3 = q
	bN = r
	a4 = s
	a5 = 0
	a6 = u
	a7 = v
	goto H
q:
	gG = 0
	q = cT
	r = c
	s = gG
	t = cU
	u = cV
	v = gG
	goto a
J:
	gF = 0
	cT = gF
	cU = gE
	cV = gF
	goto q
K:
	gE = 174
	goto J
L:
	gE = 175
	goto J
r:
	cT = bX
	cU = 175
	cV = 0
	goto q
M:
	cT = bX
	cU = 176
	cV = e
	goto q
b:
	q = ar
	r = ao
	s = as
	t = ap
	u = aq
	v = at
	goto a
g:
	if al == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gC {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gD
	if gD != 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	goto b
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gw {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gx
	if gx != 0 {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bE
	ag = bF
	ah = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	am = bL
	an = bM
	goto g
O:
	if cJ == 0 {
		af = cK
		ag = cL
		ah = cM
		ai = cN
		aj = cO
		ak = cP
		al = cQ
		am = cR
		an = cS
		goto g
	}
	bD = cJ
	bE = cK
	bF = cL
	bG = cM
	bH = cN
	bI = cO
	bJ = cP
	bK = cQ
	bL = cR
	bM = cS
	goto N
h:
	if ae == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gu {
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gv
	if gv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cJ = bC
	cK = bt
	cL = bu
	cM = bv
	cN = bw
	cO = bx
	cP = by
	cQ = bz
	cR = bA
	cS = bB
	goto O
c:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bt = G
	bu = H
	bv = J
	bw = K
	bx = L
	by = N
	bz = O
	bA = P
	bB = Q
	bC = R
	ae = S
	goto h
v:
	ad = 0
	G = c
	H = cH
	I = f
	J = e
	K = ad
	L = ad
	N = ad
	O = cI
	P = ad
	Q = ad
	R = ad
	S = ad
	goto c
P:
	gr = 0
	cJ = gi
	cK = gj
	cL = gk
	cM = gl
	cN = gm
	cO = gn
	cP = gp
	cQ = gr
	cR = gr
	cS = gq
	goto O
Q:
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto R
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	jc = Fn4931(m)
	a = m.M
	if jc != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if W != 0 {
		goto aR
	}
	gh = 29040
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55460, b+96)
	a = m.M
aQ:
	cG = 0
	gi = W
	gj = c
	gk = 176
	gl = e
	gm = 0
	gn = cG
	gp = cG
	gq = cG
	goto P
w:
	q = h
	r = c
	s = g
	t = 181
	u = e
	v = 0
	goto a
x:
	q = k
	r = d
	s = l
	t = cE
	u = j
	v = cF
	goto a
y:
	ao = d
	ap = 186
	aq = j
	ar = k
	as = l
	at = i
	goto b
S:
	gc = 0
	bD = ga
	bE = d
	bF = gb
	bG = j
	bH = k
	bI = l
	bJ = i
	bK = 0
	bL = gc
	bM = gc
	goto N
T:
	ao = d
	ap = 188
	aq = j
	ar = k
	as = l
	at = i
	goto b
aT:
	a3 = k
	bN = d
	a4 = l
	a5 = fN
	a6 = j
	a7 = i
	goto H
i:
	if aT == 0 {
		bt = aR
		bu = aS
		bv = aU
		bw = aV
		bx = aW
		by = aX
		bz = aY
		bA = aZ
		bB = a0
		bC = a1
		ae = a2
		goto h
	}
	G = aR
	H = aS
	I = aT
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	goto c
U:
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f8 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f9
	if f9 != 0 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aR = bg
	aS = bi
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	aX = bn
	aY = bo
	aZ = bp
	a0 = bq
	a1 = br
	a2 = bs
	goto i
V:
	cD = 0
	if cs == cD {
		aR = cr
		aS = ct
		aT = cu
		aU = cv
		aV = cw
		aW = cx
		aX = cy
		aY = cz
		aZ = cA
		a0 = cB
		a1 = cD
		a2 = cC
		goto i
	}
	bg = cr
	bh = cs
	bi = ct
	bj = cu
	bk = cv
	bl = cw
	bm = cx
	bn = cy
	bo = cz
	bp = cA
	bq = cB
	br = cD
	bs = cC
	goto U
aU:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	fd = m.Env.PyObject_IsInstance(m, d, Y)
	a = m.M
	if fd != -1 {
		goto aV
	}
	ga = Y
	gb = 186
	goto S
X:
	cm = 0
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = cm
	bp = cm
	bq = cm
	br = e9
	bs = fa
	goto U
z:
	cl = 0
	e1 = ce
	e2 = cf
	e3 = cg
	e4 = cl
	e5 = ch
	e6 = ci
	e7 = cj
	e8 = ck
	e9 = cl
	fa = cl
	goto X
Y:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[49])))
	if ih == 0 {
		goto Z
	}
	ii = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[50])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eQ == 0 {
		goto aW
	}
	ik = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, d, eP)
	a = m.M
	az = ik
aX:
	eR = 182
	if az != 0 {
		goto aY
	}
	cE = eR
	cF = 0
	goto x
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto ab
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if dy == 0 {
		goto aZ
	}
	hz = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[51])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dC == 0 {
		goto a0
	}
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	if dD == 0 {
		goto r
	}
	e = dD
A:
	dG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[52])))
	bY = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bY, hC)
	a = m.M
	if aF == 0 {
		goto a1
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		A = aF
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	A = aF
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hH = m.G32
	if hG == hH {
		goto a2
	}
	dO = b + 116
	aG = A
	av = 0
	dP = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	dQ = 0
	f = Fn4655(m, aG, dO, dP, dQ)
	a = m.M
	if av == dQ {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	b1 = 0
	if f != 0 {
		goto a4
	}
	dV = 0
	q = dV
	r = c
	s = dV
	t = 176
	u = e
	v = b1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 10954
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 29040
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, ba+106331, b+16)
	a = m.M
	goto d
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
a6:
	c4 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[52])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[54])))
	hd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bT, hd)
	a = m.M
	if aC == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		x = aC
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5 + 1
	x = aC
ae:
	hh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[55])))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if c9 == 0 {
		goto a8
	}
	hj = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, x, c8)
	a = m.M
	V = hj
a9:
	if V != 0 {
		goto ba
	}
	a9 = 0
	ce = c
	cf = x
	cg = 174
	ch = a9
	ci = a9
	cj = a9
	ck = a9
	goto z
F:
	if l2 != 0 {
		goto G
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS + 10954
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bS+96443, b)
	a = m.M
	goto d
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto a5
	}
	cZ = b + 112 | 4
	goto aP
a7:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bb
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, c6, hf)
	a = m.M
	if hg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c7 = Fn4666(m, bT)
	a = m.M
	if c7 == 0 {
		goto K
	}
	x = c7
	goto ae
a8:
	hk = m.Env.PyObject_GetAttr(m, x, c8)
	a = m.M
	V = hk
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dc = m.Env.PyObject_IsInstance(m, c, V)
	a = m.M
	if dc == -1 {
		y = 0
		G = c
		H = 174
		I = V
		J = y
		K = y
		L = y
		N = y
		O = y
		P = y
		Q = y
		R = y
		S = y
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	df = 0
	if dc != df {
		dg = 0
		d = c
		j = dg
		k = dg
		l = df
		goto Y
	}
	dh = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[56])))
	hm = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bU, hm)
	a = m.M
	if aD == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		z = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = di + 1
	z = aD
ah:
	hq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hr = m.G32
	if hq == hr {
		goto bd
	}
	au = 0
	dp = b + 116
	aE = z
	dq = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	dr = 0
	w = Fn4655(m, aE, dp, dq, dr)
	a = m.M
	if au == dr {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bX = 0
	if w == bX {
		goto r
	}
	hs = m.G26
	if w == hs {
		goto aj
	}
	ht = m.G14
	if w == ht {
		goto aj
	}
	hu = m.G5
	if w != hu {
		goto bf
	}
aj:
	hv = m.G26
	dy = base.B2i32(w == hv)
	goto aa
bc:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bg
	}
	hn = m.G20
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dj, ho)
	a = m.M
	if hp == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dk = Fn4666(m, bU)
	a = m.M
	if dk == 0 {
		goto L
	}
	z = dk
	goto ah
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dl + 1
bh:
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dm + 1
bi:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	au = bW
	dp = b + 112
	aE = bV
	dq = 2
	goto be
bf:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aa
	}
	T = 0
	cr = c
	cs = w
	ct = 175
	cu = T
	cv = T
	cw = T
	cx = T
	cy = T
	cz = dw
	cA = T
	cB = T
	cC = T
	goto V
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		e = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	e = c
	goto A
a0:
	dE = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	if dE == 0 {
		goto r
	}
	e = dE
	goto A
a1:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bj
	}
	hD = m.G20
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, dI, hE)
	a = m.M
	if hF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dJ = Fn4666(m, bY)
	a = m.M
	if dJ == 0 {
		goto M
	}
	A = dJ
	goto ac
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dK + 1
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
bl:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dO = b + 112
	aG = bZ
	av = b0
	dP = 2
	goto a3
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G13
	if dW == hI {
		goto bm
	}
	hJ = m.G11
	if dW != hJ {
		goto bn
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dX != 2 {
		aH = dX
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dZ {
		d0 = dY
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ + 1
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hK
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if d1 <= 1073741823 {
		d8 = bb
		b5 = b2
		d9 = d1
		goto an
	}
	aI = bb
	aJ = b2
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		h = aI
		g = aJ
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb == 0 {
		eh = aI
		ei = aJ
		ej = f
		goto ap
	}
	h = aI
	g = aJ
j:
	ek = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[52])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[54])))
	hW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b8, hW)
	a = m.M
	if aL == 0 {
		goto bp
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		B = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = el + 1
	B = aL
aq:
	h0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[55])))
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if ep == 0 {
		goto bq
	}
	h2 = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, B, eo)
	a = m.M
	X = h2
br:
	if X != 0 {
		goto bs
	}
	aw = 0
	G = c
	H = 177
	I = B
	J = e
	K = h
	L = g
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	goto c
ap:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	h = eh
	g = ei
	goto j
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	hS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	W = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if W != 0 {
		goto bu
	}
	gd = 0
	goto Q
as:
	cH = 176
	cI = 0
	goto v
bn:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bt
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + 1
	aI = d8
	aJ = b5
	goto ao
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = d6 + 1
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= d7 {
		aI = bc
		aJ = b4
		goto ao
	}
	d8 = bc
	b5 = b4
	d9 = d7
	goto an
am:
	if aH < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hL = m.G1
	hM = m.G34
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+106415, b+64)
	a = m.M
	goto as
bm:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d2 == 2 {
		goto bv
	}
	aH = d2
	goto am
bx:
	b3 = 0
	d3 = 176
	if aH < b3 {
		cH = d3
		cI = b3
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	d4 = m.G1
	if aH == 1 {
		goto by
	}
	d5 = 29040
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + d5
	hP = m.G34
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, d4+55460, b+80)
	a = m.M
	cH = d3
	cI = b3
	goto v
by:
	d5 = 106951
	goto bz
bu:
	aK = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aK == 0 {
		gd = 1
		goto Q
	}
	ee = 0
	hT = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hU = Fn4934(m, hT, 2)
	a = m.M
	if !(ee <= hU) {
		b7 = 0
		e1 = c
		e2 = aK
		e3 = 176
		e4 = b7
		e5 = e
		e6 = ee
		e7 = b7
		e8 = b7
		e9 = W
		fa = n
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		h = W
		g = aK
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		h = W
		g = aK
		goto j
	}
	eh = W
	ei = aK
	ej = n
	goto ap
bp:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto at
	}
	hX = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, em, hY)
	a = m.M
	if hZ != 0 {
		goto bA
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
at:
	en = Fn4666(m, b8)
	a = m.M
	if en != 0 {
		B = en
		goto aq
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bq:
	h3 = m.Env.PyObject_GetAttr(m, B, eo)
	a = m.M
	X = h3
	goto br
bs:
	eq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	es = m.Env.PyObject_IsInstance(m, g, X)
	a = m.M
	if es == -1 {
		ce = c
		cf = X
		cg = 177
		ch = e
		ci = h
		cj = g
		ck = 0
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	if es != 0 {
		goto bB
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h5
	be = 178
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aM = Fn4655(m, h7, b+116, -2147483647, bd)
	a = m.M
	if aM == bd {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = bd
		goto a
	}
	ax = 0
	Fn4693(m, aM, ax, ax, ax)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = h
	r = c
	s = g
	t = be
	u = e
	v = ax
	goto a
bB:
	ex = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[52])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[58])))
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, h8, b9, h9)
	a = m.M
	if aN == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		C = aN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey + 1
	C = aN
aw:
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = m.G32
	if id == ie {
		goto bD
	}
	aO = C
	ay = 0
	eF = b + 116
	eG = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	eH = 0
	eI = Fn4655(m, aO, eF, eG, eH)
	a = m.M
	if ay == eH {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ax:
	if eI == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d = eI
	j = e
	k = h
	l = g
	goto Y
bC:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bF
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ez, ib)
	a = m.M
	if ic == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	eA = Fn4666(m, b9)
	a = m.M
	if eA == 0 {
		goto w
	}
	C = eA
	goto aw
bD:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + 1
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	aO = ca
	ay = cb
	eF = b + 112
	eG = 3
	goto bE
Z:
	eU = 0
	i = m.Env.PyList_New(m, eU)
	a = m.M
	if i != 0 {
		goto bI
	}
	cE = 185
	cF = eU
	goto x
aW:
	il = m.Env.PyObject_GetAttr(m, d, eP)
	a = m.M
	az = il
	goto aX
aY:
	im = *(*int32)(unsafe.Add(a, uint32(az)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aA
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	if in != 0 {
		goto Z
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[59])))
	cc = 0
	iq = m.G12
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	Fn4693(m, ir, ip, cc, cc)
	a = m.M
	cE = eR
	cF = cc
	goto x
bI:
	eV = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[52])))
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, is, cd, it)
	a = m.M
	if aP == 0 {
		goto bJ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		D = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	D = aP
aB:
	ix = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[60])))
	iy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if e0 == 0 {
		goto bK
	}
	iz = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	Y = iz
bL:
	if Y != 0 {
		goto aU
	}
	ce = d
	cf = D
	cg = 186
	ch = j
	ci = k
	cj = l
	ck = i
	goto z
bJ:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto bM
	}
	iu = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, eX, iv)
	a = m.M
	if iw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eY = Fn4666(m, cd)
	a = m.M
	if eY == 0 {
		goto y
	}
	D = eY
	goto aB
bK:
	iA = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	Y = iA
	goto bL
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aC
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	if fd == 0 {
		goto e
	}
	iB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[61])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if fh == 0 {
		goto bN
	}
	iD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	p = iD
bO:
	if p == 0 {
		goto y
	}
	iF = m.G26
	if p == iF {
		goto aD
	}
	iG = m.G14
	if p == iG {
		goto aD
	}
	iH = m.G5
	if p != iH {
		goto bP
	}
aD:
	iI = m.G26
	fk = base.B2i32(p == iI)
bQ:
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	if fk == 0 {
		goto e
	}
	iJ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[61])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fo == 0 {
		goto bR
	}
	iL = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	Z = iL
bS:
	if Z != 0 {
		goto bT
	}
	ao = d
	ap = 187
	aq = j
	ar = k
	as = l
	at = i
	goto b
e:
	fr = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[52])))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[62])))
	iP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cn, iP)
	a = m.M
	if aQ == 0 {
		goto bU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fs {
		o = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fs + 1
	o = aQ
aF:
	iT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[50])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if fw == 0 {
		goto bV
	}
	iV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	E = iV
bW:
	co = 0
	if E != 0 {
		goto bX
	}
	bf = 0
	G = d
	H = 190
	I = o
	J = j
	K = k
	L = l
	N = i
	O = bf
	P = bf
	Q = co
	R = bf
	S = bf
	goto c
bN:
	iE = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	p = iE
	goto bO
bP:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fi <= fj {
		fk = fj
		goto bQ
	}
	gi = p
	gj = d
	gk = 186
	gl = j
	gm = k
	gn = l
	gp = i
	gq = fi
	goto P
bR:
	iM = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	Z = iM
	goto bS
bT:
	iN = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if iN == -1 {
		ga = Z
		gb = 187
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
bU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bY
	}
	iQ = m.G20
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ft, iR)
	a = m.M
	if iS == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	fu = Fn4666(m, cn)
	a = m.M
	if fu == 0 {
		goto T
	}
	o = fu
	goto aF
bV:
	iW = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	E = iW
	goto bW
bX:
	iX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[63])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if fy == 0 {
		goto bZ
	}
	iZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	F = iZ
b0:
	if F != 0 {
		goto b1
	}
	fB = 191
	fC = 0
b2:
	fD = 0
	G = d
	H = fB
	I = o
	J = j
	K = k
	L = l
	N = i
	O = fC
	P = fD
	Q = co
	R = fD
	S = E
	goto c
bZ:
	i0 = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	F = i0
	goto b0
b3:
	i5 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[64])))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fF == 0 {
		goto b4
	}
	i7 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	aa = i7
b5:
	if aa != 0 {
		goto b6
	}
	G = d
	H = 193
	I = o
	J = j
	K = k
	L = l
	N = i
	O = F
	P = U
	Q = co
	R = 0
	S = E
	goto c
b1:
	i1 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[65])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fA == 0 {
		goto b7
	}
	i3 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	U = i3
b8:
	if U != 0 {
		goto b3
	}
	fB = 192
	fC = F
	goto b2
b7:
	i4 = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	U = i4
	goto b8
b4:
	i8 = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	aa = i8
	goto b5
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = m.G32
	if i9 == ja {
		goto b9
	}
	ab = 0
	fK = b + 112 | 4
	aA = o
	fL = -2147483648
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	jb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[66])))
	if ac != 0 {
		goto cb
	}
	f2 = ab
	f3 = aA
	f4 = F
	f5 = U
	f6 = aa
	f7 = E
cc:
	cr = d
	cs = f2
	ct = 188
	cu = f3
	cv = j
	cw = k
	cx = l
	cy = i
	cz = f4
	cA = f5
	cB = f6
	cC = f7
	goto V
b9:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aG
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	ab = cq
	fK = b + 112
	aA = cp
	fL = 1
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fM + 1
cf:
	fN = m.Env.PyObject_Vectorcall(m, aA, fK, fL, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fO {
		goto E
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fP
	if fP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fQ {
		goto aH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fR
	if fR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aJ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fY {
		goto aL
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fZ
	if fZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f0 {
		goto aM
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f1
	if f1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if fN != 0 {
		goto aT
	}
	aB = 0
	f2 = aB
	f3 = aB
	f4 = aB
	f5 = aB
	f6 = aB
	f7 = aB
	goto cc
aR:
	gh = 106951
	goto aS
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, gQ, c, b, gR, gS, cN, gT, gU, gV, gW, cO, b3, gX, cP, gY int32
	var gZ, g, cQ, g0, g1, cR, cS, cT, bC, g2, cU, cV, g3, b4, bD, bE int32
	var bF, cW, cX, b5, g4, g5, cY, bG, cZ, g6, g7, g8, g9, c0, c1, c2 int32
	var c3, c4, ha, hb, v, aN, ai, C, aj, hc, hd, c5, he, b6, c6, b7 int32
	var c7, c8, b8, b9, c9, da, hf, hg, hh, ak, db, dc, dd, hi, ca, hj int32
	var aO, de, df, hk, hl, hm, dg, i, hn, dh, cb, ho, di, hp, hq, H int32
	var dj, dk, dl, hr, dm, cc, hs, dn, ht, hu, al, hv, hw, cd, ce, do int32
	var dp, dq, dr, am, ds, dt, aP, du, e, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, hx, hy, dE, dF, dG, dH, dI, bH, bI, hz, dJ, hA, cf, bJ int32
	var bK, bL, dK, aQ, aR, aS, aT, dL, dM, dN, d, dO, dP, an, cg, D int32
	var I, bM, w, J, hB, hC, dQ, hD, ch, dR, ci, dS, cj, dT, ck, dU int32
	var dV, hE, hF, hG, dW, dX, dY, dZ, hH, d0, E, bN, d1, d2, d3, hI int32
	var cl, hJ, aU, d4, d5, hK, hL, hM, d6, K, d7, hN, d8, d9, ea, hO int32
	var eb, cm, hP, ec, hQ, hR, x, hS, ed, hT, ee, hU, hV, f, ef, eg int32
	var eh, hW, hX, ei, ej, ek, bO, hY, el, cn, hZ, co, em, en, eo, ep int32
	var eq, h0, cp, h1, aV, er, es, h2, h3, h4, et, j, eu, h5, cq, h6 int32
	var aW, ev, ew, h7, h8, h9, ex, r, ey, ia, cr, ib, aX, ez, eA, ic int32
	var id, ie, eB, y, ig, ih, ii, ij, ik, il, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, im, eO, cs, in, eP, io, ip, h, iq, eQ int32
	var ir, eR, is, it, ao, eS, eT, eU, eV, eW, ct, eX, eY, bP, eZ, e0 int32
	var F, bQ, G, iu, iv, e1, iw, cu, e2, cv, e3, cw, e4, cx, e5, e6 int32
	var ix, iy, iz, z, L, ap, e7, e8, iA, e9, cy, iB, fa, iC, iD, k int32
	var cz, fb, bR, iE, iF, aY, fc, cA, fd, fe, ff, fg, fh, fi, cB, fj int32
	var fk, fl, fm, fn, fo, bS, fp, fq, aZ, a0, a1, fr, fs, aq, ft, fu int32
	var fv, iG, fw, iH, iI, A, iJ, fx, cC, iK, fy, iL, iM, B, iN, fz int32
	var iO, fA, iP, iQ, N, fB, fC, fD, iR, iS, cD, cE, fE, fF, fG, fH int32
	var ar, fI, bT, fJ, iT, iU, O, fK, fL, fM, fN, fO, fP, fQ, fR, l int32
	var n, o, fS, a2, a3, a4, a5, cF, fT, as, fU, fV, bU, fW, fX, fY int32
	var iV, cG, iW, a6, fZ, f0, iX, iY, iZ, f1, s, i0, f2, cH, i1, f3 int32
	var i2, i3, P, cI, bV, bW, bX, f4, i4, i5, cJ, cK, f5, f6, f7, f8 int32
	var f9, Q, at, ga, i6, i7, R, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, cL, bY, gl, gm, gn, gp, gq, gr, gs, gt, a7, a8, a9, ba, bb int32
	var gu, gv, gw, gx, gy, gz, gA, bc, bd, be, bf, bg, bh, bi, cM, gB int32
	var gC, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, gD, gE, S, T, U, V, W, X, Y, Z, aa int32
	var gF, gG, aE, aF, aG, aH, aI, aJ, aK, aL, bt, bu, bv, bw, bx, by int32
	var bz, bA, gH, gI, ab, ac, ad, ae, af, ag, ah, gJ, gK, gL, gM, gN int32
	var gO, p, t, q, u, i8, gP, bB, bZ, b0, i9, b1, b2 int32
	aM = 0
	gQ = m.G0
	c = gQ - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gR {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	default:
		b1 = c
		b2 = aM
	}
s:
	m.G0 = b1 + 16
	return b2
t:
	i9 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b0
	b2 = i9
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(bB)+56)) = -1
	Fn6268(m, bB)
	a = m.M
	b0 = bZ
	goto t
b:
	i8 = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if i8 == 0 {
		bB = p
		bZ = q
		goto h
	}
	Fn6696(m, 0)
	a = m.M
	gP = m.G1
	Fn6255(m, gP+16069, u, gP+2714)
	a = m.M
	bB = p
	bZ = q
	goto h
i:
	if ag == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if af == 0 {
		p = ab
		t = ac
		q = ad
		u = ae
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gN {
		p = ab
		t = ac
		q = ad
		u = ae
		goto b
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gO
	if gO != 0 {
		p = ab
		t = ac
		q = ad
		u = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	p = ab
	t = ac
	q = ad
	u = ae
	goto b
w:
	gH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gH {
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		ag = bz
		ah = bA
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gI
	if gI != 0 {
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		ag = bz
		ah = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
	ag = bz
	ah = bA
	goto i
c:
	if aJ == 0 {
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		ag = aK
		ah = aL
		goto i
	}
	bt = aE
	bu = aF
	bv = aG
	bw = aH
	bx = aI
	by = aJ
	bz = aK
	bA = aL
	goto w
j:
	if X == 0 {
		aE = S
		aF = T
		aG = U
		aH = V
		aI = W
		aJ = Y
		aK = Z
		aL = aa
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gF {
		aE = S
		aF = T
		aG = U
		aH = V
		aI = W
		aJ = Y
		aK = Z
		aL = aa
		goto c
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gG
	if gG != 0 {
		aE = S
		aF = T
		aG = U
		aH = V
		aI = W
		aJ = Y
		aK = Z
		aL = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aE = S
	aF = T
	aG = U
	aH = V
	aI = W
	aJ = Y
	aK = Z
	aL = aa
	goto c
k:
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		S = au
		T = av
		U = aw
		V = ax
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		goto j
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		S = au
		T = av
		U = aw
		V = ax
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	S = au
	T = av
	U = aw
	V = ax
	W = az
	X = aA
	Y = aB
	Z = aC
	aa = aD
	goto j
l:
	if bn == 0 {
		S = bj
		T = bk
		U = bl
		V = bm
		W = bo
		X = bp
		Y = bq
		Z = br
		aa = bs
		goto j
	}
	au = bj
	av = bk
	aw = bl
	ax = bm
	ay = bn
	az = bo
	aA = bp
	aB = bq
	aC = br
	aD = bs
	goto k
x:
	cM = 0
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		bj = l0
		bk = l1
		bl = c
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = cM
		bs = bi
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		bj = l0
		bk = l1
		bl = c
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = cM
		bs = bi
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bj = l0
	bk = l1
	bl = c
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = cM
	bs = bi
	goto l
G:
	gA = 0
	bc = gv
	bd = gw
	be = gx
	bf = gA
	bg = gy
	bh = gz
	bi = gA
	goto x
d:
	gu = 0
	bj = l0
	bk = l1
	bl = c
	bm = a7
	bn = a8
	bo = gu
	bp = a9
	bq = ba
	br = bb
	bs = gu
	goto l
H:
	gt = 0
	a7 = gq
	a8 = gr
	a9 = gs
	ba = gt
	bb = gt
	goto d
I:
	gq = gn
	gr = gp
	gs = 0
	goto H
J:
	gn = 2979
	gp = as
	goto I
aS:
	i4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i5 = m.G32
	if i4 == i5 {
		goto aT
	}
	f9 = c + 4
	Q = 0
	at = s
	ga = -2147483648
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i6
	i7 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[67])))
	if R == 0 {
		a7 = cI
		a8 = as
		a9 = Q
		ba = at
		bb = P
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gb + 1
aV:
	gc = m.Env.PyObject_Vectorcall(m, at, f9, ga, R)
	a = m.M
	if Q == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	gf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gf {
		goto K
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gg
	if gg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	gh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gh {
		goto L
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gi
	if gi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	gj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if gc != 0 {
		goto aW
	}
	cL = 0
	a7 = cI
	a8 = as
	a9 = cL
	ba = cL
	bb = cL
	goto d
m:
	f4 = 0
	a7 = bV
	a8 = bW
	a9 = f4
	ba = bX
	bb = f4
	goto d
N:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	if bU == 0 {
		goto z
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fW {
		goto z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fX
	if fX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	fY = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[68])))
	cG = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[69])))
	iW = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, iV, cG, iW)
	a = m.M
	if a6 == 0 {
		goto aX
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fZ {
		s = a6
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fZ + 1
	s = a6
O:
	i0 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[70])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if f3 == 0 {
		goto aY
	}
	i2 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, cH, f2)
	a = m.M
	P = i2
aZ:
	cI = 2979
	if P != 0 {
		goto aS
	}
	bV = cI
	bW = as
	bX = s
	goto m
e:
	cF = 0
	au = l0
	av = l1
	aw = c
	ax = a2
	ay = a3
	az = a4
	aA = cF
	aB = a5
	aC = cF
	aD = cF
	goto k
a:
	fS = 0
	aE = l0
	aF = l1
	aG = c
	aH = l
	aI = fS
	aJ = n
	aK = o
	aL = fS
	goto c
P:
	cg = dL
	D = dM
	I = dN
	bM = dO
	w = dP
Q:
	switch cg {
	case 0:
		goto a0
	default:
	}
	if bM != 0 {
		goto a1
	}
	F = D
	bQ = I
	G = w
a2:
	iu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iv = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if iu != iv {
		goto a3
	}
	if e1 <= G {
		z = F
		L = bQ
		ap = G
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(iw+G<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if e2 < 1073741824 {
		cw = cu
		e4 = e2
		goto R
	}
	cx = cu
S:
	fs = cx
	aq = F
	ft = bQ
	fu = 0
	fv = G + 1
a4:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fs
	Fn6160(m, iG)
	a = m.M
	fw = 2983
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[69])))
	A = Fn6228(m, iI)
	a = m.M
	if A == 0 {
		bV = fw
		bW = aq
		bX = d
		goto m
	}
	iJ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[71])))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fy == 0 {
		goto a5
	}
	iL = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, cC, fx)
	a = m.M
	B = iL
a6:
	if B != 0 {
		goto a7
	}
	fB = 0
a8:
	bc = A
	bd = 2984
	be = aq
	bf = 0
	bg = fB
	bh = d
	bi = 0
	goto x
f:
	dL = 0
	dM = aQ
	dN = aR
	d = aS
	dO = aM
	dP = aM
	an = aT
	goto P
o:
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	dd = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[68])))
	ca = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[72])))
	hj = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hi, ca, hj)
	a = m.M
	if aO == 0 {
		goto a9
	}
	de = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < de {
		i = aO
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = de + 1
	i = aO
U:
	hn = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[73])))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if di == 0 {
		goto ba
	}
	hp = m.T0[di].(func(*base.Module, int32, int32) int32)(m, cb, dh)
	a = m.M
	H = hp
bb:
	dj = 0
	dk = 2980
	if H != 0 {
		goto bc
	}
	dl = 0
	bt = l0
	bu = l1
	bv = c
	bw = dk
	bx = dj
	by = i
	bz = dl
	bA = dl
	goto w
bd:
	c9 = m.T0[ai].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if c9 != 0 {
		fT = c9
		as = v
		fU = aN
		fV = ai
		goto N
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		ak = v
		goto o
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn6292(m, da, hg)
	a = m.M
	if hh != 0 {
		goto be
	}
	gn = 2978
	gp = v
	goto I
V:
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hd = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if hc != hd {
		goto bf
	}
	if c5 <= aj {
		ak = C
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(he+aj<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if c6 < 1073741824 {
		c8 = c6
		b8 = b6
		goto W
	}
	b9 = b6
X:
	fT = b9
	as = C
	fU = aj + 1
	fV = 0
	goto N
p:
	if ai != 0 {
		goto bd
	}
	C = v
	aj = aN
	goto V
Y:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = aM
	aR = hb
	aS = c4
	aT = ha
	goto f
bg:
	dL = 1
	dM = cY
	dN = g9
	d = cZ
	dO = g6
	dP = g7
	an = g8
	goto P
aR:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c3
	if l2 != 0 {
		c4 = c2
		goto Y
	}
	l = 2988
	n = c2
	o = c3
	goto a
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if l2 != 0 {
		c4 = c0
		goto Y
	}
	l = 2986
	n = c0
	o = c1
	goto a
aP:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	if l2 == bG {
		goto bh
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto bg
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	if l2 == b5 {
		goto bi
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = cX
	aN = g5
	ai = g4
	goto p
aN:
	gS = m.G5
	if l2 == gS {
		goto bj
	}
	cN = 2977
	if l2 == 0 {
		p = l0
		t = l1
		q = c
		u = cN
		goto b
	}
	gT = m.G1
	gU = m.G16
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetString(m, gV, gT+38697)
	a = m.M
	p = l0
	t = l1
	q = c
	u = cN
	goto b
bj:
	gW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[74])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cP == 0 {
		goto bk
	}
	gY = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b3, cO)
	a = m.M
	g = gY
bl:
	if g != 0 {
		goto bm
	}
	p = l0
	t = l1
	q = c
	u = 2978
	goto b
bk:
	gZ = m.Env.PyObject_GetAttr(m, b3, cO)
	a = m.M
	g = gZ
	goto bl
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g0 = m.G11
	if cQ == g0 {
		goto bn
	}
	g1 = m.G13
	if cQ != g1 {
		goto bo
	}
bn:
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if cR <= 1073741823 {
		goto bp
	}
	C = g
	aj = 0
	goto V
Z:
	if 1073741823 < b4 {
		v = bD
		aN = bE
		ai = bF
		goto p
	}
	cW = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		v = bD
		aN = bE
		ai = bF
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = bD
	aN = bE
	ai = bF
	goto p
bo:
	bC = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bC != 0 {
		goto bq
	}
	cV = 0
br:
	gv = g
	gw = 2978
	gx = cV
	gy = 0
	gz = 0
	goto G
bp:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	cT = 0
	b4 = cS
	bD = g
	bE = cT
	bF = cT
	goto Z
bs:
	g3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = g3
	bD = bC
	bE = -1
	bF = cU
	goto Z
bq:
	g2 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if cU != 0 {
		goto bs
	}
	cV = bC
	goto br
bi:
	gq = 2979
	gr = cX
	gs = b5
	goto H
bh:
	a7 = 2983
	a8 = cY
	a9 = bG
	ba = cZ
	bb = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b8))) = c8 + 1
	b9 = b8
	goto X
bf:
	if c5 <= aj {
		ak = C
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C+aj<<2+16)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < c7 {
		b9 = b7
		goto X
	}
	c8 = c7
	b8 = b7
	goto W
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	ak = v
	goto o
a9:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto aa
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, df, hl)
	a = m.M
	if hm != 0 {
		goto bt
	}
	p = l0
	t = l1
	q = c
	u = 2980
	goto b
aa:
	dg = Fn6258(m, ca)
	a = m.M
	if dg != 0 {
		i = dg
		goto U
	}
	p = l0
	t = l1
	q = c
	u = 2980
	goto b
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ba:
	hq = m.Env.PyObject_GetAttr(m, cb, dh)
	a = m.M
	H = hq
	goto bb
bc:
	hr = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[75])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hs = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dn == 0 {
		goto bu
	}
	ht = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, cc, dm)
	a = m.M
	al = ht
bv:
	if al != 0 {
		goto bw
	}
	bt = l0
	bu = l1
	bv = c
	bw = dk
	bx = dj
	by = i
	bz = 0
	bA = H
	goto w
bu:
	hu = m.Env.PyObject_GetAttr(m, cc, dm)
	a = m.M
	al = hu
	goto bv
bw:
	hv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hw = m.G32
	if hv == hw {
		goto bx
	}
	am = 0
	ds = c + 4
	dt = -2147483646
	aP = i
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	du = 0
	e = Fn6235(m, aP, ds, dt, du)
	a = m.M
	if am == du {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ad:
	if e != 0 {
		goto bz
	}
	p = l0
	t = l1
	q = c
	u = 2980
	goto b
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < do {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = do + 1
bA:
	dp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dp {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dp + 1
bB:
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	am = ce
	ds = c
	dt = 3
	aP = cd
	goto by
bz:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hx = m.G11
	if dD == hx {
		goto bC
	}
	hy = m.G13
	if dD != hy {
		goto bD
	}
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if dE <= 1073741823 {
		goto bE
	}
	aQ = e
	aR = 0
	aS = e
	aT = 0
	goto f
af:
	if 1073741823 < cf {
		aQ = e
		aR = bJ
		aS = bK
		aT = bL
		goto f
	}
	dK = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		aQ = e
		aR = bJ
		aS = bK
		aT = bL
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aQ = e
	aR = bJ
	aS = bK
	aT = bL
	goto f
bD:
	dH = 0
	dI = 2980
	bH = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if bH != 0 {
		goto bF
	}
	bI = 0
	au = l0
	av = l1
	aw = c
	ax = dI
	ay = e
	az = dH
	aA = bI
	aB = bI
	aC = bI
	aD = bI
	goto k
bE:
	dF = dE + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	dG = 0
	cf = dF
	bJ = dG
	bK = e
	bL = dG
	goto af
bF:
	hz = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hz)+112))
	if dJ == 0 {
		a2 = dI
		a3 = e
		a4 = dH
		a5 = bH
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = hA
	bJ = -1
	bK = bH
	bL = dJ
	goto af
ag:
	l = 2981
	n = d
	o = 0
	goto a
g:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fr
	cg = fr
	D = aZ
	I = a0
	w = a1
	goto Q
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bS == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	b0 = c
	goto t
ah:
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	aZ = fm
	a0 = fn
	a1 = fo
	goto g
n:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	iA = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[76])))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if fa == 0 {
		goto bH
	}
	iC = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, cy, e9)
	a = m.M
	k = iC
bI:
	cz = 2986
	if k != 0 {
		goto bJ
	}
	l = cz
	n = d
	o = 0
	goto a
a1:
	e5 = m.T0[bM].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if e5 != 0 {
		fs = e5
		aq = D
		ft = I
		fu = bM
		fv = w
		goto a4
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		z = D
		L = I
		ap = w
		goto n
	}
	ix = m.G15
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = Fn6292(m, e6, iy)
	a = m.M
	if iz != 0 {
		goto bK
	}
	bV = 2982
	bW = D
	bX = d
	goto m
a0:
	J = I
bL:
	if an != 0 {
		goto bM
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = m.G11
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hB != hC {
		goto bN
	}
	if dQ <= J {
		goto q
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(hD+J<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dR < 1073741824 {
		cj = ch
		dT = dR
		goto aj
	}
	ck = ch
ak:
	d0 = ck
	E = J + 1
bO:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0
	if bN == 0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	d3 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[68])))
	cl = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[77])))
	hJ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, hI, cl, hJ)
	a = m.M
	if aU == 0 {
		goto bP
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d4 {
		K = aU
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4 + 1
	K = aU
al:
	d7 = 0
	hN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d8 = m.Env.PyObject_IsInstance(m, hN, K)
	a = m.M
	if d8 != -1 {
		goto bQ
	}
	a2 = 2981
	a3 = K
	a4 = d7
	a5 = d
	goto e
am:
	l = 2987
	n = d
	o = 0
	goto a
an:
	a2 = 2987
	a3 = j
	a4 = d7
	a5 = d
	goto e
ao:
	gv = r
	gw = 2987
	gx = j
	gy = 0
	gz = d
	goto G
r:
	im = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[78])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	in = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if eP == 0 {
		goto bR
	}
	io = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, cs, eO)
	a = m.M
	h = io
bS:
	if h == 0 {
		goto ap
	}
	iq = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[74])))
	ir = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if eR == 0 {
		goto bT
	}
	is = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, h, eQ)
	a = m.M
	ao = is
bU:
	if ao != 0 {
		goto bV
	}
	a2 = 2988
	a3 = h
	a4 = 0
	a5 = d
	goto e
bW:
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto aq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eJ
	if eJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eK {
		goto ar
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eL
	if eL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto r
q:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		bB = l0
		bZ = c
		goto h
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = dZ + 1
	bB = l0
	bZ = c
	goto h
bM:
	dU = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dU != 0 {
		d0 = dU
		E = J
		goto bO
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto q
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn6292(m, dV, hF)
	a = m.M
	if hG != 0 {
		goto bX
	}
	l = 2980
	n = d
	o = 0
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dT + 1
	ck = cj
	goto ak
bN:
	if dQ <= J {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+J<<2)))
	dS = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dS {
		ck = ci
		goto ak
	}
	cj = ci
	dT = dS
	goto aj
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bP:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bY
	}
	hK = m.G20
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, d5, hL)
	a = m.M
	if hM == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	d6 = Fn6258(m, cl)
	a = m.M
	if d6 == 0 {
		goto ag
	}
	K = d6
	goto al
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto at
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	if d8 == 0 {
		goto bZ
	}
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[71])))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto b0
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, cm, eb)
	a = m.M
	x = hQ
b1:
	if x != 0 {
		goto b2
	}
	l = 2982
	n = d
	o = 0
	goto a
bZ:
	eq = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[68])))
	cp = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[79])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cp, h1)
	a = m.M
	if aV == 0 {
		goto b3
	}
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		j = aV
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = er + 1
	j = aV
au:
	eu = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[68])))
	cq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[80])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, h5, cq, h6)
	a = m.M
	if aW == 0 {
		goto b4
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		r = aW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev + 1
	r = aW
av:
	ey = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[68])))
	cr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[81])))
	ib = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ia, cr, ib)
	a = m.M
	if aX == 0 {
		goto b5
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ez {
		y = aX
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez + 1
	y = aX
aw:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ih = m.Env.PyObject_IsInstance(m, ig, j)
	a = m.M
	if ih != 0 {
		goto ax
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ij = m.Env.PyObject_IsInstance(m, ii, r)
	a = m.M
	if ij != 0 {
		goto ax
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+12))
	il = m.Env.PyObject_IsInstance(m, ik, y)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto ay
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aA
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	if il == 0 {
		J = E
		goto bL
	}
	goto r
b0:
	hR = m.Env.PyObject_GetAttr(m, cm, eb)
	a = m.M
	x = hR
	goto b1
b2:
	hS = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[74])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if ee == 0 {
		goto b6
	}
	hU = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, x, ed)
	a = m.M
	f = hU
b7:
	if f != 0 {
		goto b8
	}
	a2 = 2982
	a3 = x
	a4 = 0
	a5 = d
	goto e
b6:
	hV = m.Env.PyObject_GetAttr(m, x, ed)
	a = m.M
	f = hV
	goto b7
b8:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto aB
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hW = m.G11
	if eh == hW {
		goto b9
	}
	hX = m.G13
	if eh != hX {
		goto ca
	}
b9:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if ei <= 1073741823 {
		goto cb
	}
	F = f
	bQ = E
	G = 0
	goto a2
aC:
	if 1073741823 < co {
		goto aD
	}
	ep = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	cg = 1
	D = em
	I = E
	bM = en
	w = eo
	goto Q
ca:
	bO = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if bO != 0 {
		goto cc
	}
	l = 2982
	n = d
	o = f
	goto a
cb:
	ej = ei + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	ek = 0
	co = ej
	em = f
	en = ek
	eo = ek
	goto aC
cc:
	hY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hY)+112))
	if el == 0 {
		cn = 0
		au = l0
		av = l1
		aw = c
		ax = 2982
		ay = bO
		az = cn
		aA = cn
		aB = d
		aC = f
		aD = cn
		goto k
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)))
	co = hZ
	em = bO
	en = el
	eo = -1
	goto aC
b3:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cd
	}
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, es, h3)
	a = m.M
	if h4 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	et = Fn6258(m, cp)
	a = m.M
	if et == 0 {
		goto am
	}
	j = et
	goto au
b4:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto ce
	}
	h7 = m.G20
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, ew, h8)
	a = m.M
	if h9 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ex = Fn6258(m, cq)
	a = m.M
	if ex == 0 {
		goto an
	}
	r = ex
	goto av
b5:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto cf
	}
	ic = m.G20
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, eA, id)
	a = m.M
	if ie == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eB = Fn6258(m, cr)
	a = m.M
	if eB == 0 {
		goto ao
	}
	y = eB
	goto aw
ax:
	goto bW
bR:
	ip = m.Env.PyObject_GetAttr(m, cs, eO)
	a = m.M
	h = ip
	goto bS
ap:
	l = 2988
	n = d
	o = 0
	goto a
bT:
	it = m.Env.PyObject_GetAttr(m, h, eQ)
	a = m.M
	ao = it
	goto bU
bV:
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eS {
		goto aE
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eT
	if eT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	eU = Fn6866(m, l0, ao, c+12)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	if eU == 1 {
		goto cg
	}
	if eU != 0 {
		goto ap
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eX {
		aZ = h
		a0 = E
		a1 = w
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = eY
	if eY == 0 {
		fl = ct
		fm = h
		fn = E
		fo = w
		goto ah
	}
	aZ = h
	a0 = E
	a1 = w
	goto g
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	b0 = c
	goto t
R:
	*(*int32)(unsafe.Add(a, uint32(cw))) = e4 + 1
	cx = cw
	goto S
a3:
	if e1 <= G {
		z = F
		L = bQ
		ap = G
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(F+G<<2+16)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e3 {
		cx = cv
		goto S
	}
	cw = cv
	e4 = e3
	goto R
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	z = D
	L = I
	ap = w
	goto n
bH:
	iD = m.Env.PyObject_GetAttr(m, cy, e9)
	a = m.M
	k = iD
	goto bI
bJ:
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fb + 1
ch:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aY = m.Env.PyObject_VectorcallMethod(m, iF, c, int32(-2147483647), bR)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fc {
		goto E
	}
	cA = fc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		fe = cA
		goto ci
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd
ci:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if aY == 0 {
		l = cz
		n = d
		o = bR
		goto a
	}
	fg = Fn6866(m, l0, aY, c+12)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fh {
		goto aG
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fi
	if fi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aG:
	if fg == 1 {
		goto bG
	}
	if fg != 0 {
		l = cz
		n = d
		o = bR
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fj {
		aZ = z
		a0 = L
		a1 = ap
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fk
	if fk != 0 {
		aZ = z
		a0 = L
		a1 = ap
		goto g
	}
	fl = cB
	fm = z
	fn = L
	fo = ap
	goto ah
a5:
	iM = m.Env.PyObject_GetAttr(m, cC, fx)
	a = m.M
	B = iM
	goto a6
cj:
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto aH
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fD
	if fD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	iR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iS = m.G32
	if iR == iS {
		goto ck
	}
	ar = A
	fI = c + 4
	bT = 0
	fJ = -2147483648
cl:
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	iT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iT
	iU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[67])))
	if O == 0 {
		goto cm
	}
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fK + 1
cn:
	fL = m.Env.PyObject_Vectorcall(m, ar, fI, fJ, O)
	a = m.M
	Fn6160(m, bT)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fM {
		goto aI
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fN
	if fN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aK:
	if fL == 0 {
		bV = fw
		bW = aq
		bX = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	b1 = c
	b2 = fL
	goto s
a7:
	iN = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[70])))
	iO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if fA == 0 {
		goto co
	}
	iP = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, B, fz)
	a = m.M
	N = iP
cp:
	if N != 0 {
		goto cj
	}
	fB = B
	goto a8
co:
	iQ = m.Env.PyObject_GetAttr(m, B, fz)
	a = m.M
	N = iQ
	goto cp
ck:
	cD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fE + 1
cq:
	fF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fF {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fF + 1
cr:
	fG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fG {
		goto aL
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fH
	if fH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	ar = cD
	fI = c
	bT = cE
	fJ = 1
	goto cl
cm:
	bc = ar
	bd = 2983
	be = aq
	bf = N
	bg = 0
	bh = d
	bi = bT
	goto x
aX:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cs
	}
	iX = m.G20
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, f0, iY)
	a = m.M
	if iZ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	f1 = Fn6258(m, cG)
	a = m.M
	if f1 == 0 {
		goto J
	}
	s = f1
	goto O
aY:
	i3 = m.Env.PyObject_GetAttr(m, cH, f2)
	a = m.M
	P = i3
	goto aZ
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < f5 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = f5 + 1
ct:
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < f6 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = f6 + 1
cu:
	f7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	f9 = c
	Q = cK
	at = cJ
	ga = 1
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fU
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bY == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gl {
		goto F
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gm
	if gm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b1 = c
	b2 = gc
	goto s
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, ci, gc, br, bs, cj, bt, ck, bu, gd, ge, cl, gf, cm, gg int32
	var cn, bv, gh, av, gi, gj, gk, aw, co, cp, ax, cq, bw, bx, cr, gl int32
	var cs, gm, ct, i, f, cu, gn, cv, gp, cw, gq, W, gr, cx, cy, cz int32
	var gs, gt, gu, ay, cA, cB, cC, gv, r, cD, gw, cE, gx, cF, gy, gz int32
	var x, gA, by, X, cG, cH, az, cI, cJ, g, cK, cL, cM, j, gB, bz int32
	var cN, gC, gD, aA, cO, gE, gF, cP, cQ, cR, cS, cT, aB, aC, gG, cU int32
	var aD, bA, cV, bB, aE, t, cW, c, E, y, F, o, G, p, H, gH int32
	var gI, cX, gJ, bC, cY, bD, cZ, bE, c0, bF, c1, c2, gK, gL, gM, c3 int32
	var c4, c5, c6, c7, c8, c9, da, z, aF, bG, db, dc, dd, gN, de, gO int32
	var df, gP, gQ, dg, dh, bH, di, dj, I, aG, dk, dl, dm, dn, do, dp int32
	var gR, gS, Y, bI, dq, dr, ds, gT, gU, gV, gW, gX, gY, gZ, g0, dt int32
	var du, g1, Z, aa, dv, dw, dx, g2, bJ, g3, ai, dy, dz, g4, g5, g6 int32
	var dA, J, dB, dC, dD, g7, bK, dE, g8, g9, d, h, ha, hb, hc, hd int32
	var dF, dG, dH, he, dI, hf, dJ, hg, hh, bL, bM, hi, dK, hj, dL, hk int32
	var dM, hl, dN, hm, e, bN, hn, ho, n, dO, dP, hp, dQ, hq, dR, hr int32
	var hs, bO, bP, dS, dT, dU, dV, dW, dX, ht, hu, bQ, aH, dY, dZ, d0 int32
	var d1, hv, d2, hw, d3, hx, hy, aj, d4, hz, hA, d5, d6, d7, aI, hB int32
	var d8, d9, bR, l, aJ, ea, A, q, B, k, hC, hD, eb, hE, bS, ec int32
	var bT, ed, ee, bU, bV, ef, eg, hF, hG, hH, eh, ei, ej, aK, s, ek int32
	var el, em, hI, bW, hJ, ak, en, eo, hK, hL, hM, ep, u, eq, hN, bX int32
	var hO, al, er, es, hP, hQ, hR, et, K, eu, ev, ew, ex, hS, hT, hU int32
	var hV, L, ey, ez, hW, hX, bY, bZ, eA, eB, eC, eD, am, ab, eE, eF int32
	var eG, C, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, hY, eS, hZ int32
	var eT, h0, h1, v, eU, eV, h2, h3, ac, eW, b0, eX, eY, eZ, aL, e0 int32
	var e1, e2, e3, e4, e5, e6, aM, aN, aO, aP, aQ, e7, e8, e9, an, ao int32
	var ap, aq, ar, fa, fb, aR, aS, N, aT, fc, fd, fe, aU, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, fr, ca, ad, ae, cb, af, cc, cd, ce int32
	var as, cf, cg, ch, ag, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, bg, bh, bi, fM, bj, bk, bl int32
	var bm, bn, bo, fN, fO, ah, O, P, Q, R, S, T, U, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, D, w, V, f3, f4 int32
	var bp, f5, f6, bq, f7, f8, at, au int32
	var h4, h5, h6, f9, ga int64
	var h7 float64
	_, _, _ = gk, gr, gu
	gb = m.G0
	b = gb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	h4 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h4
	if l3 == 0 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto n
	}
	if br == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 49677
	gr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aN
	}
	cx = W + 7696
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	if l2 < 1 {
		goto aP
	}
	cy = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	if l2 < 1 {
		goto aR
	}
	cz = W + 29040
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, W+106331, b)
	a = m.M
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	cC = m.G1
	Fn6255(m, cC+49651, 3016, cC+2714)
	a = m.M
	at = 0
	au = b
c:
	m.G0 = au + 80
	return at
U:
	if r != 0 {
		goto aT
	}
	cD = m.G1
	Fn6255(m, cD+49651, 3019, cD+2714)
	a = m.M
	D = 0
	w = b
	V = i
d:
	f3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f3 {
		goto V
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f4
	if f4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	bp = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if bp == 0 {
		goto p
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f5 {
		goto p
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f6
	if f6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if bq == 0 {
		at = D
		au = w
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f7 {
		at = D
		au = w
		goto c
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f8
	if f8 != 0 {
		at = D
		au = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	at = D
	au = w
	goto c
aU:
	gv = m.Env.PyObject_GetAttr(m, f, cv)
	a = m.M
	r = gv
	goto U
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cu + 1
aV:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[73])))
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cw == 0 {
		goto aU
	}
	gq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, cv)
	a = m.M
	r = gq
	goto U
R:
	switch l2 + -1 {
	case 0:
		bw = 0
		goto W
	case 1:
		goto aW
	default:
		goto aM
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cp
	if cp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto b
S:
	bu = 0
	gd = m.G1
	ge = Fn6687(m, l3, l1+l2<<2, b+64, bu, b+56, l2, br, gd+49677, bu)
	a = m.M
	if ge < bu {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cl != 0 {
		bv = cl
		goto aX
	}
	gf = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < cm {
		goto aY
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = cm + 1
aY:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	bv = cn
aX:
	if l2 != 0 {
		i = bv
		goto e
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gh != 0 {
		i = bv
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 49677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 106951
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, av+106331, b+32)
	a = m.M
	goto n
T:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ck {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ck + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	goto S
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	goto T
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cr + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	if bw != 0 {
		i = bw
		goto e
	}
	gl = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < cs {
		goto a2
	}
	gm = m.G5
	*(*int32)(unsafe.Add(a, uint32(gm))) = cs + 1
a2:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	i = ct
	goto e
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cq + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	bw = ax
	goto W
aN:
	cx = W + 8377
	goto aO
aP:
	cy = 1
	goto aQ
aR:
	cz = W + 106951
	goto aS
aT:
	gw = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[85])))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cF == 0 {
		goto a4
	}
	gy = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, f, cE)
	a = m.M
	x = gy
a5:
	if x != 0 {
		goto a6
	}
	fL = 3020
a7:
	bg = r
	bh = fL
	bi = 0
q:
	fM = 0
	bj = bg
	bk = fM
	bl = bh
	bm = fM
	bn = i
	bo = bi
r:
	fN = m.G1
	Fn6255(m, fN+49651, bl, fN+2714)
	a = m.M
	fO = 0
	ah = bj
	O = bk
	P = fO
	Q = bm
	R = fO
	S = bn
	T = 0
	U = bo
s:
	fP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fP {
		goto X
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fQ
	if fQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if x == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if R == 0 {
		D = P
		w = b
		V = S
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f1 {
		D = P
		w = b
		V = S
		goto d
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f2
	if f2 != 0 {
		D = P
		w = b
		V = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = P
	w = b
	V = S
	goto d
a4:
	gz = m.Env.PyObject_GetAttr(m, f, cE)
	a = m.M
	x = gz
	goto a5
a6:
	gA = m.G5
	if x == gA {
		goto Y
	}
	by = 0
	X = Fn6682(m, x, by, by)
	a = m.M
	if X != 0 {
		goto a8
	}
	bg = r
	bh = 3021
	bi = by
	goto q
Z:
	fK = m.G1
	Fn6255(m, fK+49651, fJ, fK+2714)
	a = m.M
	ah = fC
	O = fD
	P = 0
	Q = fE
	R = fF
	S = fG
	T = fH
	U = fI
	goto s
y:
	fs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fs {
		goto aa
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ft
	if ft != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	if ad == 0 {
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ag == 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if ae == 0 {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto C
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	fC = ca
	fD = cg
	fE = ch
	fF = cb
	fG = cc
	fH = cd
	fI = ce
	fJ = cf
	goto Z
f:
	fr = 0
	ca = a5
	ad = a6
	ae = fr
	cb = a7
	af = fr
	cc = a8
	cd = a9
	ce = ba
	as = bb
	cf = bc
	cg = bd
	ch = be
	ag = bf
	goto y
g:
	a5 = aV
	a6 = aW
	a7 = aX
	a8 = aY
	a9 = aZ
	ba = a0
	bb = a1
	bc = a2
	bd = a3
	be = a4
	bf = 0
	goto f
D:
	aV = b1
	aW = 0
	aX = b2
	aY = b3
	aZ = b4
	a0 = b5
	a1 = b6
	a2 = b7
	a3 = b8
	a4 = b9
	goto g
ab:
	ca = ff
	ad = fg
	ae = fh
	cb = fi
	af = 0
	cc = fj
	cd = fk
	ce = fl
	as = fm
	cf = fn
	cg = fo
	ch = fp
	ag = fq
	goto y
h:
	fc = 0
	if N == fc {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	aU = 0
	ff = g
	fg = aR
	fh = aS
	fi = aU
	fj = i
	fk = aU
	fl = fc
	fm = j
	fn = aT
	fo = aU
	fp = aU
	fq = t
	goto ab
F:
	fa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fa {
		aR = an
		aS = ao
		N = ap
		aT = ar
		goto h
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fb
	if fb != 0 {
		aR = an
		aS = ao
		N = ap
		aT = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aR = an
	aS = ao
	N = ap
	aT = ar
	goto h
ac:
	an = aa
	ao = e8
	ap = I
	aq = c
	ar = e9
	goto F
ad:
	e8 = e7
	e9 = 3026
	goto ac
ae:
	e7 = 0
	goto ad
i:
	ha = m.G26
	if d == ha {
		goto af
	}
	hb = m.G14
	if d == hb {
		goto af
	}
	hc = m.G5
	if d != hc {
		goto a9
	}
af:
	hd = m.G26
	dH = base.B2i32(d == hd)
ba:
	if dH != 0 {
		goto bb
	}
	he = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[86])))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dJ == 0 {
		goto bc
	}
	hg = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, f, dI)
	a = m.M
	bL = hg
bd:
	bM = 0
	if bL == bM {
		goto be
	}
	dS = bM
	dT = bL
	dU = 0
	dV = i
bf:
	dW = 0
	ah = h
	O = dS
	P = dT
	Q = dU
	R = dW
	S = dV
	T = dW
	U = d
	goto s
G:
	cW = 0
	E = aA
	F = bB
	G = cW
	H = cW
	c = E
	y = F
	o = G
	p = H
H:
	if aE != 0 {
		goto bg
	}
	gH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gI = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gH != gI {
		goto bh
	}
	if cX <= y {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(gJ+y<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cY < 1073741824 {
		bE = bC
		c0 = cY
		goto ag
	}
	bF = bC
ah:
	I = bF
	aG = y + 1
bi:
	if o == 0 {
		goto I
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto I
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dm + 1
bj:
	if p == 0 {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = m.G27
	gS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[87])))
	if dp != gR {
		goto bk
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI&1 == 0 {
		goto bl
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		aa = Y
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dq + 1
	aa = Y
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dx = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[68])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[77])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bJ, g3)
	a = m.M
	if ai == 0 {
		goto bm
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		J = ai
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dy + 1
	J = ai
ak:
	dB = m.Env.PyObject_IsInstance(m, I, J)
	a = m.M
	if dB == -1 {
		e7 = J
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if dB == 0 {
		E = aa
		F = aG
		G = I
		H = c
		c = E
		y = F
		o = G
		p = H
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g7 <= bK {
		goto bn
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bK + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(g8+bK<<2))) = c
	E = aa
	F = aG
	G = I
	H = c
	c = E
	y = F
	o = G
	p = H
	goto H
bp:
	bA = 0
	cV = Fn6682(m, x, 1, bA)
	a = m.M
	if cV == bA {
		goto bq
	}
	d = cV
	h = r
	goto i
Y:
	g = m.Env.PySequence_List(m, r)
	a = m.M
	if g != 0 {
		goto br
	}
	fL = 3022
	goto a7
a8:
	cG = 0
	cH = Fn6788(m, X, r)
	a = m.M
	if !(cG <= cH) {
		az = 0
		b1 = r
		b2 = az
		b3 = i
		b4 = az
		b5 = cG
		b6 = X
		b7 = 3021
		b8 = az
		b9 = az
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	if cH == 0 {
		goto bp
	}
	goto Y
br:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	cM = 0
	j = m.Env.PyList_New(m, cM)
	a = m.M
	if j == 0 {
		bg = g
		bh = 3023
		bi = cM
		goto q
	}
	gB = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[88])))
	cN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cN {
		aA = bz
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cN + 1
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[88])))
	aA = gD
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gE = m.G11
	if cO == gE {
		goto bt
	}
	gF = m.G13
	if cO != gF {
		goto bu
	}
bt:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		bB = cP
		aE = cP
		t = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ + 1
	cR = 0
	bB = cR
	aE = cR
	t = g
	goto G
bu:
	cS = 3025
	cT = 0
	aB = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aB == 0 {
		aC = 0
		aV = g
		aW = aA
		aX = aC
		aY = i
		aZ = aC
		a0 = cT
		a1 = j
		a2 = cS
		a3 = aC
		a4 = aC
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gG)+112))
	if cU != 0 {
		bB = -1
		aE = cU
		t = aB
		goto G
	}
	aD = 0
	a5 = g
	a6 = aA
	a7 = aD
	a8 = i
	a9 = aD
	ba = cT
	bb = j
	bc = cS
	bd = aD
	be = aD
	bf = aB
	goto f
bq:
	bg = r
	bh = 3030
	bi = bA
	goto q
bv:
	e8 = 0
	e9 = 3023
	goto ac
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	gN = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[85])))
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if df == 0 {
		goto bz
	}
	gP = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, f, de, z)
	a = m.M
	dg = gP
bA:
	dh = 0
	if dh <= dg {
		goto bB
	}
	bH = 0
	b1 = g
	b2 = bH
	b3 = i
	b4 = bH
	b5 = j
	b6 = z
	b7 = 3028
	b8 = dh
	b9 = bH
	goto D
bC:
	bG = 0
	db = 3025
	if p == bG {
		aR = c
		aS = bG
		N = o
		aT = db
		goto h
	}
	an = c
	ao = bG
	ap = o
	aq = p
	ar = db
	goto F
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if p == 0 {
		goto K
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto K
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if o == 0 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z != 0 {
		goto bw
	}
	aF = 0
	fC = g
	fD = aF
	fE = aF
	fF = aF
	fG = i
	fH = aF
	fI = j
	fJ = 3028
	goto Z
bg:
	c1 = m.T0[aE].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if c1 != 0 {
		I = c1
		aG = y
		goto bi
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto j
	}
	gK = m.G15
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = Fn6292(m, c2, gL)
	a = m.M
	if gM == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
	bF = bE
	goto ah
bh:
	if cX <= y {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t+16+y<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		bF = bD
		goto ah
	}
	bE = bD
	c0 = cZ
	goto ag
bz:
	gQ = m.Env.PyObject_SetAttr(m, f, de, z)
	a = m.M
	dg = gQ
	goto bA
bB:
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		d = j
		h = g
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		d = j
		h = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = j
	h = g
	goto i
a:
	if Z != 0 {
		aa = Z
		goto ai
	}
	an = c
	ao = 0
	ap = I
	aq = c
	ar = 3025
	goto F
bD:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dr != 0 {
		goto bE
	}
	du = dt
bF:
	g1 = m.Env.PyLong_FromLong(m, du+1)
	a = m.M
	Z = g1
	goto a
bk:
	gY = m.G25
	if dp != gY {
		goto bG
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gZ = m.Env.PyFloat_FromDouble(m, base.F64_add(h7, float64(1)))
	a = m.M
	Z = gZ
	goto a
bl:
	dr = bI & 2
	ds = int32(uint32(bI) >> 3)
	if ds == 1 {
		goto bD
	}
	if ds != 2 {
		goto bH
	}
	h5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	h6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f9 = h5<<30 | h6
	if dr != 0 {
		goto bI
	}
	ga = f9
bJ:
	gT = m.Env.PyLong_FromLongLong(m, ga+1)
	a = m.M
	Z = gT
	goto a
bH:
	gU = m.G27
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	Z = gX
	goto a
bI:
	ga = 0 - f9
	goto bJ
bG:
	g0 = m.Env.PyNumber_Add(m, c, Y)
	a = m.M
	Z = g0
	goto a
bE:
	du = 0 - dt
	goto bF
bm:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bK
	}
	g4 = m.G20
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dz, g5)
	a = m.M
	if g6 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dA = Fn6258(m, bJ)
	a = m.M
	if dA == 0 {
		goto ae
	}
	J = dA
	goto ak
bn:
	g9 = m.Env.PyList_Append(m, j, c)
	a = m.M
	if g9 == 0 {
		E = aa
		F = aG
		G = I
		H = c
		c = E
		y = F
		o = G
		p = H
		goto H
	}
	goto bv
k:
	bj = h
	bk = aO
	bl = aP
	bm = 0
	bn = aQ
	bo = d
	goto r
a9:
	dF = 0
	dG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dF <= dG {
		dH = dG
		goto ba
	}
	aO = dF
	aP = 3031
	aQ = i
	goto k
l:
	bj = h
	bk = n
	bl = aM
	bm = aN
	bn = e
	bo = d
	goto r
bL:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bQ = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), bQ)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if aH != 0 {
		goto bN
	}
	aM = 3038
	aN = bQ
	goto l
bO:
	aM = 3037
	aN = bP
	goto l
bb:
	hi = m.G5
	if i != hi {
		e = i
		goto ar
	}
	dK = 0
	hj = m.G5
	dL = m.Env.PySet_New(m, dK)
	a = m.M
	if dL != 0 {
		goto bP
	}
	aO = dK
	aP = 3034
	aQ = hj
	goto k
bc:
	hh = m.Env.PyObject_GetAttr(m, f, dI)
	a = m.M
	bL = hh
	goto bd
be:
	aO = bM
	aP = 3032
	aQ = i
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[90])))
	n = Fn6235(m, ho, b+68, -2147483647, bN)
	a = m.M
	if n != 0 {
		goto bQ
	}
	aO = bN
	aP = 3035
	aQ = e
	goto k
bP:
	hk = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < dM {
		goto as
	}
	hl = m.G5
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = dN
	if dN != 0 {
		goto as
	}
	hm = m.G5
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
as:
	e = dL
	goto ar
bQ:
	dO = 0
	dP = m.Env.PySequence_Contains(m, e, n)
	a = m.M
	if !(dO <= dP) {
		aM = 3036
		aN = dO
		goto l
	}
	if dP != 1 {
		goto bL
	}
	hp = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[86])))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dR == 0 {
		goto bR
	}
	hr = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, dQ)
	a = m.M
	bO = hr
bS:
	bP = 0
	if bO == bP {
		goto bO
	}
	dS = n
	dT = bO
	dU = bP
	dV = e
	goto bf
bR:
	hs = m.Env.PyObject_GetAttr(m, f, dQ)
	a = m.M
	bO = hs
	goto bS
bN:
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
at:
	hv = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[86])))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d3 == 0 {
		goto bT
	}
	hx = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, f, d2)
	a = m.M
	aj = hx
bU:
	if aj != 0 {
		goto bV
	}
	aM = 3039
	aN = bQ
	goto l
bT:
	hy = m.Env.PyObject_GetAttr(m, f, d2)
	a = m.M
	aj = hy
	goto bU
bV:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if d4 == hz {
		goto bW
	}
	hA = m.G13
	if d4 != hA {
		goto bX
	}
bW:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d6 {
		bR = d5
		l = d
		aJ = d5
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
	d7 = 0
	bR = d7
	l = d
	aJ = d7
au:
	ea = 0
	A = bR
	q = ea
	B = ea
	k = aj
M:
	if aJ != 0 {
		goto bY
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hD = m.G11
	eb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hC != hD {
		goto bZ
	}
	if eb <= A {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(hE+A<<2)))
	ec = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ec < 1073741824 {
		ee = ec
		bU = bS
		goto av
	}
	bV = bS
aw:
	aK = A + 1
	s = bV
b0:
	if B == 0 {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto N
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	em = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[68])))
	bW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[91])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hI, bW, hJ)
	a = m.M
	if ak == 0 {
		goto b1
	}
	en = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < en {
		u = ak
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = en + 1
	u = ak
ax:
	eq = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[68])))
	bX = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[77])))
	hO = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bX, hO)
	a = m.M
	if al == 0 {
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		K = al
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = er + 1
	K = al
ay:
	eu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+52))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+56))
	if ew == 0 {
		goto az
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if ex == 0 {
		goto az
	}
	hS = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, h, s)
	a = m.M
	L = hS
aA:
	ey = 3041
	if L != 0 {
		goto b3
	}
	ez = 0
	ca = h
	ad = ez
	ae = u
	cb = q
	af = K
	cc = e
	cd = s
	ce = d
	as = l
	cf = ey
	cg = n
	ch = k
	ag = ez
	goto y
bX:
	aI = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aI == 0 {
		bj = h
		bk = n
		bl = 3040
		bm = aj
		bn = e
		bo = d
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	if d8 != 0 {
		bR = -1
		l = aI
		aJ = d8
		goto au
	}
	d9 = 0
	b1 = h
	b2 = d9
	b3 = e
	b4 = d9
	b5 = d
	b6 = aI
	b7 = 3040
	b8 = n
	b9 = aj
	goto D
aB:
	aV = h
	aW = 0
	aX = q
	aY = e
	aZ = s
	a0 = d
	a1 = l
	a2 = 3041
	a3 = n
	a4 = k
	goto g
aC:
	e6 = 0
	ff = h
	fg = e6
	fh = u
	fi = q
	fj = e
	fk = s
	fl = d
	fm = l
	fn = 3041
	fo = n
	fp = k
	fq = e6
	goto ab
aD:
	a5 = h
	a6 = 0
	a7 = e4
	a8 = e
	a9 = s
	ba = d
	bb = l
	bc = e5
	bd = n
	be = k
	bf = eP
	goto f
b4:
	e4 = C
	e5 = eU
	goto aD
m:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto aE
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ej + 1
b5:
	ah = h
	O = n
	P = k
	Q = k
	R = q
	S = e
	T = B
	U = d
	goto s
bY:
	ef = m.T0[aJ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ef != 0 {
		aK = A
		s = ef
		goto b0
	}
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto m
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn6292(m, eg, hG)
	a = m.M
	if hH != 0 {
		goto b6
	}
	aV = h
	aW = 0
	aX = q
	aY = e
	aZ = B
	a0 = d
	a1 = l
	a2 = 3040
	a3 = n
	a4 = k
	goto g
av:
	*(*int32)(unsafe.Add(a, uint32(bU))) = ee + 1
	bV = bU
	goto aw
bZ:
	if eb <= A {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	ed = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ed {
		bV = bT
		goto aw
	}
	ee = ed
	bU = bT
	goto av
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
b1:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto b7
	}
	hK = m.G20
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, eo, hL)
	a = m.M
	if hM == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ep = Fn6258(m, bW)
	a = m.M
	if ep == 0 {
		goto aB
	}
	u = ep
	goto ax
b2:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b8
	}
	hP = m.G20
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, es, hQ)
	a = m.M
	if hR == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	et = Fn6258(m, bX)
	a = m.M
	if et == 0 {
		goto aC
	}
	K = et
	goto ay
az:
	if ev == 0 {
		goto b9
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	if hT != 0 {
		hU = Fn6259(m, h, s)
		a = m.M
		L = hU
		goto aA
	}
b9:
	hV = Fn6260(m, h, s)
	a = m.M
	L = hV
	goto aA
b3:
	hW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hX = m.G32
	if hW == hX {
		goto ca
	}
	am = u
	ab = 0
	eE = -2147483646
	eF = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	eG = 0
	C = Fn6235(m, am, eF, eE, eG)
	a = m.M
	if ab == eG {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	eL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto aH
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	eP = 0
	if C != 0 {
		goto cc
	}
	e4 = q
	e5 = ey
	goto aD
ca:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eA {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eA + 1
cd:
	eB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eB + 1
ce:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aI
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	am = bY
	ab = bZ
	eE = 3
	eF = b + 64
	goto cb
cc:
	if q == 0 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eR
	if eR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	hY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[76])))
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if eT == 0 {
		goto cf
	}
	h0 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, C, eS)
	a = m.M
	v = h0
cg:
	eU = 3042
	if v == 0 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eV + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ac = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto Q
	}
	b0 = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		eY = b0
		goto ci
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX
ci:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if ac == 0 {
		goto aJ
	}
	aL = Fn6818(m, k, ac, 1)
	a = m.M
	if aL != 0 {
		goto cj
	}
	a5 = h
	a6 = ac
	a7 = C
	a8 = e
	a9 = s
	ba = d
	bb = l
	bc = eU
	bd = n
	be = k
	bf = eP
	goto f
cf:
	h1 = m.Env.PyObject_GetAttr(m, C, eS)
	a = m.M
	v = h1
	goto cg
aJ:
	goto b4
cj:
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		A = aK
		q = C
		B = s
		k = aL
		goto M
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		A = aK
		q = C
		B = s
		k = aL
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = aK
	q = C
	B = s
	k = aL
	goto M
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fv, b, bM, fw, bh, bN, fx, fy, g, aN, bO, aO, bP, fz, bQ, bR int32
	var at, fA, bi, fB, fC, fD, fE, bj, fF, bS, bT, bU, bV, bW, aP, fG int32
	var fH, fI, e, bX, bY, fJ, fK, bZ, fL, fM, fN, o, aQ, aR, fO, au int32
	var fP, fQ, bk, fR, fS, fT, b0, F, bl, fU, fV, fW, fX, fY, bm, b1 int32
	var b2, b3, b4, fZ, av, b5, b6, b7, f0, bn, f1, aw, b8, b9, f2, f3 int32
	var f4, ca, G, f5, f6, bo, bp, cb, cc, cd, ce, ax, cf, ai, cg, f7 int32
	var s, ch, ci, cj, ck, f8, f9, ga, gb, cl, cm, R, cn, co, cp, cq int32
	var cr, cs, ct, cu, gc, gd, bq, c, cv, cw, cx, ge, br, gf, ay, cy int32
	var cz, gg, gh, gi, cA, S, cB, cC, cD, cE, cF, gj, cG, gk, cH, gl int32
	var gm, d, aS, cI, aT, cJ, gn, cK, cL, aj, gp, gq, cM, cN, cO, cP int32
	var K, cQ, cR, gr, az, gs, gt, gu, gv, gw, t, cS, cT, gx, gy, bs int32
	var cU, gz, gA, gB, gC, cV, aA, aU, cW, cX, cY, bt, gD, gE, p, cZ int32
	var c0, c1, gF, gG, gH, gI, aV, c2, c3, c4, c5, gJ, gK, aB, c6, aW int32
	var c7, gL, c8, gM, gN, gO, c9, aX, da, db, gP, dc, gQ, dd, gR, gS int32
	var ak, de, df, gT, aC, bu, dg, bv, gU, dh, bw, aD, bx, di, dj, by int32
	var bz, dk, dl, bA, dm, gV, al, dn, gW, do, gX, dp, gY, gZ, q, dq int32
	var g0, g1, g2, g3, dr, ds, aE, bB, dt, du, dv, dw, dx, T, g4, dy int32
	var g5, dz, g6, g7, U, dA, dB, g8, g9, ha, aF, dC, dD, dE, dF, dG int32
	var n, hb, dH, hc, dI, hd, he, f, dJ, dK, hf, hg, dL, hh, hi, hj int32
	var V, aY, dM, hk, hl, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bC, dW int32
	var dX, bD, dY, dZ, d0, d1, hm, r, hn, ho, L, hp, hq, bE, bF, d2 int32
	var d3, d4, d5, aG, d6, d7, bG, H, d8, d9, bH, ea, bI, hr, hs, N int32
	var ht, eb, hu, ec, hv, hw, I, ed, ee, ef, eg, hx, hy, eh, hz, hA int32
	var hB, W, ei, ej, hC, hD, ek, el, em, en, bJ, eo, ep, bK, eq, er int32
	var es, et, hE, X, hF, eu, hG, Y, ev, hH, hI, aZ, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, eK, eL, eM, eN, eO int32
	var eP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, bL, eQ, eR, O, P int32
	var eS, eT, eU, aH, aI, aJ, aK, aL, an, u, v, w, x, y, z, A int32
	var B, C, D, E, eV, eW, ba, bb, Z, bc, bd, aa, ab, ac, ad, ae int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, af, ag, ah, e9 int32
	var h, i, j, k, l, fa, ao, ap, aq, ar, as, fb, fc, fd, fe, ff int32
	var fg, J, Q, fh, fi, be, fj, fk, bf, fl, fm, fn, fo, hJ, hK, hL int32
	var hM, hN, fp, fq, bg, fr, fs, ft, aM int32
	var hO, fu int64
	_, _, _, _, _, _ = fA, fE, fI, gp, gE, hN
	fv = m.G0
	b = fv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bM = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fw
	hO = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto e
	}
	if bh == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	bN = 0
	fx = m.G1
	fy = Fn7962(m, l3, l1+l2<<2, b+64, b+56, bN, bh, fx+47957)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fy < bN {
		goto at
	}
	if g != 0 {
		goto au
	}
	fn = b + 64
av:
	fo = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fo + 47957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, fo+96443, b+48)
	a = m.M
at:
	if g == 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	ft = m.G1
	Fn7830(m, ft+47933, 100, ft+2662)
	a = m.M
	aM = 0
j:
	m.G0 = b + 96
	return aM
f:
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		aM = J
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		aM = J
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		aM = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aM = J
	goto j
q:
	if ao == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	if ar == 0 {
		J = ap
		Q = aq
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		J = ap
		Q = aq
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		J = ap
		Q = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	J = ap
	Q = aq
	goto f
a:
	fa = m.G1
	Fn7830(m, fa+47933, k, fa+2662)
	a = m.M
	ao = h
	ap = 0
	aq = i
	ar = j
	as = l
	goto q
c:
	e9 = 0
	h = e9
	i = af
	j = ag
	k = ah
	l = e9
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bX + 1
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fJ = m.G9
	fK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[95])))
	if bY == fJ {
		goto ax
	}
	fL = m.G10
	if bY != fL {
		goto ay
	}
ax:
	fM = Fn7973(m, g, bZ)
	a = m.M
	o = fM
az:
	aQ = 0
	aR = 101
	if o == aQ {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	fO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[96])))
	fP = m.G5
	if au != fP {
		goto aA
	}
	fQ = m.G5
	if o != fQ {
		goto k
	}
	av = 1
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if av == 0 {
		goto H
	}
	b7 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[97])))
	bn = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[98])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bn, f1)
	a = m.M
	if aw == 0 {
		goto aB
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		G = aw
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8 + 1
	G = aw
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aC
	}
	ax = G
	cf = b + 68
	ai = 0
	cg = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	s = Fn7829(m, ax, cf, cg)
	a = m.M
	if ai == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	if s != 0 {
		goto aE
	}
	af = e
	ag = 0
	ah = aR
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 47957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 29040
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+106331, b+16)
	a = m.M
	goto e
K:
	bj = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	bS = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, aO, bj)
	a = m.M
	if bS != 0 {
		e = bS
		goto F
	}
	bT = 100
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		af = bU
		ag = bj
		ah = bT
		goto c
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	af = bW
	ag = bj
	ah = bT
	goto c
C:
	if l2 != 0 {
		goto D
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 47957
	fB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, bi+96443, b)
	a = m.M
	goto e
au:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		fn = b + 64 | 4
		goto av
	}
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	if bP < 1 {
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if fz != 12 {
		goto K
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101]))) = bR
	at = *(*int32)(unsafe.Add(a, uint32(bQ+974100+bR<<2)+1768))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	fA = m.Env.PyObject_Init(m, at, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, at)
	a = m.M
	e = at
	goto F
ay:
	fN = m.Env.PyObject_GetItem(m, g, bZ)
	a = m.M
	o = fN
	goto az
L:
	h = c
	i = e
	j = bq
	k = 104
	l = 0
	goto a
m:
	if aa == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e3 {
		goto x
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	if e4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	h = ba
	i = e
	j = bb
	k = bd
	l = bc
	goto a
b:
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = u
	bb = w
	Z = x
	bc = y
	bd = z
	aa = A
	ab = B
	ac = C
	ad = D
	ae = E
	goto m
g:
	an = 0
	u = aH
	v = aI
	w = aJ
	x = an
	y = aK
	z = aL
	A = an
	B = an
	C = an
	D = an
	E = an
	goto b
aF:
	fZ = m.Env.PyUnicode_Equal(m, o, au)
	a = m.M
	av = base.B2i32(fZ != 0)
	goto l
k:
	b0 = 101
	F = m.Env.PyObject_RichCompare(m, o, au, int32(2))
	a = m.M
	if F != 0 {
		goto aG
	}
	bl = 0
	aH = bl
	aI = o
	aJ = bl
	aK = bl
	aL = b0
	goto g
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G25
	if bk == fR {
		goto k
	}
	fS = m.G27
	if bk != fS {
		goto aH
	}
	if o != au {
		goto k
	}
	av = 1
	goto l
aH:
	fT = m.G33
	if bk != fT {
		goto k
	}
	if o != au {
		goto aF
	}
	av = 1
	goto l
aG:
	fU = m.G26
	if F == fU {
		goto M
	}
	fV = m.G14
	if F == fV {
		goto M
	}
	fW = m.G5
	if F != fW {
		goto aI
	}
M:
	fX = m.G26
	bm = base.B2i32(F == fX)
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b3 = 0
	if b3 <= bm {
		av = bm
		goto l
	}
	b4 = 0
	aH = b3
	aI = o
	aJ = b4
	aK = b4
	aL = b0
	goto g
aI:
	fY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bm = fY
	goto aJ
d:
	eS = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		ao = c
		ap = eS
		aq = e
		ar = O
		as = P
		goto q
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT + 1
	ao = c
	ap = eU
	aq = e
	ar = O
	as = P
	goto q
aK:
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		O = n
		P = d
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		O = n
		P = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	O = n
	P = d
	goto d
A:
	bL = 0
	if a1 == bL {
		ba = a0
		bb = a2
		Z = a3
		bc = a4
		bd = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = bL
		goto m
	}
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = bL
	goto b
H:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
aL:
	cu = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bq = 0
	c = m.Env.PyObject_VectorcallMethod(m, gd, b+64, int32(-2147483646), bq)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if c != 0 {
		goto aM
	}
	af = e
	ag = bq
	ah = 103
	goto c
aB:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto aN
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, b9, f3)
	a = m.M
	if f4 == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	ca = Fn7833(m, bn)
	a = m.M
	if ca == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	G = ca
	goto I
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cc + 1
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	ax = bo
	cf = b + 64
	ai = bp
	cg = 2
	goto aD
aE:
	f8 = m.G26
	if s == f8 {
		goto Q
	}
	f9 = m.G14
	if s == f9 {
		goto Q
	}
	ga = m.G5
	if s != ga {
		goto aQ
	}
Q:
	gb = m.G26
	cn = base.B2i32(s == gb)
aR:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if cn == 0 {
		goto H
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		J = cq
		Q = e
		goto f
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	J = cs
	Q = e
	goto f
aQ:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aR
	}
	R = 0
	a0 = R
	a1 = s
	a2 = R
	a3 = R
	a4 = R
	a5 = 101
	a6 = cl
	a7 = R
	a8 = R
	a9 = R
	goto A
aM:
	cx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[97])))
	br = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[104])))
	gf = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, ge, br, gf)
	a = m.M
	if ay == 0 {
		goto aS
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cy {
		S = ay
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cy + 1
	S = ay
S:
	cB = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if cB != -1 {
		goto aT
	}
	cC = 0
	aH = c
	aI = S
	aJ = cC
	aK = cC
	aL = 104
	goto g
aS:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aU
	}
	gg = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cz, gh)
	a = m.M
	if gi == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cA = Fn7833(m, br)
	a = m.M
	if cA == 0 {
		goto L
	}
	S = cA
	goto S
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	if cB == 0 {
		cF = 0
		O = cF
		P = cF
		goto d
	}
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[105])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cH == 0 {
		goto aV
	}
	gl = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	d = gl
aW:
	aS = 0
	if d != 0 {
		goto aX
	}
	h = c
	i = e
	j = aS
	k = 105
	l = 0
	goto a
aV:
	gm = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	d = gm
	goto aW
aX:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[106])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107])))
	if cJ < 1 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if gn != 20 {
		goto U
	}
	cK = m.G1
	cL = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[107]))) = cL
	aj = *(*int32)(unsafe.Add(a, uint32(cK+974100+cL<<2)+1804))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 0
	fu = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(aj))) = fu
	gp = m.Env.PyObject_Init(m, aj, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	K = aj
aY:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
a0:
	gr = m.G2
	az = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	gt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[109])))
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[110])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[111])))
	gw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[112])))
	t = Fn7975(m, gs, gr+4484, gt, K, gu, gv, gw)
	a = m.M
	if t == 0 {
		aA = K
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto V
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(gy)
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	if gx == bs {
		goto a1
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[113])))
	gA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gB = m.G34
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gA == gz {
		goto a2
	}
	cV = 57901
a3:
	m.Env.PyErr_SetString(m, gC, cU+cV)
	a = m.M
	cZ = bs
a4:
	aH = c
	aI = t
	aJ = cZ
	aK = d
	aL = 106
	goto g
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	gF = m.G26
	if p == gF {
		goto X
	}
	gG = m.G14
	if p == gG {
		goto X
	}
	gH = m.G5
	if p != gH {
		goto a6
	}
X:
	gI = m.G26
	c3 = base.B2i32(p == gI)
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if c3 == 0 {
		goto a8
	}
	O = 0
	P = d
	goto d
a1:
	bt = 0
	gD = m.G5
	gE = Fn7851(m, t, gD, b+64, bt)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(bt)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p != 0 {
		goto a5
	}
	cZ = bt
	goto a4
B:
	aU = 106
	cW = m.G1
	Fn7830(m, cW+35358, aU, cW+2662)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	h = c
	i = e
	j = aS
	k = aU
	l = d
	goto a
U:
	gq = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	cM = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if cM != 0 {
		K = cM
		goto aY
	}
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		aA = cN
		goto B
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	aA = cP
	goto B
a2:
	cV = 57929
	goto a3
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if dv == 0 {
		goto a9
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto ba
	}
	h = c
	i = e
	j = dq
	k = 110
	l = d
	goto a
bb:
	bB = 106
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = c
	i = e
	j = aV
	k = bB
	l = d
	goto a
a6:
	aV = 0
	c2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c2 < aV {
		goto bb
	}
	c3 = c2
	goto a7
a8:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gK = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gJ != gK {
		goto bc
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 <= aW {
		goto ab
	}
	if aW <= c6>>1 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + 1
	gL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+aW<<2))) = aB
n:
	gP = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[114])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dd == 0 {
		goto be
	}
	gR = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	ak = gR
bf:
	if ak != 0 {
		goto bg
	}
	h = c
	i = e
	j = 0
	k = 108
	l = d
	goto a
bc:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c9 = 0
	aX = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483646), c9)
	a = m.M
	if aX != 0 {
		goto bh
	}
	h = c
	i = e
	j = c9
	k = 107
	l = d
	goto a
ab:
	c8 = 0
	gM = m.Env.PyList_Append(m, d, aB)
	a = m.M
	if c8 <= gM {
		goto n
	}
	h = c
	i = e
	j = c8
	k = 107
	l = d
	goto a
bh:
	da = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto n
be:
	gS = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	ak = gS
	goto bf
bg:
	de = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	gT = m.G5
	if ak == gT {
		O = 0
		P = d
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bu {
		bv = bu
		goto bi
	}
	dg = bu + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dg
	bv = dg
bi:
	gU = m.G20
	dh = 0
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gU)))
	if bw == aD {
		al = dh
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+172))
	if bx == 0 {
		goto bj
	}
	di = 1
	dj = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dj < di {
		al = di
		goto h
	}
	by = bx + 16
	bz = dj + -1
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	dl = base.B2i32(dk != aD)
	if dk == aD {
		al = dl
		goto h
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bk
	}
	al = dl
h:
	if 1073741823 < bv {
		goto ad
	}
	dn = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	if al == 0 {
		goto bl
	}
	O = 0
	P = d
	goto d
bj:
	bA = bw
bm:
	if bA == 0 {
		goto bn
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dm != aD {
		bA = dm
		goto bm
	}
	al = dh
	goto h
bn:
	gV = m.G23
	al = base.B2i32(aD != gV)
	goto h
bl:
	gW = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[116])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dp == 0 {
		goto bo
	}
	gY = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	q = gY
bp:
	dq = 0
	if q != 0 {
		goto bq
	}
	h = c
	i = e
	j = dq
	k = 111
	l = d
	goto a
bo:
	gZ = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	q = gZ
	goto bp
bq:
	g0 = m.G26
	if q == g0 {
		goto ae
	}
	g1 = m.G14
	if q == g1 {
		goto ae
	}
	g2 = m.G5
	if q != g2 {
		goto br
	}
ae:
	g3 = m.G26
	dv = base.B2i32(q == g3)
	goto Z
br:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dr <= ds {
		dv = ds
		goto Z
	}
	aE = 0
	a0 = c
	a1 = q
	a2 = aE
	a3 = aE
	a4 = d
	a5 = 111
	a6 = dr
	a7 = aE
	a8 = aE
	a9 = aE
	goto A
i:
	hb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[114])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dI == 0 {
		goto bs
	}
	hd = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	f = hd
bt:
	if f != 0 {
		goto bu
	}
	h = c
	i = e
	j = n
	k = 114
	l = d
	goto a
a9:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		n = dE
		goto i
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	n = dG
	goto i
ba:
	g4 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[116])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dz == 0 {
		goto bv
	}
	g6 = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	U = g6
bw:
	dA = 110
	if U != 0 {
		goto bx
	}
	aH = c
	aI = T
	aJ = 0
	aK = d
	aL = dA
	goto g
bv:
	g7 = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	U = g7
	goto bw
bx:
	dB = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[117])))
	ha = m.Env.PyDict_SetItem(m, T, g9, U)
	a = m.M
	if !(dB <= ha) {
		aF = 0
		u = c
		v = T
		w = dB
		x = aF
		y = d
		z = dA
		A = U
		B = aF
		C = aF
		D = aF
		E = aF
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(dC <= 1073741823) {
		n = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		n = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = T
	goto i
bs:
	he = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	f = he
	goto bt
bu:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ + 1
by:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hf = m.G9
	hg = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[95])))
	if dK == hf {
		goto bz
	}
	hh = m.G10
	if dK != hh {
		goto bA
	}
bz:
	hi = Fn7973(m, g, dL)
	a = m.M
	V = hi
bB:
	if V != 0 {
		goto bC
	}
	aY = 0
	dP = aY
	dQ = aY
	dR = aY
	dS = aY
bD:
	u = c
	v = f
	w = n
	x = dP
	y = d
	z = 117
	A = f
	B = 0
	C = dQ
	D = dR
	E = dS
	goto b
bA:
	hj = m.Env.PyObject_GetItem(m, g, dL)
	a = m.M
	V = hj
	goto bB
bE:
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	if dN == 0 {
		goto bF
	}
	dV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[118])))
	dW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= dW {
		r = bC
		goto ag
	}
	dZ = dW
	d0 = dV + 974524
	d1 = bC
bG:
	*(*int32)(unsafe.Add(a, uint32(d1))) = dZ + 1
	hm = *(*int32)(unsafe.Add(a, uint32(d0)))
	r = hm
ag:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[119])))
	L = Fn7822(m, ho)
	a = m.M
	if L != 0 {
		goto bH
	}
	ea = 0
bI:
	bI = 0
	u = c
	v = f
	w = n
	x = bI
	y = d
	z = 119
	A = f
	B = r
	C = bI
	D = bI
	E = ea
	goto b
bC:
	dM = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[96])))
	dN = Fn7967(m, V, hl)
	a = m.M
	if dM <= dN {
		goto bE
	}
	dO = 0
	dP = V
	dQ = dO
	dR = dO
	dS = dM
	goto bD
bF:
	dX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[120])))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		r = bD
		goto ag
	}
	dZ = dY
	d0 = dX + 974576
	d1 = bD
	goto bG
bJ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[121])))
	N = Fn7822(m, hs)
	a = m.M
	if N != 0 {
		goto bK
	}
	ed = 0
bL:
	u = c
	v = f
	w = n
	x = H
	y = d
	z = 120
	A = f
	B = r
	C = 0
	D = ed
	E = bH
	goto b
bH:
	hp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hq = m.G32
	if hp == hq {
		goto bM
	}
	aG = L
	d6 = b + 68
	d7 = -2147483648
	bG = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	H = Fn7829(m, aG, d6, d7)
	a = m.M
	Fn7806(m, bG)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bH = 0
	if H != 0 {
		goto bJ
	}
	ea = bH
	goto bI
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d2 + 1
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3 + 1
bP:
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	aG = bE
	d6 = b + 64
	d7 = 1
	bG = bF
	goto bN
bQ:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G9
	hy = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[95])))
	if eg == hx {
		goto bR
	}
	hz = m.G10
	if eg != hz {
		goto bS
	}
bR:
	hA = Fn7973(m, g, eh)
	a = m.M
	W = hA
bT:
	ei = 123
	if W != 0 {
		goto bU
	}
	u = c
	v = f
	w = n
	x = H
	y = d
	z = ei
	A = f
	B = r
	C = I
	D = 0
	E = bH
	goto b
bK:
	ht = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[122])))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ec == 0 {
		goto bV
	}
	hv = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, N, eb)
	a = m.M
	I = hv
bW:
	if I != 0 {
		goto bQ
	}
	ed = N
	goto bL
bV:
	hw = m.Env.PyObject_GetAttr(m, N, eb)
	a = m.M
	I = hw
	goto bW
bS:
	hB = m.Env.PyObject_GetItem(m, g, eh)
	a = m.M
	W = hB
	goto bT
bU:
	ej = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[96])))
	ek = Fn7967(m, W, hD)
	a = m.M
	if !(ej <= ek) {
		u = c
		v = f
		w = n
		x = H
		y = d
		z = ei
		A = f
		B = r
		C = I
		D = ej
		E = W
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto ak
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if ek == 0 {
		goto bX
	}
	en = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[123])))
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= eo {
		X = bJ
		goto al
	}
	er = en + 974476
	es = eo
	et = bJ
bY:
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	hE = *(*int32)(unsafe.Add(a, uint32(er)))
	X = hE
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	hF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	eu = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hG
	Y = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[124])))
	if Y != 0 {
		goto bZ
	}
	eK = f
	eL = H
	eM = f
	eN = r
	eO = I
	eP = X
b0:
	a0 = c
	a1 = eK
	a2 = n
	a3 = eL
	a4 = d
	a5 = 114
	a6 = eM
	a7 = eN
	a8 = eO
	a9 = eP
	goto A
bX:
	ep = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[125])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eq {
		X = bK
		goto al
	}
	er = ep + 974480
	es = eq
	et = bK
	goto bY
bZ:
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev + 1
b1:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[126])))
	aZ = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), Y)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	if aZ != 0 {
		goto aK
	}
	am = 0
	eK = am
	eL = am
	eM = am
	eN = am
	eO = am
	eP = am
	goto b0
}
func Fn8545(m *base.Module) int32 {
	a := m.M
	var bf, b, ai, c, L, bg, bh, bi, bj, aj, N, bk, bl, bm, bn, ak int32
	var z, bo, bp, bq, br, bs, al, A, bt, bu, bv, bw, bx, am, p, by int32
	var bz, bA, bB, bC, bD, bE, bF, an, l, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ao, k, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ap int32
	var g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, B int32
	var cd, ce, cf, cg, ch, ar, C, ci, cj, ck, cl, cm, as, u, cn, co int32
	var cp, cq, cr, cs, at, s, ct, cu, cv, cw, cx, cy, cz, au, O, cA int32
	var cB, cC, cD, av, P, cE, cF, cG, cH, aw, f, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, Q, cW, cX, cY, cZ, ay int32
	var R, c0, c1, c2, c3, az, S, c4, c5, c6, c7, aA, T, c8, c9, da int32
	var db, aB, e, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, aC, d, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, af, d1, d2, d3, aD, v, d4, d5 int32
	var d6, d7, d8, d9, aE, q, ea, eb, ec, aF, aG, ed, ee, ef, aH, h int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, aI, i, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aJ, n, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, aK, j, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, aL, D, e0, e1, e2, e3, e4, aM, r, e5, e6, e7 int32
	var e8, e9, fa, fb, aN, w, fc, fd, fe, ff, fg, aO, t, fh, fi, fj int32
	var fk, fl, fm, fn, aP, x, fo, fp, fq, fr, fs, ft, aQ, U, fu, fv int32
	var fw, fx, aR, V, fy, fz, fA, fB, aS, W, fC, fD, fE, fF, aT, E int32
	var fG, fH, fI, fJ, fK, aU, X, fL, fM, fN, fO, aV, Y, fP, fQ, fR int32
	var fS, aW, Z, fT, fU, fV, fW, aX, o, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, aY, aa, f6, f7, f8, f9, aZ, F, ga, gb, gc, gd, ge, a0 int32
	var y, gf, gg, gh, gi, gj, gk, a1, G, gl, gm, gn, gp, gq, a2, H int32
	var gr, gs, gt, gu, gv, a3, I, gw, gx, gy, gz, gA, a4, J, gB, gC int32
	var gD, gE, gF, a5, ab, gG, gH, gI, gJ, a6, ac, gK, gL, gM, gN, a7 int32
	var ad, gO, gP, gQ, gR, a8, K, gS, gT, gU, gV, gW, a9, ba, bb, ag int32
	var bc, ah, bd, be, ae int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ int64
	bf = m.G0
	b = bf - 576
	m.G0 = b
	ai = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ae = ai
		goto b
	}
	L = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bg
	gX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gX
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[129])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	aj = Fn8570(m, b+408, b+416, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132]))) = aj
	if aj == 0 {
		goto a
	}
	N = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	bl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	ak = Fn8570(m, b+400, b+416, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bp
	gZ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	al = Fn8570(m, b+392, b+416, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[141]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bu
	g0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	am = Fn8570(m, b+384, b+416, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bC
	g1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	an = Fn8570(m, b+376, b+416, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154]))) = an
	if an == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	g2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	ao = Fn8570(m, b+368, b+416, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = ao
	if ao == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = g3
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	g4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g4
	ap = Fn8570(m, b+360, b+416, bZ, bY, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b9
	g5 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g5
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	aq = Fn8570(m, b+352, b+416, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ce
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g6
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[187])))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[188])))
	ar = Fn8570(m, b+344, b+416, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cj
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	ck = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[192])))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	as = Fn8570(m, b+336, b+416, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cp
	g8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g8
	cq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	at = Fn8570(m, b+328, b+416, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200]))) = at
	if at == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g9
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	au = Fn8570(m, b+320, b+416, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[205]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cA
	ha = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[208])))
	av = Fn8570(m, b+312, b+416, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[209]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hb
	cF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[211])))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[212])))
	aw = Fn8570(m, b+304, b+416, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[213]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cS
	hc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hc
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	ax = Fn8570(m, b+296, b+416, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = ax
	if ax == 0 {
		goto a
	}
	Q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cW
	hd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hd
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	ay = Fn8570(m, b+288, b+416, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[227]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c0
	he = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = he
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[226])))
	az = Fn8570(m, b+280, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[229]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	hf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hf
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231])))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[232])))
	aA = Fn8570(m, b+272, b+416, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[233]))) = aA
	if aA == 0 {
		goto a
	}
	T = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c8
	hg = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hg
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235])))
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236])))
	aB = Fn8570(m, b+264, b+416, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[237]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dp
	hh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	aC = Fn8570(m, b+256, b+416, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d0
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = af
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	hi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hi
	aD = Fn8570(m, b+248, b+416, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274]))) = aD
	if aD == 0 {
		goto a
	}
	v = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = d6
	hj = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[277])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	aE = Fn8570(m, b+240, b+416, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279]))) = aE
	if aE == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ec
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aG
	hk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hk
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	aH = Fn8570(m, b+232, b+416, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[286]))) = aH
	if aH == 0 {
		goto a
	}
	h = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	hl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hl
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	aI = Fn8570(m, b+224, b+416, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297]))) = aI
	if aI == 0 {
		goto a
	}
	i = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eC
	hm = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hm
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	aJ = Fn8570(m, b+216, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	hn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hn
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[302])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	ho = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	aK = Fn8570(m, b+208, b+416, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305]))) = aK
	if aK == 0 {
		goto a
	}
	j = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eU
	hp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hp
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eW
	hq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hq
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	aL = Fn8570(m, b+200, b+416, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309]))) = aL
	if aL == 0 {
		goto a
	}
	D = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e1
	hr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hr
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[311])))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[312])))
	aM = Fn8570(m, b+192, b+416, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[313]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	hs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hs
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e8
	ht = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	fa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[317])))
	fb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[318])))
	aN = Fn8570(m, b+184, b+416, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[319]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	hu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[321])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[322])))
	aO = Fn8570(m, b+176, b+416, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fk
	hw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[327])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[328])))
	aP = Fn8570(m, b+168, b+416, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fq
	hx = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hx
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[331])))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[332])))
	aQ = Fn8570(m, b+160, b+416, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[333]))) = aQ
	if aQ == 0 {
		goto a
	}
	U = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	hy = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hy
	fv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	fw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[335])))
	fx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[336])))
	aR = Fn8570(m, b+152, b+416, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[337]))) = aR
	if aR == 0 {
		goto a
	}
	V = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fy
	hz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hz
	fz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[339])))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[340])))
	aS = Fn8570(m, b+144, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[341]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	hA = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hA
	fD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	fE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[343])))
	fF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[344])))
	aT = Fn8570(m, b+136, b+416, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[345]))) = aT
	if aT == 0 {
		goto a
	}
	E = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	hB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[348])))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[349])))
	aU = Fn8570(m, b+128, b+416, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[350]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fL
	hC = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hC
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[352])))
	fO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[353])))
	aV = Fn8570(m, b+120, b+416, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[354]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fP
	hD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[356])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[357])))
	aW = Fn8570(m, b+112, b+416, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[358]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fT
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hE
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[129])))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[360])))
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[361])))
	aX = Fn8570(m, b+104, b+416, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[362]))) = aX
	if aX == 0 {
		goto a
	}
	o = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f2
	hF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368])))
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[369])))
	aY = Fn8570(m, b+96, b+416, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f6
	hG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[372])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[373])))
	aZ = Fn8570(m, b+88, b+416, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[374]))) = aZ
	if aZ == 0 {
		goto a
	}
	F = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gb
	hH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hH
	gc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[376])))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[377])))
	a0 = Fn8570(m, b+80, b+416, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[378]))) = a0
	if a0 == 0 {
		goto a
	}
	y = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gh
	hI = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	gi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382])))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[383])))
	a1 = Fn8570(m, b+72, b+416, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[384]))) = a1
	if a1 == 0 {
		goto a
	}
	G = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gm
	hJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hJ
	gn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[386])))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[387])))
	a2 = Fn8570(m, b+64, b+416, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[388]))) = a2
	if a2 == 0 {
		goto a
	}
	H = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gs
	hK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hK
	gt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[390])))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[387])))
	a3 = Fn8570(m, b+56, b+416, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[391]))) = a3
	if a3 == 0 {
		goto a
	}
	I = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gx
	hL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hL
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[393])))
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[387])))
	a4 = Fn8570(m, b+48, b+416, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[394]))) = a4
	if a4 == 0 {
		goto a
	}
	J = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gC
	hM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	gE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[396])))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[387])))
	a5 = Fn8570(m, b+40, b+416, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[397]))) = a5
	if a5 == 0 {
		goto a
	}
	ab = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gG
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[129])))
	gI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[399])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[400])))
	a6 = Fn8570(m, b+32, b+416, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[401]))) = a6
	if a6 == 0 {
		goto a
	}
	ac = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gK
	hO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[129])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[403])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[404])))
	a7 = Fn8570(m, b+24, b+416, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[405]))) = a7
	if a7 == 0 {
		goto a
	}
	ad = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gO
	hP = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hP
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[129])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[407])))
	gR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[408])))
	a8 = Fn8570(m, b+16, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[409]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gT
	hQ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	gU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[412])))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[408])))
	a9 = Fn8570(m, b+8, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[413]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		ae = 0
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ag = 0
	if bb == ag {
		be = ag
		goto c
	}
	ae = ag
b:
	m.G0 = b + 576
	return ae
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = be
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		ae = ai
		goto b
	}
	ah = -1
	bd = bc + ah
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		ae = ah
		goto b
	}
	be = ah
	goto c
}
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, f6, b, cc, cd, g, ce, f7, bw, bx, cf, by, cg, ch, ci, f8 int32
	var cj, f9, ck, bz, bA, cl, ga, cm, cn, bB, aa, ab, gb, gc, gd, ge int32
	var co, bC, cp, bD, cq, a3, gf, gg, gh, h, cr, w, cs, gi, ct, gj int32
	var cu, gk, gl, T, cv, gm, bE, gn, aA, cw, cx, gp, gq, gr, cy, U int32
	var cz, cA, cB, cC, cD, cE, cF, gs, gt, C, gu, gv, bF, bG, cG, cH int32
	var cI, cJ, aB, cK, bH, cL, cM, aC, cN, cO, a4, cP, cQ, ac, cR, aD int32
	var gw, gx, gy, cS, cT, gz, gA, cU, cV, cW, cX, cY, cZ, e, c0, gB int32
	var bI, gC, aE, c1, c2, gD, gE, gF, c3, x, gG, gH, bJ, bK, c4, c5 int32
	var c6, c7, aF, c8, ad, c9, da, s, db, dc, dd, de, aG, gI, gJ, gK int32
	var gL, df, dg, dh, di, dj, gM, dk, a5, gN, gO, gP, dl, ae, gQ, gR int32
	var aH, af, dm, dn, bL, gS, gT, aI, do, dp, dq, a6, dr, ds, V, dt int32
	var d, du, dv, gU, bM, dw, gV, gW, a7, dx, gX, gY, dy, dz, dA, dB int32
	var dC, a8, dD, dE, dF, dG, dH, gZ, dI, bN, i, a9, dJ, j, bO, k int32
	var bP, c, bQ, W, bR, g0, g1, dK, g2, bS, dL, bT, dM, dN, bU, bV int32
	var dO, dP, g3, g4, g5, dQ, dR, dS, dT, g6, g7, ag, g8, g9, ah, ba int32
	var bb, dU, dV, dW, dX, dY, ha, hb, bc, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, f, d7, d8, d9, ea, eb, ec, ed, hc, hd, ai, bW, ee, ef, eg int32
	var he, hf, hg, hh, hi, hj, hk, hl, eh, ei, hm, aj, bd, t, ej, ek int32
	var D, hn, ho, hp, el, em, hq, hr, ak, en, eo, hs, ep, eq, er, ht int32
	var hu, es, et, X, al, eu, ev, ew, hv, ex, ey, ez, eA, eB, hw, bX int32
	var hx, aJ, eC, eD, hy, hz, hA, eE, u, eF, eG, eH, eI, hB, hC, hD int32
	var hE, Y, bY, hF, hG, bZ, b0, eJ, eK, eL, eM, eN, aK, am, eO, eP int32
	var v, eQ, eR, eS, eT, eU, eV, aL, hH, hI, hJ, hK, eW, eX, eY, eZ int32
	var e0, e1, b1, Z, hL, be, hM, hN, hO, e2, an, e3, e4, hP, hQ, aM int32
	var e5, e6, b2, hR, hS, aN, e7, e8, bf, ao, e9, fa, aO, aP, E, F int32
	var G, fb, b3, y, z, A, fc, fd, fe, ff, fg, fh, fi, fj, fk, ap int32
	var bg, bh, bi, bj, bk, bl, bm, fl, fm, aQ, aR, aS, aT, aU, aV, aW int32
	var H, I, J, K, L, B, N, O, P, Q, R, S, fn, fo, bn, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aq, ar, as, at, au, av int32
	var aw, ax, ay, fA, fB, fC, fD, fE, fF, b4, b5, b6, b7, b8, b9, ca int32
	var l, n, o, p, q, r, fG, az, bo, aX, aY, aZ, bp, bq, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, br, fR, fS, bs, fT, fU, fV, fW int32
	var a0, bt, hT, hU, hV, bu, fX, fY, bv, fZ, f0, f1, f2, f3, a1, a2 int32
	var hW, hX, hY, f4, f5 int64
	var hZ float64
	_, _ = gh, hV
	cb = 0
	f6 = m.G0
	b = f6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = 2
	if cc < l2 {
		goto aH
	}
	cd = cc
aI:
	g = m.Env.PyTuple_FromArray(m, l1+8, cd+-2)
	a = m.M
	if g == 0 {
		a1 = b
		a2 = cb
		goto h
	}
	ce = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	hW = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	if l3 == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto F
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
aK:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cg + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
aJ:
	ch = 2
	if l2 < ch {
		goto aN
	}
	ci = ch
aO:
	f8 = m.G1
	cj = 0
	f9 = Fn10114(m, l3, l1+l2<<2, b+56, 0, b+72, ci, bw, f8+43749, cj)
	a = m.M
	if f9 < cj {
		goto F
	}
	if 1 < l2 {
		goto i
	}
	ck = (2 - l2) & 3
	if ck == 0 {
		bB = l2
		goto aP
	}
	bz = b + 72 + l2<<2
	bA = l2
	cl = ck
aQ:
	ga = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ga == 0 {
		a0 = bA
		goto j
	}
	cm = bA + 1
	cn = cl + -1
	if cn != 0 {
		bz = bz + 4
		bA = cm
		cl = cn
		goto aQ
	}
	bB = cm
aP:
	if uint32(l2+1) < 3 {
		goto i
	}
	aa = b + 72 + bB<<2
	ab = bB
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gb == 0 {
		a0 = ab
		goto j
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gc != 0 {
		goto aS
	}
	a0 = ab + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 43749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 29040
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bt+106331, b+32)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bu == 0 {
		goto k
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fX {
		goto k
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fY
	if fY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	f3 = m.G1
	Fn10013(m, f3+43722, 1354, f3+1036)
	a = m.M
	a1 = b
	a2 = cb
h:
	m.G0 = a1 + 80
	return a2
aH:
	cd = l2
	goto aI
aT:
	a0 = ab + 2
	goto j
aU:
	a0 = ab + 3
	goto j
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cr + 1
aV:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
aW:
	gi = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[416])))
	gj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cu == 0 {
		goto aX
	}
	gk = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, w, ct)
	a = m.M
	T = gk
aY:
	if T != 0 {
		goto aZ
	}
	y = 0
	z = h
	A = 1359
b:
	fc = 0
	fd = y
	fe = z
	ff = A
a0:
	l = fc
	n = 0
	o = fd
	p = fe
	q = ff
	r = g
a:
	fG = m.G1
	Fn10013(m, fG+43722, q, fG+1036)
	a = m.M
	az = b
	bo = 0
	aX = l
	aY = n
	aZ = o
	bp = p
	bq = r
a1:
	fH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	if aY == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	if aX == 0 {
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fL {
		goto q
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fM
	if fM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aZ == 0 {
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
I:
	br = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if br == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if bs == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= fV {
		a1 = az
		a2 = bo
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		a1 = az
		a2 = bo
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a1 = az
	a2 = bo
	goto h
E:
	if l2 < 2 {
		goto a2
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto i
aN:
	ci = l2
	goto aO
aS:
	gd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if gd == 0 {
		goto aT
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if ge == 0 {
		goto aU
	}
	co = ab + 4
	if co != 2 {
		aa = aa + 16
		ab = co
		goto aR
	}
	goto i
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 43749
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 29040
	gf = m.G16
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, a3+106331, b)
	a = m.M
	goto k
aX:
	gl = m.Env.PyObject_GetAttr(m, w, ct)
	a = m.M
	T = gl
	goto aY
u:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = b4
	n = b5
	o = b6
	p = b7
	q = b8
	r = ca
	goto a
v:
	if aw == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if aq == 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto x
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	if ax == 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	b4 = ar
	b5 = as
	b6 = at
	b7 = au
	b8 = av
	b9 = ax
	ca = ay
	goto u
J:
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fy {
		goto K
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fz
	if fz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
K:
	aq = fp
	ar = fr
	as = fq
	at = fw
	au = fs
	av = ft
	aw = fu
	ax = fx
	ay = fv
	goto v
c:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fn {
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fo
	if fo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if I == 0 {
		aq = J
		ar = L
		as = K
		at = R
		au = N
		av = O
		aw = P
		ax = S
		ay = Q
		goto v
	}
	bn = I
	fp = J
	fq = K
	fr = L
	fs = N
	ft = O
	fu = P
	fv = Q
	fw = R
	fx = S
	goto J
l:
	H = 0
	if aR == H {
		aq = H
		ar = aQ
		as = aS
		at = H
		au = aT
		av = aU
		aw = aV
		ax = H
		ay = aW
		goto v
	}
	I = H
	J = H
	K = aS
	L = aQ
	B = aR
	N = aT
	O = aU
	P = aV
	Q = aW
	R = H
	S = H
	goto c
m:
	fl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	aQ = bh
	aR = bi
	aS = bg
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	goto l
N:
	fk = 0
	ap = T
	bg = fk
	bh = fk
	bi = fh
	bj = h
	bk = fi
	bl = fj
	bm = g
	goto m
O:
	fg = 0
	fh = fg
	fi = 1359
	fj = fg
	goto N
aZ:
	cv = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[417])))
	bE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[418])))
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bE, gn)
	a = m.M
	if aA == 0 {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		U = aA
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
	U = aA
P:
	cz = 0
	cA = Fn10150(m, T, U)
	a = m.M
	if cz <= cA {
		goto a6
	}
	fh = U
	fi = 1359
	fj = cz
	goto N
a5:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a7
	}
	gp = m.G20
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cx, gq)
	a = m.M
	if gr == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cy = Fn10016(m, bE)
	a = m.M
	if cy == 0 {
		goto O
	}
	U = cy
	goto P
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if cA == 0 {
		goto a8
	}
	cF = 1360
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[419])))
	C = Fn9994(m, gt)
	a = m.M
	if C == 0 {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gv = m.G32
	if gu == gv {
		goto a9
	}
	aB = C
	cK = b + 60
	bH = 0
	cL = -2147483648
ba:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	aC = Fn9997(m, aB, cK, cL, cM)
	a = m.M
	Fn9980(m, bH)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto T
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	if cO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if aC == 0 {
		goto S
	}
	a4 = 0
	Fn10050(m, aC, a4, a4, a4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cP {
		y = a4
		z = h
		A = cF
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cQ
	ac = 0
	cR = 1360
	if cQ != 0 {
		l = ac
		n = ac
		o = ac
		p = h
		q = cR
		r = g
		goto a
	}
	b4 = ac
	b5 = ac
	b6 = ac
	b7 = h
	b8 = cR
	b9 = aC
	ca = g
	goto u
S:
	y = 0
	z = h
	A = cF
	goto b
a8:
	aD = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[420])))
	gy = m.Env.PyObject_HasAttrWithError(m, h, gx)
	a = m.M
	switch gy + 1 {
	case 0:
		l = aD
		n = aD
		o = aD
		p = h
		q = 1362
		r = g
		goto a
	case 1:
		e = h
		goto U
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cS + 1
bb:
	cT = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cU = 0
	cV = m.Env.PyObject_VectorcallMethod(m, gA, b+56, int32(-2147483646), cU)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if cV != 0 {
		goto bc
	}
	fc = cU
	fd = 0
	fe = h
	ff = 1363
	goto a0
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cG + 1
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cH + 1
be:
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aB = bF
	cK = b + 56
	bH = bG
	cL = 1
	goto ba
U:
	c0 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[417])))
	bI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[422])))
	gC = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bI, gC)
	a = m.M
	if aE == 0 {
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		x = aE
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1 + 1
	x = aE
X:
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gH = m.G32
	if gG == gH {
		goto bg
	}
	aF = x
	c8 = b + 60
	ad = 0
	c9 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	da = 0
	s = Fn9997(m, aF, c8, c9, da)
	a = m.M
	if ad == da {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	aG = 0
	if s == aG {
		b3 = aG
		goto z
	}
	gI = m.G26
	if s == gI {
		goto Z
	}
	gJ = m.G14
	if s == gJ {
		goto Z
	}
	gK = m.G5
	if s != gK {
		goto bi
	}
Z:
	gL = m.G26
	dh = base.B2i32(s == gL)
bj:
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dh != 0 {
		goto bk
	}
	gM = m.G1
	dk = 1366
	a5 = m.Env.PyObject_Repr(m, e)
	a = m.M
	if a5 == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[423])))
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gP = m.G33
	if gO == gP {
		ae = a5
		goto bl
	}
	dl = Fn10116(m, a5, gN)
	a = m.M
	if dl == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	ae = dl
bl:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[424])))
	aH = m.Env.PyUnicode_Concat(m, gR, ae)
	a = m.M
	if aH != 0 {
		goto bm
	}
	af = 0
	bn = ae
	fp = af
	fq = af
	fr = af
	fs = e
	ft = 1366
	fu = af
	fv = g
	fw = af
	fx = af
	goto J
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	e = cV
	goto U
z:
	y = b3
	z = e
	A = 1365
	goto b
bf:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bn
	}
	gD = m.G20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c2, gE)
	a = m.M
	if gF == 0 {
		b3 = aD
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c3 = Fn10016(m, bI)
	a = m.M
	if c3 == 0 {
		b3 = aD
		goto z
	}
	x = c3
	goto X
bg:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c4 + 1
bo:
	c5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c5 + 1
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aF = bJ
	c8 = b + 56
	ad = bK
	c9 = 2
	goto bh
A:
	dJ = 0
	bO = dJ
	bP = dJ
	bQ = a7
	bR = bN
	j = bO
	k = bP
	c = bQ
	W = bR
bq:
	if a9 != 0 {
		goto br
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g1 = m.G11
	dK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g0 != g1 {
		goto bs
	}
	if dK <= W {
		goto n
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g2+W<<2)))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dL < 1073741824 {
		dN = dL
		bU = bS
		goto ad
	}
	bV = bS
ae:
	f = bV
	d7 = W + 1
bt:
	if k == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bu:
	if j == 0 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G27
	hd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[425])))
	if ed != hc {
		goto bv
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW&1 == 0 {
		goto bw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		t = ai
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ee + 1
	t = ai
af:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	D = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[420])))
	hp = m.Env.PyObject_HasAttrWithError(m, f, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		I = D
		J = D
		K = c
		L = f
		B = t
		N = e
		O = 1370
		P = i
		Q = d
		R = D
		S = D
		goto c
	case 1:
		goto bx
	default:
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = el + 1
by:
	em = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = m.Env.PyObject_VectorcallMethod(m, hr, b+56, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	if ak != 0 {
		goto bz
	}
	E = 0
	F = 1371
	G = D
d:
	fb = 0
	I = fb
	J = E
	K = c
	L = f
	B = t
	N = e
	O = F
	P = i
	Q = d
	R = fb
	S = G
	goto c
bA:
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gZ)+112))
	if dI != 0 {
		bN = -1
		i = a8
		a9 = dI
		goto A
	}
	aQ = 0
	aR = a7
	aS = dC
	aT = e
	aU = dB
	aV = a8
	aW = d
	goto l
ai:
	dH = 0
	aQ = dH
	aR = dD
	aS = dE
	aT = e
	aU = dF
	aV = dH
	aW = dG
	goto l
bi:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if df <= dg {
		dh = dg
		goto bj
	}
	dD = s
	dE = df
	dF = 1365
	dG = g
	goto ai
bk:
	d = m.Env.PySequence_List(m, g)
	a = m.M
	if d != 0 {
		goto bB
	}
	y = aG
	z = e
	A = 1368
	goto b
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto aj
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	gS = m.G34
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aI = Fn9997(m, gT, b+60, -2147483647, bL)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	dq = 1366
	if aI == 0 {
		y = bL
		z = e
		A = dq
		goto b
	}
	a6 = 0
	Fn10050(m, aI, a6, a6, a6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		y = a6
		z = e
		A = dq
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ds
	V = 0
	dt = 1366
	if ds == V {
		b4 = V
		b5 = V
		b6 = V
		b7 = e
		b8 = dt
		b9 = aI
		ca = g
		goto u
	}
	l = V
	n = V
	o = V
	p = e
	q = dt
	r = g
	goto a
bB:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[427])))
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dw {
		a7 = bM
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw + 1
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[427])))
	a7 = gW
bC:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G11
	if dx == gX {
		goto bD
	}
	gY = m.G13
	if dx != gY {
		goto bE
	}
bD:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		bN = dy
		i = d
		a9 = dy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
	dA = 0
	bN = dA
	i = d
	a9 = dA
	goto A
bE:
	dB = 1369
	dC = 0
	a8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if a8 != 0 {
		goto bA
	}
	dD = a7
	dE = dC
	dF = dB
	dG = d
	goto ai
am:
	E = 0
	F = 1375
	G = D
	goto d
f:
	E = aO
	F = aP
	G = 0
	goto d
bF:
	b1 = 1376
	Z = Fn10252(m, d, c)
	a = m.M
	if Z == 0 {
		aO = aL
		aP = b1
		goto f
	}
	hL = m.G1
	be = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if be == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[423])))
	hN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hO = m.G33
	if hN == hO {
		an = be
		goto bG
	}
	e2 = Fn10116(m, be, hM)
	a = m.M
	if e2 == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	an = e2
bG:
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e4
	if e4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[428])))
	aM = m.Env.PyUnicode_Concat(m, hQ, an)
	a = m.M
	if aM != 0 {
		goto bH
	}
	ap = an
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1376
	bl = i
	bm = d
	goto m
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[429])))
	ag = m.Env.PyBytes_Join(m, g7, d)
	a = m.M
	if ag != 0 {
		goto bI
	}
	l = k
	n = j
	o = 0
	p = e
	q = 1378
	r = d
	goto a
br:
	dO = m.T0[a9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dO != 0 {
		f = dO
		d7 = W
		goto bt
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = Fn10041(m, dP, g4)
	a = m.M
	if g5 != 0 {
		goto bJ
	}
	aQ = k
	aR = c
	aS = j
	aT = e
	aU = 1369
	aV = i
	aW = d
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
	bV = bU
	goto ae
bs:
	if dK <= W {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i+16+W<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		bV = bT
		goto ae
	}
	dN = dM
	bU = bT
	goto ad
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bI:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[430])))
	ah = m.Env.PyNumber_Add(m, e, g9)
	a = m.M
	if ah == 0 {
		l = k
		n = j
		o = ag
		p = e
		q = 1379
		r = d
		goto a
	}
	ba = m.Env.PyNumber_Add(m, ah, ag)
	a = m.M
	if ba == 0 {
		bb = 0
		I = bb
		J = bb
		K = j
		L = k
		B = ah
		N = e
		O = 1379
		P = bb
		Q = d
		R = ag
		S = bb
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bc = m.Env.PyObject_VectorcallMethod(m, hb, b+56, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	if bc == 0 {
		l = k
		n = j
		o = ag
		p = ba
		q = 1380
		r = d
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		d6 = d3
		goto bL
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	d6 = d5
bL:
	az = b
	bo = d6
	aX = k
	aY = j
	aZ = ag
	bp = ba
	bq = d
	goto a1
g:
	if aj != 0 {
		t = aj
		goto af
	}
	bd = 0
	I = bd
	J = bd
	K = c
	L = f
	B = c
	N = e
	O = 1369
	P = i
	Q = d
	R = bd
	S = bd
	goto c
bM:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ef != 0 {
		goto bN
	}
	ei = eh
bO:
	hm = m.Env.PyLong_FromLong(m, ei+1)
	a = m.M
	aj = hm
	goto g
bv:
	hj = m.G25
	if ed != hj {
		goto bP
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_add(hZ, float64(1)))
	a = m.M
	aj = hk
	goto g
bw:
	ef = bW & 2
	eg = int32(uint32(bW) >> 3)
	if eg == 1 {
		goto bM
	}
	if eg != 2 {
		goto bQ
	}
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f4 = hX<<30 | hY
	if ef != 0 {
		goto bR
	}
	f5 = f4
bS:
	he = m.Env.PyLong_FromLongLong(m, f5+1)
	a = m.M
	aj = he
	goto g
bQ:
	hf = m.G27
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	aj = hi
	goto g
bR:
	f5 = 0 - f4
	goto bS
bP:
	hl = m.Env.PyNumber_Add(m, c, ai)
	a = m.M
	aj = hl
	goto g
bN:
	ei = 0 - eh
	goto bO
e:
	eB = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[417])))
	bX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[432])))
	hx = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bX, hx)
	a = m.M
	if aJ == 0 {
		goto bT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		u = aJ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eC + 1
	u = aJ
au:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(eF)+56))
	if eH == 0 {
		goto av
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto av
	}
	hB = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	Y = hB
aw:
	bY = 1375
	if Y == 0 {
		E = u
		F = bY
		G = D
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hG = m.G32
	if hF == hG {
		goto bU
	}
	eN = -2147483647
	aK = u
	am = 0
	eO = b + 60
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	eP = 0
	v = Fn9997(m, aK, eO, eN, eP)
	a = m.M
	if am == eP {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	aL = 0
	if v == aL {
		aO = aL
		aP = bY
		goto f
	}
	hH = m.G26
	if v == hH {
		goto az
	}
	hI = m.G14
	if v == hI {
		goto az
	}
	hJ = m.G5
	if v != hJ {
		goto bW
	}
az:
	hK = m.G26
	eZ = base.B2i32(v == hK)
bX:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	if eZ == 0 {
		bO = c
		bP = f
		bQ = t
		bR = d7
		j = bO
		k = bP
		c = bQ
		W = bR
		goto bq
	}
	goto bF
aB:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto e
bx:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(er)+87)))
	if ht&1 == 0 {
		goto e
	}
	hu = m.G33
	if er != hu {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		X = f
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = es + 1
	X = f
aC:
	al = m.Env.PyUnicode_AsASCIIString(m, X)
	a = m.M
	if al != 0 {
		goto bZ
	}
	ap = X
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1373
	bl = i
	bm = d
	goto m
bz:
	hs = m.Env.PyObject_SetItem(m, d, c, ak)
	a = m.M
	if !(0 <= hs) {
		ap = ak
		bg = c
		bh = f
		bi = t
		bj = e
		bk = 1371
		bl = i
		bm = d
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq == 0 {
		eA = ak
		goto aB
	}
	goto e
bY:
	et = m.Env.PyObject_Str(m, f)
	a = m.M
	if et != 0 {
		X = et
		goto aC
	}
	E = 0
	F = 1373
	G = D
	goto d
bZ:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	ew = 0
	hv = m.Env.PyObject_SetItem(m, d, c, al)
	a = m.M
	if !(ew <= hv) {
		ex = 0
		I = al
		J = ew
		K = c
		L = f
		B = t
		N = e
		O = 1373
		P = i
		Q = d
		R = ex
		S = ex
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto e
	}
	eA = al
	goto aB
bT:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	hy = m.G20
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, eD, hz)
	a = m.M
	if hA == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn10016(m, bX)
	a = m.M
	if eE == 0 {
		goto am
	}
	u = eE
	goto au
av:
	if eG == 0 {
		goto b1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hC != 0 {
		hD = Fn10250(m, d, c)
		a = m.M
		Y = hD
		goto aw
	}
b1:
	hE = Fn10251(m, d, c)
	a = m.M
	Y = hE
	goto aw
bU:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eJ + 1
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eK {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eK + 1
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eN = 2
	aK = bZ
	am = b0
	eO = b + 56
	goto bV
bW:
	eW = 0
	eX = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bX
	}
	eY = 0
	I = v
	J = eY
	K = c
	L = f
	B = t
	N = e
	O = bY
	P = i
	Q = d
	R = eY
	S = eW
	goto c
bH:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	hR = m.G34
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aN = Fn9997(m, hS, b+60, -2147483647, b2)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	bf = 1376
	if aN == 0 {
		aO = b2
		aP = bf
		goto f
	}
	ao = 0
	Fn10050(m, aN, ao, ao, ao)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e9 {
		aO = ao
		aP = bf
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa
	if fa != 0 {
		aO = ao
		aP = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	E = ao
	F = bf
	G = 0
	goto d
}
func Fn12239(m *base.Module, l0 int32) int32 {
	a := m.M
	var dq, d, dr, a1, ds, dt, du, a2, a3, al, aw, a4, a5, a6, a7, a8 int32
	var a9, ax, dv, dw, dx, dy, ay, ba, az, bb, dz, bc, aA, dA, bd, dB int32
	var be, bf, bg, bh, bi, bj, bk, aB, n, U, bl, bm, aC, dC, dD, I int32
	var am, C, dE, dF, bn, bo, dG, bp, bq, aD, V, dH, dI, aE, an, aF int32
	var aG, ao, ap, aH, aq, aI, aJ, dJ, dK, br, bs, ar, dL, as, bt, bu int32
	var dM, bv, bw, dN, J, bx, dO, by, dP, bz, dQ, bA, dR, bB, dS, bC int32
	var bD, bE, aK, at, dT, dU, dV, bF, W, dW, bG, dX, bH, dY, bI, dZ int32
	var d0, bJ, X, bK, bL, bM, bN, d1, d2, bO, d3, d4, d5, d6, aL, d7 int32
	var d8, d9, ea, aM, eb, ec, bP, ed, ee, v, aN, ef, eg, D, eh, Y int32
	var ei, ej, ek, K, bQ, bR, el, em, en, bS, bT, aO, eo, ep, eq, er int32
	var aP, es, et, s, bU, bV, au, bW, L, eu, ev, ew, bX, bY, N, ex int32
	var ey, ez, bZ, b0, b1, b2, aQ, eA, eB, b3, eC, E, b4, eD, b5, O int32
	var eE, eF, eG, b6, b7, b8, b9, Z, eH, eI, P, ca, eJ, eK, eL, cb int32
	var cc, cd, eM, eN, Q, aR, aS, eO, ce, eP, F, cf, R, cg, ch, ci int32
	var cj, ck, cl, eQ, eR, eS, cm, cn, h, co, t, eT, eU, eV, eW, cp int32
	var eX, eY, eZ, e0, cq, e1, e2, e3, e4, cr, e5, e6, e7, e8, cs, e9 int32
	var fa, fb, fc, ct, fd, fe, ff, fg, cu, fh, fi, fj, fk, cv, fl, fm int32
	var fn, fo, aT, fp, fq, fr, fs, aa, ft, fu, fv, fw, w, fx, ab, cw int32
	var fy, fz, fA, cx, cy, i, u, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, ac, gb, gc, gd, ge int32
	var x, gf, ad, cz, cA, gg, gh, gi, cB, cC, cD, gj, gk, ae, S, cE int32
	var cF, cG, cH, gl, gm, gn, cI, cJ, af, gp, gq, gr, gs, G, gt, cK int32
	var cL, gu, gv, gw, cM, cN, j, cO, y, gx, gy, gz, gA, cP, gB, gC int32
	var gD, gE, cQ, gF, gG, gH, gI, cR, gJ, gK, gL, gM, cS, gN, gO, gP int32
	var gQ, cT, gR, gS, gT, gU, aU, gV, gW, gX, gY, ag, gZ, g0, g1, g2 int32
	var z, g3, ah, cU, g4, g5, g6, cV, cW, k, A, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, ai, hz, hA, hB, hC, B, hD, aj, cX int32
	var cY, hE, hF, hG, cZ, c0, ak, hH, hI, hJ, hK, H, hL, c1, c2, hM int32
	var hN, hO, c3, c4, T, c5, c6, hP, hQ, hR, c7, c8, o, p, c9, da int32
	var q, r, db, dc, b, e, c, dd, de, df, dg, l, aV, aW, dh, di int32
	var hS, hT, hU, aX, aY, dj, dk, f, g, hV, dl, hW, hX, aZ, dm, av int32
	var hY, dn, do, hZ, h0, h1, h2, h3, h4, dp, a0 int32
	var h5, h6, h7 int64
	_, _, _, _, _, _, _ = dz, fx, gf, gt, g3, hD, hL
	dq = m.G0
	d = dq - 256
	m.G0 = d
	dr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[433])))
	if a1 == 0 {
		goto K
	}
	if a1 != l0 {
		goto L
	}
	a0 = 0
m:
	m.G0 = d + 256
	return a0
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a2 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
M:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[433]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[434]))) = al
	aw = 0
	if al != 0 {
		goto N
	}
	f = aw
	g = 1
b:
	hV = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[433])))
	if dl == 0 {
		goto O
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[434])))
	if f^1|base.B2i32(hX == 0) != 0 {
		av = dl
		goto P
	}
	aZ = m.G1
	Fn12250(m, aZ+47808, g, aZ+3254)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[433])))
	if dm == 0 {
		goto f
	}
	av = dm
P:
	hY = m.G1
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[433]))) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[433])))
	if h4 != 0 {
		goto Q
	}
	dp = -1
R:
	a0 = dp
	goto m
L:
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+103850)
	a = m.M
	a0 = -1
	goto m
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
S:
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[435]))) = a6
	if a6 == 0 {
		f = aw
		g = 1
		goto b
	}
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[436]))) = a8
	if a8 == 0 {
		f = aw
		g = 1
		goto b
	}
	a9 = 0
	ax = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[433])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[435])))
	dx = m.Env.PyObject_SetAttrString(m, dv, ax+88099, dw)
	a = m.M
	if !(a9 <= dx) {
		f = a9
		g = 1
		goto b
	}
	dy = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ay&-65536 == 51314688 {
		goto T
	}
	ba = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ay)>>(uint(ba)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az + 47813
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az + 57703
	bb = d + 48
	dz = m.Env.PyOS_snprintf(m, bb, int32(200), az+79118, d+ba)
	a = m.M
	bc = 1
	aA = 0
	dA = m.Env.PyErr_WarnEx(m, aA, bb, bc)
	a = m.M
	if dA < aA {
		f = aA
		g = bc
		goto b
	}
T:
	bd = 0
	dB = m.G1
	be = m.Env.PyTuple_New(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[437]))) = be
	if be == 0 {
		f = bd
		g = 1
		goto b
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, bg+106951, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[438]))) = bh
	if bh == 0 {
		f = bf
		g = 1
		goto b
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+106951, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[439]))) = bk
	if bk == 0 {
		f = bi
		g = 1
		goto b
	}
	aB = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aB, int32(1924))
	a = m.M
	if n == aB {
		f = aB
		g = 1
		goto b
	}
	U = n + 16
	bl = 0
	bm = bl
	aC = bl
U:
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+686512+aC))))
	I = bm
	am = dD | 65280
	C = aC + 1
V:
	if am&1 == 0 {
		goto W
	}
	dE = m.G1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+686512+C))))
	*(*uint8)(unsafe.Add(a, uint32(U+I))) = uint8(dF)
	bn = 1
	ao = I + bn
	ap = C + bn
X:
	if 1924 <= uint32(ao) {
		goto Y
	}
	if am&512 == 0 {
		bm = ao
		aC = ap
		goto U
	}
	I = ao
	am = int32(uint32(am) >> 1)
	C = ap
	goto V
Y:
	if ap != 1512 {
		goto Z
	}
	aH = 0
	aq = aH
	aI = aH
	aJ = aH
aa:
	dJ = m.G1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+686128+aq))))
	br = dK & 63
	bs = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, U+aI, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	if ar == bs {
		as = ar
		goto n
	}
	if uint32(aJ) < 20 {
		as = ar
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	as = dL
n:
	if as != 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	f = 0
	g = 1
	goto b
W:
	bo = C + 2
	dG = m.G1
	bp = dG + 686512 + C
	bq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	aD = bq & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if bq <= -1 {
		goto ac
	}
	aE = bo
	an = V
	aF = aD
p:
	aG = an + 3
	if aG == 0 {
		goto ad
	}
	base.MemoryCopy(m, U+I, U+(I-(aF+an))+-3, aG)
ad:
	ao = aG + I
	ap = aE
	goto X
ac:
	if !(base.I32_extend8_s(V) < 0) {
		aE = bo
		an = V & 31
		aF = V<<2&384 + aD
		goto p
	}
	dH = m.G1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+686512+C+2))))
	aE = C + 3
	an = dI
	aF = V<<7&16256 + aD
	goto p
Z:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+77622)
	a = m.M
	aX = 0
	aY = 1
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		f = aX
		g = aY
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		f = aX
		g = aY
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aX
	g = aY
	goto b
ae:
	dN = m.G1
	J = U + bv
	bx = m.Env.PyBytes_FromStringAndSize(m, J, int32(55))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[440]))) = bx
	if bx == 0 {
		goto h
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, J+55, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[441]))) = by
	if by == 0 {
		goto h
	}
	dP = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, J+241, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[442]))) = bz
	if bz == 0 {
		goto h
	}
	dQ = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, J+313, int32(332))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[443]))) = bA
	if bA == 0 {
		goto h
	}
	dR = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+645, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[444]))) = bB
	if bB == 0 {
		goto h
	}
	dS = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+817, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[445]))) = bC
	if bC == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aK = 120
af:
	at = 1
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT+1029140+aK)))
	dV = m.Env.PyObject_Hash(m, dU)
	a = m.M
	if dV == -1 {
		goto ag
	}
	bF = aK + 4
	if bF != 516 {
		aK = bF
		goto af
	}
	W = 0
	dW = m.G1
	bG = m.Env.PyLong_FromLong(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[446]))) = bG
	if bG == W {
		f = W
		g = at
		goto b
	}
	dX = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[447]))) = bH
	if bH == 0 {
		f = W
		g = at
		goto b
	}
	dY = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[448]))) = bI
	if bI == 0 {
		f = W
		g = at
		goto b
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto g
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	bJ = 1
	X = m.Env.PyTuple_Pack(m, bJ, d)
	a = m.M
	if X == 0 {
		goto ah
	}
	bK = m.G1
	bL = Fn12240(m, 0, bK+901408, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[449]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		bO = bL
		goto ai
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[449])))
	bO = d2
ai:
	if bO != 0 {
		goto ak
	}
ah:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		l = bJ
		goto c
	}
ak:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto g
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[450])))
	if d6 == 0 {
		goto al
	}
	aL = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[433])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[451])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[452])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto g
	}
al:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto g
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aM, eb+47813)
	a = m.M
	if ec != 0 {
		goto am
	}
	bP = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[433])))
	ee = m.Env.PyDict_SetItemString(m, aM, bP+47813, ed)
	a = m.M
	if ee < 0 {
		goto g
	}
am:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[453]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[454]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[455]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[456]))) = v + 1029620
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[457]))) = v + 1029580
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[458]))) = v + 1029524
	ef = Fn12241(m)
	a = m.M
	if ef < 0 {
		goto g
	}
	eg = Fn12242(m)
	a = m.M
	if eg < 0 {
		goto g
	}
	D = 1
	eh = Fn12243(m)
	a = m.M
	if 0 <= eh {
		goto an
	}
	f = D
	g = 1
	goto b
ab:
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(dM+1029140+aq+120))) = as
	bv = aI + br
	bw = aJ + 1
	if bw != 93 {
		aq = aq + 4
		aI = bv
		aJ = bw
		goto aa
	}
	goto ae
h:
	aV = 0
	aW = 1
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		f = aV
		g = aW
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = di
	if di != 0 {
		f = aV
		g = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aV
	g = aW
	goto b
c:
	f = 1
	g = l
	goto b
g:
	l = 1
	goto c
a:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		f = D
		g = b
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		f = D
		g = b
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		f = D
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	g = b
	goto b
e:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		l = q
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto c
ag:
	f = 0
	g = at
	goto b
an:
	Y = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h6
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ek
	K = Fn12244(m, d+48, 7)
	a = m.M
	if K == 0 {
		f = D
		g = 98
		goto b
	}
	bQ = 0
	bR = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[434])))
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[464])))
	en = m.Env.PyDict_SetItem(m, el, em, K)
	a = m.M
	if !(bQ <= en) {
		b = 98
		e = K
		c = bQ
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	aO = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[434])))
	ep = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[465])))
	eq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[466])))
	er = m.Env.PyDict_SetItem(m, eo, ep, eq)
	a = m.M
	if !(0 <= er) {
		f = D
		g = 103
		goto b
	}
	aP = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_rotl(h7, int64(32))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[467])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[468])))
	s = Fn12245(m, es, d+48, 2, et, 1)
	a = m.M
	if s == 0 {
		l = 105
		goto c
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[462])))
	au = 105
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[461])))
	L = Fn12246(m, s, bW)
	a = m.M
	if L == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[434])))
	ew = m.Env.PyDict_SetItem(m, ev, bW, L)
	a = m.M
	if ew < 0 {
		b = au
		e = s
		c = L
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = Fn12246(m, s, bV)
	a = m.M
	if N == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[434])))
	ez = m.Env.PyDict_SetItem(m, ey, bV, N)
	a = m.M
	if ez < 0 {
		b = au
		e = s
		c = N
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[469])))
	b3 = 1
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[470])))
	E = Fn12245(m, eB, d+48, b3, eC, b3)
	a = m.M
	if E == 0 {
		l = 106
		goto c
	}
	b4 = 106
	eD = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[463])))
	O = Fn12246(m, E, b5)
	a = m.M
	if O == 0 {
		b = b4
		e = E
		c = 0
		goto a
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[434])))
	eG = m.Env.PyDict_SetItem(m, eF, b5, O)
	a = m.M
	if eG < 0 {
		b = b4
		e = E
		c = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	Z = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[471])))
	P = Fn12245(m, eI, Z, Z, Z, Z)
	a = m.M
	if P == 0 {
		l = 107
		goto c
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[434])))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[471])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, P)
	a = m.M
	if !(0 <= eL) {
		b = 107
		e = P
		c = Z
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cd = 109
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[463])))
	Q = Fn12247(m, eN)
	a = m.M
	if Q == 0 {
		l = cd
		goto c
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aR
	aS = m.G26
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aS
	eO = m.G14
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eO
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ce
	eP = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[472])))
	if F == ce {
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cf + 1
ap:
	R = m.Env.PyObject_Vectorcall(m, Q, d+48|4, int32(-2147483648), F)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if R == 0 {
		l = cd
		goto c
	}
	ck = 0
	cl = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[434])))
	eR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[473])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, R)
	a = m.M
	if ck <= eS {
		goto aq
	}
	b = 109
	e = R
	c = ck
	goto a
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		l = o
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
ao:
	o = 109
	p = Q
	goto d
aq:
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	h = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if h == 0 {
		l = 119
		goto c
	}
	co = 0
	t = 119
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[474])))
	eV = m.G14
	eW = m.Env.PyDict_SetItem(m, h, eU, eV)
	a = m.M
	if eW < co {
		b = t
		e = h
		c = co
		goto a
	}
	cp = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[475])))
	eZ = m.G26
	e0 = m.Env.PyDict_SetItem(m, h, eY, eZ)
	a = m.M
	if e0 < cp {
		b = t
		e = h
		c = cp
		goto a
	}
	cq = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[476])))
	e3 = m.G26
	e4 = m.Env.PyDict_SetItem(m, h, e2, e3)
	a = m.M
	if e4 < cq {
		b = t
		e = h
		c = cq
		goto a
	}
	cr = 0
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[477])))
	e7 = m.G26
	e8 = m.Env.PyDict_SetItem(m, h, e6, e7)
	a = m.M
	if e8 < cr {
		b = t
		e = h
		c = cr
		goto a
	}
	cs = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[478])))
	fb = m.G5
	fc = m.Env.PyDict_SetItem(m, h, fa, fb)
	a = m.M
	if fc < cs {
		b = t
		e = h
		c = cs
		goto a
	}
	ct = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[479])))
	ff = m.G5
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < ct {
		b = t
		e = h
		c = ct
		goto a
	}
	cu = 0
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[480])))
	fj = m.G5
	fk = m.Env.PyDict_SetItem(m, h, fi, fj)
	a = m.M
	if fk < cu {
		b = t
		e = h
		c = cu
		goto a
	}
	cv = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[481])))
	fn = m.G5
	fo = m.Env.PyDict_SetItem(m, h, fm, fn)
	a = m.M
	if fo < cv {
		b = t
		e = h
		c = cv
		goto a
	}
	aT = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[482])))
	fr = m.G14
	fs = m.Env.PyDict_SetItem(m, h, fq, fr)
	a = m.M
	if fs < aT {
		b = t
		e = h
		c = aT
		goto a
	}
	aa = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[459])))
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[483])))
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[434])))
	fw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[484])))
	w = Fn12248(m, aa+901312, ft, fu, fv, fw)
	a = m.M
	if w == 0 {
		b = t
		e = h
		c = aT
		goto a
	}
	fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	if ab == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cw = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[434])))
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[459])))
	fA = m.Env.PyDict_SetItem(m, fy, fz, w)
	a = m.M
	if !(0 <= fA) {
		o = 119
		p = w
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	i = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if i == 0 {
		l = 184
		goto c
	}
	u = 184
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[474])))
	fD = m.G14
	fE = m.Env.PyDict_SetItem(m, i, fC, fD)
	a = m.M
	if fE < 0 {
		o = u
		p = i
		goto d
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[475])))
	fH = m.G26
	fI = m.Env.PyDict_SetItem(m, i, fG, fH)
	a = m.M
	if fI < 0 {
		o = u
		p = i
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[476])))
	fL = m.G26
	fM = m.Env.PyDict_SetItem(m, i, fK, fL)
	a = m.M
	if fM < 0 {
		o = u
		p = i
		goto d
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[477])))
	fP = m.G26
	fQ = m.Env.PyDict_SetItem(m, i, fO, fP)
	a = m.M
	if fQ < 0 {
		o = u
		p = i
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[478])))
	fT = m.G5
	fU = m.Env.PyDict_SetItem(m, i, fS, fT)
	a = m.M
	if fU < 0 {
		o = u
		p = i
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[479])))
	fX = m.G5
	fY = m.Env.PyDict_SetItem(m, i, fW, fX)
	a = m.M
	if fY < 0 {
		o = u
		p = i
		goto d
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[480])))
	f1 = m.G5
	f2 = m.Env.PyDict_SetItem(m, i, f0, f1)
	a = m.M
	if f2 < 0 {
		o = u
		p = i
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[481])))
	f5 = m.G5
	f6 = m.Env.PyDict_SetItem(m, i, f4, f5)
	a = m.M
	if f6 < 0 {
		o = u
		p = i
		goto d
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[482])))
	f9 = m.G14
	ga = m.Env.PyDict_SetItem(m, i, f8, f9)
	a = m.M
	if ga < 0 {
		o = u
		p = i
		goto d
	}
	ac = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[485])))
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[483])))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[434])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[486])))
	x = Fn12248(m, ac+901328, gb, gc, gd, ge)
	a = m.M
	if x == 0 {
		o = u
		p = i
		goto d
	}
	gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	if ad == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	cz = 0
	cA = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[434])))
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[485])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, x)
	a = m.M
	if !(cz <= gi) {
		b = 184
		e = x
		c = cz
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cD = 244
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[461])))
	ae = Fn12247(m, gk)
	a = m.M
	if ae == 0 {
		l = cD
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	S = Fn12249(m, ae, d+52, -2147483648, 0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if S == 0 {
		l = cD
		goto c
	}
	cG = 0
	cH = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[434])))
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[487])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, S)
	a = m.M
	if !(cG <= gn) {
		b = 244
		e = S
		c = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	af = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[488])))
	gq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[483])))
	gr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[434])))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[489])))
	G = Fn12248(m, af+901344, gp, gq, gr, gs)
	a = m.M
	if G == 0 {
		l = 247
		goto c
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = 0
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[434])))
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[488])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, G)
	a = m.M
	if !(cK <= gw) {
		b = 247
		e = G
		c = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = 277
		goto c
	}
	cO = 0
	y = 277
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[478])))
	gz = m.G5
	gA = m.Env.PyDict_SetItem(m, j, gy, gz)
	a = m.M
	if gA < cO {
		b = y
		e = j
		c = cO
		goto a
	}
	cP = 0
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[490])))
	gD = m.G5
	gE = m.Env.PyDict_SetItem(m, j, gC, gD)
	a = m.M
	if gE < cP {
		b = y
		e = j
		c = cP
		goto a
	}
	cQ = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[491])))
	gH = m.G5
	gI = m.Env.PyDict_SetItem(m, j, gG, gH)
	a = m.M
	if gI < cQ {
		b = y
		e = j
		c = cQ
		goto a
	}
	cR = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[492])))
	gL = m.G5
	gM = m.Env.PyDict_SetItem(m, j, gK, gL)
	a = m.M
	if gM < cR {
		b = y
		e = j
		c = cR
		goto a
	}
	cS = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[493])))
	gP = m.G5
	gQ = m.Env.PyDict_SetItem(m, j, gO, gP)
	a = m.M
	if gQ < cS {
		b = y
		e = j
		c = cS
		goto a
	}
	cT = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[494])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, j, gS, gT)
	a = m.M
	if gU < cT {
		b = y
		e = j
		c = cT
		goto a
	}
	aU = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[495])))
	gX = m.G5
	gY = m.Env.PyDict_SetItem(m, j, gW, gX)
	a = m.M
	if gY < aU {
		b = y
		e = j
		c = aU
		goto a
	}
	ag = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[460])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[483])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[434])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[496])))
	z = Fn12248(m, ag+901360, gZ, g0, g1, g2)
	a = m.M
	if z == 0 {
		b = y
		e = j
		c = aU
		goto a
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	if ah == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[434])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[460])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, z)
	a = m.M
	if !(0 <= g6) {
		q = 277
		r = z
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = 313
		goto c
	}
	A = 313
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[478])))
	g9 = m.G5
	ha = m.Env.PyDict_SetItem(m, k, g8, g9)
	a = m.M
	if ha < 0 {
		q = A
		r = k
		goto e
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[490])))
	hd = m.G5
	he = m.Env.PyDict_SetItem(m, k, hc, hd)
	a = m.M
	if he < 0 {
		q = A
		r = k
		goto e
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[491])))
	hh = m.G5
	hi = m.Env.PyDict_SetItem(m, k, hg, hh)
	a = m.M
	if hi < 0 {
		q = A
		r = k
		goto e
	}
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[492])))
	hl = m.G5
	hm = m.Env.PyDict_SetItem(m, k, hk, hl)
	a = m.M
	if hm < 0 {
		q = A
		r = k
		goto e
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[493])))
	hp = m.G5
	hq = m.Env.PyDict_SetItem(m, k, ho, hp)
	a = m.M
	if hq < 0 {
		q = A
		r = k
		goto e
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[494])))
	ht = m.G5
	hu = m.Env.PyDict_SetItem(m, k, hs, ht)
	a = m.M
	if hu < 0 {
		q = A
		r = k
		goto e
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[495])))
	hx = m.G5
	hy = m.Env.PyDict_SetItem(m, k, hw, hx)
	a = m.M
	if hy < 0 {
		q = A
		r = k
		goto e
	}
	ai = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[497])))
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[483])))
	hB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[434])))
	hC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[498])))
	B = Fn12248(m, ai+901376, hz, hA, hB, hC)
	a = m.M
	if B == 0 {
		q = A
		r = k
		goto e
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	cX = 0
	cY = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[434])))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[497])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, B)
	a = m.M
	if !(cX <= hG) {
		b = 313
		e = B
		c = cX
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto I
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ak = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[499])))
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[483])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[434])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[500])))
	H = Fn12248(m, ak+901392, hH, hI, hJ, hK)
	a = m.M
	if H == 0 {
		l = 389
		goto c
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c1 = 0
	c2 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[434])))
	hN = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[499])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, H)
	a = m.M
	if !(c1 <= hO) {
		b = 389
		e = H
		c = c1
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto g
	}
	c5 = 0
	c6 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[434])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[501])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, T)
	a = m.M
	if !(c5 <= hR) {
		b = 1
		e = T
		c = c5
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
O:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto f
	}
	h0 = m.G1
	h1 = m.G3
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+47808)
	a = m.M
	goto f
Q:
	dp = 0
	goto R
}
