//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p44"
	"unsafe"
)

func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, gm, b, cr, a8, cs, bR, ct, bS, cu, bT, cv, gn, gp, bU, cw int32
	var bV, cx, bW, cy, a9, gq, gr, gs, gt, gu, cz, cA, bX, bY, gv, bZ int32
	var b0, P, Q, gw, gx, gy, gz, cB, f, cC, s, gA, b1, gB, gC, gD int32
	var gE, gF, cD, b2, gG, cE, gH, gI, B, gJ, cF, ba, gK, gL, gM, cG int32
	var R, cH, cI, gN, gO, ag, ah, cJ, cK, gP, gQ, ai, cL, cM, bb, cN int32
	var cO, cP, cQ, gR, b3, gS, aj, cR, cS, gT, gU, gV, cT, t, gW, gX int32
	var b4, b5, cU, cV, cW, cX, ak, cY, S, cZ, e, c0, c1, c2, c3, c4 int32
	var gY, b6, gZ, al, c5, c6, g0, g1, g2, c7, u, g3, g4, b7, b8, c8 int32
	var c9, da, db, am, dc, T, dd, q, de, df, dg, dh, di, g5, g6, g7 int32
	var g8, dj, dk, dl, dm, dn, do, b9, g9, dp, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, bc, dq, hl, hm, an, ao, dr, ds, ca, cb, dt int32
	var du, bd, w, C, be, dv, c, dw, dx, dy, dz, dA, hn, ho, ap, aq int32
	var dB, dC, cc, cd, dD, dE, x, D, bf, bg, dF, d, dG, dH, dI, dJ int32
	var ce, dK, hp, cf, hq, ar, dL, dM, hr, hs, ht, dN, p, dO, hu, cg int32
	var hv, as, dP, dQ, hw, hx, hy, dR, v, hz, dS, hA, dT, hB, hC, U int32
	var dU, dV, dW, hD, hE, ch, ci, dX, dY, dZ, d0, at, V, d1, d2, h int32
	var d3, d4, d5, d6, d7, d8, d9, ea, W, eb, ec, ed, ee, hF, hG, au int32
	var av, ef, eg, cj, ck, eh, ei, y, bh, bi, E, r, ej, ek, el, em int32
	var en, eo, ep, hH, hI, bj, eq, cl, er, es, et, eu, ev, o, ew, ex int32
	var hJ, hK, g, ey, ez, eA, eB, eC, eD, eE, hL, cm, hM, aw, eF, eG int32
	var hN, hO, hP, eH, X, hQ, hR, ax, eI, eJ, eK, eL, hS, hT, bk, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, hU, hV, ay, hW, hX, az, eV, eW int32
	var eX, eY, eZ, hY, hZ, bl, e0, e1, e2, e3, e4, e5, e6, h0, h1, bm int32
	var e7, e8, e9, fa, fb, fc, fd, h2, h3, aA, fe, ff, h4, h5, bn, fg int32
	var fh, fi, fj, fk, fl, fm, fn, h6, h7, fo, fp, fq, aB, bo, bp, bq int32
	var br, bs, fr, fs, F, h8, h9, aC, aD, bt, bu, bv, aE, bw, bx, by int32
	var bz, ft, fu, fv, fw, fx, ia, ib, aF, fy, fz, fA, cn, fB, fC, bA int32
	var fD, fE, fF, fG, fH, fI, G, H, fJ, i, j, k, l, n, fK, z int32
	var fL, fM, fN, fO, fP, fQ, fR, co, aG, aH, aI, Y, aJ, aK, aL, aM int32
	var aN, fS, fT, bB, bC, bD, bE, bF, bG, bH, bI, fU, fV, Z, aa, ab int32
	var ac, ad, ae, af, aO, aP, aQ, aR, aS, aT, aU, fW, fX, aV, aW, aX int32
	var aY, aZ, bJ, fY, cp, a0, a1, a2, a3, a4, a5, fZ, f0, I, J, K int32
	var L, N, f1, f2, f3, f4, f5, f6, O, A, f7, f8, bK, f9, ga, bL int32
	var gb, gc, bM, gd, ge, a6, bN, ic, id, ie, bO, gf, gg, bP, gh, gi int32
	var bQ, gj, gk, gl, a7 int32
	var ig, ih int64
	_, _ = gs, ie
	cq = 0
	gm = m.G0
	b = gm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cr = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ih
	if l3 == cq {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto f
	}
	if a8 == 0 {
		goto I
	}
	cs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 + 48240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9 + 24961
	gq = m.G10
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a9+94797, b)
	a = m.M
g:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bP == 0 {
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gh {
		goto o
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gi
	if gi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == 0 {
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gj {
		goto p
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk
	if gk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
p:
	gl = m.G1
	Fn5971(m, gl+48235, 276, gl+3376)
	a = m.M
	a7 = 0
h:
	m.G0 = b + 96
	return a7
f:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bO == 0 {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gg
	if gg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 48240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN + 24961
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bN+94797, b+32)
	a = m.M
	goto f
aW:
	a6 = Q + 2
	goto d
aX:
	a6 = Q + 3
	goto d
aY:
	a6 = l2 + bY
	goto d
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
aZ:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	gC = m.G36
	if b1 == gC {
		goto q
	}
	if gB&134217728 != 0 {
		goto q
	}
	gD = m.G36
	gE = m.Env.PyType_IsSubtype(m, b1, gD)
	a = m.M
	if gE != 0 {
		goto q
	}
	gF = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[2])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cE == 0 {
		goto a0
	}
	gH = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, b2, cD)
	a = m.M
	B = gH
a1:
	if B != 0 {
		goto a2
	}
	z = 279
b:
	fL = m.G1
	Fn5971(m, fL+48235, z, fL+3376)
	a = m.M
	O = f
	A = 0
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto L
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bK == 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f9 {
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ga
	if ga != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bL == 0 {
		goto s
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gb {
		goto s
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gc
	if gc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bM == 0 {
		a7 = A
		goto h
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gd {
		a7 = A
		goto h
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ge
	if ge != 0 {
		a7 = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	a7 = A
	goto h
M:
	cz = 3
	cA = l2 & cz
	if cA == cz {
		b0 = l2
		goto a3
	}
	bX = b + 80 + l2<<2
	bY = 0
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gv == 0 {
		goto aY
	}
	bZ = bY + 1
	if cA^bZ != 3 {
		bX = bX + 4
		bY = bZ
		goto a4
	}
	b0 = l2 + bZ
a3:
	if uint32(l2) < 3 {
		goto i
	}
	P = b + 80 + b0<<2
	Q = b0
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(P)))
	if gw == 0 {
		a6 = Q
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if gx != 0 {
		goto a6
	}
	a6 = Q + 1
	goto d
aT:
	gt = m.G1
	gu = Fn6072(m, l3, cs, b+64, b+80, l2, a8, gt+48240)
	a = m.M
	if gu < 0 {
		goto f
	}
	goto M
I:
	if l2 != 3 {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cw + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cx + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	goto i
J:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cv + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	gn = m.G1
	gp = Fn6072(m, l3, cs, b+64, b+80, l2, a8, gn+48240)
	a = m.M
	if gp < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	goto J
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ct {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ct + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	goto K
a6:
	gy = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gy == 0 {
		goto aW
	}
	gz = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if gz == 0 {
		goto aX
	}
	cB = Q + 4
	if cB != 3 {
		P = P + 16
		Q = cB
		goto a5
	}
	goto i
k:
	if I == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto u
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f4
	if f4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if N == 0 {
		O = J
		A = K
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		O = J
		A = K
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		O = J
		A = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = J
	A = K
	goto j
v:
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fZ {
		I = a0
		J = a1
		K = a3
		L = a4
		N = a5
		goto k
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0
	if f0 != 0 {
		I = a0
		J = a1
		K = a3
		L = a4
		N = a5
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	I = a0
	J = a1
	K = a3
	L = a4
	N = a5
	goto k
l:
	fY = m.G1
	Fn5971(m, fY+48235, bJ, fY+3376)
	a = m.M
	cp = 0
	if aX == cp {
		I = aV
		J = aW
		K = cp
		L = aY
		N = aZ
		goto k
	}
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = cp
	a4 = aY
	a5 = aZ
	goto v
w:
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fW {
		aV = aO
		aW = aP
		aX = aQ
		aY = aR
		aZ = aS
		bJ = aT
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fX
	if fX != 0 {
		aV = aO
		aW = aP
		aX = aQ
		aY = aR
		aZ = aS
		bJ = aT
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
	bJ = aT
	goto l
e:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		bJ = ae
		goto l
	}
	aO = Z
	aP = aa
	aQ = ab
	aR = ac
	aS = ad
	aT = ae
	aU = af
	goto w
N:
	fU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fU {
		Z = bB
		aa = bC
		ab = bD
		ac = bF
		ad = bG
		ae = bH
		af = bI
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fV
	if fV != 0 {
		Z = bB
		aa = bC
		ab = bD
		ac = bF
		ad = bG
		ae = bH
		af = bI
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	Z = bB
	aa = bC
	ab = bD
	ac = bF
	ad = bG
	ae = bH
	af = bI
	goto e
m:
	fS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fS {
		goto O
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fT
	if fT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if aJ == 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto e
	}
	bB = aG
	bC = aH
	bD = aI
	bE = aJ
	bF = aK
	bG = aL
	bH = aM
	bI = aN
	goto N
P:
	co = 0
	aG = fN
	aH = f
	aI = fO
	Y = fP
	aJ = co
	aK = fQ
	aL = co
	aM = fR
	aN = co
	goto m
Q:
	fM = 0
	fN = fM
	fO = cF
	fP = B
	fQ = fM
	fR = 279
	goto P
q:
	cQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[4])))
	gS = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gR, b3, gS)
	a = m.M
	if aj == 0 {
		goto bd
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		t = aj
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	t = aj
R:
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gX = m.G21
	if gW == gX {
		goto be
	}
	ak = t
	cY = b + 68
	S = 0
	cZ = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	e = Fn5976(m, ak, cY, cZ)
	a = m.M
	if S == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
S:
	if e != 0 {
		goto bg
	}
	z = 280
	goto b
a0:
	gI = m.Env.PyObject_GetAttr(m, b2, cD)
	a = m.M
	B = gI
	goto a1
a2:
	gJ = m.G1
	cF = 0
	ba = m.Env.PyObject_Repr(m, B)
	a = m.M
	if ba == cF {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[5])))
	gL = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gM = m.G20
	if gL == gM {
		R = ba
		goto bh
	}
	cG = Fn6084(m, ba, gK)
	a = m.M
	if cG == 0 {
		goto Q
	}
	R = cG
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[6])))
	ag = m.Env.PyUnicode_Concat(m, gO, R)
	a = m.M
	if ag == 0 {
		ah = 0
		bB = ah
		bC = f
		bD = ah
		bE = R
		bF = ah
		bG = ah
		bH = 278
		bI = ah
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	gP = m.G10
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ai = Fn5976(m, gQ, b+68, -2147483647)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	bb = 278
	if ai == 0 {
		z = bb
		goto b
	}
	cN = 0
	Fn6017(m, ai, cN, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		z = bb
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		z = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	z = bb
	goto b
bd:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto W
	}
	gT = m.G15
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cS, gU)
	a = m.M
	if gV != 0 {
		goto bi
	}
	z = 280
	goto b
W:
	cT = Fn5983(m, b3)
	a = m.M
	if cT != 0 {
		t = cT
		goto R
	}
	z = 280
	goto b
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = cU + 1
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cV + 1
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ak = b4
	cY = b + 64
	S = b5
	cZ = 2
	goto bf
bg:
	c4 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[3])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[7])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gY, b6, gZ)
	a = m.M
	if al == 0 {
		goto bl
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		u = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c5 + 1
	u = al
Y:
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g4 = m.G21
	if g3 == g4 {
		goto bm
	}
	am = u
	dc = b + 68
	T = 0
	dd = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn5976(m, am, dc, dd)
	a = m.M
	if T == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto Z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	di = 0
	if q != 0 {
		goto bo
	}
	G = di
	H = 281
c:
	fJ = 0
	i = G
	j = f
	k = fJ
	l = fJ
	n = H
a:
	fK = m.G1
	Fn5971(m, fK+48235, n, fK+3376)
	a = m.M
	a0 = i
	a1 = j
	a2 = e
	a3 = 0
	a4 = k
	a5 = l
	goto v
aa:
	G = 0
	H = 281
	goto c
bl:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	g0 = m.G15
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, c6, g1)
	a = m.M
	if g2 == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn5983(m, b6)
	a = m.M
	if c7 == 0 {
		goto aa
	}
	u = c7
	goto Y
bm:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto ab
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	am = b7
	dc = b + 64
	T = b8
	dd = 2
	goto bn
bo:
	g5 = m.G12
	if q == g5 {
		goto ac
	}
	g6 = m.G11
	if q == g6 {
		goto ac
	}
	g7 = m.G5
	if q != g7 {
		goto bs
	}
ac:
	g8 = m.G12
	dm = base.B2i32(q == g8)
bt:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	if do != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	if dm == 0 {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g9 = m.G20
	if b9 != g9 {
		goto bv
	}
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		F = s
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dp + 1
	F = s
ae:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[8])))
	aC = m.Env.PyUnicode_Concat(m, h9, F)
	a = m.M
	if aC != 0 {
		goto bw
	}
	aD = 0
	bt = aD
	bu = f
	bv = aD
	aE = F
	bw = aD
	bx = aD
	by = 282
	bz = aD
af:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ft {
		goto ag
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fu
	if fu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ag:
	if bv == 0 {
		Z = bt
		aa = bu
		ab = e
		ac = bw
		ad = bx
		ae = by
		af = bz
		goto e
	}
	aG = bt
	aH = bu
	aI = e
	Y = bv
	aJ = 0
	aK = bw
	aL = bx
	aM = by
	aN = bz
	goto m
ah:
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	i = fE
	j = f
	k = fG
	l = fH
	n = fI
	goto a
bw:
	fv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fv {
		goto ai
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fw
	if fw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	ia = m.G24
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	aF = Fn5976(m, ib, b+68, -2147483647)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto aj
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fz
	if fz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	fA = 282
	if aF == 0 {
		G = fx
		H = fA
		goto c
	}
	cn = 0
	Fn6017(m, aF, cn, cn)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fB {
		G = cn
		H = fA
		goto c
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fC
	bA = 0
	fD = 282
	if fC != 0 {
		G = bA
		H = fD
		goto c
	}
	fE = bA
	fF = aF
	fG = bA
	fH = bA
	fI = fD
	goto ah
ak:
	fr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fr {
		i = bo
		j = f
		k = bq
		l = br
		n = bs
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fs
	if fs == 0 {
		fE = bo
		fF = bp
		fG = bq
		fH = br
		fI = bs
		goto ah
	}
	i = bo
	j = f
	k = bq
	l = br
	n = bs
	goto a
bs:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dj <= dk {
		dm = dk
		goto bt
	}
	dl = 0
	bo = dl
	bp = q
	bq = dj
	br = dl
	bs = 281
	goto ak
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bx:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hm = m.G21
	if hl == hm {
		goto by
	}
	bd = b + 68
	w = 0
	C = e
	be = -2147483648
z:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	c = Fn5976(m, C, bd, be)
	a = m.M
	if w == dv {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto al
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dz
	if dz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if c != 0 {
		goto bz
	}
	G = 0
	H = 283
	goto c
bv:
	ha = m.G34
	if b9 != ha {
		goto bA
	}
	hb = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
	hd = m.T0[hc].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bc = hd
am:
	if bc != 0 {
		F = bc
		goto ae
	}
	G = di
	H = 282
	goto c
bA:
	he = m.G33
	if b9 == he {
		hf = m.G33
		hg = *(*int32)(unsafe.Add(a, uint32(hf)+44))
		hh = m.T0[hg].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bc = hh
		goto am
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[5])))
	hk = m.Env.PyObject_Format(m, s, hj)
	a = m.M
	bc = hk
	goto am
by:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dr + 1
bB:
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ds + 1
bC:
	ca = 1
	cb = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		bd = cb
		w = ao
		C = an
		be = ca
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		bd = cb
		w = ao
		C = an
		be = ca
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bd = cb
	w = ao
	C = an
	be = ca
	goto z
bz:
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dA + 1
bD:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = m.G21
	if hn == ho {
		goto bE
	}
	x = 0
	D = e
	bf = b + 68
	bg = -2147483648
B:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	d = Fn5976(m, D, bf, bg)
	a = m.M
	if x == dF {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	ce = 0
	if d != 0 {
		goto bF
	}
	i = c
	j = f
	k = 0
	l = ce
	n = 284
	goto a
bE:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB + 1
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC + 1
bH:
	cc = 1
	cd = b + 64
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		x = aq
		D = ap
		bf = cd
		bg = cc
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE != 0 {
		x = aq
		D = ap
		bf = cd
		bg = cc
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	x = aq
	D = ap
	bf = cd
	bg = cc
	goto B
bF:
	dK = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[9])))
	hq = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hp, cf, hq)
	a = m.M
	if ar == 0 {
		goto bI
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		p = ar
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	p = ar
ao:
	dO = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[10])))
	hv = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hu, cg, hv)
	a = m.M
	if as == 0 {
		goto bJ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dP {
		v = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dP + 1
	v = as
ap:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[11])))
	hA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dT == 0 {
		goto bK
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, v, dS)
	a = m.M
	U = hB
bL:
	if U != 0 {
		goto bM
	}
	dU = 0
	bt = c
	bu = f
	bv = p
	aE = v
	bw = d
	bx = dU
	by = 285
	bz = dU
	goto af
bI:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aq
	}
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dM, hs)
	a = m.M
	if ht != 0 {
		goto bN
	}
	i = c
	j = f
	k = d
	l = ce
	n = 285
	goto a
aq:
	dN = Fn5983(m, cf)
	a = m.M
	if dN != 0 {
		p = dN
		goto ao
	}
	i = c
	j = f
	k = d
	l = ce
	n = 285
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	fN = c
	fO = e
	fP = p
	fQ = d
	fR = 285
	goto P
bJ:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bO
	}
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dQ, hx)
	a = m.M
	if hy == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dR = Fn5983(m, cg)
	a = m.M
	if dR == 0 {
		goto ar
	}
	v = dR
	goto ap
bK:
	hC = m.Env.PyObject_GetAttr(m, v, dS)
	a = m.M
	U = hC
	goto bL
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto as
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G21
	if hD == hE {
		goto bP
	}
	at = p
	V = 0
	d1 = b + 68
	d2 = -2147483646
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	h = Fn5976(m, at, d1, d2)
	a = m.M
	if V == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	d5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d7 {
		goto au
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d8
	if d8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	if h != 0 {
		goto bR
	}
	i = c
	j = f
	k = d
	l = 0
	n = 285
	goto a
bP:
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dX + 1
bS:
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dY + 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	at = ch
	V = ci
	d1 = b + 64
	d2 = 3
	goto bQ
bR:
	d9 = 286
	ea = m.Env.PyObject_Size(m, f)
	a = m.M
	if ea == -1 {
		i = c
		j = f
		k = d
		l = h
		n = d9
		goto a
	}
	W = m.Env.PyLong_FromSsize_t(m, ea)
	a = m.M
	if W == 0 {
		i = c
		j = f
		k = d
		l = h
		n = d9
		goto a
	}
	eb = Fn6089(m, W, h)
	a = m.M
	if !(0 <= eb) {
		bo = c
		bp = W
		bq = d
		br = h
		bs = 286
		goto ak
	}
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	if eb != 0 {
		goto bU
	}
	o = f
E:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ex = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483645), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto ax
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ez
	if ez != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	if g != 0 {
		goto bW
	}
	i = c
	j = o
	k = d
	l = h
	n = 288
	goto a
bU:
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ee + 1
bX:
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = m.G21
	if hF == hG {
		goto bY
	}
	y = 0
	bh = b + 68
	bi = -2147483647
	E = e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn5976(m, E, bh, bi)
	a = m.M
	if y == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto ay
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	en = 287
	if r == 0 {
		i = c
		j = f
		k = d
		l = h
		n = en
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eo + 1
bZ:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto H
	}
	cl = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		es = cl
		goto b0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto H
	}
	es = er
b0:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if bj == 0 {
		i = c
		j = f
		k = d
		l = h
		n = en
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		o = bj
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		o = bj
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = bj
	goto E
bY:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ef + 1
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eg {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eg + 1
b2:
	cj = 2
	ck = b + 64
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		y = av
		bh = ck
		bi = cj
		E = au
		goto F
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ei
	if ei != 0 {
		y = av
		bh = ck
		bi = cj
		E = au
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = av
	bh = ck
	bi = cj
	E = au
	goto F
bW:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
b3:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eD + 1
b4:
	eE = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[15])))
	hM = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hL, cm, hM)
	a = m.M
	if aw == 0 {
		goto b5
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		X = aw
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eF + 1
	X = aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto aB
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aC
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	if ax != 0 {
		goto b6
	}
	aO = c
	aP = g
	aQ = e
	aR = d
	aS = h
	aT = 289
	aU = c
	goto w
aD:
	bt = c
	bu = g
	bv = 0
	aE = g
	bw = d
	bx = h
	by = 289
	bz = c
	goto af
b5:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b7
	}
	hN = m.G15
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, eG, hO)
	a = m.M
	if hP == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eH = Fn5983(m, cm)
	a = m.M
	if eH == 0 {
		goto aD
	}
	X = eH
	goto aA
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, hT, b+64, int32(-2147483646), int32(0))
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if bk != 0 {
		goto b8
	}
	aB = 289
n:
	i = c
	j = g
	k = d
	l = h
	n = aB
	goto a
b8:
	eQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
b9:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + 1
ca:
	eU = 290
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[18])))
	ay = Fn5969(m, hV)
	a = m.M
	if ay == 0 {
		aG = c
		aH = g
		aI = e
		Y = d
		aJ = g
		aK = d
		aL = h
		aM = eU
		aN = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	az = m.Env.PyObject_VectorcallMethod(m, hX, b+64, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	if az == 0 {
		eZ = 0
		aG = c
		aH = g
		aI = e
		Y = d
		aJ = eZ
		aK = d
		aL = h
		aM = eU
		aN = eZ
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bl = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto aK
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	if bl == 0 {
		aB = 290
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e4 {
		goto aL
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5
	if e5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto aM
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if bm == 0 {
		aB = 291
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e9 {
		goto aN
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fa
	if fa != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aN:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fb + 1
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fc + 1
cd:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), fd)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto aO
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	if aA == 0 {
		aO = c
		aP = g
		aQ = e
		aR = d
		aS = h
		aT = 292
		aU = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bn = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto aP
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fh
	if fh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		goto aQ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fj
	if fj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	if bn == 0 {
		aB = 292
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fm + 1
ce:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fo = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483647), fn)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto aS
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	if fo != 0 {
		a0 = c
		a1 = g
		a2 = e
		a3 = fo
		a4 = d
		a5 = h
		goto v
	}
	aB = 293
	goto n
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, c5, g7, ba, c6, bZ, c7, b0, c8, g8, g9, b1, c9, b2, da int32
	var bb, ha, hb, hc, hd, he, db, b3, b4, dc, hf, dd, de, b5, ab, ac int32
	var hg, hh, hi, hj, df, hk, i, F, hl, hm, hn, dg, dh, di, aF, dj int32
	var u, ho, dk, hp, hq, hr, hs, aG, b6, dl, dm, ht, dn, do, hu, hv int32
	var hw, hx, hy, dp, hz, dq, hA, aH, dr, hB, ds, dt, aI, du, dv, hC int32
	var hD, dw, dx, dy, hE, b7, hF, aJ, dz, hG, dA, dB, hH, hI, hJ, b8 int32
	var hK, aK, b9, dC, hL, hM, ca, hN, hO, y, dD, dE, hP, hQ, dF, ad int32
	var dG, dH, dI, dJ, hR, hS, hT, U, dK, dL, f, dM, hU, cb, hV, aL int32
	var dN, dO, hW, hX, hY, dP, G, hZ, dQ, h0, dR, h1, h2, H, V, dS int32
	var dT, h3, h4, cc, cd, dU, dV, dW, dX, dY, aM, ae, dZ, c, d0, d1 int32
	var d2, d3, ce, h5, h6, h7, h8, d4, d5, d6, W, h9, ia, ib, d7, d8 int32
	var d9, bc, cf, ic, id, ie, ea, eb, ig, ih, z, ec, ed, ee, ef, ii int32
	var ij, cg, eg, eh, ch, ei, ej, ek, X, el, af, ik, il, t, em, en int32
	var eo, im, in, ep, eq, bd, er, io, ci, be, es, ip, et, cj, eu, ev int32
	var aN, iq, ir, is, it, ck, ew, ex, ey, iu, iv, iw, bf, ez, bg, eA int32
	var cl, eB, eC, eD, cm, eE, aO, aP, aQ, eF, eG, v, eH, eI, ix, iy int32
	var bh, ag, eJ, iz, ah, iA, aR, eK, iB, iC, bi, eL, eM, eN, eO, eP int32
	var eQ, d, g, e, iD, eR, iE, iF, iG, iH, aS, cn, eS, eT, iI, eU int32
	var iJ, iK, iL, iM, iN, eV, iO, eW, iP, aT, eX, iQ, eY, iR, iS, co int32
	var eZ, iT, e0, iU, e1, iV, iW, Y, e2, iX, iY, e3, e4, e5, iZ, cp int32
	var e6, i0, i1, bj, e7, e8, i2, cq, e9, i3, i4, bk, fa, fb, fc, j int32
	var i5, fd, fe, i6, i7, i8, aU, cr, ff, fg, i9, fh, ja, jb, jc, jd int32
	var je, fi, jf, fj, jg, aV, fk, jh, fl, fm, bl, ji, fn, jj, fo, jk int32
	var jl, cs, Z, jm, fp, jn, fq, jo, jp, aa, jq, jr, bm, fr, fs, w int32
	var h, js, jt, ju, jv, ft, fu, jw, jx, ai, fv, jy, jz, aj, fw, fx int32
	var bn, ct, fy, fz, fA, fB, B, jA, jB, jC, jD, fC, fD, jE, jF, bo int32
	var fE, fF, k, jG, jH, fG, fH, C, cu, jI, fI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bp, A, cv, jU, fJ, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, bq, fK, D, cw, j6, fL, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, br, cx, cy, cz, cA, cB, cC, I, cD int32
	var ki, fM, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, bs, J, ku int32
	var kv, fN, fO, kw, kx, ky, kz, bt, bu, bv, bw, fP, fQ, ak, fR, fS int32
	var fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, cE, f9, ga, gb, gc, gd, ge, gf, cF, cG, cH, gg, gh, kA, kB int32
	var kC, kD, kE, cI, cJ, cK, cL, cM, x, cN, cO, al, cP, cQ, gi, gj int32
	var gk, gl, cR, gm, gn, gp, gq, cS, am, by, E, gr, gs, aW, an, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, gt, gu, bz, bA, bB, ao, bC int32
	var bD, bE, bF, bG, bH, bI, gv, gw, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, gx, gy, ap, aq int32
	var ar, as, at, L, au, av, aw, gz, gA, ax, a7, ay, az, aA, aB, aC int32
	var aD, aE, gB, gC, gD, gE, c3, c4, gF, gG, gH, bT, l, n, o, p int32
	var q, r, s, gI, N, O, P, Q, R, S, T, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, K, bU, gX, gY, bV, gZ, g0 int32
	var a8, bW, kF, kG, kH, bX, g1, g2, bY, g3, g4, g5, a9 int32
	var kI int64
	_, _, _, _, _ = hc, it, iw, kE, kH
	g6 = m.G0
	b = g6 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	c5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	kI = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto f
	}
	if ba == 0 {
		goto O
	}
	c6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto P
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 75073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 24961
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bb+94797, b+48)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	g5 = m.G1
	Fn8063(m, g5+75020, 613, g5+1558)
	a = m.M
	a9 = 0
h:
	m.G0 = b + 144
	return a9
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX == 0 {
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		goto g
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g2
	if g2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW + 75073
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW + 24961
	kF = m.G10
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bW+94797, b+80)
	a = m.M
	goto f
aW:
	a8 = ab + 2
	goto b
aX:
	a8 = ab + 3
	goto b
i:
	hk = m.G12
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hk == F {
		goto Q
	}
	hl = m.G11
	if F == hl {
		goto Q
	}
	hm = m.G5
	if F != hm {
		goto aY
	}
Q:
	hn = m.G12
	di = base.B2i32(F == hn)
aZ:
	if di == 0 {
		goto a0
	}
	aF = 0
	dj = 1
	u = Fn8344(m, F, -1, dj)
	a = m.M
	if u == aF {
		dn = aF
		goto R
	}
	ho = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[21])))
	if u == dk {
		aI = dj
		goto j
	}
	hp = m.G5
	if u == hp {
		aI = 0
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hr = m.G20
	if hq != hr {
		goto a1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hs != 1 {
		goto a2
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b6 = aG & 32
	dl = int32(uint32(aG)>>2) & 7
	if dl == 1 {
		goto a3
	}
	if dl != 2 {
		goto a4
	}
	if b6 == 0 {
		goto a5
	}
	if aG&64 != 0 {
		goto a6
	}
	dm = 28
a7:
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(u+dm))))
	aH = ht
k:
	if aH == 115 {
		aI = 1
		goto j
	}
a2:
	aI = 0
j:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aI == 0 {
		goto a8
	}
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G20
	if hC != hD {
		goto a9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dw + 1
ba:
	am = i
bb:
	by = m.Env.PyObject_Format(m, am, F)
	a = m.M
	if by != 0 {
		goto bc
	}
	E = 0
	aW = E
	an = am
	aX = E
	aY = E
	aZ = E
	a0 = 628
	a1 = E
	a2 = E
	a3 = E
	a4 = E
	a5 = E
	a6 = E
r:
	gt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if aZ == 0 {
		cT = a5
		cU = aX
		cV = aW
		cW = aY
		cX = a4
		cY = a0
		cZ = a1
		c0 = a2
		c1 = a6
		c2 = a3
		goto bd
	}
	bz = aW
	bA = aX
	bB = aY
	ao = aZ
	bC = a0
	bD = a1
	bE = a2
	bF = a3
	bG = a4
	bH = a5
	bI = a6
s:
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	cT = bH
	cU = bA
	cV = bz
	cW = bB
	cX = bG
	cY = bC
	cZ = bD
	c0 = bE
	c1 = bI
	c2 = bF
bd:
	if cW == 0 {
		ap = cT
		aq = cU
		ar = cV
		as = cX
		at = cY
		L = cZ
		au = c0
		av = c1
		aw = c2
		goto l
	}
	bJ = cT
	bK = cU
	bL = cV
	bM = cW
	bN = cX
	bO = cY
	bP = cZ
	bQ = c0
	bR = c1
	bS = c2
be:
	gx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gx {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gy
	if gy != 0 {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ap = bJ
	aq = bK
	ar = bL
	as = bN
	at = bO
	L = bP
	au = bQ
	av = bR
	aw = bS
l:
	if L == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if aq != 0 {
		goto bf
	}
	l = ap
	n = ar
	o = aw
	p = as
	q = at
	r = au
	s = av
a:
	gI = m.G1
	Fn8063(m, gI+75020, q, gI+1558)
	a = m.M
	N = l
	O = 0
	P = n
	Q = o
	R = p
	S = r
	T = s
m:
	if S == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if T == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gN {
		goto w
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gO
	if gO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gP {
		goto x
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gQ
	if gQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gR {
		goto y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gS
	if gS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		K = O
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gT {
		K = O
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU
	if gU != 0 {
		K = O
		goto c
	}
	gV = O
	gW = Q
bg:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	K = gV
c:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU == 0 {
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gX {
		goto z
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gY
	if gY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV == 0 {
		a9 = K
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gZ {
		a9 = K
		goto h
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g0
	if g0 != 0 {
		a9 = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	a9 = K
	goto h
V:
	db = (2 - l2) & 3
	if db == 0 {
		b5 = l2
		goto bh
	}
	b3 = l2
	b4 = b + 104 + l2<<2
	dc = db
bi:
	hf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hf == 0 {
		a8 = b3
		goto b
	}
	dd = b3 + 1
	de = dc + -1
	if de != 0 {
		b3 = dd
		b4 = b4 + 4
		dc = de
		goto bi
	}
	b5 = dd
bh:
	if uint32(l2+1) < 3 {
		goto i
	}
	ab = b5
	ac = b + 104 + b5<<2
bj:
	hg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hg == 0 {
		a8 = ab
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hh != 0 {
		goto bk
	}
	a8 = ab + 1
	goto b
aT:
	hd = m.G1
	he = Fn8248(m, l3, c6, b+112, b+104, l2, ba, hd+75073)
	a = m.M
	if he < 0 {
		goto f
	}
	goto V
O:
	if l2 != 2 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = da + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto i
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	g8 = m.G1
	g9 = Fn8248(m, l3, c6, b+112, b+104, l2, ba, g8+75073)
	a = m.M
	if g9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto V
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c7 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c7 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	goto P
bk:
	hi = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hi == 0 {
		goto aW
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hj == 0 {
		goto aX
	}
	df = ab + 4
	if df != 2 {
		ab = df
		ac = ac + 16
		goto bj
	}
	goto i
W:
	bT = 0
	l = bT
	n = bT
	o = gF
	p = gG
	q = gH
	r = bT
	s = bT
	goto a
A:
	gF = c3
	gG = 0
	gH = c4
	goto W
B:
	gB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if aD == 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gD {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gE
	if gE != 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	l = ax
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aE
	goto a
Y:
	c3 = aF
	c4 = 632
	goto A
Z:
	cS = 0
	l = cS
	n = cS
	o = gm
	p = gn
	q = gp
	r = gq
	s = cS
	goto a
C:
	gm = cR
	gn = 0
	gp = 636
	gq = f
	goto Z
aa:
	gl = 0
	l = gl
	n = c
	o = gi
	p = gj
	q = gk
	r = f
	s = gl
	goto a
D:
	gi = cP
	gj = 0
	gk = cQ
	goto aa
E:
	al = 0
	bz = c
	bA = al
	bB = cN
	ao = t
	bC = cO
	bD = al
	bE = f
	bF = al
	bG = al
	bH = al
	bI = al
	goto s
ab:
	x = 0
	if cJ == x {
		ap = x
		aq = x
		ar = cI
		as = x
		at = cK
		L = cL
		au = cM
		av = x
		aw = x
		goto l
	}
	aW = cI
	an = cJ
	aX = x
	aY = x
	aZ = x
	a0 = cK
	a1 = cL
	a2 = cM
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	goto r
a8:
	dy = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[22])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[23])))
	hF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hE, b7, hF)
	a = m.M
	if aJ == 0 {
		goto bp
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dz < 1073741824 {
		goto bq
	}
	hG = m.G5
	if aJ == hG {
		goto F
	}
	f = 0
d:
	dM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[22])))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[23])))
	hV = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cb, hV)
	a = m.M
	if aL == 0 {
		goto br
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dN {
		G = aL
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN + 1
	G = aL
ac:
	hZ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[24])))
	h0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dR == 0 {
		goto bs
	}
	h1 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, G, dQ)
	a = m.M
	H = h1
bt:
	if H != 0 {
		goto bu
	}
	V = 0
	bJ = V
	bK = V
	bL = V
	bM = G
	bN = V
	bO = 636
	bP = V
	bQ = f
	bR = V
	bS = V
	goto be
a1:
	dr = 0
	hB = m.Env.PyObject_RichCompare(m, u, dk, int32(2))
	a = m.M
	ds = Fn8277(m, hB)
	a = m.M
	if dr <= ds {
		aI = ds
		goto j
	}
	dt = 0
	cI = dt
	cJ = u
	cK = 627
	cL = dr
	cM = dt
	goto ab
a4:
	if b6 == 0 {
		goto bv
	}
	if aG&64 != 0 {
		goto bw
	}
	dp = 28
bx:
	dq = u + dp
by:
	hA = *(*int32)(unsafe.Add(a, uint32(dq)))
	aH = hA
	goto k
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	aH = hy
	goto k
a3:
	if b6 == 0 {
		goto bz
	}
	if aG&64 != 0 {
		goto bA
	}
	do = 28
bB:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(u+do))))
	aH = hu
	goto k
R:
	c3 = dn
	c4 = 627
	goto A
aY:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dh < dg {
		dn = dg
		goto R
	}
	di = dh
	goto aZ
a6:
	dm = 20
	goto a7
bz:
	hv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	aH = hw
	goto k
bA:
	do = 20
	goto bB
bv:
	hz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dq = hz
	goto by
bw:
	dp = 20
	goto bx
a9:
	dx = m.Env.PyObject_Str(m, i)
	a = m.M
	if dx != 0 {
		am = dx
		goto bb
	}
	c3 = 0
	c4 = 628
	goto A
F:
	ca = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[25])))
	y = Fn8050(m, hO, ca, ca)
	a = m.M
	if y != 0 {
		goto bC
	}
	gF = 0
	gG = ca
	gH = 633
	goto W
ad:
	if 1073741823 < b9 {
		goto ae
	}
	dC = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	hL = m.G5
	if aK == hL {
		goto F
	}
	f = 0
	goto d
bp:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bD
	}
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dB, hI)
	a = m.M
	if hJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	b8 = Fn8070(m, b7)
	a = m.M
	if b8 == 0 {
		goto Y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b8)))
	aK = b8
	b9 = hK
	goto ad
bq:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dA
	aK = aJ
	b9 = dA
	goto ad
ae:
	hM = m.G5
	if aK == hM {
		goto F
	}
	f = 0
	goto d
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dD + 1
bE:
	dE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	dF = 0
	ad = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if ad == 0 {
		gm = 0
		gn = dF
		gp = 634
		gq = y
		goto Z
	}
	dI = 0
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[22])))
	hS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[23])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, ad)
	a = m.M
	if !(dI <= hT) {
		U = 0
		bz = U
		bA = U
		bB = dI
		ao = ad
		bC = 634
		bD = U
		bE = y
		bF = U
		bG = U
		bH = U
		bI = U
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dK {
		f = y
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dL
	if dL != 0 {
		f = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = y
	goto d
br:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bF
	}
	hW = m.G15
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dO, hX)
	a = m.M
	if hY == 0 {
		cR = aF
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dP = Fn8070(m, cb)
	a = m.M
	if dP == 0 {
		cR = aF
		goto C
	}
	G = dP
	goto ac
bs:
	h2 = m.Env.PyObject_GetAttr(m, G, dQ)
	a = m.M
	H = h2
	goto bt
bu:
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto ag
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h4 = m.G21
	if h3 == h4 {
		goto bG
	}
	dY = b + 116
	aM = H
	ae = 0
	dZ = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	c = Fn8056(m, aM, dY, dZ)
	a = m.M
	if ae == 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	ce = 0
	if c == ce {
		cR = ce
		goto C
	}
	h5 = m.G12
	if c == h5 {
		goto ai
	}
	h6 = m.G11
	if c == h6 {
		goto ai
	}
	h7 = m.G5
	if c != h7 {
		goto bI
	}
ai:
	h8 = m.G12
	d6 = base.B2i32(c == h8)
bJ:
	if d6 != 0 {
		goto bK
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto bL
	}
	h9 = m.G1
	ia = m.G6
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+45664)
	a = m.M
	cP = ce
	cQ = 638
	goto D
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dU + 1
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dV + 1
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	dY = b + 112
	aM = cc
	ae = cd
	dZ = 2
	goto bH
bI:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bJ
	}
	gi = 0
	gj = d4
	gk = 637
	goto aa
bK:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bO:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	t = m.Env.PyObject_VectorcallMethod(m, il, b+112, int32(-2147483647), af)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if t != 0 {
		goto bP
	}
	cP = af
	cQ = 640
	goto D
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	d8 = b + 116
	d9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[29])))
	cf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[30])))
	if cf != ic {
		goto bR
	}
	ea = 24
bS:
	eb = *(*int32)(unsafe.Add(a, uint32(bc+ea)))
	if eb == 0 {
		goto al
	}
	ig = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, d8, -2147483646, 0)
	a = m.M
	z = ig
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	ee = 638
	if z != 0 {
		goto bU
	}
	cP = 0
	cQ = ee
	goto D
al:
	ih = m.Env.PyObject_VectorcallDict(m, bc, d8, int32(-2147483646), int32(0))
	a = m.M
	z = ih
	goto bT
bR:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+85)))
	if id&8 == 0 {
		goto al
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	ea = ie
	goto bS
bU:
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ef + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	cg = 0
	eg = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), cg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto H
	}
	ch = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		ej = ch
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei
bW:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	X = 0
	if eg == X {
		l = X
		n = c
		o = cg
		p = X
		q = ee
		r = f
		s = X
		goto a
	}
	N = X
	O = eg
	P = c
	Q = cg
	R = X
	S = f
	T = X
	goto m
bP:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	im = m.G31
	if eo == im {
		goto bX
	}
	in = m.G30
	if eo != in {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ep != 3 {
		aN = ep
		goto an
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		ci = eq
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = er + 1
	io = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = io
bZ:
	be = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	es = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < es {
		et = ci
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = es + 1
	ip = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = ip
b0:
	cj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if eu <= 1073741823 {
		eC = be
		eD = eu
		cm = cj
		eE = bd
		goto ao
	}
	aO = be
	aP = cj
	aQ = bd
ap:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		d = aO
		g = aP
		e = aQ
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG == 0 {
		eN = aO
		eO = t
		eP = aP
		eQ = aQ
		goto aq
	}
	d = aO
	g = aP
	e = aQ
n:
	iD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[32])))
	if g == eR {
		goto ar
	}
	iE = m.G5
	if g == iE {
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = m.G20
	if iF != iG {
		goto b2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iH != 1 {
		goto b3
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cn = aS & 32
	eS = int32(uint32(aS)>>2) & 7
	if eS == 1 {
		goto b4
	}
	if eS != 2 {
		goto b5
	}
	if cn == 0 {
		goto b6
	}
	if aS&64 != 0 {
		goto b7
	}
	eT = 28
b8:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(g+eT))))
	aT = iI
o:
	if aT == 110 {
		eX = 2
		goto b9
	}
b3:
	eX = 3
b9:
	eZ = base.B2i32(2 == eX)
ca:
	if eZ != 0 {
		goto ar
	}
	j = g
e:
	i5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[33])))
	if j == fd {
		bl = j
		goto as
	}
	fe = m.G5
	if j == fe {
		Z = fe
		goto I
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i7 = m.G20
	if i6 != i7 {
		goto cb
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i8 != 1 {
		goto cc
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cr = aU & 32
	ff = int32(uint32(aU)>>2) & 7
	if ff == 1 {
		goto cd
	}
	if ff != 2 {
		goto ce
	}
	if cr == 0 {
		goto cf
	}
	if aU&64 != 0 {
		goto cg
	}
	fg = 28
ch:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(j+fg))))
	aV = i9
p:
	if aV == 98 {
		fk = 2
		goto ci
	}
cc:
	fk = 3
ci:
	fm = base.B2i32(2 == fk)
cj:
	if fm == 0 {
		Z = j
		goto I
	}
	bl = j
as:
	ji = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[34])))
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fo == 0 {
		goto ck
	}
	jk = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, i, fn)
	a = m.M
	cs = jk
cl:
	if cs == 0 {
		goto cm
	}
	w = cs
	h = bl
J:
	js = m.G12
	if d == js {
		goto at
	}
	jt = m.G11
	if d == jt {
		goto at
	}
	ju = m.G5
	if d != ju {
		goto cn
	}
at:
	jv = m.G12
	fu = base.B2i32(d == jv)
co:
	if fu != 0 {
		goto cp
	}
	B = w
K:
	jA = m.G12
	if e == jA {
		goto au
	}
	jB = m.G11
	if e == jB {
		goto au
	}
	jC = m.G5
	if e != jC {
		goto cq
	}
au:
	jD = m.G12
	fD = base.B2i32(e == jD)
cr:
	if fD != 0 {
		goto cs
	}
	k = B
L:
	jG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jH = m.G34
	if jG != jH {
		goto ct
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fG {
		C = i
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fG + 1
	C = i
av:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jI = m.G20
	if cu != jI {
		goto cu
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fI {
		A = e
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fI + 1
	A = e
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jU = m.G20
	if cv != jU {
		goto cv
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		D = k
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fJ + 1
	D = k
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = m.G20
	if cw != j6 {
		goto cw
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		I = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fL + 1
	I = d
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ki = m.G20
	if cD != ki {
		goto cx
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		J = h
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fM + 1
	J = h
az:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	fN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	fO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	kw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bt = 25
	bu = 31
	bv = 2
	bw = 7
	fP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn8292(m, b+112, 5, kw+kx+ky+kz+1, fO<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fO)>>(uint(bv)%32))&bw|(fN<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fN)>>(uint(bv)%32))&bw)|(fP<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fP)>>(uint(bv)%32))&bw)|(fQ<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fQ)>>(uint(bv)%32))&bw))
	a = m.M
	if ak == 0 {
		f0 = J
		goto aA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	bx = m.Env.PyObject_Format(m, C, ak)
	a = m.M
	if bx != 0 {
		goto cy
	}
	fZ = ak
cz:
	ax = d
	a7 = C
	ay = c
	az = k
	aA = h
	aB = 660
	aC = f
	aD = fZ
	aE = e
	goto B
M:
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		goto aF
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	kA = Fn8323(m)
	a = m.M
	if kA != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	kB = m.G1
	kC = m.G24
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+48057, b+32)
	a = m.M
cA:
	cI = c
	cJ = ag
	cK = 640
	cL = cF
	cM = f
	goto ab
aq:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	d = eN
	g = eP
	e = eQ
	goto n
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eH {
		goto aG
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(iy)+112))
	ag = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ag != 0 {
		goto cC
	}
	eJ = 0
	cF = eJ
	cG = ix + 24961
	cH = eJ
	goto M
aH:
	cN = 0
	cO = 640
	goto E
bY:
	v = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if v != 0 {
		goto cB
	}
	goto aH
ao:
	*(*int32)(unsafe.Add(a, uint32(cm))) = eD + 1
	aO = eC
	aP = cm
	aQ = eE
	goto ap
cD:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ez {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ez + 1
cE:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eA {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA + 1
cF:
	cl = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= eB {
		aO = bg
		aP = cl
		aQ = bf
		goto ap
	}
	eC = bg
	eD = eB
	cm = cl
	eE = bf
	goto ao
an:
	if aN < 4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iq = m.G1
	ir = m.G24
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, iq+94881, b)
	a = m.M
	goto aH
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ev == 3 {
		goto cD
	}
	aN = ev
	goto an
cG:
	ck = 0
	ew = 640
	if aN < ck {
		cN = ck
		cO = ew
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	ex = m.G1
	if aN == 1 {
		goto cH
	}
	ey = 24961
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex + ey
	iu = m.G24
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, ex+48057, b+16)
	a = m.M
	cN = ck
	cO = ew
	goto E
cH:
	ey = 95378
	goto cI
cC:
	iz = m.G1
	ah = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ah == 0 {
		cF = 0
		cG = iz + 95378
		cH = 1
		goto M
	}
	iA = m.G1
	aR = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		cF = ah
		cG = iA + 24961
		cH = 2
		goto M
	}
	eK = 0
	iB = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	iC = Fn8324(m, iB, 3)
	a = m.M
	if !(eK <= iC) {
		bi = 0
		aW = c
		an = ag
		aX = aR
		aY = v
		aZ = bi
		a0 = 640
		a1 = ah
		a2 = f
		a3 = bi
		a4 = bi
		a5 = bi
		a6 = eK
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eN = ah
	eO = v
	eP = aR
	eQ = ag
	goto aq
aI:
	bz = c
	bA = f9
	bB = ga
	ao = gb
	bC = gd
	bD = ge
	bE = f
	bF = gf
	bG = gc
	bH = d
	bI = e
	goto s
aJ:
	cE = 0
	f9 = cE
	ga = f5
	gb = f6
	gc = f7
	gd = f8
	ge = cE
	gf = cE
	goto aI
I:
	jm = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[34])))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if fq == 0 {
		goto cJ
	}
	jo = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, i, fp)
	a = m.M
	aa = jo
cK:
	if aa != 0 {
		goto cL
	}
	l = d
	n = c
	o = af
	p = Z
	q = 652
	r = f
	s = e
	goto a
ar:
	iT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[36])))
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if e1 == 0 {
		goto cM
	}
	iV = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = iV
cN:
	if Y != 0 {
		goto cO
	}
	l = d
	n = c
	o = af
	p = g
	q = 644
	r = f
	s = e
	goto a
b1:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[33])))
	co = m.G5
	if iS == co {
		bl = co
		goto as
	}
	Z = co
	goto I
b2:
	iQ = m.Env.PyObject_RichCompare(m, g, eR, int32(2))
	a = m.M
	eY = Fn8277(m, iQ)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto ca
	}
	l = d
	n = c
	o = 0
	p = g
	q = 643
	r = f
	s = e
	goto a
b5:
	if cn == 0 {
		goto cP
	}
	if aS&64 != 0 {
		goto cQ
	}
	eV = 28
cR:
	eW = g + eV
cS:
	iP = *(*int32)(unsafe.Add(a, uint32(eW)))
	aT = iP
	goto o
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	aT = iN
	goto o
b4:
	if cn == 0 {
		goto cT
	}
	if aS&64 != 0 {
		goto cU
	}
	eU = 28
cV:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+eU))))
	aT = iJ
	goto o
b7:
	eT = 20
	goto b8
cT:
	iK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	aT = iL
	goto o
cU:
	eU = 20
	goto cV
cP:
	iO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = iO
	goto cS
cQ:
	eV = 20
	goto cR
cM:
	iW = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = iW
	goto cN
cO:
	e2 = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[37])))
	e3 = Fn8281(m, Y, iY, 4)
	a = m.M
	if !(e2 <= e3) {
		f5 = e2
		f6 = Y
		f7 = g
		f8 = 644
		goto aJ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	if e3 == 0 {
		goto cW
	}
	iZ = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[33])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		bj = cp
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e6 + 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[33])))
	bj = i1
cX:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e7 {
		j = bj
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 == 0 {
		fc = bj
		goto aL
	}
	j = bj
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = fc
	goto e
cW:
	i2 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[38])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e9 {
		bk = cq
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e9 + 1
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[38])))
	bk = i4
cY:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		j = bk
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fb
	if fb != 0 {
		j = bk
		goto e
	}
	fc = bk
	goto aL
cb:
	jh = m.Env.PyObject_RichCompare(m, j, fd, int32(2))
	a = m.M
	fl = Fn8277(m, jh)
	a = m.M
	if 0 <= fl {
		fm = fl
		goto cj
	}
	l = d
	n = c
	o = 0
	p = j
	q = 649
	r = f
	s = e
	goto a
ce:
	if cr == 0 {
		goto cZ
	}
	if aU&64 != 0 {
		goto c0
	}
	fi = 28
c1:
	fj = j + fi
c2:
	jg = *(*int32)(unsafe.Add(a, uint32(fj)))
	aV = jg
	goto p
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd))))
	aV = je
	goto p
cd:
	if cr == 0 {
		goto c3
	}
	if aU&64 != 0 {
		goto c4
	}
	fh = 28
c5:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(j+fh))))
	aV = ja
	goto p
cg:
	fg = 20
	goto ch
c3:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	aV = jc
	goto p
c4:
	fh = 20
	goto c5
cZ:
	jf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fj = jf
	goto c2
c0:
	fi = 20
	goto c1
ck:
	jl = m.Env.PyObject_GetAttr(m, i, fn)
	a = m.M
	cs = jl
	goto cl
cm:
	l = d
	n = c
	o = af
	p = bl
	q = 650
	r = f
	s = e
	goto a
cJ:
	jp = m.Env.PyObject_GetAttr(m, i, fp)
	a = m.M
	aa = jp
	goto cK
cL:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[37])))
	bm = Fn8338(m, aa, jr, 4)
	a = m.M
	if bm == 0 {
		f5 = 0
		f6 = aa
		f7 = Z
		f8 = 652
		goto aJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		w = bm
		h = Z
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fs
	if fs != 0 {
		w = bm
		h = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = bm
	h = Z
	goto J
cn:
	ft = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ft {
		fu = ft
		goto co
	}
	l = d
	n = c
	o = w
	p = h
	q = 654
	r = f
	s = e
	goto a
cy:
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f3 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4
	if f4 != 0 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = d
	O = bx
	P = c
	Q = k
	R = h
	S = f
	T = e
	goto m
aA:
	aW = c
	an = I
	aX = C
	aY = f0
	aZ = A
	a0 = 660
	a1 = D
	a2 = f
	a3 = k
	a4 = h
	a5 = d
	a6 = e
	goto r
N:
	f9 = cy
	ga = cz
	gb = cA
	gc = h
	gd = cB
	ge = cC
	gf = cx
	goto aI
cp:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[37])))
	ai = Fn8338(m, w, jx, 4)
	a = m.M
	if ai == 0 {
		l = d
		n = c
		o = w
		p = h
		q = 655
		r = f
		s = e
		goto a
	}
	fv = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[39])))
	aj = Fn8061(m, ai, jz, fv)
	a = m.M
	if aj == 0 {
		ax = d
		a7 = ai
		ay = c
		az = w
		aA = h
		aB = 655
		aC = f
		aD = fv
		aE = e
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	bn = Fn8290(m, w, aj, 1)
	a = m.M
	if bn == 0 {
		ct = 0
		cx = w
		cy = ct
		cz = ct
		cA = aj
		cB = 655
		cC = ct
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fy {
		goto aO
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fz
	if fz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aO:
	fA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fA {
		B = bn
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fB
	if fB != 0 {
		B = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = bn
	goto K
cq:
	fC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cr
	}
	l = d
	n = c
	o = B
	p = h
	q = 657
	r = f
	s = e
	goto a
cs:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[40])))
	bo = Fn8271(m, B, jF, 2, 1)
	a = m.M
	if bo == 0 {
		l = d
		n = c
		o = B
		p = h
		q = 658
		r = f
		s = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		k = bo
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fF
	if fF != 0 {
		k = bo
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = bo
	goto L
ct:
	fH = m.Env.PyNumber_Long(m, i)
	a = m.M
	if fH != 0 {
		C = fH
		goto av
	}
	l = d
	n = c
	o = k
	p = h
	q = 660
	r = f
	s = e
	goto a
cu:
	jJ = m.G34
	if cu != jJ {
		goto c6
	}
	jK = m.G34
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bp = jM
aP:
	if bp != 0 {
		A = bp
		goto aw
	}
	fZ = 0
	goto cz
c6:
	jN = m.G33
	if cu == jN {
		jO = m.G33
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bp = jQ
		goto aP
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[41])))
	jT = m.Env.PyObject_Format(m, e, jS)
	a = m.M
	bp = jT
	goto aP
cv:
	jV = m.G34
	if cv != jV {
		goto c7
	}
	jW = m.G34
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+44))
	jY = m.T0[jX].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bq = jY
aQ:
	if bq != 0 {
		D = bq
		goto ax
	}
	fK = 0
	cx = k
	cy = C
	cz = fK
	cA = A
	cB = 660
	cC = fK
	goto N
c7:
	jZ = m.G33
	if cv == jZ {
		j0 = m.G33
		j1 = *(*int32)(unsafe.Add(a, uint32(j0)+44))
		j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bq = j2
		goto aQ
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[41])))
	j5 = m.Env.PyObject_Format(m, k, j4)
	a = m.M
	bq = j5
	goto aQ
cw:
	j7 = m.G34
	if cw != j7 {
		goto c8
	}
	j8 = m.G34
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
	ka = m.T0[j9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	br = ka
aR:
	if br != 0 {
		I = br
		goto ay
	}
	cx = k
	cy = C
	cz = 0
	cA = A
	cB = 660
	cC = D
	goto N
c8:
	kb = m.G33
	if cw == kb {
		kc = m.G33
		kd = *(*int32)(unsafe.Add(a, uint32(kc)+44))
		ke = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		br = ke
		goto aR
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[41])))
	kh = m.Env.PyObject_Format(m, d, kg)
	a = m.M
	br = kh
	goto aR
cx:
	kj = m.G34
	if cD != kj {
		goto c9
	}
	kk = m.G34
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+44))
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bs = km
aS:
	if bs != 0 {
		J = bs
		goto az
	}
	f0 = 0
	goto aA
c9:
	kn = m.G33
	if cD == kn {
		ko = m.G33
		kp = *(*int32)(unsafe.Add(a, uint32(ko)+44))
		kq = m.T0[kp].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bs = kq
		goto aS
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[41])))
	kt = m.Env.PyObject_Format(m, h, ks)
	a = m.M
	bs = kt
	goto aS
bc:
	gr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gr {
		K = by
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gs
	if gs == 0 {
		gV = by
		gW = am
		goto bg
	}
	K = by
	goto c
bf:
	ax = ap
	a7 = aq
	ay = ar
	az = aw
	aA = as
	aB = at
	aC = au
	aD = 0
	aE = av
	goto B
}
func Fn9727(m *base.Module, l0 int32) int32 {
	a := m.M
	var et, b, eu, bj, ev, ew, ex, bk, bl, aC, aO, bm, bn, bo, bp, bq int32
	var br, aP, ey, ez, eA, eB, aQ, bs, aR, bt, eC, bu, aS, eD, bv, eE int32
	var bw, bx, by, bz, bA, bB, bC, aT, o, ae, bD, bE, aU, eF, eG, O int32
	var aD, F, eH, eI, bF, bG, eJ, bH, bI, aV, af, eK, eL, aW, aE, aX int32
	var aY, aF, aG, aZ, aH, a0, a1, eM, eN, bJ, bK, aI, eO, aJ, bL, bM int32
	var eP, bN, bO, eQ, G, bP, eR, bQ, eS, bR, eT, bS, eU, bT, eV, bU int32
	var eW, bV, bW, bX, a2, eX, eY, eZ, bY, e0, bZ, ag, b0, b1, b2, b3 int32
	var e1, e2, b4, e3, e4, e5, e6, a3, e7, e8, e9, fa, a4, fb, fc, b5 int32
	var fd, fe, u, a5, ff, fg, H, fh, fi, fj, b6, P, b7, b8, fk, fl int32
	var fm, b9, ca, aK, fn, fo, Q, cb, fp, fq, fr, cc, cd, ce, fs, ft int32
	var I, cf, fu, cg, R, fv, fw, fx, ch, ci, cj, ck, cl, fy, fz, J int32
	var cm, fA, cn, S, fB, fC, fD, co, cp, cq, cr, a6, fE, fF, fG, t int32
	var cs, ct, aL, cu, T, fH, fI, fJ, cv, cw, U, fK, fL, fM, cx, cy int32
	var cz, cA, cB, fN, fO, K, cC, fP, cD, V, fQ, fR, fS, cE, cF, cG int32
	var cH, cI, fT, fU, L, cJ, fV, cK, W, fW, fX, fY, cL, cM, cN, cO int32
	var fZ, f0, z, f1, cP, f2, cQ, f3, f4, N, cR, cS, f5, f6, ah, X int32
	var cT, cU, cV, cW, cX, cY, f7, f8, f9, cZ, c0, v, a7, c1, c2, ga int32
	var gb, gc, ai, gd, ge, gf, gg, A, gh, aj, c3, gi, gj, gk, c4, c5 int32
	var c6, gl, gm, ak, Y, c7, c8, c9, gn, gp, gq, da, db, q, a8, dc int32
	var gr, gs, gt, dd, gu, gv, gw, al, gx, gy, gz, gA, B, gB, am, de int32
	var gC, gD, gE, df, dg, p, aM, dh, gF, gG, gH, di, gI, gJ, gK, dj int32
	var gL, gM, gN, an, gO, gP, gQ, gR, w, gS, gT, a9, dk, ao, dl, gU int32
	var gV, gW, dm, dn, j, ap, do, gX, gY, gZ, dp, g0, g1, g2, dq, g3 int32
	var g4, g5, dr, g6, g7, g8, aq, g9, ha, hb, hc, x, hd, he, ba, ds int32
	var ar, dt, hf, hg, hh, du, dv, y, dw, dx, hi, hj, hk, as, hl, hm int32
	var hn, ho, C, hp, at, dy, hq, hr, hs, dz, dA, r, bb, dB, ht, hu int32
	var hv, dC, hw, hx, hy, au, hz, hA, hB, hC, D, hD, av, dD, hE, hF int32
	var hG, dE, dF, s, bc, dG, hH, hI, hJ, dH, hK, hL, hM, aw, hN, hO int32
	var hP, hQ, E, hR, ax, dI, hS, hT, hU, dJ, dK, dL, hV, hW, ay, hX int32
	var hY, Z, dM, dN, dO, hZ, h0, h1, dP, dQ, dR, h2, h3, az, h4, h5 int32
	var aa, dS, dT, dU, h6, h7, h8, dV, dW, dX, h9, ia, aA, ib, ic, ab int32
	var dY, dZ, d0, id, ie, ig, d1, d2, aB, ih, ii, ij, ac, d3, ik, il int32
	var im, d4, d5, ad, d6, in, io, ip, d7, d8, e, f, d9, ea, k, l int32
	var eb, ec, n, g, i, h, ed, ee, ef, eg, eh, bd, be, ei, ej, iq int32
	var ir, is, bf, bg, ek, el, em, en, c, d, it, eo, iu, iv, bh, ep int32
	var aN, iw, eq, er, ix, iy, iz, iA, iB, iC, es, bi int32
	var iD, iE int64
	_, _, _, _, _, _, _, _ = eC, gh, gB, gS, hd, hp, hD, hR
	et = m.G0
	b = et - 256
	m.G0 = b
	eu = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[42])))
	if bj == 0 {
		goto ae
	}
	if bj != l0 {
		goto af
	}
	bi = 0
q:
	m.G0 = b + 256
	return bi
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bk + 1
ag:
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[42]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43]))) = aC
	aO = 0
	if aC != 0 {
		goto ah
	}
	c = aO
	d = 1
a:
	it = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[42])))
	if eo == 0 {
		goto ai
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[43])))
	if c^1|base.B2i32(iv == 0) != 0 {
		aN = eo
		goto aj
	}
	bh = m.G1
	Fn9738(m, bh+6458, d, bh+3532)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
	if ep == 0 {
		goto f
	}
	aN = ep
aj:
	iw = m.G1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[42]))) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
f:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[42])))
	if iC != 0 {
		goto ak
	}
	es = -1
al:
	bi = es
	goto q
af:
	ev = m.G1
	ew = m.G6
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+87511)
	a = m.M
	bi = -1
	goto q
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bm {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bm + 1
am:
	bn = m.G1
	bo = m.Env.PyImport_AddModuleRef(m, bn+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[44]))) = bo
	if bo == 0 {
		c = aO
		d = 1
		goto a
	}
	bp = m.G1
	bq = m.Env.PyImport_AddModuleRef(m, bp+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[45]))) = bq
	if bq == 0 {
		c = aO
		d = 1
		goto a
	}
	br = 0
	aP = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[42])))
	ez = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[44])))
	eA = m.Env.PyObject_SetAttrString(m, ey, aP+76223, ez)
	a = m.M
	if !(br <= eA) {
		c = br
		d = 1
		goto a
	}
	eB = m.G7
	aQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if aQ&-65536 == 51314688 {
		goto an
	}
	bs = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aQ)>>(uint(bs)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR + 6463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 49329
	bt = b + 48
	eC = m.Env.PyOS_snprintf(m, bt, int32(200), aR+66380, b+bs)
	a = m.M
	bu = 1
	aS = 0
	eD = m.Env.PyErr_WarnEx(m, aS, bt, bu)
	a = m.M
	if eD < aS {
		c = aS
		d = bu
		goto a
	}
an:
	bv = 0
	eE = m.G1
	bw = m.Env.PyTuple_New(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[46]))) = bw
	if bw == 0 {
		c = bv
		d = 1
		goto a
	}
	bx = 0
	by = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, by+95378, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyUnicode_FromStringAndSize(m, bB+95378, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48]))) = bC
	if bC == 0 {
		c = bA
		d = 1
		goto a
	}
	aT = 0
	o = m.Env.PyBytes_FromStringAndSize(m, aT, int32(1313))
	a = m.M
	if o == aT {
		c = aT
		d = 1
		goto a
	}
	ae = o + 16
	bD = 0
	bE = bD
	aU = bD
ao:
	eF = m.G1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+536016+aU))))
	O = bE
	aD = eG | 65280
	F = aU + 1
ap:
	if aD&1 == 0 {
		goto aq
	}
	eH = m.G1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+536016+F))))
	*(*uint8)(unsafe.Add(a, uint32(ae+O))) = uint8(eI)
	bF = 1
	aF = O + bF
	aG = F + bF
ar:
	if 1313 <= uint32(aF) {
		goto as
	}
	if aD&512 == 0 {
		bE = aF
		aU = aG
		goto ao
	}
	O = aF
	aD = int32(uint32(aD) >> 1)
	F = aG
	goto ap
as:
	if aG != 992 {
		goto at
	}
	aZ = 0
	aH = aZ
	a0 = aZ
	a1 = aZ
au:
	eM = m.G1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+535712+aH))))
	bJ = eN & 63
	bK = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ae+a0, bJ, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if aI == bK {
		aJ = aI
		goto r
	}
	if uint32(a1) < 8 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aJ = eO
r:
	if aJ != 0 {
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	c = 0
	d = 1
	goto a
aq:
	bG = F + 2
	eJ = m.G1
	bH = eJ + 536016 + F
	bI = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	aV = bI & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	if bI <= -1 {
		goto aw
	}
	aW = bG
	aE = af
	aX = aV
s:
	aY = aE + 3
	if aY == 0 {
		goto ax
	}
	base.MemoryCopy(m, ae+O, ae+(O-(aX+aE))+-3, aY)
ax:
	aF = aY + O
	aG = aW
	goto ar
aw:
	if !(base.I32_extend8_s(af) < 0) {
		aW = bG
		aE = af & 31
		aX = af<<2&384 + aV
		goto s
	}
	eK = m.G1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+536016+F+2))))
	aW = F + 3
	aE = eL
	aX = af<<7&16256 + aV
	goto s
t:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = em
	d = en
	goto a
at:
	iq = m.G1
	ir = m.G6
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	m.Env.PyErr_SetString(m, is, iq+64509)
	a = m.M
	bf = 0
	bg = 1
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		c = bf
		d = bg
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		c = bf
		d = bg
		goto a
	}
	em = bf
	en = bg
	goto t
ay:
	eQ = m.G1
	G = ae + bN
	bP = m.Env.PyBytes_FromStringAndSize(m, G, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[49]))) = bP
	if bP == 0 {
		goto g
	}
	eR = m.G1
	bQ = m.Env.PyBytes_FromStringAndSize(m, G+34, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[50]))) = bQ
	if bQ == 0 {
		goto g
	}
	eS = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, G+75, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[51]))) = bR
	if bR == 0 {
		goto g
	}
	eT = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, G+134, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[52]))) = bS
	if bS == 0 {
		goto g
	}
	eU = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, G+155, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[53]))) = bT
	if bT == 0 {
		goto g
	}
	eV = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, G+172, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54]))) = bU
	if bU == 0 {
		goto g
	}
	eW = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, G+200, int32(108))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[55]))) = bV
	if bV == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	a2 = 120
az:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX+920276+a2)))
	eZ = m.Env.PyObject_Hash(m, eY)
	a = m.M
	if eZ == -1 {
		goto i
	}
	bY = a2 + 4
	if bY != 452 {
		a2 = bY
		goto az
	}
	e0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	bZ = 1
	ag = m.Env.PyTuple_Pack(m, bZ, b)
	a = m.M
	if ag == 0 {
		goto aA
	}
	b0 = m.G1
	b1 = Fn9728(m, 0, b0+781040, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[56]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		b4 = b1
		goto aB
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3
	if b3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aC:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[56])))
	b4 = e2
aB:
	if b4 != 0 {
		goto aD
	}
aA:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		n = bZ
		goto d
	}
aD:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 != 0 {
		goto h
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[57])))
	if e6 == 0 {
		goto aE
	}
	a3 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[42])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[58])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[59])))
	fa = m.Env.PyObject_SetAttr(m, e7, e8, e9)
	a = m.M
	if fa < 0 {
		goto h
	}
aE:
	a4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a4 == 0 {
		goto h
	}
	fb = m.G1
	fc = m.Env.PyDict_GetItemString(m, a4, fb+6463)
	a = m.M
	if fc != 0 {
		goto aF
	}
	b5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[42])))
	fe = m.Env.PyDict_SetItemString(m, a4, b5+6463, fd)
	a = m.M
	if fe < 0 {
		goto h
	}
aF:
	u = m.G1
	a5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63]))) = u + 920696
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64]))) = u + 920652
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65]))) = u + 920580
	ff = Fn9729(m)
	a = m.M
	if ff < 0 {
		goto h
	}
	fg = Fn9730(m)
	a = m.M
	if fg < 0 {
		goto h
	}
	H = 1
	fh = Fn9731(m)
	a = m.M
	if 0 <= fh {
		goto aG
	}
	c = H
	d = 1
	goto a
av:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+920276+aH+120))) = aJ
	bN = a0 + bJ
	bO = a1 + 1
	if bO != 76 {
		aH = aH + 4
		a0 = bN
		a1 = bO
		goto au
	}
	goto ay
g:
	bd = 0
	be = 1
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ei {
		c = bd
		d = be
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ej
	if ej == 0 {
		em = bd
		en = be
		goto t
	}
	c = bd
	d = be
	goto a
h:
	eh = 1
	c = eh
	d = eh
	goto a
c:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if h == 0 {
		c = H
		d = g
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		c = H
		d = g
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg != 0 {
		c = H
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = H
	d = g
	goto a
w:
	c = 1
	d = 16
	goto a
d:
	c = 1
	d = n
	goto a
aG:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[66])))
	b6 = 0
	P = Fn9732(m, fj, b6, b6)
	a = m.M
	if P == 0 {
		c = H
		d = 6
		goto a
	}
	b7 = 0
	b8 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[43])))
	fl = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[66])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, P)
	a = m.M
	if !(b7 <= fm) {
		g = 6
		i = P
		h = b7
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	aK = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[67])))
	Q = Fn9732(m, fo, aK, aK)
	a = m.M
	if Q == 0 {
		c = H
		d = 7
		goto a
	}
	cb = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[43])))
	fq = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[67])))
	fr = m.Env.PyDict_SetItem(m, fp, fq, Q)
	a = m.M
	if !(0 <= fr) {
		g = 7
		i = Q
		h = aK
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[69])))
	I = Fn9732(m, ft, b+48, 1)
	a = m.M
	if I == 0 {
		c = 1
		d = 8
		goto a
	}
	cf = 8
	fu = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	R = Fn9733(m, I, cg)
	a = m.M
	if R == 0 {
		g = cf
		i = I
		h = aK
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[43])))
	fx = m.Env.PyDict_SetItem(m, fw, cg, R)
	a = m.M
	if !(0 <= fx) {
		g = cf
		i = I
		h = R
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto A
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cl = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[71])))
	J = Fn9732(m, fz, b+48, 1)
	a = m.M
	if J == 0 {
		c = 1
		d = 9
		goto a
	}
	cm = 9
	fA = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[70])))
	S = Fn9733(m, J, cn)
	a = m.M
	if S == 0 {
		g = cm
		i = J
		h = 0
		goto c
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[43])))
	fD = m.Env.PyDict_SetItem(m, fC, cn, S)
	a = m.M
	if fD < 0 {
		g = cm
		i = J
		h = S
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	a6 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[74])))
	t = Fn9732(m, fG, b+48, 2)
	a = m.M
	if t == 0 {
		c = 1
		d = 12
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[73])))
	aL = 12
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[72])))
	T = Fn9733(m, t, cu)
	a = m.M
	if T == 0 {
		g = aL
		i = t
		h = 0
		goto c
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[43])))
	fJ = m.Env.PyDict_SetItem(m, fI, cu, T)
	a = m.M
	if fJ < 0 {
		g = aL
		i = t
		h = T
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = Fn9733(m, t, ct)
	a = m.M
	if U == 0 {
		g = aL
		i = t
		h = 0
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[43])))
	fM = m.Env.PyDict_SetItem(m, fL, ct, U)
	a = m.M
	if fM < 0 {
		g = aL
		i = t
		h = U
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cB = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[76])))
	K = Fn9732(m, fO, b+48, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 13
		goto a
	}
	cC = 13
	fP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[75])))
	V = Fn9733(m, K, cD)
	a = m.M
	if V == 0 {
		g = cC
		i = K
		h = 0
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[43])))
	fS = m.Env.PyDict_SetItem(m, fR, cD, V)
	a = m.M
	if fS < 0 {
		g = cC
		i = K
		h = V
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cI = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[78])))
	L = Fn9732(m, fU, b+48, 1)
	a = m.M
	if L == 0 {
		c = 1
		d = 14
		goto a
	}
	cJ = 14
	fV = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[77])))
	W = Fn9733(m, L, cK)
	a = m.M
	if W == 0 {
		g = cJ
		i = L
		h = 0
		goto c
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[43])))
	fY = m.Env.PyDict_SetItem(m, fX, cK, W)
	a = m.M
	if fY < 0 {
		g = cJ
		i = L
		h = W
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[66])))
	z = Fn9734(m, f0)
	a = m.M
	if z == 0 {
		goto w
	}
	f1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[79])))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cQ == 0 {
		goto aH
	}
	f3 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	N = f3
aI:
	if N != 0 {
		goto aJ
	}
	k = 16
	l = z
e:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		n = k
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = 1
	d = k
	goto a
aH:
	f4 = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	N = f4
	goto aI
aJ:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[58])))
	ah = Fn9734(m, f6)
	a = m.M
	if ah != 0 {
		goto aK
	}
	e = 16
	f = N
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		n = e
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	X = Fn9735(m, N, b+52, -2147483647)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if X == 0 {
		goto w
	}
	cX = 0
	cY = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[43])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[80])))
	f9 = m.Env.PyDict_SetItem(m, f7, f8, X)
	a = m.M
	if !(cX <= f9) {
		g = 16
		i = X
		h = cX
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		goto N
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = 1
		d = 19
		goto a
	}
	a7 = 0
	c1 = 19
	c2 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[81])))
	gb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[73])))
	gc = m.Env.PyDict_SetItem(m, v, ga, gb)
	a = m.M
	if gc < a7 {
		g = c1
		i = v
		h = a7
		goto c
	}
	ai = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[83])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[43])))
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
	A = Fn9736(m, ai+780928, gd, ge, gf, gg)
	a = m.M
	if A == 0 {
		g = c1
		i = v
		h = a7
		goto c
	}
	gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	if aj == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	c3 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[43])))
	gj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[82])))
	gk = m.Env.PyDict_SetItem(m, gi, gj, A)
	a = m.M
	if !(0 <= gk) {
		e = 19
		f = A
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto O
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	c6 = 44
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[82])))
	ak = Fn9734(m, gm)
	a = m.M
	if ak == 0 {
		n = c6
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Y = Fn9735(m, ak, b+52, -2147483648)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if Y == 0 {
		n = c6
		goto d
	}
	c9 = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[85])))
	gq = m.Env.PyDict_SetItem(m, gn, gp, Y)
	a = m.M
	if !(0 <= gq) {
		e = 44
		f = Y
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = 1
		d = 47
		goto a
	}
	a8 = 47
	dc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[86])))
	gs = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[87])))
	gt = m.Env.PyDict_SetItem(m, q, gr, gs)
	a = m.M
	if gt < 0 {
		e = a8
		f = q
		goto b
	}
	dd = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[81])))
	gv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[87])))
	gw = m.Env.PyDict_SetItem(m, q, gu, gv)
	a = m.M
	if gw < 0 {
		e = a8
		f = q
		goto b
	}
	al = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	gy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[83])))
	gz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	gA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	B = Fn9736(m, al+780944, gx, gy, gz, gA)
	a = m.M
	if B == 0 {
		e = a8
		f = q
		goto b
	}
	gB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	if am == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	de = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[43])))
	gD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[88])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, B)
	a = m.M
	if !(0 <= gE) {
		k = 47
		l = B
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		c = 1
		d = 59
		goto a
	}
	aM = 59
	dh = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[90])))
	gG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	gH = m.Env.PyDict_SetItem(m, p, gF, gG)
	a = m.M
	if gH < 0 {
		k = aM
		l = p
		goto e
	}
	di = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[91])))
	gJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	gK = m.Env.PyDict_SetItem(m, p, gI, gJ)
	a = m.M
	if gK < 0 {
		k = aM
		l = p
		goto e
	}
	dj = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[81])))
	gM = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93])))
	gN = m.Env.PyDict_SetItem(m, p, gL, gM)
	a = m.M
	if gN < 0 {
		k = aM
		l = p
		goto e
	}
	an = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[83])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43])))
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	w = Fn9736(m, an+780960, gO, gP, gQ, gR)
	a = m.M
	if w == 0 {
		k = aM
		l = p
		goto e
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	gT = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a9
	dk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	dl = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[43])))
	gV = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[94])))
	gW = m.Env.PyDict_SetItem(m, gU, gV, w)
	a = m.M
	if !(0 <= gW) {
		e = 59
		f = w
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = 1
		d = 74
		goto a
	}
	ap = 74
	do = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[90])))
	gY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[87])))
	gZ = m.Env.PyDict_SetItem(m, j, gX, gY)
	a = m.M
	if gZ < 0 {
		e = ap
		f = j
		goto b
	}
	dp = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[97])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[93])))
	g2 = m.Env.PyDict_SetItem(m, j, g0, g1)
	a = m.M
	if g2 < 0 {
		e = ap
		f = j
		goto b
	}
	dq = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[91])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[92])))
	g5 = m.Env.PyDict_SetItem(m, j, g3, g4)
	a = m.M
	if g5 < 0 {
		e = ap
		f = j
		goto b
	}
	dr = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[81])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[72])))
	g8 = m.Env.PyDict_SetItem(m, j, g6, g7)
	a = m.M
	if g8 < 0 {
		e = ap
		f = j
		goto b
	}
	aq = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[98])))
	ha = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[83])))
	hb = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[43])))
	hc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
	x = Fn9736(m, aq+780976, g9, ha, hb, hc)
	a = m.M
	if x == 0 {
		e = ap
		f = j
		goto b
	}
	hd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	he = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = ba
	ds = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ds {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ds + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
	if ar == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[43])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[98])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, x)
	a = m.M
	if !(0 <= hh) {
		k = 74
		l = x
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = 1
		d = 95
		goto a
	}
	dw = 95
	dx = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[81])))
	hj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[72])))
	hk = m.Env.PyDict_SetItem(m, y, hi, hj)
	a = m.M
	if hk < 0 {
		k = dw
		l = y
		goto e
	}
	as = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[100])))
	hm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[83])))
	hn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	ho = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[101])))
	C = Fn9736(m, as+780992, hl, hm, hn, ho)
	a = m.M
	if C == 0 {
		k = dw
		l = y
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = y
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
	if at == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	dy = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[43])))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[100])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, C)
	a = m.M
	if !(0 <= hs) {
		e = 95
		f = C
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto U
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = 1
		d = 106
		goto a
	}
	bb = 106
	dB = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[91])))
	hu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[72])))
	hv = m.Env.PyDict_SetItem(m, r, ht, hu)
	a = m.M
	if hv < 0 {
		e = bb
		f = r
		goto b
	}
	dC = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[81])))
	hx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[102])))
	hy = m.Env.PyDict_SetItem(m, r, hw, hx)
	a = m.M
	if hy < 0 {
		e = bb
		f = r
		goto b
	}
	au = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[103])))
	hA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
	hB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[43])))
	hC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	D = Fn9736(m, au+781008, hz, hA, hB, hC)
	a = m.M
	if D == 0 {
		e = bb
		f = r
		goto b
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = r
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	if av == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	dD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[43])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[103])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, D)
	a = m.M
	if !(0 <= hG) {
		k = 106
		l = D
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = 1
		d = 119
		goto a
	}
	bc = 119
	dG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[105])))
	hI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[102])))
	hJ = m.Env.PyDict_SetItem(m, s, hH, hI)
	a = m.M
	if hJ < 0 {
		k = bc
		l = s
		goto e
	}
	dH = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[81])))
	hL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[106])))
	hM = m.Env.PyDict_SetItem(m, s, hK, hL)
	a = m.M
	if hM < 0 {
		k = bc
		l = s
		goto e
	}
	aw = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[107])))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[83])))
	hP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[43])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[108])))
	E = Fn9736(m, aw+781024, hN, hO, hP, hQ)
	a = m.M
	if E == 0 {
		k = bc
		l = s
		goto e
	}
	hR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = s
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	if ax == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dI = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[43])))
	hT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[107])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, E)
	a = m.M
	if !(0 <= hU) {
		e = 119
		f = E
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dJ {
		goto W
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dK
	if dK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	dL = 135
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[88])))
	ay = Fn9734(m, hW)
	a = m.M
	if ay == 0 {
		n = dL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	Z = Fn9735(m, ay, b+52, -2147483647)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto X
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
X:
	if Z == 0 {
		n = dL
		goto d
	}
	dO = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[43])))
	h0 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[110])))
	h1 = m.Env.PyDict_SetItem(m, hZ, h0, Z)
	a = m.M
	if !(0 <= h1) {
		e = 135
		f = Z
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	dR = 136
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[88])))
	az = Fn9734(m, h3)
	a = m.M
	if az == 0 {
		n = dR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5
	aa = Fn9735(m, az, b+52, -2147483647)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if aa == 0 {
		n = dR
		goto d
	}
	dU = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[43])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[112])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, aa)
	a = m.M
	if !(0 <= h8) {
		e = 136
		f = aa
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	dX = 137
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[88])))
	aA = Fn9734(m, ia)
	a = m.M
	if aA == 0 {
		n = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	ab = Fn9735(m, aA, b+52, -2147483647)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ab:
	if ab == 0 {
		n = dX
		goto d
	}
	d0 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[43])))
	ie = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[114])))
	ig = m.Env.PyDict_SetItem(m, id, ie, ab)
	a = m.M
	if !(0 <= ig) {
		e = 137
		f = ab
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	aB = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ii
	iD = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iE
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	ac = Fn9737(m, b+48, 7)
	a = m.M
	if ac == 0 {
		c = 1
		d = 139
		goto a
	}
	d3 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[43])))
	il = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[115])))
	im = m.Env.PyDict_SetItem(m, ik, il, ac)
	a = m.M
	if !(0 <= im) {
		e = 139
		f = ac
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto ad
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		goto h
	}
	d6 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43])))
	io = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[116])))
	ip = m.Env.PyDict_SetItem(m, in, io, ad)
	a = m.M
	if !(0 <= ip) {
		e = 1
		f = ad
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d7 {
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8
	if d8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
ai:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto f
	}
	iy = m.G1
	iz = m.G3
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+6458)
	a = m.M
	goto f
ak:
	es = 0
	goto al
}
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 35087
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24961
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 7248
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+94797, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn10076(m, f2+34933, 591, f2+4010)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 35087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 24961
	h1 = m.G10
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+94797, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn10076(m, fF+34933, 600, fF+4010)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[120])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn10123(m, bR, b+64, a8, b+124, f8+35087)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[121])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn10124(m, l3, b+64, b+96, l2, aq, gb+35087, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[121])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[121])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 7675
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[122])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[123])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G21
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn10068(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[124])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 601
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn10076(m, eZ+34933, eR, eZ+4010)
	a = m.M
	Fn10131(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G12
	if l == hV {
		goto an
	}
	hW = m.G11
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G12
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[124])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 602
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[125])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G21
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[128])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 606
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G12
	if k == gL {
		goto ay
	}
	gM = m.G11
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G12
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 601
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 606
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 609
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[129])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G21
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 608
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[126])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[130])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn10078(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+55662)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 606
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G21
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 602
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G9
	bz = Fn10068(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G9
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 608
	goto e
aM:
	bD = Fn10078(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 608
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[131])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 609
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G30
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12646)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G14
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+45831)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12646)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G14
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+45831)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 34684
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24961
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 7248
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+94797, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn10076(m, f2+34514, 612, f2+4010)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 34684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 24961
	h1 = m.G10
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+94797, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn10076(m, fF+34514, 621, fF+4010)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[120])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn10123(m, bR, b+64, a8, b+124, f8+34684)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[121])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn10124(m, l3, b+64, b+96, l2, aq, gb+34684, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[121])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[121])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 7675
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[122])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[123])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G21
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn10068(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[124])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 622
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn10076(m, eZ+34514, eR, eZ+4010)
	a = m.M
	Fn10131(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G12
	if l == hV {
		goto an
	}
	hW = m.G11
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G12
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[124])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 623
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[133])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G21
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[128])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 627
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G12
	if k == gL {
		goto ay
	}
	gM = m.G11
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G12
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 622
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 627
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 630
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[129])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G21
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 629
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[126])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[134])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn10078(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+55662)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 627
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G21
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 623
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G9
	bz = Fn10068(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G9
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 629
	goto e
aM:
	bD = Fn10078(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 629
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[131])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 630
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G30
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12646)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G14
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+45831)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12646)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G14
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+45831)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn10161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 59119
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24961
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 7248
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+94797, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn10076(m, f2+58969, 685, f2+4010)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 59119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 24961
	h1 = m.G10
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+94797, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn10076(m, fF+58969, 694, fF+4010)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[120])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn10123(m, bR, b+64, a8, b+124, f8+59119)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[121])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn10124(m, l3, b+64, b+96, l2, aq, gb+59119, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[121])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[121])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 7675
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[122])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[123])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G21
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn10068(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[124])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 695
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn10076(m, eZ+58969, eR, eZ+4010)
	a = m.M
	Fn10131(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G12
	if l == hV {
		goto an
	}
	hW = m.G11
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G12
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[124])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 696
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[135])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G21
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[128])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 700
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G12
	if k == gL {
		goto ay
	}
	gM = m.G11
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G12
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 695
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 700
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 703
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[129])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G21
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 702
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[126])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[136])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn10078(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+55662)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 700
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G21
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 696
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G9
	bz = Fn10068(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G9
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 702
	goto e
aM:
	bD = Fn10078(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 702
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[131])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 703
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G30
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12646)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G14
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+45831)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12646)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G14
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+45831)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn10486(m *base.Module, l0 int32) int32 {
	a := m.M
	var gc, d, gd, ch, ge, gf, gg, ci, cj, bc, bF, ck, cl, cm, cn, co int32
	var cp, bG, gh, gi, gj, gk, bH, cq, bI, cr, gl, cs, bJ, gm, ct, gn int32
	var cu, cv, cw, cx, cy, cz, cA, bK, v, aF, cB, cC, bL, gp, gq, al int32
	var bd, S, gr, gs, cD, cE, gt, cF, cG, bM, aG, gu, gv, bN, be, bO int32
	var bP, bf, bg, bQ, bh, bR, bS, gw, cH, cI, bi, gx, bj, cJ, cK, gy int32
	var cL, cM, gz, bk, cN, gA, cO, gB, cP, gC, cQ, cR, cS, bT, gD, gE int32
	var gF, cT, gG, cU, aH, cV, cW, cX, cY, gH, gI, cZ, gJ, gK, gL, gM int32
	var bU, gN, gO, gP, gQ, bV, gR, gS, c0, gT, gU, gV, gW, gX, gY, gZ int32
	var am, g0, g1, c1, an, c2, c3, g2, g3, g4, c4, c5, bl, g5, g6, ao int32
	var c6, g7, g8, g9, c7, c8, c9, ha, hb, T, da, hc, db, ap, dc, hd int32
	var he, hf, dd, de, df, dg, dh, hg, hh, U, di, hi, dj, aq, dk, hj int32
	var hk, hl, dl, dm, dn, do, dp, hm, hn, V, dq, ho, dr, ar, ds, hp int32
	var hq, hr, dt, du, dv, dw, hs, ht, N, hu, dx, hv, dy, hw, hx, W int32
	var dz, dA, hy, hz, aI, as, dB, dC, dD, dE, bW, dF, hA, hB, hC, dG int32
	var dH, hD, hE, O, hF, dI, hG, dJ, hH, hI, X, dK, dL, r, dM, dN int32
	var dO, bm, c, bX, dP, dQ, dR, e, dS, bY, dT, hJ, hK, b, dU, hL int32
	var hM, dV, dW, x, dX, bZ, dY, hN, hO, hP, b0, dZ, hQ, hR, hS, aJ int32
	var hT, hU, hV, hW, F, hX, aK, hY, hZ, h0, d0, h1, h2, d1, d2, d3 int32
	var d4, at, h, d5, d6, h3, h4, h5, d7, d8, h6, h7, h8, d9, ea, h9 int32
	var ia, ib, b1, eb, ic, id, ie, aL, ig, ih, ii, ij, t, ik, bn, il int32
	var im, ec, ed, in, io, P, ip, ee, iq, ef, ir, is, b2, eg, eh, it int32
	var iu, aM, iv, iw, ix, ei, iy, iz, ej, ek, el, em, i, en, au, eo int32
	var iA, iB, iC, ep, eq, iD, iE, iF, er, es, iG, iH, iI, b3, et, iJ int32
	var iK, iL, aN, iM, iN, iO, iP, u, iQ, aO, iR, iS, eu, ev, iT, iU int32
	var Q, iV, ew, iW, ex, iX, iY, b4, ey, ez, iZ, i0, aP, i1, i2, i3 int32
	var eA, i4, i5, eB, eC, eD, eE, aQ, G, b5, eF, i6, i7, i8, aR, i9 int32
	var ja, jb, jc, Y, jd, aS, eG, je, jf, Z, eH, eI, jg, jh, ji, eJ int32
	var jj, jk, eK, eL, eM, eN, eO, jl, jm, aa, jn, eP, eQ, jo, jp, jq int32
	var eR, eS, eT, eU, eV, eW, eX, eY, jr, js, av, eZ, e0, s, e1, e2 int32
	var e3, b6, e4, e5, e6, w, e7, e8, e9, bo, fa, y, b7, fb, jt, ju int32
	var H, fc, jv, jw, fd, fe, ff, jx, jy, R, jz, jA, jB, aT, fg, jC int32
	var jD, aU, fh, fi, fj, aw, fk, fl, fm, fn, jE, jF, jG, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, ax, fy, fz, jH, jI, jJ, fA, fB, fC int32
	var b8, fD, fE, b9, ab, ac, ad, ae, af, fF, bp, bq, br, fG, fH, ca int32
	var fI, fJ, fK, I, J, K, L, fL, z, A, B, C, D, E, bs, bt int32
	var bu, bv, bw, bx, by, ag, ay, az, aA, aB, aC, aD, aE, fM, fN, j int32
	var k, l, n, o, p, q, fO, fP, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, fQ, fR, a7, a8, a9, ba, bb, bz, bA, bB, bC, bD int32
	var fS, fT, ah, ai, aj, ak, fU, fV, fW, fX, fY, fZ, f0, cb, cc, f1 int32
	var f2, jK, jL, jM, cd, ce, f3, f4, f5, f6, f, g, jN, f7, jO, jP int32
	var cf, f8, bE, jQ, f9, ga, jR, jS, jT, jU, jV, jW, gb, cg int32
	_, _, _, _, _, _, _ = gl, hX, ik, iQ, jd, jn, jz
	gc = m.G0
	d = gc - 256
	m.G0 = d
	gd = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[137])))
	if ch == 0 {
		goto at
	}
	if ch != l0 {
		goto au
	}
	cg = 0
x:
	m.G0 = d + 256
	return cg
at:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
av:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[137]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[138]))) = bc
	bF = 0
	if bc != 0 {
		goto aw
	}
	f = bF
	g = 1
a:
	jN = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[137])))
	if f7 == 0 {
		goto ax
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[138])))
	if f^1|base.B2i32(jP == 0) != 0 {
		bE = f7
		goto ay
	}
	cf = m.G1
	Fn10504(m, cf+52846, g, cf+3078)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[137])))
	if f8 == 0 {
		goto e
	}
	bE = f8
ay:
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[137]))) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
e:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[137])))
	if jW != 0 {
		goto az
	}
	gb = -1
aA:
	cg = gb
	goto x
au:
	ge = m.G1
	gf = m.G6
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+92891)
	a = m.M
	cg = -1
	goto x
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
aB:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[139]))) = cm
	if cm == 0 {
		f = bF
		g = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[140]))) = co
	if co == 0 {
		f = bF
		g = 1
		goto a
	}
	cp = 0
	bG = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[137])))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[139])))
	gj = m.Env.PyObject_SetAttrString(m, gh, bG+76223, gi)
	a = m.M
	if !(cp <= gj) {
		f = cp
		g = 1
		goto a
	}
	gk = m.G7
	bH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if bH&-65536 == 51314688 {
		goto aC
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bH)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI + 52851
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bI + 49329
	cr = d + 48
	gl = m.Env.PyOS_snprintf(m, cr, int32(200), bI+66380, d+cq)
	a = m.M
	cs = 1
	bJ = 0
	gm = m.Env.PyErr_WarnEx(m, bJ, cr, cs)
	a = m.M
	if gm < bJ {
		f = bJ
		g = cs
		goto a
	}
aC:
	ct = 0
	gn = m.G1
	cu = m.Env.PyTuple_New(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[141]))) = cu
	if cu == 0 {
		f = ct
		g = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+95378, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[142]))) = cx
	if cx == 0 {
		f = cv
		g = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+95378, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[143]))) = cA
	if cA == 0 {
		f = cy
		g = 1
		goto a
	}
	bK = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bK, int32(1430))
	a = m.M
	if v == bK {
		f = bK
		g = 1
		goto a
	}
	aF = v + 16
	cB = 0
	cC = cB
	bL = cB
aD:
	gp = m.G1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+581312+bL))))
	al = cC
	bd = gq | 65280
	S = bL + 1
aE:
	if bd&1 == 0 {
		goto aF
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+581312+S))))
	*(*uint8)(unsafe.Add(a, uint32(aF+al))) = uint8(gs)
	cD = 1
	bf = al + cD
	bg = S + cD
aG:
	if 1430 <= uint32(bf) {
		goto aH
	}
	if bd&512 == 0 {
		cC = bf
		bL = bg
		goto aD
	}
	al = bf
	bd = int32(uint32(bd) >> 1)
	S = bg
	goto aE
aH:
	if bg != 840 {
		goto aI
	}
	bQ = 0
	bh = bQ
	bR = bQ
	bS = bQ
aJ:
	gw = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(gw+581008+bh))))
	cI = 0
	bi = m.Env.PyUnicode_DecodeUTF8(m, aF+bR, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	if bi == cI {
		bj = bi
		goto y
	}
	if uint32(bS) < 16 {
		bj = bi
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bj = gx
y:
	if bj != 0 {
		goto aK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	f = 0
	g = 1
	goto a
aF:
	cE = S + 2
	gt = m.G1
	cF = gt + 581312 + S
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	bM = cG & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	if cG <= -1 {
		goto aL
	}
	bN = cE
	be = aG
	bO = bM
z:
	bP = be + 3
	if bP == 0 {
		goto aM
	}
	base.MemoryCopy(m, aF+al, aF+(al-(bO+be))+-3, bP)
aM:
	bf = bP + al
	bg = bN
	goto aG
aL:
	if !(base.I32_extend8_s(aG) < 0) {
		bN = cE
		be = aG & 31
		bO = aG<<2&384 + bM
		goto z
	}
	gu = m.G1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+581312+S+2))))
	bN = S + 3
	be = gv
	bO = aG<<7&16256 + bM
	goto z
A:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = f5
	g = f6
	goto a
aI:
	jK = m.G1
	jL = m.G6
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+64509)
	a = m.M
	cd = 1
	ce = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f3 {
		f = ce
		g = cd
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f4
	if f4 != 0 {
		f = ce
		g = cd
		goto a
	}
	f5 = ce
	f6 = cd
	goto A
aN:
	gz = m.G1
	bk = aF + cL
	cN = m.Env.PyBytes_FromStringAndSize(m, bk, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[144]))) = cN
	if cN == 0 {
		goto h
	}
	gA = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, bk+44, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[145]))) = cO
	if cO == 0 {
		goto h
	}
	gB = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, bk+90, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[146]))) = cP
	if cP == 0 {
		goto h
	}
	gC = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, bk+143, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[147]))) = cQ
	if cQ == 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bT = 116
aO:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD+927172+bT)))
	gF = m.Env.PyObject_Hash(m, gE)
	a = m.M
	if gF == -1 {
		goto k
	}
	cT = bT + 4
	if cT != 424 {
		bT = cT
		goto aO
	}
	gG = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	cU = 1
	aH = m.Env.PyTuple_Pack(m, cU, d)
	a = m.M
	if aH == 0 {
		goto aP
	}
	cV = m.G1
	cW = Fn10487(m, 0, cV+792432, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[148]))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cX {
		cZ = cW
		goto aQ
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cY
	if cY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[148])))
	cZ = gI
aQ:
	if cZ != 0 {
		goto C
	}
aP:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto C
	}
	f = cU
	g = 1
	goto a
aK:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy+927172+bh+116))) = bj
	cL = bR + cH
	cM = bS + 1
	if cM != 73 {
		bh = bh + 4
		bR = cL
		bS = cM
		goto aJ
	}
	goto aN
h:
	cb = 1
	cc = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		f = cc
		g = cb
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 == 0 {
		f5 = cc
		f6 = cb
		goto A
	}
	f = cc
	g = cb
	goto a
C:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK != 0 {
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[149])))
	if gM == 0 {
		goto aS
	}
	bU = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[137])))
	gO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[150])))
	gP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[151])))
	gQ = m.Env.PyObject_SetAttr(m, gN, gO, gP)
	a = m.M
	if gQ < 0 {
		goto c
	}
aS:
	bV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bV == 0 {
		goto c
	}
	gR = m.G1
	gS = m.Env.PyDict_GetItemString(m, bV, gR+52851)
	a = m.M
	if gS != 0 {
		goto aT
	}
	c0 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[137])))
	gU = m.Env.PyDict_SetItemString(m, bV, c0+52851, gT)
	a = m.M
	if gU < 0 {
		goto c
	}
aT:
	gV = Fn10488(m)
	a = m.M
	if gV < 0 {
		goto c
	}
	gW = Fn10489(m)
	a = m.M
	if gW < 0 {
		goto c
	}
	gX = Fn10490(m)
	a = m.M
	if gX < 0 {
		goto c
	}
	gY = Fn10491(m)
	a = m.M
	if gY < 0 {
		goto c
	}
	gZ = Fn10492(m)
	a = m.M
	if gZ < 0 {
		goto c
	}
	am = 1
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[152])))
	c1 = 0
	an = Fn10493(m, g1, c1, c1)
	a = m.M
	if an != 0 {
		goto aU
	}
	f = am
	g = 3
	goto a
c:
	f0 = 1
	f = f0
	g = f0
	goto a
aU:
	c2 = 0
	c3 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[138])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[153])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, an)
	a = m.M
	if c2 <= g4 {
		goto aV
	}
	I = an
	J = 3
	K = 0
	L = c2
f:
	fL = 0
	z = I
	A = J
	B = K
	C = L
	D = fL
	E = fL
d:
	bs = z
	bt = A
	bu = B
	bv = 0
	bw = C
	bx = D
	by = E
l:
	ag = bs
	ay = bt
	az = 0
	aA = bu
	aB = bv
	aC = bw
	aD = bx
	aE = by
i:
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto D
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	if aC == 0 {
		aV = ay
		aW = az
		aX = aA
		aY = aB
		aZ = aD
		a0 = aE
		goto m
	}
	j = ay
	k = az
	l = aA
	n = aB
	o = aC
	p = aD
	q = aE
b:
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fO {
		aV = j
		aW = k
		aX = l
		aY = n
		aZ = p
		a0 = q
		goto m
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fP
	if fP != 0 {
		aV = j
		aW = k
		aX = l
		aY = n
		aZ = p
		a0 = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aV = j
	aW = k
	aX = l
	aY = n
	aZ = p
	a0 = q
m:
	if aX == 0 {
		a7 = aV
		a8 = aW
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		goto n
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a7 = a1
	a8 = a2
	a9 = a4
	ba = a5
	bb = a6
n:
	if ba == 0 {
		ah = a7
		ai = a8
		aj = a9
		ak = bb
		goto o
	}
	bz = a7
	bA = a8
	bB = a9
	bC = ba
	bD = bb
aW:
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		ah = bz
		ai = bA
		aj = bB
		ak = bD
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		ah = bz
		ai = bA
		aj = bB
		ak = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ah = bz
	ai = bA
	aj = bB
	ak = bD
o:
	if ak == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ai == 0 {
		f = am
		g = ah
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fY {
		f = am
		g = ah
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fZ
	if fZ != 0 {
		f = am
		g = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = am
	g = ah
	goto a
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	bl = 0
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[154])))
	ao = Fn10493(m, g6, bl, bl)
	a = m.M
	if ao == 0 {
		f = am
		g = 4
		goto a
	}
	c6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[138])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[154])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, ao)
	a = m.M
	if !(0 <= g9) {
		I = ao
		J = 4
		K = 0
		L = bl
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	c9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[156])))
	T = Fn10493(m, hb, d+48, 1)
	a = m.M
	if T == 0 {
		f = 1
		g = 6
		goto a
	}
	da = 6
	hc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[155])))
	ap = Fn10494(m, T, db)
	a = m.M
	if ap == 0 {
		I = T
		J = da
		K = 0
		L = bl
		goto f
	}
	dc = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[138])))
	hf = m.Env.PyDict_SetItem(m, he, db, ap)
	a = m.M
	if !(dc <= hf) {
		I = T
		J = da
		K = dc
		L = ap
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	dh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[158])))
	U = Fn10493(m, hh, d+48, 1)
	a = m.M
	if U == 0 {
		f = 1
		g = 8
		goto a
	}
	di = 8
	hi = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[157])))
	aq = Fn10494(m, U, dj)
	a = m.M
	if aq == 0 {
		fI = U
		fJ = di
		goto J
	}
	dk = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[138])))
	hl = m.Env.PyDict_SetItem(m, hk, dj, aq)
	a = m.M
	if hl < dk {
		I = U
		J = di
		K = dk
		L = aq
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	dp = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[160])))
	V = Fn10493(m, hn, d+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	f = 1
	g = 9
	goto a
J:
	fK = 0
	I = fI
	J = fJ
	K = fK
	L = fK
	goto f
aX:
	dq = 9
	ho = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[159])))
	ar = Fn10494(m, V, dr)
	a = m.M
	if ar == 0 {
		fI = V
		fJ = dq
		goto J
	}
	ds = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[138])))
	hr = m.Env.PyDict_SetItem(m, hq, dr, ar)
	a = m.M
	if hr < ds {
		I = V
		J = dq
		K = ds
		L = ar
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[154])))
	N = Fn10495(m, ht)
	a = m.M
	if N == 0 {
		goto O
	}
	hu = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[161])))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dy == 0 {
		goto aY
	}
	hw = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, N, dx)
	a = m.M
	W = hw
aZ:
	if W != 0 {
		goto a0
	}
	e1 = 11
	e2 = 0
	e3 = N
a1:
	b6 = 0
	a1 = e1
	a2 = e2
	a3 = e3
	a4 = b6
	a5 = b6
	a6 = b6
	goto E
O:
	f = 1
	g = 11
	goto a
aY:
	hx = m.Env.PyObject_GetAttr(m, N, dx)
	a = m.M
	W = hx
	goto aZ
P:
	ca = 0
	bz = fG
	bA = ca
	bB = ca
	bC = fH
	bD = ca
	goto aW
j:
	bs = bp
	bt = bq
	bu = c
	bv = br
	bw = b
	bx = e
	by = 0
	goto l
g:
	fF = 0
	j = ab
	k = fF
	l = ac
	n = fF
	o = ad
	p = ae
	q = af
	goto b
r:
	ab = b9
	ac = c
	ad = b
	ae = e
	af = 0
	goto g
a2:
	e4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e6 + 1
a3:
	w = Fn10497(m, s)
	a = m.M
	if w != 0 {
		goto a4
	}
	e7 = 0
	a1 = e0
	a2 = eZ
	a3 = s
	a4 = e7
	a5 = s
	a6 = e7
	goto E
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[150])))
	aI = Fn10495(m, hz)
	a = m.M
	if aI == 0 {
		fG = 11
		fH = W
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aI
	as = Fn10496(m, W, d+52, -2147483647)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	dD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dD {
		goto T
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dE
	if dE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if as == 0 {
		goto O
	}
	bW = 0
	dF = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[138])))
	hB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[162])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, as)
	a = m.M
	if !(bW <= hC) {
		I = as
		J = 11
		K = 0
		L = bW
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dG {
		goto U
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dH
	if dH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[159])))
	O = Fn10495(m, hE)
	a = m.M
	if O == 0 {
		f = 1
		g = 14
		goto a
	}
	hF = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[163])))
	hG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dJ == 0 {
		goto a5
	}
	hH = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	X = hH
a6:
	if X != 0 {
		goto a7
	}
	I = O
	J = 14
	K = 0
	L = bW
	goto f
a5:
	hI = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	X = hI
	goto a6
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto V
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	r = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if r == 0 {
		fG = 14
		fH = X
		goto P
	}
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dM {
		goto W
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dN
	if dN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
a8:
	bm = 14
	c = Fn10497(m, r)
	a = m.M
	if c == 0 {
		bX = 0
		z = r
		A = bm
		B = bX
		C = bX
		D = r
		E = bX
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	dR = 0
	e = Fn10498(m, c)
	a = m.M
	if e == 0 {
		dS = 0
		z = r
		A = bm
		B = c
		C = dS
		D = dS
		E = dR
		goto d
	}
	bY = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[164])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[165])))
	hK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[166])))
	b = Fn10499(m, e, c, dT, dT, hJ, hK)
	a = m.M
	if b == 0 {
		z = r
		A = bm
		B = c
		C = 0
		D = e
		E = dR
		goto d
	}
	if c == r {
		goto a9
	}
	dU = 0
	hL = m.G1
	hM = m.Env.PyDict_SetItemString(m, b, hL+76538, r)
	a = m.M
	if hM < dU {
		z = r
		A = bm
		B = c
		C = b
		D = e
		E = dU
		goto d
	}
a9:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		ab = 22
		ac = c
		ad = b
		ae = e
		af = 0
		goto g
	}
	dX = 0
	bZ = 22
	dY = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[167])))
	hO = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[168])))
	hP = m.Env.PyDict_SetItem(m, x, hN, hO)
	a = m.M
	if hP < dX {
		z = x
		A = bZ
		B = c
		C = b
		D = e
		E = dX
		goto d
	}
	b0 = 0
	dZ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[169])))
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[170])))
	hS = m.Env.PyDict_SetItem(m, x, hQ, hR)
	a = m.M
	if hS < b0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	aJ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[171])))
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[165])))
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[138])))
	hW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[172])))
	F = Fn10500(m, aJ+792368, hT, hU, hV, hW)
	a = m.M
	if F == 0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	hX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
	if aK == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hZ = m.G9
	h0 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[173])))
	if hY != hZ {
		goto ba
	}
	h1 = m.Env.PyDict_SetItem(m, b, d0, F)
	a = m.M
	d1 = h1
bb:
	d2 = 0
	if d2 <= d1 {
		goto bc
	}
	j = 22
	k = 0
	l = c
	n = d2
	o = b
	p = e
	q = F
	goto b
ba:
	h2 = m.Env.PyObject_SetItem(m, b, d0, F)
	a = m.M
	d1 = h2
	goto bb
bc:
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d3 {
		goto Z
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d4
	if d4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	at = 25
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = at
		goto r
	}
	d5 = 0
	d6 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[174])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[175])))
	h5 = m.Env.PyDict_SetItem(m, h, h3, h4)
	a = m.M
	if !(d5 <= h5) {
		j = at
		k = 0
		l = c
		n = d5
		o = b
		p = e
		q = h
		goto b
	}
	d7 = 0
	d8 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[176])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[177])))
	h8 = m.Env.PyDict_SetItem(m, h, h6, h7)
	a = m.M
	if !(d7 <= h8) {
		j = at
		k = 0
		l = c
		n = d7
		o = b
		p = e
		q = h
		goto b
	}
	d9 = 0
	ea = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[178])))
	ia = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[179])))
	ib = m.Env.PyDict_SetItem(m, h, h9, ia)
	a = m.M
	if !(d9 <= ib) {
		j = at
		k = 0
		l = c
		n = d9
		o = b
		p = e
		q = h
		goto b
	}
	b1 = 0
	eb = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[169])))
	id = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[157])))
	ie = m.Env.PyDict_SetItem(m, h, ic, id)
	a = m.M
	if !(b1 <= ie) {
		j = at
		k = 0
		l = c
		n = b1
		o = b
		p = e
		q = h
		goto b
	}
	aL = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[180])))
	ih = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[165])))
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[138])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[181])))
	t = Fn10500(m, aL+792384, ig, ih, ii, ij)
	a = m.M
	if t == 0 {
		j = at
		k = 0
		l = c
		n = b1
		o = b
		p = e
		q = h
		goto b
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bn = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[182])))
	ec = m.Env.PyObject_CallObject(m, im, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = ec
	ed = 25
	if ec == 0 {
		ag = t
		ay = ed
		az = bn
		aA = c
		aB = 0
		aC = b
		aD = e
		aE = h
		goto i
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[159])))
	P = Fn10495(m, io)
	a = m.M
	if P == 0 {
		ag = t
		ay = 29
		az = bn
		aA = c
		aB = 0
		aC = b
		aD = e
		aE = h
		goto i
	}
	ip = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[183])))
	iq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if ef == 0 {
		goto bd
	}
	ir = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, P, ee)
	a = m.M
	b2 = ir
be:
	if b2 != 0 {
		goto bf
	}
	ag = t
	ay = 29
	az = bn
	aA = c
	aB = P
	aC = b
	aD = e
	aE = h
	goto i
bd:
	is = m.Env.PyObject_GetAttr(m, P, ee)
	a = m.M
	b2 = is
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = h
	it = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = b2
	iu = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = iu + 5777
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	if aM == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iw = m.G9
	ix = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[184])))
	if iv != iw {
		goto bg
	}
	iy = m.Env.PyDict_SetItem(m, b, ei, t)
	a = m.M
	ej = iy
bh:
	ek = 0
	if ej < ek {
		z = t
		A = ed
		B = c
		C = b
		D = e
		E = ek
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bi
	}
	ab = 42
	ac = c
	ad = b
	ae = e
	af = 0
	goto g
bg:
	iz = m.Env.PyObject_SetItem(m, b, ei, t)
	a = m.M
	ej = iz
	goto bh
bi:
	en = 0
	au = 42
	eo = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[174])))
	iB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[175])))
	iC = m.Env.PyDict_SetItem(m, i, iA, iB)
	a = m.M
	if iC < en {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = en
		goto d
	}
	ep = 0
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[176])))
	iE = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[177])))
	iF = m.Env.PyDict_SetItem(m, i, iD, iE)
	a = m.M
	if iF < ep {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = ep
		goto d
	}
	er = 0
	es = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[185])))
	iH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[186])))
	iI = m.Env.PyDict_SetItem(m, i, iG, iH)
	a = m.M
	if iI < er {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = er
		goto d
	}
	b3 = 0
	et = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[169])))
	iK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[170])))
	iL = m.Env.PyDict_SetItem(m, i, iJ, iK)
	a = m.M
	if iL < b3 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	aN = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[187])))
	iN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[165])))
	iO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[138])))
	iP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[188])))
	u = Fn10500(m, aN+792400, iM, iN, iO, iP)
	a = m.M
	if u == 0 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	iQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	aO = 0
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[182])))
	eu = m.Env.PyObject_CallObject(m, iS, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eu
	if eu == aO {
		bs = i
		bt = au
		bu = c
		bv = aO
		bw = b
		bx = e
		by = u
		goto l
	}
	ev = 46
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[159])))
	Q = Fn10495(m, iU)
	a = m.M
	if Q == 0 {
		bs = i
		bt = ev
		bu = c
		bv = aO
		bw = b
		bx = e
		by = u
		goto l
	}
	iV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[189])))
	iW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if ex == 0 {
		goto bj
	}
	iX = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, Q, ew)
	a = m.M
	b4 = iX
bk:
	if b4 == 0 {
		ag = i
		ay = ev
		az = Q
		aA = c
		aB = aO
		aC = b
		aD = e
		aE = u
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ey {
		goto ac
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ez
	if ez != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = i
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(iZ)+8)) = b4
	i0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = i0 + 5778
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
	if aP == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G9
	i3 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[190])))
	if i1 != i2 {
		goto bl
	}
	i4 = m.Env.PyDict_SetItem(m, b, eA, u)
	a = m.M
	eB = i4
bm:
	eC = 0
	if eC <= eB {
		goto bn
	}
	j = 42
	k = 0
	l = c
	n = eC
	o = b
	p = e
	q = u
	goto b
bj:
	iY = m.Env.PyObject_GetAttr(m, Q, ew)
	a = m.M
	b4 = iY
	goto bk
bl:
	i5 = m.Env.PyObject_SetItem(m, b, eA, u)
	a = m.M
	eB = i5
	goto bm
bn:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto ad
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	aQ = 58
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b9 = aQ
		goto r
	}
	b5 = 0
	eF = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[169])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[191])))
	i8 = m.Env.PyDict_SetItem(m, G, i6, i7)
	a = m.M
	if !(b5 <= i8) {
		j = aQ
		k = 0
		l = c
		n = G
		o = b
		p = e
		q = b5
		goto b
	}
	aR = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[192])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[165])))
	jb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
	jc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[193])))
	Y = Fn10500(m, aR+792416, i9, ja, jb, jc)
	a = m.M
	if Y == 0 {
		j = aQ
		k = 0
		l = c
		n = G
		o = b
		p = e
		q = b5
		goto b
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	if aS == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eG
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	Z = Fn10496(m, jf, d+52, -2147483647)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto ae
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	if Z == 0 {
		ab = aQ
		ac = c
		ad = b
		ae = e
		af = eG
		goto g
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jh = m.G9
	ji = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[195])))
	if jg != jh {
		goto bo
	}
	jj = m.Env.PyDict_SetItem(m, b, eJ, Z)
	a = m.M
	eK = jj
bp:
	eL = 0
	if eL <= eK {
		goto bq
	}
	j = aQ
	k = 0
	l = c
	n = eL
	o = b
	p = e
	q = Z
	goto b
bo:
	jk = m.Env.PyObject_SetItem(m, b, eJ, Z)
	a = m.M
	eK = jk
	goto bp
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	eO = 14
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[164])))
	aa = Fn10503(m, e, jm, c, b)
	a = m.M
	if aa == 0 {
		b9 = eO
		goto r
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	eP = 0
	eQ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[138])))
	jp = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[164])))
	jq = m.Env.PyDict_SetItem(m, jo, jp, aa)
	a = m.M
	if !(eP <= jq) {
		j = eO
		k = 0
		l = c
		n = eP
		o = b
		p = e
		q = aa
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto ai
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[164])))
	av = Fn10495(m, js)
	a = m.M
	if av == 0 {
		f = 1
		g = 75
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = av
	eZ = 0
	e0 = 75
	s = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if s != 0 {
		goto a2
	}
	e1 = e0
	e2 = eZ
	e3 = av
	goto a1
a4:
	e8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e8 {
		goto ak
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e9
	if e9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bo = 75
	fa = 0
	y = Fn10498(m, w)
	a = m.M
	if y == 0 {
		ab = bo
		ac = 0
		ad = w
		ae = s
		af = fa
		goto g
	}
	b7 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[196])))
	jt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[165])))
	ju = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[197])))
	H = Fn10499(m, y, w, fb, fb, jt, ju)
	a = m.M
	if H == 0 {
		ab = bo
		ac = y
		ad = w
		ae = s
		af = fa
		goto g
	}
	if w == s {
		goto br
	}
	fc = 0
	jv = m.G1
	jw = m.Env.PyDict_SetItemString(m, H, jv+76538, s)
	a = m.M
	if jw < fc {
		fD = fc
		fE = s
		goto bs
	}
br:
	fd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fd {
		goto al
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fe
	if fe != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	ff = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[196])))
	R = Fn10503(m, y, jy, w, H)
	a = m.M
	if R != 0 {
		goto bt
	}
	fD = ff
	fE = 0
bs:
	j = bo
	k = 0
	l = y
	n = fD
	o = w
	p = fE
	q = H
	goto b
bt:
	jz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[155])))
	aT = Fn10495(m, jB)
	a = m.M
	if aT == 0 {
		b8 = ff
		goto w
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fg
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jD
	aU = Fn10496(m, aT, d+52, -2147483647)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
am:
	if aU == 0 {
		b8 = fg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = R
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fj
	aw = Fn10496(m, aU, d+52, -2147483647)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	if aw == 0 {
		b8 = fj
		goto w
	}
	fm = 0
	fn = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[138])))
	jF = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[196])))
	jG = m.Env.PyDict_SetItem(m, jE, jF, aw)
	a = m.M
	if fm <= jG {
		goto bu
	}
	j = bo
	k = aw
	l = y
	n = fm
	o = w
	p = R
	q = H
	goto b
w:
	j = 74
	k = 0
	l = y
	n = b8
	o = w
	p = R
	q = H
	goto b
bu:
	fo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fo {
		goto ao
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	fs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fs {
		goto aq
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fu {
		goto ar
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto c
	}
	fy = 0
	fz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[138])))
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[199])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ax)
	a = m.M
	if !(fy <= jJ) {
		fA = 0
		ab = 1
		ac = fy
		ad = ax
		ae = fA
		af = fA
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto e
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
ax:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR != 0 {
		goto e
	}
	jS = m.G1
	jT = m.G3
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.Env.PyErr_SetString(m, jU, jS+52846)
	a = m.M
	goto e
az:
	gb = 0
	goto aA
}
func Fn11284(m *base.Module, l0 int32) int32 {
	a := m.M
	var fA, d, fB, bR, fC, fD, fE, bS, bT, aR, aS, bU, bV, bW, bX, bY int32
	var bZ, be, fF, fG, fH, fI, bf, b0, bg, b1, fJ, b2, bh, fK, bi, fL int32
	var b3, bj, b4, b5, bk, b6, b7, bl, s, aq, b8, b9, bm, fM, fN, Z int32
	var aT, O, fO, fP, ca, cb, fQ, cc, cd, bn, ar, fR, fS, bo, aU, bp int32
	var bq, aV, aW, br, aX, bs, bt, fT, fU, ce, cf, aY, fV, aZ, cg, ch int32
	var fW, ci, cj, fX, aa, ck, fY, cl, cm, fZ, cn, f0, co, f1, cp, f2 int32
	var cq, cr, cs, bu, a0, f3, f4, f5, ct, a1, f6, cu, f7, cv, f8, cw int32
	var f9, ga, cx, as, cy, cz, cA, cB, gb, gc, cC, gd, ge, bv, gf, cD int32
	var gg, gh, gi, bw, gj, gk, gl, gm, bx, gn, gp, cE, gq, gr, gs, gt int32
	var gu, gv, gw, gx, A, gy, gz, gA, cF, ab, cG, cH, gB, gC, gD, cI int32
	var cJ, by, gE, gF, ac, cK, gG, gH, gI, cL, cM, bz, gJ, gK, ad, cN int32
	var gL, gM, gN, cO, cP, bA, gO, gP, ae, cQ, gQ, gR, gS, cR, cS, bB int32
	var gT, gU, af, cT, gV, gW, gX, cU, cV, a2, gY, gZ, ag, cW, g0, g1 int32
	var g2, cX, cY, cZ, g3, g4, P, c0, g5, c1, ah, c2, g6, g7, g8, c3 int32
	var c4, c5, c6, c7, g9, ha, Q, c8, hb, c9, ai, da, hc, hd, he, db int32
	var dc, dd, de, df, hf, D, dg, dh, a3, di, aj, dj, hg, hh, hi, dk int32
	var dl, ak, dm, hj, hk, hl, dn, do, dp, dq, dr, hm, hn, R, ds, ho int32
	var dt, al, du, hp, hq, hr, dv, dw, dx, dy, hs, ht, H, hu, dz, hv int32
	var dA, hw, hx, S, dB, dC, hy, hz, at, dD, am, dE, dF, dG, dH, bC int32
	var dI, hA, hB, hC, dJ, dK, hD, hE, I, hF, dL, hG, dM, hH, hI, T int32
	var dN, dO, bD, hJ, hK, hL, dP, dQ, dR, dS, hM, hN, U, hO, dT, an int32
	var dU, hP, hQ, hR, dV, dW, dX, dY, dZ, B, d0, bE, d1, hS, hT, hU int32
	var d2, d3, hV, hW, hX, d4, au, hY, hZ, h0, h1, J, h2, av, d5, d6 int32
	var h3, h4, h5, d7, d8, C, d9, bF, ea, h6, h7, h8, eb, ec, h9, ia int32
	var ib, bG, aw, ic, id, ie, ig, K, ih, ax, ed, ee, ii, ij, ik, ef int32
	var eg, l, eh, ay, ei, il, im, in, ej, ek, io, ip, iq, el, em, ir int32
	var is, it, en, eo, iu, iv, iw, ep, az, ix, iy, iz, iA, L, iB, aA int32
	var a4, eq, iC, iD, iE, er, es, iF, iG, ao, et, g, eu, ev, ew, e int32
	var ex, ey, ez, h, eA, aB, bH, eB, iH, iI, f, eC, eD, iJ, iK, eE int32
	var eF, bI, u, eG, E, eH, eI, iL, iM, iN, eJ, iO, iP, iQ, aC, iR int32
	var iS, iT, iU, G, iV, iW, aD, V, eK, eL, iX, iY, iZ, eM, i0, i1 int32
	var eN, eO, eP, eQ, i2, i3, N, eR, i4, eS, eT, eU, eV, i5, i6, i7 int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, ap, e4, e5, i8, i9, ja, e6, e7 int32
	var e8, e9, fa, fb, aE, aF, aG, aH, bJ, a5, a6, i, j, k, bK, a7 int32
	var a8, a9, ba, bb, bc, v, t, r, w, x, y, z, fc, fd, fe, ff int32
	var aI, aJ, aK, aL, aM, fg, fh, aN, aO, aP, aQ, n, o, p, q, fi int32
	var fj, W, X, Y, fk, fl, fm, fn, fo, bL, bM, fp, fq, jb, jc, jd int32
	var bN, bO, fr, fs, ft, fu, F, b, c, je, fv, jf, jg, bP, fw, bd int32
	var jh, fx, fy, ji, jj, jk, jl, jm, jn, fz, bQ int32
	var jo int64
	_, _, _, _, _, _, _ = fJ, h2, ih, iB, iV, iW, i4
	fA = m.G0
	d = fA - 256
	m.G0 = d
	fB = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[200])))
	if bR == 0 {
		goto ao
	}
	if bR != l0 {
		goto ap
	}
	bQ = 0
u:
	m.G0 = d + 256
	return bQ
ao:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
aq:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[200]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[201]))) = aR
	aS = 0
	if aR == aS {
		F = aS
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
ar:
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[202]))) = bW
	if bW == 0 {
		F = aS
		goto e
	}
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[203]))) = bY
	if bY == 0 {
		F = aS
		goto e
	}
	bZ = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[200])))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[202])))
	fH = m.Env.PyObject_SetAttrString(m, fF, be+76223, fG)
	a = m.M
	if fH < bZ {
		F = bZ
		goto e
	}
	fI = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if bf&-65536 == 51314688 {
		goto as
	}
	b0 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bf)>>(uint(b0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bg + 13212
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bg + 49329
	b1 = d + 48
	fJ = m.Env.PyOS_snprintf(m, b1, int32(200), bg+66380, d+b0)
	a = m.M
	b2 = 1
	bh = 0
	fK = m.Env.PyErr_WarnEx(m, bh, b1, b2)
	a = m.M
	if fK < bh {
		b = b2
		c = bh
		goto a
	}
as:
	bi = 0
	fL = m.G1
	b3 = m.Env.PyTuple_New(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[204]))) = b3
	if b3 == bi {
		F = bi
		goto e
	}
	bj = 0
	b4 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, b4+95378, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[205]))) = b5
	if b5 == bj {
		F = bj
		goto e
	}
	bk = 0
	b6 = m.G1
	b7 = m.Env.PyUnicode_FromStringAndSize(m, b6+95378, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[206]))) = b7
	if b7 == bk {
		F = bk
		goto e
	}
	bl = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bl, int32(3210))
	a = m.M
	if s == bl {
		b = 1
		c = bl
		goto a
	}
	aq = s + 16
	b8 = 0
	b9 = b8
	bm = b8
at:
	fM = m.G1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM+619696+bm))))
	Z = b9
	aT = fN | 65280
	O = bm + 1
au:
	if aT&1 == 0 {
		goto av
	}
	fO = m.G1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+619696+O))))
	*(*uint8)(unsafe.Add(a, uint32(aq+Z))) = uint8(fP)
	ca = 1
	aV = Z + ca
	aW = O + ca
aw:
	if 3210 <= uint32(aV) {
		goto ax
	}
	if aT&512 == 0 {
		b9 = aV
		bm = aW
		goto at
	}
	Z = aV
	aT = int32(uint32(aT) >> 1)
	O = aW
	goto au
ap:
	fC = m.G1
	fD = m.G6
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+88173)
	a = m.M
	bQ = -1
	goto u
g:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[200])))
	if jn != 0 {
		goto ay
	}
	fz = -1
az:
	bQ = fz
	goto u
a:
	je = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[200])))
	if fv == 0 {
		goto aA
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[201])))
	if c^1|base.B2i32(jg == 0) != 0 {
		bd = fv
		goto aB
	}
	bP = m.G1
	Fn11305(m, bP+13207, b, bP+1361)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[200])))
	if fw == 0 {
		goto g
	}
	bd = fw
aB:
	jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[200]))) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto g
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto g
e:
	b = 1
	c = F
	goto a
ax:
	if aW != 2367 {
		goto aC
	}
	br = 0
	aX = br
	bs = br
	bt = br
aD:
	fT = m.G1
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+619168+aX))))
	ce = fU & 2047
	cf = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, aq+bs, ce, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aY
	if aY == cf {
		aZ = aY
		goto v
	}
	if uint32(bt) < 21 {
		aZ = aY
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = fV
v:
	if aZ != 0 {
		goto aE
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	F = 0
	goto e
av:
	cb = O + 2
	fQ = m.G1
	cc = fQ + 619696 + O
	cd = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	bn = cd & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cc+1))))
	if cd <= -1 {
		goto aF
	}
	bo = cb
	aU = ar
	bp = bn
x:
	bq = aU + 3
	if bq == 0 {
		goto aG
	}
	base.MemoryCopy(m, aq+Z, aq+(Z-(bp+aU))+-3, bq)
aG:
	aV = bq + Z
	aW = bo
	goto aw
aF:
	if !(base.I32_extend8_s(ar) < 0) {
		bo = cb
		aU = ar & 31
		bp = ar<<2&384 + bn
		goto x
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+619696+O+2))))
	bo = O + 3
	aU = fS
	bp = ar<<7&16256 + bn
	goto x
y:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = ft
	c = fu
	goto a
aC:
	jb = m.G1
	jc = m.G6
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+64509)
	a = m.M
	bN = 0
	bO = 1
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		b = bO
		c = bN
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		b = bO
		c = bN
		goto a
	}
	ft = bO
	fu = bN
	goto y
aH:
	fX = m.G1
	aa = aq + ci
	ck = m.Env.PyBytes_FromStringAndSize(m, aa, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[207]))) = ck
	if ck == 0 {
		goto h
	}
	fY = m.G1
	cl = 2
	cm = m.Env.PyBytes_FromStringAndSize(m, aa+cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[208]))) = cm
	if cm == 0 {
		goto h
	}
	fZ = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, aa+4, int32(52))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[209]))) = cn
	if cn == 0 {
		goto h
	}
	f0 = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, aa+56, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[210]))) = co
	if co == 0 {
		goto h
	}
	f1 = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, aa+119, int32(413))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[211]))) = cp
	if cp == 0 {
		goto h
	}
	f2 = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, aa+532, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[212]))) = cq
	if cq == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bu = 152
aI:
	a0 = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+932868+bu)))
	f5 = m.Env.PyObject_Hash(m, f4)
	a = m.M
	if f5 == -1 {
		F = a0
		goto e
	}
	ct = bu + 4
	if ct != 692 {
		bu = ct
		goto aI
	}
	a1 = 1
	f6 = m.G1
	cu = m.Env.PyLong_FromLong(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[213]))) = cu
	if cu == 0 {
		b = a1
		c = a0
		goto a
	}
	f7 = m.G1
	cv = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[214]))) = cv
	if cv == 0 {
		b = a1
		c = a0
		goto a
	}
	f8 = m.G1
	cw = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[215]))) = cw
	if cw == 0 {
		b = a1
		c = a0
		goto a
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto c
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	cx = 1
	as = m.Env.PyTuple_Pack(m, cx, d)
	a = m.M
	if as == 0 {
		goto aJ
	}
	cy = m.G1
	cz = Fn11285(m, 0, cy+804304, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[216]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cA {
		cC = cz
		goto aK
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[216])))
	cC = gc
aK:
	if cC != 0 {
		goto A
	}
aJ:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto A
	}
	b = cx
	c = 1
	goto a
aE:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(fW+932868+aX+152))) = aZ
	ci = bs + ce
	cj = bt + 1
	if cj != 129 {
		aX = aX + 4
		bs = ci
		bt = cj
		goto aD
	}
	goto aH
h:
	bL = 0
	bM = 1
	fp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fp {
		b = bM
		c = bL
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fq
	if fq == 0 {
		ft = bM
		fu = bL
		goto y
	}
	b = bM
	c = bL
	goto a
c:
	fo = 1
	b = fo
	c = fo
	goto a
A:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge != 0 {
		goto c
	}
	bv = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[216])))
	cD = Fn11285(m, gf, bv+804392, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[217]))) = cD
	if cD != 0 {
		goto aM
	}
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto c
	}
aM:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[218])))
	if gi == 0 {
		goto aN
	}
	bw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[200])))
	gk = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[219])))
	gl = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[220])))
	gm = m.Env.PyObject_SetAttr(m, gj, gk, gl)
	a = m.M
	if gm < 0 {
		goto c
	}
aN:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto c
	}
	gn = m.G1
	gp = m.Env.PyDict_GetItemString(m, bx, gn+13212)
	a = m.M
	if gp != 0 {
		goto aO
	}
	cE = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[200])))
	gr = m.Env.PyDict_SetItemString(m, bx, cE+13212, gq)
	a = m.M
	if gr < 0 {
		goto c
	}
aO:
	gs = Fn11286(m)
	a = m.M
	if gs < 0 {
		goto c
	}
	gt = Fn11287(m)
	a = m.M
	if gt < 0 {
		goto c
	}
	gu = Fn11288(m)
	a = m.M
	if gu < 0 {
		goto c
	}
	gv = Fn11289(m)
	a = m.M
	if gv < 0 {
		goto c
	}
	gw = Fn11290(m)
	a = m.M
	if gw < 0 {
		goto c
	}
	gx = Fn11291(m)
	a = m.M
	if gx < 0 {
		goto c
	}
	A = 1
	gy = Fn11292(m)
	a = m.M
	if gy < 0 {
		F = A
		goto e
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[221])))
	cF = 0
	ab = Fn11293(m, gA, cF, cF)
	a = m.M
	if ab == 0 {
		b = 4
		c = A
		goto a
	}
	cG = 0
	cH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[201])))
	gC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[221])))
	gD = m.Env.PyDict_SetItem(m, gB, gC, ab)
	a = m.M
	if cG <= gD {
		goto aP
	}
	i = 4
	j = ab
	k = cG
b:
	bK = 0
	a7 = i
	a8 = j
	a9 = bK
	ba = k
	bb = bK
	bc = bK
l:
	v = a7
	t = a8
	r = 0
	w = a9
	x = ba
	y = bb
	z = bc
f:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if r == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if z == 0 {
		aN = v
		aO = w
		aP = x
		aQ = y
		goto n
	}
	aI = v
	aJ = w
	aK = x
	aL = y
	aM = z
C:
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		aN = aI
		aO = aJ
		aP = aK
		aQ = aL
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		aN = aI
		aO = aJ
		aP = aK
		aQ = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
n:
	if aQ == 0 {
		W = aN
		X = aO
		Y = aP
		goto o
	}
	n = aN
	o = aO
	p = aP
	q = aQ
d:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		W = n
		X = o
		Y = p
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		W = n
		X = o
		Y = p
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	W = n
	X = o
	Y = p
o:
	if X == 0 {
		goto p
	}
	fk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fk {
		goto p
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fl
	if fl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if Y == 0 {
		b = W
		c = A
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fm {
		b = W
		c = A
		goto a
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fn
	if fn != 0 {
		b = W
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = W
	c = A
	goto a
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	by = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[222])))
	ac = Fn11293(m, gF, by, by)
	a = m.M
	if ac == 0 {
		b = 5
		c = A
		goto a
	}
	cK = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[201])))
	gH = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[222])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, ac)
	a = m.M
	if !(0 <= gI) {
		i = 5
		j = ac
		k = by
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	bz = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[223])))
	ad = Fn11293(m, gK, bz, bz)
	a = m.M
	if ad == 0 {
		b = 6
		c = A
		goto a
	}
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[201])))
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[223])))
	gN = m.Env.PyDict_SetItem(m, gL, gM, ad)
	a = m.M
	if !(0 <= gN) {
		i = 6
		j = ad
		k = bz
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	bA = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[224])))
	ae = Fn11293(m, gP, bA, bA)
	a = m.M
	if ae == 0 {
		b = 7
		c = A
		goto a
	}
	cQ = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[201])))
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[224])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, ae)
	a = m.M
	if !(0 <= gS) {
		i = 7
		j = ae
		k = bA
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	bB = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[225])))
	af = Fn11293(m, gU, bB, bB)
	a = m.M
	if af == 0 {
		b = 8
		c = A
		goto a
	}
	cT = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[201])))
	gW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[225])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, af)
	a = m.M
	if !(0 <= gX) {
		i = 8
		j = af
		k = bB
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	a2 = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[226])))
	ag = Fn11293(m, gZ, a2, a2)
	a = m.M
	if ag == 0 {
		b = 9
		c = A
		goto a
	}
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[201])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[226])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, ag)
	a = m.M
	if !(0 <= g2) {
		i = 9
		j = ag
		k = a2
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	cZ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[228])))
	P = Fn11293(m, g4, d+48, 1)
	a = m.M
	if P == 0 {
		b = 10
		c = 1
		goto a
	}
	c0 = 10
	g5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[227])))
	ah = Fn11294(m, P, c1)
	a = m.M
	if ah == 0 {
		i = c0
		j = P
		k = a2
		goto b
	}
	c2 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[201])))
	g8 = m.Env.PyDict_SetItem(m, g7, c1, ah)
	a = m.M
	if g8 < c2 {
		aE = c0
		aF = P
		aG = ah
		aH = c2
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	c7 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[230])))
	Q = Fn11293(m, ha, d+48, 1)
	a = m.M
	if Q != 0 {
		goto aQ
	}
	b = 11
	c = 1
	goto a
j:
	i = a5
	j = a6
	k = 0
	goto b
i:
	bJ = 0
	v = aE
	t = aF
	r = aG
	w = bJ
	x = aH
	y = bJ
	z = bJ
	goto f
aQ:
	c8 = 11
	hb = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[229])))
	ai = Fn11294(m, Q, c9)
	a = m.M
	if ai == 0 {
		a5 = c8
		a6 = Q
		goto j
	}
	da = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[201])))
	he = m.Env.PyDict_SetItem(m, hd, c9, ai)
	a = m.M
	if he < da {
		aE = c8
		aF = Q
		aG = ai
		aH = da
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		goto M
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	df = m.G1
	jo = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = jo
	hf = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[222])))
	D = Fn11293(m, hf, d+48, 2)
	a = m.M
	if D == 0 {
		b = 12
		c = 1
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[232])))
	a3 = 12
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[231])))
	aj = Fn11294(m, D, di)
	a = m.M
	if aj == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dj = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[201])))
	hi = m.Env.PyDict_SetItem(m, hh, di, aj)
	a = m.M
	if hi < dj {
		aE = a3
		aF = D
		aG = aj
		aH = dj
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ak = Fn11294(m, D, dh)
	a = m.M
	if ak == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dm = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[201])))
	hl = m.Env.PyDict_SetItem(m, hk, dh, ak)
	a = m.M
	if hl < dm {
		aE = a3
		aF = D
		aG = ak
		aH = dm
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto O
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dp {
		goto P
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	dr = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[234])))
	R = Fn11293(m, hn, d+48, 1)
	a = m.M
	if R == 0 {
		b = 13
		c = 1
		goto a
	}
	ds = 13
	ho = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[233])))
	al = Fn11294(m, R, dt)
	a = m.M
	if al == 0 {
		a5 = ds
		a6 = R
		goto j
	}
	du = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[201])))
	hr = m.Env.PyDict_SetItem(m, hq, dt, al)
	a = m.M
	if hr < du {
		aE = ds
		aF = R
		aG = al
		aH = du
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[224])))
	H = Fn11295(m, ht)
	a = m.M
	if H == 0 {
		goto S
	}
	hu = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[235])))
	hv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dA == 0 {
		goto aR
	}
	hw = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, H, dz)
	a = m.M
	S = hw
aS:
	if S != 0 {
		goto aT
	}
	e6 = 15
	e7 = 0
	e8 = H
aU:
	e9 = 0
	aI = e6
	aJ = e9
	aK = e7
	aL = e9
	aM = e8
	goto C
S:
	b = 15
	c = 1
	goto a
aR:
	hx = m.Env.PyObject_GetAttr(m, H, dz)
	a = m.M
	S = hx
	goto aS
T:
	v = 127
	t = h
	r = f
	w = E
	x = 0
	y = u
	z = e
	goto f
aV:
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[219])))
	at = Fn11295(m, hz)
	a = m.M
	if at == 0 {
		dD = 0
		n = 15
		o = dD
		p = dD
		q = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = at
	am = Fn11296(m, S, d+52, -2147483647)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
V:
	dG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	if am == 0 {
		goto S
	}
	bC = 0
	dI = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[201])))
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[236])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, am)
	a = m.M
	if !(bC <= hC) {
		i = 15
		j = am
		k = bC
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[225])))
	I = Fn11295(m, hE)
	a = m.M
	if I == 0 {
		b = 17
		c = 1
		goto a
	}
	hF = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[237])))
	hG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dM == 0 {
		goto aW
	}
	hH = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, I, dL)
	a = m.M
	T = hH
aX:
	if T != 0 {
		goto aY
	}
	i = 17
	j = I
	k = bC
	goto b
aW:
	hI = m.Env.PyObject_GetAttr(m, I, dL)
	a = m.M
	T = hI
	goto aX
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	bD = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[238])))
	hL = m.Env.PyObject_RichCompare(m, T, hK, int32(5))
	a = m.M
	dP = Fn11297(m, hL)
	a = m.M
	if !(bD <= dP) {
		n = 17
		o = bD
		p = 0
		q = T
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dQ {
		goto Z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dR
	if dR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if dP == 0 {
		goto k
	}
	dS = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[240])))
	U = Fn11293(m, hN, d+48, 1)
	a = m.M
	if U != 0 {
		goto aZ
	}
	b = 18
	c = 1
	goto a
k:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto a0
	}
	b = 21
	c = 1
	goto a
aZ:
	hO = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[239])))
	an = Fn11294(m, U, dT)
	a = m.M
	if an == 0 {
		n = 18
		o = bD
		p = 0
		q = U
		goto d
	}
	dU = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[201])))
	hR = m.Env.PyDict_SetItem(m, hQ, dT, an)
	a = m.M
	if !(dU <= hR) {
		dV = 0
		a7 = 18
		a8 = an
		a9 = dV
		ba = dU
		bb = U
		bc = dV
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aa:
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
a0:
	d0 = 0
	bE = 21
	d1 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[241])))
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[242])))
	hU = m.Env.PyDict_SetItem(m, B, hS, hT)
	a = m.M
	if !(d0 <= hU) {
		n = bE
		o = d0
		p = 0
		q = B
		goto d
	}
	d2 = 0
	d3 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[243])))
	hW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[244])))
	hX = m.Env.PyDict_SetItem(m, B, hV, hW)
	a = m.M
	if !(d2 <= hX) {
		n = bE
		o = d2
		p = 0
		q = B
		goto d
	}
	d4 = 0
	au = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[245])))
	hZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[246])))
	h0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[201])))
	h1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[247])))
	J = Fn11298(m, au+804240, d4, hY, hZ, h0, h1)
	a = m.M
	if J == 0 {
		n = bE
		o = d4
		p = 0
		q = B
		goto d
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = B
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	if av == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	d5 = 0
	d6 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[201])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[245])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, J)
	a = m.M
	if !(d5 <= h5) {
		i = 21
		j = J
		k = d5
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d7 {
		goto ab
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		b = 30
		c = 1
		goto a
	}
	d9 = 0
	bF = 30
	ea = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[241])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[242])))
	h8 = m.Env.PyDict_SetItem(m, C, h6, h7)
	a = m.M
	if h8 < d9 {
		i = bF
		j = C
		k = d9
		goto b
	}
	eb = 0
	ec = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[243])))
	ia = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[248])))
	ib = m.Env.PyDict_SetItem(m, C, h9, ia)
	a = m.M
	if ib < eb {
		i = bF
		j = C
		k = eb
		goto b
	}
	bG = 0
	aw = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[249])))
	id = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[246])))
	ie = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[201])))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[250])))
	K = Fn11298(m, aw+804256, bG, ic, id, ie, ig)
	a = m.M
	if K == bG {
		i = bF
		j = C
		k = bG
		goto b
	}
	ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = C
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 1
	if ax == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	ed = 0
	ee = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[201])))
	ij = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[249])))
	ik = m.Env.PyDict_SetItem(m, ii, ij, K)
	a = m.M
	if !(ed <= ik) {
		n = 30
		o = ed
		p = 0
		q = K
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto ac
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 93
		c = 1
		goto a
	}
	eh = 0
	ay = 93
	ei = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[251])))
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[252])))
	in = m.Env.PyDict_SetItem(m, l, il, im)
	a = m.M
	if !(eh <= in) {
		n = ay
		o = eh
		p = 0
		q = l
		goto d
	}
	ej = 0
	ek = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[253])))
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[254])))
	iq = m.Env.PyDict_SetItem(m, l, io, ip)
	a = m.M
	if !(ej <= iq) {
		n = ay
		o = ej
		p = 0
		q = l
		goto d
	}
	el = 0
	em = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[241])))
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[255])))
	it = m.Env.PyDict_SetItem(m, l, ir, is)
	a = m.M
	if !(el <= it) {
		n = ay
		o = el
		p = 0
		q = l
		goto d
	}
	en = 0
	eo = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[243])))
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[256])))
	iw = m.Env.PyDict_SetItem(m, l, iu, iv)
	a = m.M
	if !(en <= iw) {
		n = ay
		o = en
		p = 0
		q = l
		goto d
	}
	ep = 0
	az = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[257])))
	iy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[246])))
	iz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[201])))
	iA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[258])))
	L = Fn11298(m, az+804272, ep, ix, iy, iz, iA)
	a = m.M
	if L == 0 {
		n = ay
		o = ep
		p = 0
		q = l
		goto d
	}
	iB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = l
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
	if aA == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a4 = 0
	eq = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[201])))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[257])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, L)
	a = m.M
	if !(a4 <= iE) {
		i = 93
		j = L
		k = a4
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[227])))
	ao = Fn11295(m, iG)
	a = m.M
	if ao == 0 {
		b = 103
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	et = 103
	g = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if g == 0 {
		i = et
		j = ao
		k = a4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ew + 1
a1:
	e = Fn11299(m, g)
	a = m.M
	if e == 0 {
		ex = 0
		a7 = et
		a8 = g
		a9 = ex
		ba = a4
		bb = g
		bc = ex
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	h = Fn11300(m, e)
	a = m.M
	if h == 0 {
		eA = 0
		aI = 103
		aJ = eA
		aK = eA
		aL = g
		aM = e
		goto C
	}
	aB = 103
	bH = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[259])))
	iH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[246])))
	iI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[260])))
	f = Fn11301(m, h, e, eB, eB, iH, iI)
	a = m.M
	if f == 0 {
		eC = 0
		a7 = aB
		a8 = h
		a9 = eC
		ba = eC
		bb = g
		bc = e
		goto l
	}
	if e == g {
		goto a2
	}
	eD = 0
	iJ = m.G1
	iK = m.Env.PyDict_SetItemString(m, f, iJ+76538, g)
	a = m.M
	if !(eD <= iK) {
		v = aB
		t = h
		r = f
		w = 0
		x = eD
		y = g
		z = e
		goto f
	}
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	bI = 0
	u = m.Env.PyList_New(m, bI)
	a = m.M
	if u == 0 {
		eG = 0
		v = aB
		t = h
		r = f
		w = eG
		x = bI
		y = eG
		z = e
		goto f
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		v = 127
		t = h
		r = f
		w = 0
		x = bI
		y = u
		z = e
		goto f
	}
	eH = 0
	eI = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[261])))
	iM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[233])))
	iN = m.Env.PyDict_SetItem(m, E, iL, iM)
	a = m.M
	if !(eH <= iN) {
		v = 127
		t = h
		r = f
		w = E
		x = eH
		y = u
		z = e
		goto f
	}
	eJ = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[243])))
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[262])))
	iQ = m.Env.PyDict_SetItem(m, E, iO, iP)
	a = m.M
	if iQ < 0 {
		goto T
	}
	aC = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[263])))
	iS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[246])))
	iT = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[201])))
	iU = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[264])))
	G = Fn11298(m, aC+804288, 2, iR, iS, iT, iU)
	a = m.M
	if G == 0 {
		goto T
	}
	iV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iW = m.Env.PyList_Append(m, u, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	V = Fn11302(m, G)
	a = m.M
	if V == 0 {
		v = 127
		t = h
		r = f
		w = 0
		x = G
		y = u
		z = e
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto ah
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iY = m.G9
	iZ = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[265])))
	if iX != iY {
		goto a3
	}
	i0 = m.Env.PyDict_SetItem(m, f, eM, V)
	a = m.M
	eN = i0
a4:
	eO = 0
	if eO <= eN {
		goto a5
	}
	v = 127
	t = h
	r = f
	w = V
	x = eO
	y = u
	z = e
	goto f
a3:
	i1 = m.Env.PyObject_SetItem(m, f, eM, V)
	a = m.M
	eN = i1
	goto a4
a5:
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[259])))
	N = Fn11303(m, h, i3, e, f)
	a = m.M
	if N == 0 {
		eR = 0
		v = aB
		t = h
		r = f
		w = eR
		x = eR
		y = u
		z = e
		goto f
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Fn11304(m, u, N)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eS {
		goto aj
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eT
	if eT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	eU = 0
	eV = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[201])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[259])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, N)
	a = m.M
	if !(eU <= i7) {
		v = aB
		t = h
		r = f
		w = N
		x = eU
		y = 0
		z = e
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eW {
		goto ak
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eX
	if eX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	if eZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto an
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	e4 = 0
	e5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[201])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[266])))
	ja = m.Env.PyDict_SetItem(m, i8, i9, ap)
	a = m.M
	if e4 <= ja {
		goto aV
	}
	e6 = 1
	e7 = e4
	e8 = ap
	goto aU
aA:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji != 0 {
		goto g
	}
	jj = m.G1
	jk = m.G3
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	m.Env.PyErr_SetString(m, jl, jj+13207)
	a = m.M
	goto g
ay:
	fz = 0
	goto az
}
