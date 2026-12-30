//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p71"
	"unsafe"
)

func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gy, b, c9, gz, a6, da, ci, db, cj, dc, ck, gA, gB, cl, dd, cm int32
	var de, a7, gC, gD, gE, cn, gF, gG, df, co, cp, dg, gH, dh, di, cq int32
	var an, ao, gI, gJ, gK, gL, dj, ap, az, gM, gN, gO, gP, dk, dl, dm int32
	var gQ, a8, gR, dn, gS, gT, c, do, d, a9, cr, dp, aA, cs, gU, gV int32
	var dq, gW, gX, ct, gY, gZ, dr, g0, ds, g1, g2, g3, g4, A, dt, du int32
	var dv, i, g5, cu, dw, dx, cv, ba, aB, t, aq, bb, u, f, dy, dz int32
	var g6, g7, dA, g8, g9, e, dB, dC, dD, dE, dF, dG, dH, ha, hb, hc int32
	var hd, h, aC, cw, dI, he, hf, ar, cx, dJ, dK, dL, hg, hh, hi, hj int32
	var hk, hl, hm, hn, dM, dN, ho, as, v, dO, dP, dQ, dR, hp, hq, hr int32
	var hs, j, dS, dT, dU, dV, dW, dX, dY, dZ, ht, cy, hu, aD, d0, d1 int32
	var hv, hw, hx, d2, V, d3, d4, d5, d6, at, hy, cz, W, hz, d7, cA int32
	var d8, cB, d9, hA, X, o, p, ea, eb, hB, cC, hC, aE, ec, ed, hD int32
	var hE, hF, ee, w, hG, hH, bc, cD, ef, eg, eh, ei, aF, ej, ek, el int32
	var em, B, bd, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var cE, hI, hJ, eA, eB, be, bf, eC, eD, cF, eE, hK, k, hL, Y, hM int32
	var r, hN, hO, hP, aG, cG, cH, eF, eG, cI, cJ, eH, cK, hQ, cL, eI int32
	var hR, eJ, cM, eK, cN, cO, eL, eM, cP, eN, hS, q, bg, hT, hU, eO int32
	var bh, eP, eQ, eR, hV, eS, hW, eT, eU, eV, bi, eW, eX, eY, eZ, hX int32
	var aH, e0, hY, e1, hZ, h0, e2, bj, e3, e4, e5, e6, cQ, e7, e8, e9 int32
	var cR, fa, aI, g, fb, fc, h1, h2, aJ, fd, fe, ff, fg, fh, h3, au int32
	var cS, h4, h5, bk, fi, fj, fk, fl, fm, cT, fn, fo, fp, l, n, x int32
	var aK, fq, fr, h6, h7, y, fs, ft, aL, fu, fv, bl, fw, h8, h9, fx int32
	var fy, fz, fA, ia, ib, z, fB, fC, fD, fE, bm, fF, ic, id, fG, fH int32
	var cU, ie, fI, ig, ih, cV, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, C, D, E, F, G, H, I, fJ, av, aw, fK, ax, ay, fL, ii int32
	var ij, ik, fM, fN, fO, fP, il, im, fQ, aM, by, bz, bA, bB, bC, bD int32
	var bE, bF, fR, fS, Z, aa, ab, ac, ad, ae, af, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, J, K, L, N, O, P, Q, R int32
	var S, T, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, f6, f7, bQ, bR int32
	var bS, bT, bU, bV, bW, ag, bX, f8, f9, cW, cX, cY, cZ, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, ga, c0, c1, c2, c3, c4, c5, c6, bY, in int32
	var bZ, b0, b1, b2, b3, b4, b5, c7, c8, gb, aW, aX, aY, aZ, a0, a1 int32
	var a2, b6, b7, b8, b9, ca, cb, cc, gc, gd, ah, ai, aj, ak, al, am int32
	var ge, gf, gg, gh, gi, gj, gk, gl, U, s, cd, gm, gn, ce, gp, gq int32
	var a3, cf, io, ip, iq, cg, gr, gs, ch, gt, gu, gv, a4, a5 int32
	var ir, is, it, gw, gx int64
	var iu float64
	_, _ = gE, iq
	gy = m.G0
	b = gy - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	c9 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gz
	ir = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ir
	if l3 == 0 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto g
	}
	if a6 == 0 {
		goto U
	}
	da = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto V
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 4864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 26280
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a7+98397, b)
	a = m.M
h:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ch == 0 {
		goto s
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gt {
		goto s
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gu
	if gu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
s:
	gv = m.G1
	Fn508(m, gv+4860, 219, gv+2099)
	a = m.M
	a4 = 0
	a5 = b
i:
	m.G0 = a5 + 96
	return a4
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cg == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gr {
		goto h
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gs
	if gs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf + 4864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf + 26280
	io = m.G26
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, cf+98397, b+32)
	a = m.M
	goto g
aI:
	a3 = an + 2
	goto e
aJ:
	a3 = an + 3
	goto e
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gM = m.G33
	if az == gM {
		goto W
	}
	gN = m.G34
	if az == gN {
		goto W
	}
	gO = m.G5
	if az != gO {
		goto aK
	}
W:
	gP = m.G33
	dm = base.B2i32(az == gP)
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dm == 0 {
		goto aM
	}
	gR = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[2])))
	if a8 == 0 {
		goto aN
	}
	gS = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ap, dn)
	a = m.M
	c = gS
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	do = 0
	if c != 0 {
		goto aP
	}
	cY = do
	cZ = 221
X:
	aN = 0
	aO = aN
	aP = aN
	aQ = b
	aR = aN
	aS = aN
	aT = cY
	aU = cZ
	aV = aN
k:
	ga = m.G1
	Fn508(m, ga+4860, aU, ga+2099)
	a = m.M
	c0 = aO
	c1 = aP
	c2 = 0
	c3 = aQ
	c4 = aR
	c5 = aS
	c6 = aT
	bY = aV
aQ:
	if bY == 0 {
		aW = c0
		aX = c1
		aY = c2
		aZ = c3
		a0 = c4
		a1 = c5
		a2 = c6
		goto t
	}
	in = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = c0
	b0 = c1
	b1 = c2
	b2 = c3
	b3 = c4
	b4 = c5
	b5 = c6
	c7 = in
	c8 = bY
aR:
	if 1073741823 < c7 {
		aW = bZ
		aX = b0
		aY = b1
		aZ = b2
		a0 = b3
		a1 = b4
		a2 = b5
		goto t
	}
	gb = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = gb
	if gb != 0 {
		aW = bZ
		aX = b0
		aY = b1
		aZ = b2
		a0 = b3
		a1 = b4
		a2 = b5
		goto t
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	aW = bZ
	aX = b0
	aY = b1
	aZ = b2
	a0 = b3
	a1 = b4
	a2 = b5
t:
	if a1 == 0 {
		ah = aW
		ai = aX
		aj = aY
		ak = aZ
		al = a0
		am = a2
		goto u
	}
	b6 = aW
	b7 = aX
	b8 = aY
	b9 = aZ
	ca = a0
	cb = a1
	cc = a2
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gc {
		ah = b6
		ai = b7
		aj = b8
		ak = b9
		al = ca
		am = cc
		goto u
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gd
	if gd != 0 {
		ah = b6
		ai = b7
		aj = b8
		ak = b9
		al = ca
		am = cc
		goto u
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	ah = b6
	ai = b7
	aj = b8
	ak = b9
	al = ca
	am = cc
u:
	if ai == 0 {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ge {
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf
	if gf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gg {
		goto w
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gh
	if gh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	gi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gi {
		goto x
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gj
	if gj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if am == 0 {
		U = aj
		s = ak
		goto l
	}
	gk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gk {
		U = aj
		s = ak
		goto l
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gl
	if gl != 0 {
		U = aj
		s = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	U = aj
	s = ak
l:
	cd = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if cd == 0 {
		goto y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gm {
		goto y
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gn
	if gn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if ce == 0 {
		a4 = U
		a5 = s
		goto i
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gp {
		a4 = U
		a5 = s
		goto i
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gq
	if gq != 0 {
		a4 = U
		a5 = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = U
	a5 = s
	goto i
Y:
	df = (2 - l2) & 3
	if df == 0 {
		cq = l2
		goto aT
	}
	co = l2
	cp = b + 56 + l2<<2
	dg = df
aU:
	gH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if gH == 0 {
		a3 = co
		goto e
	}
	dh = co + 1
	di = dg + -1
	if di != 0 {
		co = dh
		cp = cp + 4
		dg = di
		goto aU
	}
	cq = dh
aT:
	if uint32(l2+1) < 3 {
		goto j
	}
	an = cq
	ao = b + 56 + cq<<2
aV:
	gI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if gI == 0 {
		a3 = an
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if gJ != 0 {
		goto aW
	}
	a3 = an + 1
	goto e
aF:
	cn = 0
	gF = m.G1
	gG = Fn641(m, l3, da, b+64, cn, b+56, l2, a6, gF+4864, cn)
	a = m.M
	if gG < cn {
		goto g
	}
	goto Y
U:
	if l2 != 2 {
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dd + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	de = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < de {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = de + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	goto j
V:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dc {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dc + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = 0
	gA = m.G1
	gB = Fn641(m, l3, da, b+64, ck, b+56, l2, a6, gA+4864, ck)
	a = m.M
	if gB < ck {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto Y
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < db {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = db + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	goto V
aW:
	gK = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if gK == 0 {
		goto aI
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if gL == 0 {
		goto aJ
	}
	dj = an + 4
	if dj != 2 {
		an = dj
		ao = ao + 16
		goto aV
	}
	goto j
aK:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if dk <= dl {
		dm = dl
		goto aL
	}
	cY = dk
	cZ = 220
	goto X
z:
	cX = 0
	aO = cX
	aP = cX
	aQ = b
	aR = cX
	aS = d
	aT = cW
	aU = 224
	aV = c
	goto k
m:
	if ag == 0 {
		goto A
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto A
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	aO = bU
	aP = bQ
	aQ = bR
	aR = bX
	aS = bS
	aT = bT
	aU = bV
	aV = bW
	goto k
Z:
	f6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f6 {
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		bV = bL
		bW = bM
		ag = bO
		bX = bP
		goto m
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = f7
	if f7 != 0 {
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		bV = bL
		bW = bM
		ag = bO
		bX = bP
		goto m
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	bW = bM
	ag = bO
	bX = bP
	goto m
b:
	if R == 0 {
		bQ = J
		bR = K
		bS = L
		bT = N
		bU = O
		bV = P
		bW = Q
		ag = S
		bX = T
		goto m
	}
	bG = J
	bH = K
	bI = L
	bJ = N
	bK = O
	bL = P
	bM = Q
	bN = R
	bO = S
	bP = T
	goto Z
aa:
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	J = fV
	K = fX
	L = fY
	N = fZ
	O = f0
	P = f1
	Q = f2
	R = f3
	S = f4
	T = f5
	goto b
n:
	if aa == 0 {
		J = Z
		K = b
		L = d
		N = ab
		O = ac
		P = ad
		Q = c
		R = i
		S = ae
		T = af
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fT {
		J = Z
		K = b
		L = d
		N = ab
		O = ac
		P = ad
		Q = c
		R = i
		S = ae
		T = af
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fU
	if fU != 0 {
		J = Z
		K = b
		L = d
		N = ab
		O = ac
		P = ad
		Q = c
		R = i
		S = ae
		T = af
		goto b
	}
	fV = Z
	fW = aa
	fX = b
	fY = d
	fZ = ab
	f0 = ac
	f1 = ad
	f2 = c
	f3 = i
	f4 = ae
	f5 = af
	goto aa
ab:
	fR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fR {
		Z = bz
		aa = bA
		ab = bB
		ac = bC
		ad = bD
		ae = bE
		af = bF
		goto n
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fS
	if fS != 0 {
		Z = bz
		aa = bA
		ab = bB
		ac = bC
		ad = bD
		ae = bE
		af = bF
		goto n
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	Z = bz
	aa = bA
	ab = bB
	ac = bC
	ad = bD
	ae = bE
	af = bF
	goto n
ac:
	aM = 0
	by = A
	bz = dv
	bA = aM
	bB = aM
	bC = aM
	bD = 224
	bE = aM
	bF = aM
	goto ab
ad:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto ae
	}
	ii = m.G37
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = Fn507(m, fL, ij)
	a = m.M
	if ik != 0 {
		goto a1
	}
	bG = aw
	bH = b
	bI = d
	bJ = ay
	bK = av
	bL = 224
	bM = c
	bN = i
	bO = 0
	bP = ax
	goto Z
a2:
	av = l
	aw = e
	fK = base.B2i32(aK == 0)
	ax = n
	ay = x
	goto ad
c:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fJ == 0 {
		Z = C
		aa = D
		ab = E
		ac = F
		ad = G
		ae = H
		af = I
		goto n
	}
	by = fJ
	bz = C
	bA = D
	bB = E
	bC = F
	bD = G
	bE = H
	bF = I
	goto ab
o:
	C = e
	D = bt
	E = bv
	F = bs
	G = bw
	H = bx
	I = bu
	goto c
p:
	bs = bn
	bt = 0
	bu = bo
	bv = bp
	bw = bq
	bx = br
	goto o
af:
	C = e
	D = 0
	E = f
	F = h
	G = 226
	H = aC
	I = j
	goto c
aM:
	ie = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[3])))
	if a8 == 0 {
		goto a3
	}
	ig = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, ap, fI)
	a = m.M
	cV = ig
a4:
	if cV != 0 {
		U = cV
		s = b
		goto l
	}
	cY = 0
	cZ = 240
	goto X
aN:
	gT = m.Env.PyObject_GetAttr(m, ap, dn)
	a = m.M
	c = gT
	goto aO
aP:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d == 0 {
		a9 = 0
		aO = a9
		aP = a9
		aQ = b
		aR = a9
		aS = a9
		aT = do
		aU = 222
		aV = c
		goto k
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	dp = m.Env.PyObject_Size(m, c)
	a = m.M
	if dp == -1 {
		cW = cr
		goto z
	}
	aA = m.Env.PyLong_FromSsize_t(m, dp)
	a = m.M
	if aA == 0 {
		cW = cr
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	cs = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gV
	dq = b + 64 | 4
	gW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[6])))
	gX = m.G20
	ct = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gW != ct {
		goto a5
	}
	dr = 24
a6:
	g0 = m.G20
	ds = *(*int32)(unsafe.Add(a, uint32(g0+dr)))
	if ds == 0 {
		goto ag
	}
	g1 = m.G20
	g2 = m.T0[ds].(func(*base.Module, int32, int32, int32, int32) int32)(m, g1, dq, -2147483645, 0)
	a = m.M
	A = g2
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	if A != 0 {
		goto a8
	}
	cW = 0
	goto z
ag:
	g3 = m.G20
	g4 = m.Env.PyObject_VectorcallDict(m, g3, dq, int32(-2147483645), int32(0))
	a = m.M
	A = g4
	goto a7
a5:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if gY&8 == 0 {
		goto ag
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	dr = gZ
	goto a6
a8:
	dv = 0
	i = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if i == dv {
		goto ac
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	if cu == 0 {
		goto ac
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto ai
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	if cv == 0 {
		ba = 0
		av = ba
		aw = ba
		fK = 1
		ax = ba
		ay = ba
		goto ad
	}
	aB = 0
	t = aB
	aq = aB
	bb = cv
	u = aB
	f = aB
	dy = aB
a9:
	dz = m.G5
	if bb == dz {
		e = dz
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	g7 = m.G11
	if g6 == g7 {
		e = bb
		goto B
	}
	dA = 0
	g8 = Fn669(m, b+92)
	a = m.M
	if dA <= g8 {
		goto ba
	}
	C = aq
	D = 0
	E = f
	F = t
	G = 224
	H = dA
	I = u
	goto c
B:
	if aq == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+56))
	if dG == dD {
		goto aj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH == 0 {
		goto aj
	}
	ha = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	h = ha
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aC = 0
	cw = 225
	if h == aC {
		bn = t
		bo = u
		bp = f
		bq = cw
		br = aC
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = m.G11
	hf = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[7])))
	if dI != he {
		goto bb
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cx&1 == 0 {
		goto bc
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		v = ar
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ + 1
	v = ar
al:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+52))
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+56))
	if dQ == 0 {
		goto am
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if dR == 0 {
		goto am
	}
	hp = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	j = hp
an:
	if j == 0 {
		bs = t
		bt = v
		bu = u
		bv = f
		bw = cw
		bx = aC
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	if t == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
	if u == dW {
		goto E
	}
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dX {
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	dZ = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[8])))
	cy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[9])))
	hu = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ht, cy, hu)
	a = m.M
	if aD == 0 {
		goto bd
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		V = aD
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0 + 1
	V = aD
ap:
	d3 = 0
	d4 = Fn670(m, h, V)
	a = m.M
	if d3 <= d4 {
		goto be
	}
	C = e
	D = d3
	E = f
	F = h
	G = 226
	H = V
	I = j
	goto c
ba:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = g9
	goto B
aj:
	if dF == 0 {
		goto bf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if hb != 0 {
		hc = Fn660(m, c, e)
		a = m.M
		h = hc
		goto ak
	}
bf:
	hd = Fn661(m, c, e)
	a = m.M
	h = hd
	goto ak
f:
	if as == 0 {
		bn = t
		bo = u
		bp = f
		bq = cw
		br = aC
		goto p
	}
	v = as
	goto al
bg:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dK != 0 {
		goto bh
	}
	dN = dM
bi:
	ho = m.Env.PyLong_FromLong(m, dN+1)
	a = m.M
	as = ho
	goto f
bb:
	hl = m.G12
	if dI != hl {
		goto bj
	}
	iu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hm = m.Env.PyFloat_FromDouble(m, base.F64_add(iu, float64(1)))
	a = m.M
	as = hm
	goto f
bc:
	dK = cx & 2
	dL = int32(uint32(cx) >> 3)
	if dL == 1 {
		goto bg
	}
	if dL != 2 {
		goto bk
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gw = is<<30 | it
	if dK != 0 {
		goto bl
	}
	gx = gw
bm:
	hg = m.Env.PyLong_FromLongLong(m, gx+1)
	a = m.M
	as = hg
	goto f
bk:
	hh = m.G11
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+48))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	as = hk
	goto f
bl:
	gx = 0 - gw
	goto bm
bj:
	hn = m.Env.PyNumber_Add(m, e, ar)
	a = m.M
	as = hn
	goto f
bh:
	dN = 0 - dM
	goto bi
am:
	if dP == 0 {
		goto bn
	}
	hq = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	if hq != 0 {
		hr = Fn660(m, c, v)
		a = m.M
		j = hr
		goto an
	}
bn:
	hs = Fn661(m, c, v)
	a = m.M
	j = hs
	goto an
bd:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bo
	}
	hv = m.G8
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, d1, hw)
	a = m.M
	if hx == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	d2 = Fn509(m, cy)
	a = m.M
	if d2 == 0 {
		goto af
	}
	V = d2
	goto ap
be:
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto aq
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d6
	if d6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	if d4 == 0 {
		fp = f
		goto ar
	}
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(at)+92))
	cz = hy
bp:
	W = *(*int32)(unsafe.Add(a, uint32(cz)))
	if W == 0 {
		goto bq
	}
	hz = m.G5
	if W != hz {
		goto br
	}
bq:
	d7 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if d7 != 0 {
		cz = d7
		goto bp
	}
	cA = 0
	X = cA
	o = cA
	p = cA
bs:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ea
	eb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8])))
	cC = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[10])))
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hB, cC, hC)
	a = m.M
	if aE == ea {
		goto bt
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		w = aE
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ec + 1
	w = aE
as:
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hH = m.G32
	if hG == hH {
		goto bu
	}
	aF = w
	ej = 0
	ek = -2147483646
	el = b + 68
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	em = 0
	B = Fn492(m, aF, el, ek, em)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bd == em {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < en {
		goto F
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eo
	if eo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
at:
	if B == 0 {
		goto bw
	}
	if f == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if X == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ez = m.G33
	cE = base.B2i32(B == ez)
	if B == ez {
		be = cE
		goto K
	}
	hI = m.G34
	if B == hI {
		be = cE
		goto K
	}
	hJ = m.G5
	if B == hJ {
		be = cE
		goto K
	}
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eB < eA {
		goto bx
	}
	be = eB
K:
	aI = be
	g = B
q:
	if aI == 0 {
		fp = g
		goto ar
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fb + 1
by:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fc
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aJ = m.Env.PyObject_VectorcallMethod(m, h2, b+64, int32(-2147483647), fc)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ff = 233
	if aJ != 0 {
		goto bz
	}
	fg = 0
	C = e
	D = fg
	E = g
	F = h
	G = ff
	H = fg
	I = j
	goto c
r:
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fq + 1
bA:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fr
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	y = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483647), fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto av
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	aL = 0
	fu = 236
	if y == aL {
		bn = l
		bo = n
		bp = x
		bq = fu
		br = aL
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fv <= bl {
		goto aw
	}
	if bl <= fv>>1 {
		goto aw
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fw + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bl<<2))) = y
bC:
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fz + 1
bD:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	z = m.Env.PyObject_VectorcallMethod(m, ib, b+64, int32(-2147483647), fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	fD = 237
	if z == 0 {
		bn = l
		bo = n
		bp = x
		bq = fD
		br = aL
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fE <= bm {
		goto az
	}
	if bm <= fE>>1 {
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fF + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bm + 1
	ic = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ic+bm<<2))) = z
bF:
	fG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	cU = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
	if cU == 0 {
		goto a2
	}
	t = l
	aq = e
	bb = cU
	u = n
	f = x
	dy = aK
	goto a9
ar:
	l = h
	n = j
	x = fp
	aK = dy
	goto r
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d8 + 1
bG:
	cB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
bH:
	hA = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	o = hA
	p = cB
	goto bs
bx:
	C = e
	D = 0
	E = B
	F = h
	G = 232
	H = eA
	I = j
	goto c
d:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	eE = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if eE == cF {
		k = cF
		goto bI
	}
	hK = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	k = hK
bI:
	hL = m.G39
	Y = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = m.G6
	if k == Y {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(hM)))
	if k == r {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if -1 < hO {
		goto aB
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if hP&64 == 0 {
		goto aB
	}
	if Y == 0 {
		goto bJ
	}
	aG = 1
	if k == Y {
		q = aG
		goto a
	}
	if k == r {
		q = aG
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cG != 0 {
		goto bK
	}
	cH = k
bL:
	if cH == 0 {
		goto bM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if eF != Y {
		cH = eF
		goto bL
	}
	q = aG
a:
	bg = q
M:
	eO = bg
bN:
	if eO == 0 {
		goto bO
	}
L:
	bh = *(*int32)(unsafe.Add(a, uint32(at)+88))
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = eP
	if bh == eP {
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	hV = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < eS {
		goto bP
	}
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(hW))) = eS + 1
bP:
	if f == 0 {
		goto O
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	eV = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = X
	if bi == 0 {
		goto P
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	if p == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	hX = m.G5
	aH = 0
	if o == aH {
		aI = aH
		g = hX
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	hY = m.G5
	if 1073741823 < e0 {
		aI = aH
		g = hY
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	hZ = m.G5
	if e1 != 0 {
		aI = aH
		g = hZ
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h0 = m.G5
	aI = aH
	g = h0
	goto q
bt:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bQ
	}
	hD = m.G8
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, ed, hE)
	a = m.M
	if hF == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	ee = Fn509(m, cC)
	a = m.M
	if ee == 0 {
		goto d
	}
	w = ee
	goto as
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	cD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ef + 1
bR:
	eg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eg {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eg + 1
bS:
	eh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eh {
		goto aC
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ei
	if ei != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	aF = cD
	ej = bc
	ek = 3
	el = b + 64
	goto bv
bw:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf == 0 {
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eC {
		goto d
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eD
	if eD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = X
	if bj == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e5 {
		goto S
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e6
	if e6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	cQ = 0
	e7 = 228
	if o == cQ {
		J = e
		K = b
		L = d
		N = f
		O = h
		P = e7
		Q = c
		R = i
		S = cQ
		T = j
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		J = e
		K = b
		L = d
		N = f
		O = h
		P = e7
		Q = c
		R = i
		S = cQ
		T = j
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	cR = 0
	fa = 228
	if e9 == cR {
		fV = e
		fW = o
		fX = b
		fY = d
		fZ = f
		f0 = h
		f1 = fa
		f2 = c
		f3 = i
		f4 = cR
		f5 = j
		goto aa
	}
	J = e
	K = b
	L = d
	N = f
	O = h
	P = fa
	Q = c
	R = i
	S = cR
	T = j
	goto b
aB:
	hT = m.Env.PyErr_GivenExceptionMatches(m, k, Y)
	a = m.M
	if hT != 0 {
		goto L
	}
	hU = m.Env.PyErr_GivenExceptionMatches(m, k, r)
	a = m.M
	eO = hU
	goto bN
bJ:
	eJ = 1
	if k == r {
		q = eJ
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cM == 0 {
		goto bT
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if 1 <= eK {
		goto bU
	}
	bg = 0
	goto M
bM:
	hQ = m.G30
	if Y == hQ {
		q = aG
		goto a
	}
	cL = k
bV:
	if cL == 0 {
		goto bW
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if eI != r {
		cL = eI
		goto bV
	}
	q = aG
	goto a
bK:
	eG = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if !(1 <= eG) {
		bg = 0
		goto M
	}
	cI = cG + 16
	cJ = eG + -1
bX:
	eH = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = base.B2i32(eH == Y) | base.B2i32(eH == r)
	if cK != 0 {
		q = cK
		goto a
	}
	if cJ != 0 {
		cI = cI + 4
		cJ = cJ + -1
		goto bX
	}
	q = cK
	goto a
bW:
	hR = m.G30
	bg = base.B2i32(r == hR)
	goto M
bT:
	cP = k
bY:
	if cP == 0 {
		goto bZ
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if eN != r {
		cP = eN
		goto bY
	}
	q = eJ
	goto a
bU:
	cN = cM + 16
	cO = eK + -1
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(cN)))
	eM = base.B2i32(eL == r)
	if eL == r {
		q = eM
		goto a
	}
	if cO != 0 {
		cN = cN + 4
		cO = cO + -1
		goto b0
	}
	q = eM
	goto a
bZ:
	hS = m.G30
	q = base.B2i32(r == hS)
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		au = g
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fh + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	au = h3
b1:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	bk = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483647), cS)
	a = m.M
	if au == cS {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fk
	if bk == 0 {
		C = e
		D = fk
		E = g
		F = h
		G = ff
		H = aJ
		I = j
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto aD
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	cT = 1
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		l = aJ
		n = bk
		x = g
		aK = cT
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		l = aJ
		n = bk
		x = g
		aK = cT
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = aJ
	n = bk
	x = g
	aK = cT
	goto r
aw:
	h9 = m.Env.PyList_Append(m, d, y)
	a = m.M
	if h9 == -1 {
		bs = l
		bt = y
		bu = n
		bv = x
		bw = fu
		bx = aL
		goto o
	}
	goto bC
az:
	id = m.Env.PyList_Append(m, d, z)
	a = m.M
	if id == -1 {
		bs = l
		bt = z
		bu = n
		bv = x
		bw = fD
		bx = aL
		goto o
	}
	goto bF
a3:
	ih = m.Env.PyObject_GetAttr(m, ap, fI)
	a = m.M
	cV = ih
	goto a4
ae:
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto aE
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	if fK == 0 {
		goto b2
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if fO <= 1073741823 {
		goto b3
	}
	b6 = av
	b7 = aw
	b8 = c
	b9 = b
	ca = ax
	cb = d
	cc = ay
	goto aS
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
b2:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[14])))
	fQ = m.Env.PyBytes_Join(m, im, d)
	a = m.M
	if fQ != 0 {
		c0 = av
		c1 = aw
		c2 = fQ
		c3 = b
		c4 = ax
		c5 = d
		c6 = ay
		bY = c
		goto aQ
	}
	aO = av
	aP = aw
	aQ = b
	aR = ax
	aS = d
	aT = ay
	aU = 238
	aV = c
	goto k
b3:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fP
	bZ = av
	b0 = aw
	b1 = c
	b2 = b
	b3 = ax
	b4 = d
	b5 = ay
	c7 = fP
	c8 = c
	goto aR
}
func Fn3018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, ek, b, c, el, em, be, en, eo, ep, F, bf, bg, eq, er, p int32
	var bh, bi, es, et, eu, ev, bj, bk, bl, aF, ew, ex, bm, bn, bo, bp int32
	var bq, ey, G, br, bs, ez, eA, q, bt, bu, bv, bw, bx, eB, eC, e int32
	var by, aG, bz, bA, bB, bC, eD, eE, bD, bE, ac, bF, eF, bG, aH, bH int32
	var bI, Q, eG, eH, eI, eJ, aI, bJ, bK, bL, eK, eL, eM, ad, bM, aJ int32
	var bN, bO, bP, aK, R, S, bQ, bR, h, bS, bT, eN, aL, s, T, eO int32
	var eP, bU, bV, bW, bX, bY, H, U, eQ, eR, bZ, eS, eT, b0, ae, b1 int32
	var eU, b2, eV, eW, aM, af, aN, b3, eX, b4, eY, V, b5, b6, eZ, b7 int32
	var b8, e0, b9, e1, e2, ca, ag, cb, aO, e3, e4, r, e5, e6, e7, e8 int32
	var cc, cd, ce, cf, e9, cg, ch, fa, fb, fc, fd, ci, ah, cj, ck, fe int32
	var ff, i, cl, fg, fh, cm, cn, co, ai, fi, cp, fj, aP, aj, ak, al int32
	var cq, W, f, A, B, fk, fl, cr, fm, aQ, cs, aR, ct, aS, cu, aT int32
	var cv, cw, fn, fo, fp, cx, cy, fq, cz, cA, fr, cB, aU, am, cC, cD int32
	var I, cE, fs, ft, fu, fv, X, cF, cG, aV, cH, cI, cJ, cK, aW, cL int32
	var cM, an, cN, cO, fw, fx, fy, cP, ao, cQ, cR, fz, cS, fA, aX, ap int32
	var aY, cT, fB, cU, fC, cV, fD, fE, J, cW, cX, fF, fG, C, cY, cZ int32
	var fH, fI, fJ, fK, c0, c1, K, c2, c3, fL, fM, j, c4, c5, c6, fN int32
	var fO, c7, c8, c9, aq, fP, da, fQ, aZ, ar, as, at, db, au, g, Y int32
	var D, fR, fS, dc, fT, a0, dd, a1, de, a2, df, a3, dg, dh, fU, fV int32
	var fW, di, dj, dk, dl, av, dm, dn, a4, do, fX, fY, Z, fZ, f0, f1 int32
	var f2, aa, f3, f4, dp, dq, f5, f6, f7, f8, f9, t, dr, ga, ds, dt int32
	var du, a5, dv, gb, dw, a6, dx, dy, dz, dA, dB, gc, L, dC, dD, gd int32
	var ge, E, dE, dF, gf, gg, gh, gi, dG, u, v, w, l, n, o, dH int32
	var dI, N, O, a7, a8, a9, aw, ax, ay, az, dJ, dK, dL, gj, dM, dN int32
	var dO, dP, dQ, aA, ba, dR, dS, gk, bb, gl, dT, P, dU, gm, dV, gn int32
	var gp, gq, ab, dW, dX, dY, dZ, d0, d1, bc, d2, d3, d4, d5, gr, aB int32
	var d6, d7, d8, d9, ea, eb, ec, gs, ed, ee, gt, gu, gv, x, y, z int32
	var ef, eg, eh, ei, d, gw, ej, k, aC, gx, aD, aE int32
	_, _, _ = eJ, eM, gv
	bd = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	el = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch el {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		aD = b
		aE = bd
	}
n:
	m.G0 = aD + 80
	return aE
o:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	aD = aC
	aE = gx
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2825(m, l0)
	a = m.M
	aC = k
	goto o
a:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gw == 0 {
		k = b
		goto b
	}
	ej = m.G1
	Fn2983(m)
	a = m.M
	Fn2814(m, ej+4591, d, ej+3024)
	a = m.M
	k = b
	goto b
f:
	if y == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if x == 0 {
		d = z
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		d = z
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = z
	goto a
y:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	eb = 0
	ec = 1024
	gs = Fn2951(m)
	a = m.M
	if gs != 0 {
		x = eb
		y = s
		z = ec
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	ed = m.G1
	if s != 0 {
		goto as
	}
	ee = 26280
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	gt = m.G39
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, ed+49410, b+48)
	a = m.M
	x = eb
	y = s
	z = ec
	goto f
au:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aC = b
	goto o
g:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < d5 {
		k = b
		goto b
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = d5 + 1
	k = b
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		dV = dT
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dU + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dV = gm
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gn
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ab = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dY = 1048
	if ab == 0 {
		d = dY
		goto a
	}
	dZ = Fn3020(m, l0, ab, b+76)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if dZ == 1 {
		goto au
	}
	if dZ != 0 {
		d = dY
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d2 {
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d3
	if d3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
D:
	if dL == 0 {
		goto aw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = 0
	dN = Fn2930(m, gj, dM, dM)
	a = m.M
	if dN != 0 {
		aA = dN
		goto r
	}
	d = 1046
	goto a
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		x = aw
		y = ax
		z = ay
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		x = aw
		y = ax
		z = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	x = aw
	y = ax
	z = ay
	goto f
s:
	aw = a7
	ax = 0
	ay = a8
	az = a9
	goto E
h:
	if O == 0 {
		d = N
		goto a
	}
	a7 = 0
	a8 = N
	a9 = O
	goto s
c:
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		N = l
		O = n
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		N = l
		O = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	N = l
	O = n
	goto h
d:
	if w == 0 {
		N = u
		O = v
		goto h
	}
	l = u
	n = v
	o = w
	goto c
F:
	fC = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cV {
		goto ax
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = cV + 1
ax:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fE
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
ay:
	cX = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	C = m.Env.PyObject_VectorcallMethod(m, fG, b+64, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if C != 0 {
		goto az
	}
	d = 1038
	goto a
aA:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[18])))
	cP = m.Env.PySequence_Contains(m, fx, fy)
	a = m.M
	if 0 <= cP {
		goto aB
	}
	d = 1035
	goto a
i:
	B = W
aC:
	if A != 0 {
		goto aD
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fk != fl {
		goto aE
	}
	if cr <= B {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(fm+B<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cs < 1073741824 {
		aS = aQ
		cu = cs
		goto H
	}
	aT = aQ
I:
	cB = aT
	aU = B + 1
aF:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	if am == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cE + 1
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ft
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	X = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483645), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cF {
		goto J
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cG
	if cG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	aV = 0
	cH = 1033
	if X == aV {
		u = cH
		v = aV
		w = f
		goto d
	}
	cI = Fn3020(m, l0, X, b+76)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		goto K
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	if cI == 1 {
		goto aH
	}
	if cI != 0 {
		u = cH
		v = aV
		w = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = aU
	goto aC
aI:
	e0 = m.G1
	b9 = 1029
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[19])))
	ca = Fn3019(m, e1, e2)
	a = m.M
	if ca < 0 {
		d = b9
		goto a
	}
	if ca != 0 {
		goto aJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb + 1
aK:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[20])))
	r = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483647), aO)
	a = m.M
	Fn2790(m, ag)
	a = m.M
	if r == aO {
		d = b9
		goto a
	}
	e5 = m.G33
	if r == e5 {
		goto M
	}
	e6 = m.G34
	if r == e6 {
		goto M
	}
	e7 = m.G5
	if r != e7 {
		goto aL
	}
M:
	e8 = m.G33
	cd = base.B2i32(r == e8)
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if cd != 0 {
		goto aN
	}
aJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		goto aO
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = ch + 1
aO:
	Fn2790(m, e9)
	a = m.M
	k = b
	goto b
O:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		goto aP
	}
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b6 + 1
aP:
	if V == 0 {
		k = b
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		k = b
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		k = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	k = b
	goto b
P:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if bm == 0 {
		goto aQ
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		k = b
		goto b
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = bq + 1
	k = b
	goto b
aR:
	u = 1033
	v = aF
	w = bl
	goto d
ar:
	if l2 != 0 {
		goto g
	}
	d = 1048
	goto a
aq:
	if l2 != 0 {
		goto F
	}
	d = 1036
	goto a
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aF
	if l2 == aF {
		goto aR
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = ex
	f = bl
	A = ew
	goto i
ao:
	if l2 != 0 {
		V = 0
		goto O
	}
	d = 1027
	goto a
an:
	em = m.G5
	if l2 == em {
		goto aS
	}
	be = 1021
	if l2 == 0 {
		d = be
		goto a
	}
	en = m.G1
	eo = m.G26
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+35711)
	a = m.M
	d = be
	goto a
aS:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
aT:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	p = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if p == 0 {
		d = 1022
		goto a
	}
	es = m.G33
	if p == es {
		goto S
	}
	et = m.G34
	if p == et {
		goto S
	}
	eu = m.G5
	if p != eu {
		goto aU
	}
S:
	ev = m.G33
	bm = base.B2i32(p == ev)
	goto P
aU:
	bj = 0
	bk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bj <= bk {
		bm = bk
		goto P
	}
	u = 1022
	v = bj
	w = p
	goto d
aQ:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br + 1
aV:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	q = m.Env.PyObject_VectorcallMethod(m, eA, b+64, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	bv = 1024
	if q == 0 {
		d = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bw + 1
aW:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	e = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto u
	}
	aG = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		bA = aG
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz
aX:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if e == 0 {
		d = bv
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G16
	if bC == eD {
		goto aY
	}
	eE = m.G22
	if bC != eE {
		goto aZ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD != 2 {
		Q = bD
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		bG = bE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bF + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = eF
a0:
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bH <= 1073741823 {
		bO = bH
		bP = ac
		aK = aH
		goto V
	}
	R = ac
	S = aH
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		H = R
		U = S
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR == 0 {
		bW = R
		bX = S
		bY = e
		goto X
	}
	H = R
	U = S
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[25])))
	bZ = Fn2962(m, H, eR)
	a = m.M
	if 0 <= bZ {
		goto a1
	}
	d = 1025
	goto a
X:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	H = bW
	U = bX
	goto l
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto Y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	s = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s != 0 {
		goto a3
	}
	d8 = 0
	goto y
Z:
	l = 1024
	n = 0
	o = e
	goto c
aZ:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto a2
	}
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
	R = bP
	S = aK
	goto W
a4:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM + 1
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bN {
		R = ad
		S = aJ
		goto W
	}
	bO = bN
	bP = ad
	aK = aJ
	goto V
U:
	if Q < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eG = m.G1
	eH = m.G39
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+98481, b+16)
	a = m.M
	goto Z
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI == 2 {
		goto a4
	}
	Q = bI
	goto U
a6:
	aI = 0
	bJ = 1024
	if Q < aI {
		l = bJ
		n = aI
		o = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bK = m.G1
	if Q == 1 {
		goto a7
	}
	bL = 26280
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + bL
	eK = m.G39
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, bK+49410, b+32)
	a = m.M
	l = bJ
	n = aI
	o = e
	goto c
a7:
	bL = 99017
	goto a8
a3:
	T = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		d8 = 1
		goto y
	}
	eO = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eP = Fn2950(m, eO, 2)
	a = m.M
	if !(0 <= eP) {
		aw = h
		ax = s
		ay = 1024
		az = T
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		H = s
		U = T
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		H = s
		U = T
		goto l
	}
	bW = s
	bX = T
	bY = h
	goto X
a1:
	if bZ == 0 {
		goto aI
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = m.Env.PySequence_Contains(m, eS, eT)
	a = m.M
	if !(0 <= b0) {
		d = 1026
		goto a
	}
	if b0 != 1 {
		goto a9
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	b2 = 0
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[26])))
	aM = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483646), b2)
	a = m.M
	Fn2790(m, ae)
	a = m.M
	if aM != 0 {
		goto bb
	}
	d = 1027
	goto a
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = eY
	goto O
bb:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		l = 1027
		n = b2
		o = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		b4 = aN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = eX
bc:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = b4
	Fn2836(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aD = b
	aE = af
	goto n
aN:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[18])))
	ci = Fn3019(m, fc, fd)
	a = m.M
	if 0 <= ci {
		goto bd
	}
	d = 1031
	goto a
aL:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aM
	}
	N = 1029
	O = r
	goto h
bd:
	if ci == 0 {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj + 1
be:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[27])))
	i = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483647), ck)
	a = m.M
	Fn2790(m, ah)
	a = m.M
	if i == 0 {
		d = 1032
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fg = m.G22
	if cl == fg {
		goto bf
	}
	fh = m.G16
	if cl != fh {
		goto bg
	}
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if cm <= 1073741823 {
		goto bh
	}
	W = 0
	f = i
	A = 0
	goto i
aa:
	if 1073741823 < aP {
		W = aj
		f = ak
		A = al
		goto i
	}
	cq = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		W = aj
		f = ak
		A = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = aj
	f = ak
	A = al
	goto i
bg:
	ai = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ai != 0 {
		goto bi
	}
	a7 = 0
	a8 = 1032
	a9 = i
	goto s
bh:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	co = 0
	aP = cn
	aj = co
	ak = i
	al = co
	goto aa
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fi)+112))
	if cp == 0 {
		l = 1032
		n = i
		o = ai
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = fj
	aj = -1
	ak = ai
	al = cp
	goto aa
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aC = b
	goto o
k:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		goto bj
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = cA + 1
bj:
	Fn2790(m, fq)
	a = m.M
	k = b
	goto b
aD:
	cv = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cv != 0 {
		cB = cv
		aU = B
		goto aF
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto k
	}
	fn = m.G37
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = Fn2838(m, cw, fo)
	a = m.M
	if fp != 0 {
		goto bk
	}
	u = 1032
	v = 0
	w = f
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cu + 1
	aT = aS
	goto I
aE:
	if cr <= B {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+16+B<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ct {
		aT = aR
		goto I
	}
	aS = aR
	cu = ct
	goto H
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aB:
	if cP != 1 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	cS = 0
	fA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[26])))
	aX = m.Env.PyObject_VectorcallMethod(m, fA, b+64, int32(-2147483646), cS)
	a = m.M
	Fn2790(m, ao)
	a = m.M
	if aX == 0 {
		d = 1036
		goto a
	}
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap == 0 {
		l = 1036
		n = cS
		o = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cT {
		cU = aY
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT + 1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = fB
bm:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = cU
	Fn2836(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aD = b
	aE = ap
	goto n
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	fH = m.G33
	if C == fH {
		goto ac
	}
	fI = m.G34
	if C == fI {
		goto ac
	}
	fJ = m.G5
	if C != fJ {
		goto bn
	}
ac:
	fK = m.G33
	c1 = base.B2i32(C == fK)
bo:
	if c1 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c2 + 1
bp:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	j = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if j != 0 {
		goto bq
	}
	d = 1040
	goto a
bn:
	c0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= c0 {
		c1 = c0
		goto bo
	}
	d = 1039
	goto a
e:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = m.G5
	if dB != gc {
		dT = dB
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
br:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	E = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483647), dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if E != 0 {
		goto bs
	}
	d = 1045
	goto a
bq:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fN = m.G22
	if c6 == fN {
		goto bt
	}
	fO = m.G16
	if c6 != fO {
		goto bu
	}
bt:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 <= 1073741823 {
		goto bv
	}
	au = 0
	g = j
	Y = 0
w:
	D = au
bw:
	if Y != 0 {
		goto bx
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fS = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fR != fS {
		goto by
	}
	if dc <= D {
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(fT+D<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dd < 1073741824 {
		a2 = a0
		df = dd
		goto af
	}
	a3 = a0
ag:
	dk = a3
	dl = D + 1
bz:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dk
	if av == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	do = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fX = m.G23
	fY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[29])))
	if do == fX {
		goto bA
	}
	fZ = m.G18
	if do != fZ {
		goto bB
	}
bA:
	f0 = m.Env.PyDict_GetItemRef(m, a4, Z, b+64)
	a = m.M
	if f0 != 0 {
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if aa == 0 {
		goto j
	}
	f3 = m.G38
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, aa)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = f5
ah:
	dr = 1041
	if t != 0 {
		goto bD
	}
	u = dr
	v = 0
	w = g
	goto d
ai:
	if 1073741823 < aZ {
		au = ar
		g = as
		Y = at
		goto w
	}
	db = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		au = ar
		g = as
		Y = at
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	au = ar
	g = as
	Y = at
	goto w
bu:
	aq = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aq != 0 {
		goto bE
	}
	a7 = 0
	a8 = 1040
	a9 = j
	goto s
bv:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	c9 = 0
	aZ = c8
	ar = c9
	as = j
	at = c9
	goto ai
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fP)+112))
	if da == 0 {
		l = 1040
		n = j
		o = aq
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = fQ
	ar = -1
	as = aq
	at = da
	goto ai
aj:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
bF:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dv {
		dw = a5
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dv + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dw = gb
bG:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto e
	}
	goto aj
m:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto e
	}
	goto aj
bx:
	dg = m.T0[Y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dg != 0 {
		dk = dg
		dl = D
		goto bz
	}
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto m
	}
	fU = m.G37
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = Fn2838(m, dh, fV)
	a = m.M
	if fW != 0 {
		goto bH
	}
	l = 1040
	n = 0
	o = g
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(a2))) = df + 1
	a3 = a2
	goto ag
by:
	if dc <= D {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+16+D<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < de {
		a3 = a1
		goto ag
	}
	a2 = a1
	df = de
	goto af
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bB:
	f9 = m.Env.PyObject_GetItem(m, a4, Z)
	a = m.M
	t = f9
	goto ah
j:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = f8
	goto ah
bC:
	f6 = m.G38
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetObject(m, f7, Z)
	a = m.M
	goto j
bD:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ds = Fn2938(m, t, ga)
	a = m.M
	if ds < 0 {
		u = dr
		v = t
		w = g
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if ds == 0 {
		D = dl
		goto bw
	}
	goto bF
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	gf = m.G33
	if E == gf {
		goto am
	}
	gg = m.G34
	if E == gg {
		goto am
	}
	gh = m.G5
	if E != gh {
		goto bI
	}
am:
	gi = m.G33
	dL = base.B2i32(E == gi)
	goto D
bI:
	dG = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= dG {
		dL = dG
		goto D
	}
	d = 1046
	goto a
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	dR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dR {
		bb = aA
		goto bJ
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dS
	if dS != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bK:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = gk
bJ:
	gl = m.G5
	if bb == gl {
		goto g
	}
	dT = bb
	goto A
aw:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		aA = dO
		goto r
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	aA = dQ
	goto r
as:
	ee = 99017
	goto at
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eM, b, bF, eN, az, bG, aS, bH, aT, bI, eO, eP, aU, bJ, aV, bK int32
	var aA, eQ, eR, eS, eT, eU, bL, aW, aX, bM, eV, bN, bO, aY, T, U int32
	var eW, eX, eY, eZ, bP, e0, L, aZ, s, V, e1, a0, bQ, e2, e3, bR int32
	var bS, e4, a1, bT, e5, e6, e7, bU, a2, e8, a3, bV, e9, fa, fb, bW int32
	var a4, fc, a5, bX, fd, fe, ff, bY, a6, fg, a7, bZ, fh, fi, fj, b0 int32
	var a8, fk, a9, b1, fl, fm, fn, b2, ba, fo, bb, b3, fp, fq, fr, b4 int32
	var b5, bc, D, W, b6, b7, b8, b9, fs, ft, fu, fv, E, ca, cb, cc int32
	var cd, ce, fw, cf, aB, fx, fy, fz, cg, d, ch, ci, cj, aj, y, X int32
	var ck, fA, cl, cm, cn, aC, fB, fC, co, cp, N, fD, ak, O, fE, fF int32
	var e, cq, cr, cs, ct, f, al, am, fG, bd, cu, fH, fI, cv, cw, fJ int32
	var be, cx, fK, fL, fM, cy, bf, fN, bg, cz, fO, fP, fQ, cA, bh, fR int32
	var bi, cB, fS, fT, fU, cC, bj, fV, bk, cD, fW, fX, fY, cE, bl, fZ int32
	var bm, cF, f0, f1, f2, cG, bn, f3, bo, cH, f4, f5, f6, cI, bp, f7 int32
	var bq, cJ, f8, f9, ga, cK, br, gb, bs, cL, gc, gd, ge, cM, bt, gf int32
	var bu, cN, gg, gh, gi, cO, bv, gj, bw, cP, gk, gl, gm, cQ, bx, gn int32
	var by, cR, gp, gq, gr, cS, cT, aD, aE, z, cU, cV, gs, gt, cW, bz int32
	var gu, cX, cY, gv, gw, gx, gy, gz, gA, gB, gC, cZ, c0, gD, A, c1 int32
	var c2, c3, c4, c5, c6, gE, gF, gG, gH, F, c7, c8, c9, da, gI, db int32
	var aF, gJ, gK, gL, dc, c, dd, de, B, an, u, df, gM, dg, dh, di int32
	var aG, gN, gO, dj, dk, ao, gP, P, gQ, gR, g, dl, dm, dn, do, dp int32
	var v, dq, gS, dr, ds, dt, aH, gT, gU, du, dv, bA, gV, Q, gW, gX int32
	var h, dw, dx, dy, dz, w, dA, dB, dC, dD, bB, dE, dF, gY, dG, dH int32
	var dI, aI, gZ, g0, dJ, dK, bC, g1, R, g2, g3, t, dL, dM, dN, dO int32
	var x, dP, Y, Z, aa, ab, ac, dQ, dR, g4, dS, dT, dU, aJ, g5, g6 int32
	var dV, dW, g7, S, g8, g9, C, dX, dY, dZ, d0, ha, d1, aK, hb, hc int32
	var hd, d2, G, bD, he, aL, d3, d4, d5, d6, d7, d8, d9, ea, hf, hg int32
	var hh, hi, hj, hk, hl, hm, H, I, J, K, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, ap, aq, ar, as int32
	var at, au, av, hn, ho, hp, ad, ae, af, ag, ah, ai, bE, aM, et, eu int32
	var ev, ew, ex, ey, ez, i, j, k, l, n, o, p, q, r, eA, aw int32
	var aN, eB, eC, aO, eD, eE, ax, aP, hq, hr, hs, aQ, eF, eG, aR, eH int32
	var eI, eJ, ay int32
	var ht, hu, hv, eK, eL int64
	var hw float64
	_, _ = eS, hs
	eM = m.G0
	b = eM - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	ht = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ht
	if l3 == 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto x
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto y
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 59574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 26280
	eQ = m.G26
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aA+98397, b)
	a = m.M
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto k
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eJ = m.G1
	Fn3282(m, eJ+59562, 230, eJ+1950)
	a = m.M
	ay = 0
i:
	m.G0 = b + 128
	return ay
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		goto h
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 59574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 26280
	hq = m.G26
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, aP+98397, b+32)
	a = m.M
	goto g
al:
	ax = T + 2
	goto b
am:
	ax = T + 3
	goto b
j:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = 232
	s = m.Env.PyList_New(m, int32(7))
	a = m.M
	if s != 0 {
		goto an
	}
	V = 0
	et = V
	eu = V
	ev = V
	ew = V
	ex = V
	ey = V
ao:
	ez = 0
	i = et
	j = eu
	k = ev
	l = ez
	n = ez
	o = ew
	p = aZ
	q = ex
	r = ey
a:
	Fn3266(m, l)
	a = m.M
	Fn3266(m, n)
	a = m.M
	Fn3266(m, i)
	a = m.M
	Fn3266(m, k)
	a = m.M
	Fn3266(m, j)
	a = m.M
	Fn3266(m, o)
	a = m.M
	Fn3266(m, q)
	a = m.M
	Fn3266(m, r)
	a = m.M
	eA = m.G1
	Fn3282(m, eA+59562, p, eA+1950)
	a = m.M
	aw = 0
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eB {
		goto l
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eC
	if eC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO == 0 {
		ay = aw
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eD {
		ay = aw
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eE
	if eE != 0 {
		ay = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ay = aw
	goto i
z:
	bL = (2 - l2) & 3
	if bL == 0 {
		aY = l2
		goto aq
	}
	aW = l2
	aX = b + 56 + l2<<2
	bM = bL
ar:
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eV == 0 {
		ax = aW
		goto b
	}
	bN = aW + 1
	bO = bM + -1
	if bO != 0 {
		aW = bN
		aX = aX + 4
		bM = bO
		goto ar
	}
	aY = bN
aq:
	if uint32(l2+1) < 3 {
		goto j
	}
	T = aY
	U = b + 56 + aY<<2
as:
	eW = *(*int32)(unsafe.Add(a, uint32(U)))
	if eW == 0 {
		ax = T
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if eX != 0 {
		goto at
	}
	ax = T + 1
	goto b
ai:
	eT = m.G1
	eU = Fn3370(m, l3, bG, b+64, b+56, l2, az, eT+59574)
	a = m.M
	if eU < 0 {
		goto g
	}
	goto z
x:
	if l2 != 2 {
		goto ak
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto j
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	eO = m.G1
	eP = Fn3370(m, l3, bG, b+64, b+56, l2, az, eO+59574)
	a = m.M
	if eP < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto z
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto y
at:
	eY = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if eY == 0 {
		goto al
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if eZ == 0 {
		goto am
	}
	bP = T + 4
	if bP != 2 {
		T = bP
		U = U + 16
		goto as
	}
	goto j
an:
	e1 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[32])))
	bQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bQ {
		bR = a0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bQ + 1
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[32])))
	bR = e3
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	e4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[33])))
	bT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bT {
		bU = a1
		a2 = bS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT + 1
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[33])))
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bU = e6
	a2 = e7
az:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bU
	e8 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[34])))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		bW = a3
		a4 = a2
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[34])))
	fb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = fa
	a4 = fb
aA:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = bW
	fc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[35])))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		bY = a5
		a6 = a4
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[35])))
	ff = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = fe
	a6 = ff
aB:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bY
	fg = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[36])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bZ {
		b0 = a7
		a8 = a6
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bZ + 1
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[36])))
	fj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b0 = fi
	a8 = fj
aC:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = b0
	fk = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[37])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		b2 = a9
		ba = a8
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[37])))
	fn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b2 = fm
	ba = fn
aD:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = b2
	fo = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[38])))
	b3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b3 {
		b4 = bb
		b5 = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b3 + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[38])))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = fq
	b5 = fr
aE:
	*(*int32)(unsafe.Add(a, uint32(b5)+24)) = b4
	bc = 0
	D = Fn3402(m, L, 6, bc)
	a = m.M
	if D == 0 {
		W = 0
		i = W
		j = W
		k = bc
		l = s
		n = W
		o = W
		p = aZ
		q = W
		r = W
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+56))
	if b8 == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto A
	}
	fs = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	E = fs
B:
	if E != 0 {
		goto aF
	}
	ca = 0
	ad = ca
	ae = bc
	af = s
	ag = D
	ah = ca
	ai = aZ
c:
	bE = 0
	i = bE
	j = ad
	k = ae
	l = af
	n = ag
	o = ah
	p = ai
	q = bE
	r = bE
	goto a
A:
	if b7 == 0 {
		goto aG
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if ft != 0 {
		fu = Fn3407(m, s, D)
		a = m.M
		E = fu
		goto B
	}
aG:
	fv = Fn3408(m, s, D)
	a = m.M
	E = fv
	goto B
C:
	aM = 0
	et = E
	eu = aM
	ev = cf
	ew = aM
	ex = aM
	ey = aM
	goto ao
aF:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	fw = m.G1
	cf = 0
	aB = m.Env.PyObject_Str(m, E)
	a = m.M
	if aB == cf {
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[39])))
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fz = m.G15
	if fy == fz {
		d = aB
		goto aH
	}
	cg = Fn3381(m, aB, fx)
	a = m.M
	if cg == 0 {
		goto C
	}
	d = cg
aH:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	cj = 233
	aj = 0
	y = Fn3402(m, L, 2, aj)
	a = m.M
	if y == 0 {
		X = 0
		i = X
		j = X
		k = X
		l = X
		n = d
		o = X
		p = cj
		q = X
		r = aj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	if fA&1 == 0 {
		goto aI
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		O = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cl + 1
	O = y
m:
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[40])))
	e = m.Env.PyObject_Format(m, O, fF)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	f = m.Env.PyList_New(m, int32(12))
	a = m.M
	if f != 0 {
		goto aJ
	}
	al = 0
	i = al
	j = al
	k = al
	l = e
	n = d
	o = al
	p = 234
	q = al
	r = aj
	goto a
J:
	ad = 0
	ae = F
	af = e
	ag = d
	ah = db
	ai = aD
	goto c
d:
	hn = m.G1
	ho = m.G26
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	m.Env.PyErr_SetString(m, hp, hn+68582)
	a = m.M
	i = ap
	j = aq
	k = ar
	l = as
	n = d
	o = at
	p = au
	q = av
	r = aj
	goto a
aJ:
	fG = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[41])))
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cu {
		cv = bd
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cu + 1
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[41])))
	cv = fI
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	fJ = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[42])))
	cx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cx {
		cy = be
		bf = cw
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cx + 1
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[42])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = fL
	bf = fM
aL:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cy
	fN = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[43])))
	cz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cz {
		cA = bg
		bh = bf
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cz + 1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[43])))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = fP
	bh = fQ
aM:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cA
	fR = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[44])))
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cB {
		cC = bi
		bj = bh
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cB + 1
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[44])))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = fT
	bj = fU
aN:
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cC
	fV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[45])))
	cD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cD {
		cE = bk
		bl = bj
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cD + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[45])))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = fX
	bl = fY
aO:
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = cE
	fZ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[46])))
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cF {
		cG = bm
		bn = bl
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cF + 1
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[46])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = f1
	bn = f2
aP:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = cG
	f3 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[47])))
	cH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cH {
		cI = bo
		bp = bn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cH + 1
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[47])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cI = f5
	bp = f6
aQ:
	*(*int32)(unsafe.Add(a, uint32(bp)+24)) = cI
	f7 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[48])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cJ {
		cK = bq
		br = bp
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[48])))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = f9
	br = ga
aR:
	*(*int32)(unsafe.Add(a, uint32(br)+28)) = cK
	gb = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[49])))
	cL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cL {
		cM = bs
		bt = br
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cL + 1
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[49])))
	ge = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = gd
	bt = ge
aS:
	*(*int32)(unsafe.Add(a, uint32(bt)+32)) = cM
	gf = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[50])))
	cN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cN {
		cO = bu
		bv = bt
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cN + 1
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[50])))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = gh
	bv = gi
aT:
	*(*int32)(unsafe.Add(a, uint32(bv)+36)) = cO
	gj = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[51])))
	cP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cP {
		cQ = bw
		bx = bv
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cP + 1
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[51])))
	gm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cQ = gl
	bx = gm
aU:
	*(*int32)(unsafe.Add(a, uint32(bx)+40)) = cQ
	gn = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[52])))
	cR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cR {
		cS = by
		cT = bx
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cR + 1
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[52])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = gq
	cT = gr
aV:
	*(*int32)(unsafe.Add(a, uint32(cT)+44)) = cS
	aD = 235
	aE = 0
	z = Fn3402(m, L, 1, aE)
	a = m.M
	if z != 0 {
		goto aW
	}
	cU = 0
	Y = f
	Z = cU
	aa = cU
	ab = aE
	ac = aD
e:
	dQ = 0
	i = Y
	j = Z
	k = aa
	l = e
	n = d
	o = ab
	p = ac
	q = dQ
	r = dQ
	goto a
H:
	am = 0
	i = y
	j = am
	k = am
	l = am
	n = d
	o = am
	p = cj
	q = am
	r = aj
	goto a
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if cm == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if cn == 0 {
		goto n
	}
	aC = m.T0[cn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aC == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fC = m.G11
	if fB == fC {
		O = aC
		goto m
	}
	co = Fn3409(m, aC)
	a = m.M
	if co != 0 {
		O = co
		goto m
	}
	goto H
n:
	cp = 233
	N = 0
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == N {
		ap = y
		aq = N
		ar = N
		as = N
		at = N
		au = cp
		av = N
		goto d
	}
	ak = 0
	i = y
	j = ak
	k = N
	l = ak
	n = d
	o = ak
	p = cp
	q = ak
	r = ak
	goto a
aX:
	dR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+87)))
	if g4&1 == 0 {
		goto aY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		S = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dS + 1
	S = x
o:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[40])))
	C = m.Env.PyObject_Format(m, S, g9)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto K
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	if C != 0 {
		goto aZ
	}
	i = g
	j = c
	k = x
	l = e
	n = d
	o = h
	p = B
	q = t
	r = 0
	goto a
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gs = m.G11
	gt = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[53])))
	if cV != gs {
		goto a0
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bz&1 == 0 {
		goto a1
	}
	gu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = gu
f:
	if A != 0 {
		goto a2
	}
	Y = f
	Z = 0
	aa = z
	ab = aE
	ac = aD
	goto e
a3:
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cX != 0 {
		goto a4
	}
	c0 = cZ
a5:
	gD = m.Env.PyLong_FromLong(m, c0+-1)
	a = m.M
	A = gD
	goto f
a0:
	gA = m.G12
	if cV != gA {
		goto a6
	}
	hw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	gB = m.Env.PyFloat_FromDouble(m, base.F64_add(hw, float64(-1)))
	a = m.M
	A = gB
	goto f
a1:
	cX = bz & 2
	cY = int32(uint32(bz) >> 3)
	if cY == 1 {
		goto a3
	}
	if cY != 2 {
		goto a7
	}
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	eK = hu<<30 | hv
	if cX != 0 {
		goto a8
	}
	eL = eK
a9:
	gv = m.Env.PyLong_FromLongLong(m, eL+-1)
	a = m.M
	A = gv
	goto f
a7:
	gw = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	gz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, z, cW)
	a = m.M
	A = gz
	goto f
a8:
	eL = 0 - eK
	goto a9
a6:
	gC = m.Env.PyNumber_Subtract(m, z, cW)
	a = m.M
	A = gC
	goto f
a4:
	c0 = 0 - cZ
	goto a5
a2:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+52))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	if c5 == 0 {
		goto M
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		goto M
	}
	gE = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	F = gE
N:
	if F == 0 {
		dA = f
		dB = A
		dC = aE
		dD = aD
		goto O
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto Q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	gI = m.G1
	db = 0
	aF = m.Env.PyObject_Str(m, F)
	a = m.M
	if aF == db {
		goto J
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[39])))
	gK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gL = m.G15
	if gK == gL {
		c = aF
		goto ba
	}
	dc = Fn3381(m, aF, gJ)
	a = m.M
	if dc == 0 {
		goto J
	}
	c = dc
ba:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	B = 236
	an = 0
	u = Fn3402(m, L, an, an)
	a = m.M
	if u != 0 {
		goto bb
	}
	ad = c
	ae = 0
	af = e
	ag = d
	ah = an
	ai = B
	goto c
M:
	if c4 == 0 {
		goto bc
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if gF != 0 {
		gG = Fn3407(m, f, A)
		a = m.M
		F = gG
		goto N
	}
bc:
	gH = Fn3408(m, f, A)
	a = m.M
	F = gH
	goto N
bd:
	dF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+87)))
	if gY&1 == 0 {
		goto be
	}
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		R = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dG + 1
	R = w
p:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[40])))
	t = m.Env.PyObject_Format(m, R, g3)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto S
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if t == 0 {
		Y = g
		Z = c
		aa = w
		ab = h
		ac = B
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto T
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	if dO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	x = Fn3402(m, L, 5, 0)
	a = m.M
	if x != 0 {
		goto aX
	}
	dP = 0
	i = g
	j = c
	k = dP
	l = e
	n = d
	o = h
	p = B
	q = t
	r = dP
	goto a
q:
	dE = 0
	i = g
	j = c
	k = bB
	l = e
	n = d
	o = dE
	p = B
	q = dp
	r = dE
	goto a
O:
	Y = dA
	Z = dB
	aa = 0
	ab = dC
	ac = dD
	goto e
bb:
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(df)+87)))
	if gM&1 == 0 {
		goto bf
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		P = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dg + 1
	P = u
r:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[54])))
	g = m.Env.PyObject_Format(m, P, gR)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dl {
		goto U
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dm
	if dm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if g == 0 {
		ad = c
		ae = u
		af = e
		ag = d
		ah = an
		ai = B
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto V
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	if do != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	dp = 0
	v = Fn3402(m, L, 3, dp)
	a = m.M
	if v != 0 {
		goto bg
	}
	bB = 0
	goto q
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(df)+48))
	if dh == 0 {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if di == 0 {
		goto s
	}
	aG = m.T0[di].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aG == 0 {
		goto s
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gO = m.G11
	if gN == gO {
		P = aG
		goto r
	}
	dj = Fn3409(m, aG)
	a = m.M
	if dj != 0 {
		P = dj
		goto r
	}
	ad = c
	ae = u
	af = e
	ag = d
	ah = an
	ai = B
	goto c
s:
	dk = 236
	ao = 0
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == ao {
		ap = ao
		aq = c
		ar = u
		as = e
		at = ao
		au = dk
		av = ao
		goto d
	}
	ad = c
	ae = u
	af = e
	ag = d
	ah = ao
	ai = dk
	goto c
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+87)))
	if gS&1 == 0 {
		goto bh
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dr {
		Q = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dr + 1
	Q = v
t:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[40])))
	h = m.Env.PyObject_Format(m, Q, gX)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dw {
		goto W
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dx
	if dx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	if h == 0 {
		bB = v
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		goto X
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	w = Fn3402(m, L, 4, 0)
	a = m.M
	if w != 0 {
		goto bd
	}
	dA = g
	dB = c
	dC = h
	dD = B
	goto O
bh:
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if ds == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if dt == 0 {
		goto u
	}
	aH = m.T0[dt].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aH == 0 {
		goto u
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gU = m.G11
	if gT == gU {
		Q = aH
		goto t
	}
	du = Fn3409(m, aH)
	a = m.M
	if du != 0 {
		Q = du
		goto t
	}
	bB = v
	goto q
u:
	dv = 236
	bA = 0
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		Y = g
		Z = c
		aa = v
		ab = bA
		ac = dv
		goto e
	}
	ap = g
	aq = c
	ar = v
	as = e
	at = bA
	au = dv
	av = bA
	goto d
be:
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	if dH == 0 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	if dI == 0 {
		goto v
	}
	aI = m.T0[dI].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aI == 0 {
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	g0 = m.G11
	if gZ == g0 {
		R = aI
		goto p
	}
	dJ = Fn3409(m, aI)
	a = m.M
	if dJ != 0 {
		R = dJ
		goto p
	}
	Y = g
	Z = c
	aa = w
	ab = h
	ac = B
	goto e
v:
	dK = 236
	bC = 0
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == bC {
		ap = g
		aq = c
		ar = w
		as = e
		at = h
		au = dK
		av = bC
		goto d
	}
	i = g
	j = c
	k = w
	l = e
	n = d
	o = h
	p = dK
	q = bC
	r = 0
	goto a
aY:
	dT = *(*int32)(unsafe.Add(a, uint32(dR)+48))
	if dT == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	if dU == 0 {
		goto w
	}
	aJ = m.T0[dU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aJ == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	g6 = m.G11
	if g5 == g6 {
		S = aJ
		goto o
	}
	dV = Fn3409(m, aJ)
	a = m.M
	if dV != 0 {
		S = dV
		goto o
	}
	i = g
	j = c
	k = x
	l = e
	n = d
	o = h
	p = B
	q = t
	r = 0
	goto a
w:
	dW = 236
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		ap = g
		aq = c
		ar = x
		as = e
		at = h
		au = dW
		av = t
		goto d
	}
	i = g
	j = c
	k = x
	l = e
	n = d
	o = h
	p = dW
	q = t
	r = 0
	goto a
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto Y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ha = m.G1
	d1 = 237
	aK = m.Env.PyObject_Str(m, e0)
	a = m.M
	if aK == 0 {
		i = g
		j = c
		k = 0
		l = e
		n = d
		o = h
		p = d1
		q = t
		r = C
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[39])))
	hc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hd = m.G15
	if hc == hd {
		G = aK
		goto Z
	}
	d2 = Fn3381(m, aK, hb)
	a = m.M
	if d2 != 0 {
		G = d2
		goto Z
	}
	i = g
	j = c
	k = 0
	l = e
	n = d
	o = h
	p = d1
	q = t
	r = C
	goto a
Z:
	bD = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = he
	aL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ea = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	hf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = 25
	I = 31
	J = 2
	K = 7
	eb = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ec = Fn3382(m, b+64, 15, hf+hg+hh+hi+hj+hk+hl+hm+8, d5<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d5)>>(uint(J)%32))&K|(d4<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d4)>>(uint(J)%32))&K)|(d6<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d6)>>(uint(J)%32))&K)|(d7<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d7)>>(uint(J)%32))&K)|(d8<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d8)>>(uint(J)%32))&K)|(d9<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d9)>>(uint(J)%32))&K)|(ea<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(ea)>>(uint(J)%32))&K)|(eb<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(eb)>>(uint(J)%32))&K))
	a = m.M
	if ec == 0 {
		i = g
		j = c
		k = G
		l = e
		n = d
		o = h
		p = 231
		q = t
		r = C
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		goto ab
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	if eg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto ac
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	if ei != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto ad
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		goto ae
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto af
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto ag
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	aw = ec
	goto ap
}
func Fn3927(m *base.Module, l0 int32) int32 {
	a := m.M
	var fd, b, fe, cc, ff, fg, fh, cd, ce, aI, bn, cf, cg, ch, ci, cj int32
	var ck, bo, fi, fj, fk, fl, bp, cl, bq, cm, fm, cn, br, fn, co, fo int32
	var cp, cq, cr, cs, ct, cu, cv, bs, o, ai, cw, cx, bt, fp, fq, T int32
	var aJ, C, fr, fs, cy, cz, ft, cA, cB, bu, aj, fu, fv, bv, aK, bw int32
	var bx, aL, aM, by, aN, bz, bA, fw, fx, cC, cD, aO, fy, aP, cE, cF int32
	var fz, cG, cH, fA, cI, aQ, bB, bC, cJ, cK, bD, fB, fC, fD, cL, fE int32
	var cM, ak, cN, cO, cP, cQ, fF, fG, cR, fH, fI, fJ, fK, bE, fL, fM int32
	var fN, fO, bF, fP, fQ, cS, fR, fS, y, bG, fT, fU, fV, cT, fW, cU int32
	var fX, D, cV, fY, cW, U, cX, fZ, f0, f1, cY, cZ, c0, c1, c2, f2 int32
	var bH, f3, E, c3, f4, c4, V, c5, f5, f6, f7, c6, c7, c8, c9, aR int32
	var f8, f9, da, ga, i, aS, db, dc, dd, z, de, W, df, gb, gc, gd int32
	var dg, dh, X, di, ge, gf, gg, dj, dk, Y, dl, gh, gi, gj, dm, dn int32
	var Z, do, gk, gl, gm, dp, dq, dr, ds, dt, gn, bI, gp, F, du, gq int32
	var dv, aa, dw, gr, gs, gt, dx, dy, dz, dA, gu, gv, ab, bJ, dB, f int32
	var dC, dD, dE, e, al, dF, dG, g, am, bK, gw, gx, gy, gz, j, bL int32
	var dH, gA, gB, h, bM, dI, gC, gD, dJ, dK, k, bN, dL, dM, gE, gF int32
	var gG, dN, dO, gH, gI, gJ, dP, dQ, gK, gL, gM, gN, gO, gP, dR, gQ int32
	var gR, dS, dT, dU, dV, bO, gS, gT, l, dW, gU, ac, gV, gW, A, dX int32
	var gX, gY, ad, gZ, aT, dY, g0, G, dZ, an, d0, d1, d2, d3, d4, ao int32
	var d5, d6, d7, d8, bP, ae, d9, ea, eb, ec, g1, g2, g3, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bQ, g4, g5, af, g6, g7, ap int32
	var ep, ag, eq, er, es, et, eu, ev, g8, g9, ha, ew, ex, x, ey, bR int32
	var ez, hb, hc, hd, bS, eA, he, hf, hg, aU, hh, hi, hj, hk, B, hl int32
	var aq, eB, eC, hm, hn, ho, eD, eE, ah, eF, eG, hp, hq, hr, eH, eI int32
	var bT, bU, bV, bW, aV, aW, aX, aY, ar, as, bX, bY, bZ, eJ, aZ, H int32
	var I, J, K, at, L, N, eK, eL, eM, au, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, p, q, n, r, s, t, u, v, w, eN, eO, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, eP, eQ, av, aw, ax, ay, az, aA, aB, a8, a9 int32
	var ba, bb, bc, bd, be, eR, eS, aC, aD, aE, aF, aG, aH, bf, bg, bh int32
	var bi, bj, bk, eT, eU, O, P, Q, R, S, eV, eW, eX, eY, eZ, e0 int32
	var bl, e1, e2, e3, hs, ht, hu, b8, b9, e4, e5, e6, e7, c, d, hv int32
	var e8, hw, hx, ca, e9, bm, hy, fa, fb, hz, hA, hB, hC, hD, hE, fc int32
	var cb int32
	var hF int64
	_, _, _ = fm, gU, hl
	fd = m.G0
	b = fd - 256
	m.G0 = b
	fe = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[58])))
	if cc == 0 {
		goto ai
	}
	if cc != l0 {
		goto aj
	}
	cb = 0
s:
	m.G0 = b + 256
	return cb
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
ak:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[58]))) = l0
	aI = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[59]))) = aI
	bn = 0
	if aI != 0 {
		goto al
	}
	c = bn
	d = 1
a:
	hv = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[58])))
	if e8 == 0 {
		goto am
	}
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[59])))
	if c^1|base.B2i32(hx == 0) != 0 {
		bm = e8
		goto an
	}
	ca = m.G1
	Fn3941(m, ca+15796, d, ca+1299)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	if e9 == 0 {
		goto c
	}
	bm = e9
an:
	hy = m.G1
	*(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[58]))) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fa {
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fb
	if fb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
c:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[58])))
	if hE != 0 {
		goto ao
	}
	fc = -1
ap:
	cb = fc
	goto s
aj:
	ff = m.G1
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetString(m, fh, ff+92081)
	a = m.M
	cb = -1
	goto s
al:
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
aq:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[60]))) = ch
	if ch == 0 {
		c = bn
		d = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[61]))) = cj
	if cj == 0 {
		c = bn
		d = 1
		goto a
	}
	ck = 0
	bo = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[58])))
	fj = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[60])))
	fk = m.Env.PyObject_SetAttrString(m, fi, bo+79331, fj)
	a = m.M
	if !(ck <= fk) {
		c = ck
		d = 1
		goto a
	}
	fl = m.G7
	bp = *(*int32)(unsafe.Add(a, uint32(fl)))
	if bp&-65536 == 51314688 {
		goto ar
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bp) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bp)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq + 15801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq + 50919
	cm = b + 48
	fm = m.Env.PyOS_snprintf(m, cm, int32(200), bq+70480, b+cl)
	a = m.M
	cn = 1
	br = 0
	fn = m.Env.PyErr_WarnEx(m, br, cm, cn)
	a = m.M
	if fn < br {
		c = br
		d = cn
		goto a
	}
ar:
	co = 0
	fo = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[62]))) = cp
	if cp == 0 {
		c = co
		d = 1
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+99017, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[63]))) = cs
	if cs == 0 {
		c = cq
		d = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+99017, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[64]))) = cv
	if cv == 0 {
		c = ct
		d = 1
		goto a
	}
	bs = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bs, int32(875))
	a = m.M
	if o == bs {
		c = bs
		d = 1
		goto a
	}
	ai = o + 16
	cw = 0
	cx = cw
	bt = cw
as:
	fp = m.G1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+284832+bt))))
	T = cx
	aJ = fq | 65280
	C = bt + 1
at:
	if aJ&1 == 0 {
		goto au
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+284832+C))))
	*(*uint8)(unsafe.Add(a, uint32(ai+T))) = uint8(fs)
	cy = 1
	aL = T + cy
	aM = C + cy
av:
	if 875 <= uint32(aL) {
		goto aw
	}
	if aJ&512 == 0 {
		cx = aL
		bt = aM
		goto as
	}
	T = aL
	aJ = int32(uint32(aJ) >> 1)
	C = aM
	goto at
aw:
	if aM != 613 {
		goto ax
	}
	by = 0
	aN = by
	bz = by
	bA = by
ay:
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+284608+aN))))
	cC = fx & 127
	cD = 0
	aO = m.Env.PyUnicode_DecodeUTF8(m, ai+bz, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	if aO == cD {
		aP = aO
		goto t
	}
	if uint32(bA) < 8 {
		aP = aO
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = fy
t:
	if aP != 0 {
		goto az
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	c = 0
	d = 1
	goto a
au:
	cz = C + 2
	ft = m.G1
	cA = ft + 284832 + C
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bu = cB & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aA
	}
	bv = cz
	aK = aj
	bw = bu
u:
	bx = aK + 3
	if bx == 0 {
		goto aB
	}
	base.MemoryCopy(m, ai+T, ai+(T-(bw+aK))+-3, bx)
aB:
	aL = bx + T
	aM = bv
	goto av
aA:
	if !(base.I32_extend8_s(aj) < 0) {
		bv = cz
		aK = aj & 31
		bw = aj<<2&384 + bu
		goto u
	}
	fu = m.G1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+284832+C+2))))
	bv = C + 3
	aK = fv
	bw = aj<<7&16256 + bu
	goto u
v:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = e6
	d = e7
	goto a
ax:
	hs = m.G1
	ht = m.G6
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+69012)
	a = m.M
	b8 = 0
	b9 = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e4 {
		c = b8
		d = b9
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e5
	if e5 != 0 {
		c = b8
		d = b9
		goto a
	}
	e6 = b8
	e7 = b9
	goto v
aC:
	fA = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, ai+cG, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[65]))) = cI
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI != 0 {
		goto aD
	}
	bB = 0
	bC = 1
	if 1073741823 < aQ {
		c = bB
		d = bC
		goto a
	}
	cJ = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ == 0 {
		e6 = bB
		e7 = bC
		goto v
	}
	c = bB
	d = bC
	goto a
az:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(fz+910244+aN+92))) = aP
	cG = bz + cC
	cH = bA + 1
	if cH != 54 {
		aN = aN + 4
		bz = cG
		bA = cH
		goto ay
	}
	goto aC
aD:
	if 1073741823 < aQ {
		goto w
	}
	cK = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bD = 92
aE:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB+910244+bD)))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		goto l
	}
	cL = bD + 4
	if cL != 312 {
		bD = cL
		goto aE
	}
	fE = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	cM = 1
	ak = m.Env.PyTuple_Pack(m, cM, b)
	a = m.M
	if ak == 0 {
		goto aF
	}
	cN = m.G1
	cO = Fn3928(m, 0, cN+745680, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[66]))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		cR = cO
		goto aG
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[66])))
	cR = fG
aG:
	if cR != 0 {
		goto aI
	}
aF:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		c = 1
		d = cM
		goto a
	}
aI:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI != 0 {
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[67])))
	if fK == 0 {
		goto aJ
	}
	bE = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[58])))
	fM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[68])))
	fN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[69])))
	fO = m.Env.PyObject_SetAttr(m, fL, fM, fN)
	a = m.M
	if fO < 0 {
		goto d
	}
aJ:
	bF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bF == 0 {
		goto d
	}
	fP = m.G1
	fQ = m.Env.PyDict_GetItemString(m, bF, fP+15801)
	a = m.M
	if fQ != 0 {
		goto aK
	}
	cS = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	fS = m.Env.PyDict_SetItemString(m, bF, cS+15801, fR)
	a = m.M
	if fS < 0 {
		goto d
	}
aK:
	y = m.G1
	bG = m.G23
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73]))) = y + 910544
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74]))) = y + 910508
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75]))) = y + 910484
	fT = Fn3929(m)
	a = m.M
	if fT < 0 {
		goto d
	}
	fU = Fn3930(m)
	a = m.M
	if fU < 0 {
		goto d
	}
	fV = Fn3931(m)
	a = m.M
	if fV < 0 {
		goto d
	}
	cT = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	cU = 1
	fX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[77])))
	D = Fn3932(m, fX, b+48, cU)
	a = m.M
	if D != 0 {
		goto aL
	}
	c = 1
	d = cU
	goto a
d:
	e3 = 1
	c = e3
	d = e3
	goto a
aL:
	cV = 1
	fY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[76])))
	U = Fn3933(m, D, cW)
	a = m.M
	if U == 0 {
		L = cV
		N = D
		goto e
	}
	cX = 0
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[59])))
	f1 = m.Env.PyDict_SetItem(m, f0, cW, U)
	a = m.M
	if f1 < cX {
		H = cV
		I = D
		J = cX
		K = U
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c2 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2
	bH = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[79])))
	E = Fn3932(m, f3, b+48, bH)
	a = m.M
	if E != 0 {
		goto aM
	}
	c = bH
	d = 3
	goto a
h:
	if O == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if S == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eX {
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eY
	if eY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eZ {
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e0
	if e0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	bl = 1
	if R == 0 {
		c = bl
		d = P
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e1 {
		c = bl
		d = P
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e2
	if e2 != 0 {
		c = bl
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = bl
	d = P
	goto a
z:
	eT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eT {
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eU
	if eU != 0 {
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	O = bf
	P = bg
	Q = bh
	R = bi
	S = bj
	goto h
i:
	if aH == 0 {
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		goto h
	}
	bf = aC
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	goto z
A:
	eR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eR {
		aC = a8
		aD = a9
		aE = ba
		aF = bb
		aG = bc
		aH = be
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eS
	if eS != 0 {
		aC = a8
		aD = a9
		aE = ba
		aF = bb
		aG = bc
		aH = be
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aC = a8
	aD = a9
	aE = ba
	aF = bb
	aG = bc
	aH = be
	goto i
j:
	if aA == 0 {
		aC = av
		aD = aw
		aE = ax
		aF = ay
		aG = az
		aH = aB
		goto i
	}
	a8 = av
	a9 = aw
	ba = ax
	bb = ay
	bc = az
	bd = aA
	be = aB
	goto A
B:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eP {
		av = a0
		aw = a1
		ax = a2
		ay = a3
		az = a4
		aA = a6
		aB = a7
		goto j
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eQ
	if eQ != 0 {
		av = a0
		aw = a1
		ax = a2
		ay = a3
		az = a4
		aA = a6
		aB = a7
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	av = a0
	aw = a1
	ax = a2
	ay = a3
	az = a4
	aA = a6
	aB = a7
	goto j
b:
	eN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if u == 0 {
		av = p
		aw = q
		ax = r
		ay = s
		az = t
		aA = v
		aB = w
		goto j
	}
	a0 = p
	a1 = q
	a2 = r
	a3 = s
	a4 = t
	a5 = u
	a6 = v
	a7 = w
	goto B
p:
	p = b0
	q = b1
	n = b2
	r = b3
	s = b4
	t = b5
	u = 0
	v = b6
	w = b7
	goto b
D:
	au = 0
	b0 = au
	b1 = eK
	b2 = eL
	b3 = au
	b4 = eM
	b5 = au
	b6 = au
	b7 = au
	goto p
e:
	eK = L
	eL = N
	eM = 0
	goto D
f:
	at = 0
	p = at
	q = H
	n = I
	r = at
	s = J
	t = at
	u = K
	v = at
	w = at
	goto b
aM:
	c3 = 3
	f4 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[78])))
	V = Fn3933(m, E, c4)
	a = m.M
	if V == 0 {
		L = c3
		N = E
		goto e
	}
	c5 = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[59])))
	f7 = m.Env.PyDict_SetItem(m, f6, c4, V)
	a = m.M
	if f7 < c5 {
		H = c3
		I = E
		J = c5
		K = V
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	aR = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f8
	hF = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = hF
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f9
	da = 4
	ga = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[83])))
	i = Fn3932(m, ga, b+48, da)
	a = m.M
	if i == 0 {
		c = bH
		d = da
		goto a
	}
	aS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[84])))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[81])))
	z = 4
	de = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[80])))
	W = Fn3933(m, i, de)
	a = m.M
	if W == 0 {
		L = z
		N = i
		goto e
	}
	df = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[59])))
	gd = m.Env.PyDict_SetItem(m, gc, de, W)
	a = m.M
	if gd < df {
		H = z
		I = i
		J = df
		K = W
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto G
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	X = Fn3933(m, i, dd)
	a = m.M
	if X == 0 {
		L = z
		N = i
		goto e
	}
	di = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[59])))
	gg = m.Env.PyDict_SetItem(m, gf, dd, X)
	a = m.M
	if gg < di {
		H = z
		I = i
		J = di
		K = X
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn3933(m, i, dc)
	a = m.M
	if Y == 0 {
		L = z
		N = i
		goto e
	}
	dl = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[59])))
	gj = m.Env.PyDict_SetItem(m, gi, dc, Y)
	a = m.M
	if gj < dl {
		H = z
		I = i
		J = dl
		K = Y
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	Z = Fn3933(m, i, db)
	a = m.M
	if Z == 0 {
		L = z
		N = i
		goto e
	}
	do = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[59])))
	gm = m.Env.PyDict_SetItem(m, gl, db, Z)
	a = m.M
	if gm < do {
		H = z
		I = i
		J = do
		K = Z
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto K
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	dt = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gn
	bI = 1
	gp = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[86])))
	F = Fn3932(m, gp, b+48, bI)
	a = m.M
	if F == 0 {
		c = bI
		d = 5
		goto a
	}
	du = 5
	gq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[85])))
	aa = Fn3933(m, F, dv)
	a = m.M
	if aa == 0 {
		L = du
		N = F
		goto e
	}
	dw = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[59])))
	gt = m.Env.PyDict_SetItem(m, gs, dv, aa)
	a = m.M
	if gt < dw {
		H = du
		I = F
		J = dw
		K = aa
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[85])))
	ab = Fn3934(m, gv)
	a = m.M
	if ab == 0 {
		c = bI
		d = 9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bJ = 0
	dB = 9
	f = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if f == bJ {
		eK = dB
		eL = ab
		eM = bJ
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto N
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dE + 1
aN:
	e = Fn3935(m, f)
	a = m.M
	if e == 0 {
		al = 0
		p = al
		q = dB
		n = f
		r = al
		s = bJ
		t = al
		u = f
		v = al
		w = al
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		am = 0
		a0 = am
		a1 = 9
		a2 = am
		a3 = am
		a4 = am
		a5 = f
		a6 = e
		a7 = am
		goto B
	}
	bK = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[87])))
	gy = m.G34
	gz = m.Env.PyDict_SetItem(m, g, gx, gy)
	a = m.M
	if gz < bK {
		goto P
	}
	j = Fn3936(m, e, g)
	a = m.M
	if j == 0 {
		goto P
	}
	bL = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[88])))
	gA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[89])))
	gB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[90])))
	h = Fn3937(m, j, e, dH, dH, g, gA, gB)
	a = m.M
	if h != 0 {
		goto aO
	}
	bM = 0
	p = bM
	q = 9
	n = g
	r = bM
	s = bK
	t = bM
	u = f
	v = e
	w = j
	goto b
P:
	aZ = 0
	p = aZ
	q = 9
	n = g
	r = aZ
	s = bK
	t = aZ
	u = f
	v = e
	w = aZ
	goto b
aO:
	if e == f {
		goto aP
	}
	dI = 0
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, h, gC+79663, f)
	a = m.M
	if gD < dI {
		ar = dI
		as = f
		goto g
	}
aP:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto Q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aQ
	}
	bN = 0
	b0 = h
	b1 = 9
	b2 = g
	b3 = bN
	b4 = bN
	b5 = bN
	b6 = e
	b7 = j
	goto p
q:
	eJ = 0
	p = h
	q = bX
	n = g
	r = eJ
	s = bY
	t = eJ
	u = bZ
	v = e
	w = j
	goto b
g:
	bX = 9
	bY = ar
	bZ = as
	goto q
aQ:
	dL = 0
	dM = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[91])))
	gF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[92])))
	gG = m.Env.PyDict_SetItem(m, k, gE, gF)
	a = m.M
	if gG < dL {
		ar = dL
		as = k
		goto g
	}
	dN = 0
	dO = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	gI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[94])))
	gJ = m.Env.PyDict_SetItem(m, k, gH, gI)
	a = m.M
	if gJ < dN {
		ar = dN
		as = k
		goto g
	}
	dP = 0
	dQ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
	gL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[96])))
	gM = m.Env.PyDict_SetItem(m, k, gK, gL)
	a = m.M
	if gM < dP {
		ar = dP
		as = k
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gO = m.G23
	gP = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[97])))
	if gN != gO {
		goto aR
	}
	gQ = m.Env.PyDict_SetItem(m, h, dR, k)
	a = m.M
	dS = gQ
aS:
	dT = 0
	if dS < dT {
		ar = dT
		as = k
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bO = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[88])))
	l = Fn3938(m, j, gT, e, h, g)
	a = m.M
	if l != 0 {
		goto aT
	}
	dW = 0
	b0 = h
	b1 = 9
	b2 = g
	b3 = dW
	b4 = dW
	b5 = bO
	b6 = e
	b7 = j
	goto p
aR:
	gR = m.Env.PyObject_SetItem(m, h, dR, k)
	a = m.M
	dS = gR
	goto aS
aT:
	gU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	ac = 8
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[82])))
	A = Fn3934(m, gW)
	a = m.M
	if A == 0 {
		dX = 0
		p = h
		q = ac
		n = g
		r = dX
		s = dX
		t = bO
		u = l
		v = e
		w = j
		goto b
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[80])))
	ad = Fn3934(m, gY)
	a = m.M
	if ad == 0 {
		p = h
		q = ac
		n = g
		r = A
		s = 0
		t = bO
		u = l
		v = e
		w = j
		goto b
	}
	gZ = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gZ
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	dY = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	G = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[99])))
	if G == aT {
		p = h
		q = ac
		n = g
		r = A
		s = ad
		t = aT
		u = l
		v = e
		w = j
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ + 1
aU:
	an = m.Env.PyObject_Vectorcall(m, ad, b+52, int32(-2147483648), G)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	if an == 0 {
		p = h
		q = ac
		n = g
		r = A
		s = 0
		t = aT
		u = l
		v = e
		w = j
		goto b
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = Fn3939(m, A, b+52, -2147483647, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if ao == 0 {
		bX = ac
		bY = 0
		bZ = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	ae = Fn3939(m, ao, b+52, -2147483647, bP)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		goto W
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if ae == 0 {
		bX = ac
		bY = bP
		bZ = l
		goto q
	}
	eb = 0
	ec = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[59])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[88])))
	g3 = m.Env.PyDict_SetItem(m, g1, g2, ae)
	a = m.M
	if !(eb <= g3) {
		p = h
		q = 9
		n = g
		r = 0
		s = eb
		t = ae
		u = l
		v = e
		w = j
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto Y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto aa
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < en {
		goto ac
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eo
	if eo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	bQ = 1
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[84])))
	af = Fn3934(m, g5)
	a = m.M
	if af == 0 {
		c = bQ
		d = 23
		goto a
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[88])))
	ap = Fn3934(m, g7)
	a = m.M
	if ap != 0 {
		goto aV
	}
	bT = 0
	bU = 23
	bV = af
ad:
	bW = 0
	bf = bT
	bg = bU
	bh = bW
	bi = bW
	bj = bW
	bk = bV
	goto z
k:
	aY = 0
	a8 = aY
	a9 = aV
	ba = aY
	bb = aW
	bc = aY
	bd = aX
	be = aY
	goto A
aV:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	ag = Fn3939(m, af, b+52, -2147483647, ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eq {
		goto ae
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = er
	if er != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	es = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < es {
		goto af
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = et
	if et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	if ag == 0 {
		c = bQ
		d = 23
		goto a
	}
	eu = 0
	ev = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[59])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[100])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, ag)
	a = m.M
	if !(eu <= ha) {
		aV = 23
		aW = eu
		aX = ag
		goto k
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ew {
		goto ag
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ex
	if ex != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bQ
		d = 26
		goto a
	}
	ey = 0
	bR = 26
	ez = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[101])))
	hc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[102])))
	hd = m.Env.PyDict_SetItem(m, x, hb, hc)
	a = m.M
	if hd < ey {
		aV = bR
		aW = ey
		aX = x
		goto k
	}
	bS = 0
	eA = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[103])))
	hf = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[88])))
	hg = m.Env.PyDict_SetItem(m, x, he, hf)
	a = m.M
	if hg < bS {
		aV = bR
		aW = bS
		aX = x
		goto k
	}
	aU = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[104])))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[89])))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[59])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[105])))
	B = Fn3940(m, hh, hi, hj, hk)
	a = m.M
	if B == 0 {
		aV = bR
		aW = bS
		aX = x
		goto k
	}
	hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	if aq == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	eB = 0
	eC = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[59])))
	hn = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[104])))
	ho = m.Env.PyDict_SetItem(m, hm, hn, B)
	a = m.M
	if !(eB <= ho) {
		bT = eB
		bU = 26
		bV = B
		goto ad
	}
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto ah
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	eF = 0
	eG = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[59])))
	hq = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[106])))
	hr = m.Env.PyDict_SetItem(m, hp, hq, ah)
	a = m.M
	if !(eF <= hr) {
		bT = eF
		bU = 1
		bV = ah
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eH {
		goto c
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eI
	if eI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
am:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	hA = m.G1
	hB = m.G3
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+15796)
	a = m.M
	goto c
ao:
	fc = 0
	goto ap
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, fp, b, fq, bm, bn, bX, fr, fs, I, aF, ft, fu, fv, aG, bY int32
	var e, bZ, aH, b0, fw, b1, b2, ab, fx, aI, fy, fz, fA, b3, b4, fB int32
	var b5, b6, b7, b8, b9, ca, c, fC, fD, fE, fF, cb, cc, cd, ce, cf int32
	var d, cg, fG, fH, ch, ci, cj, ck, cl, aJ, fI, cm, bo, f, aK, bp int32
	var x, k, fJ, fK, cn, fL, bq, co, br, cp, cq, bs, bt, cr, cs, fM int32
	var fN, fO, ct, cu, cv, cw, cx, bu, cy, cz, cA, cB, cC, cD, fP, bv int32
	var fQ, ac, cE, cF, fR, fS, fT, cG, y, fU, fV, ad, ae, cH, cI, bw int32
	var bx, cJ, cK, J, E, aL, aM, fW, cL, p, cM, cN, cO, cP, fX, fY int32
	var fZ, f0, cQ, cR, cS, cT, cU, cV, cW, cX, f1, f2, f3, f4, f5, f6 int32
	var f7, q, cY, aN, cZ, f8, c0, c1, T, f9, ga, c2, c3, c4, c5, F int32
	var c6, c7, gb, af, gc, gd, ge, gf, gg, r, c8, c9, da, db, gh, gi int32
	var by, ag, aO, dc, bz, dd, de, bA, gj, gk, s, df, dg, dh, gl, gm int32
	var gn, gp, di, dj, dk, dl, dm, dn, do, dp, gq, dq, bB, gr, dr, gs int32
	var gt, K, gu, gv, gw, gx, ds, gy, gz, dt, t, du, dv, gA, gB, gC int32
	var gD, dw, dx, dy, dz, dA, dB, dC, dD, gE, dE, bC, gF, dF, gG, gH int32
	var z, dG, gI, bD, gJ, ah, dH, dI, gK, gL, gM, dJ, A, gN, dK, gO int32
	var dL, gP, gQ, L, dM, dN, dO, dP, dQ, dR, dS, dT, dU, gR, bE, gS int32
	var ai, dV, dW, gT, gU, gV, dX, n, gW, dY, bF, gX, dZ, gY, gZ, B int32
	var bG, aP, g0, d0, g1, d1, g2, g3, N, d2, d3, d4, d5, g4, bH, g5 int32
	var aj, d6, d7, g6, g7, g8, d8, U, g9, ha, ak, al, d9, ea, bI, bJ int32
	var eb, ec, G, aQ, O, aR, ed, u, ee, ef, eg, eh, ei, ej, ek, el int32
	var hb, hc, hd, he, em, en, eo, ep, eq, er, hf, hg, H, hh, hi, am int32
	var an, es, et, bK, bL, eu, ev, P, ao, aS, aT, hj, v, ew, ex, hk int32
	var hl, hm, hn, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, bM, bN, bO, ap, aq, ar, eO, eP, eQ, l, eR, aU, C int32
	var eS, eT, ho, eU, hp, eV, hq, hr, Q, hs, eW, eX, as, at, bP, bQ int32
	var eY, eZ, V, W, X, Y, Z, au, bR, bS, bT, bU, e0, e1, e2, e3 int32
	var e4, e5, aV, aW, aa, aX, aY, aZ, a0, e6, e7, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, e8, e9, av, aw, ax, ay, az, bd, be int32
	var bf, bg, bh, fa, fb, R, aA, S, aB, bi, aC, fc, fd, fe, ff, fg int32
	var bV, g, h, i, j, fh, fi, bj, bk, fj, w, o, D, fk, fl, bl int32
	var fm, fn, aD, aE int32
	var ht, fo int64
	_, _, _, _, _, _ = fv, fx, fA, f5, f9, gk
	bW = 0
	fp = m.G0
	b = fp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	fq = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ht
	if l3 == bW {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto d
	}
	if bm == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 25067
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 99017
	fy = m.G26
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aI+98397, b+16)
	a = m.M
d:
	ca = m.G1
	Fn4607(m, ca+25040, 1185, ca+1913)
	a = m.M
	aD = 0
	aE = b
f:
	m.G0 = aE + 96
	return aD
c:
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fk {
		goto E
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fl
	if fl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if bl == 0 {
		aD = w
		aE = o
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fm {
		aD = w
		aE = o
		goto f
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fn
	if fn != 0 {
		aD = w
		aE = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aD = w
	aE = o
	goto f
g:
	fj = m.G1
	Fn4607(m, fj+25040, bj, fj+1913)
	a = m.M
	w = 0
	o = b
	D = bk
	goto c
F:
	fC = m.G33
	if e == fC {
		goto G
	}
	fD = m.G34
	if e == fD {
		goto G
	}
	fE = m.G5
	if e != fE {
		goto aA
	}
G:
	fF = m.G33
	cc = base.B2i32(e == fF)
aB:
	if cc != 0 {
		goto aC
	}
	cd = m.G34
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		w = cd
		o = b
		D = c
		goto c
	}
	cf = m.G34
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	w = cf
	o = b
	D = c
	goto c
H:
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	b5 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if b5 != 0 {
		c = b5
		goto F
	}
	b6 = 1185
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		bj = b6
		bk = b7
		goto g
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	bj = b6
	bk = b9
	goto g
aD:
	if I == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
j:
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[108])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[109])))
	if b0 < 1 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fw != 12 {
		goto H
	}
	b1 = m.G1
	b2 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[109]))) = b2
	ab = *(*int32)(unsafe.Add(a, uint32(b1+914436+b2<<2)+3968))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	fx = m.Env.PyObject_Init(m, ab, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	c = ab
	goto F
C:
	if l2 != 1 {
		goto az
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bY + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	e = aG
	goto j
D:
	fr = m.G1
	fs = Fn4873(m, l3, l1+l2<<2, b+80, b+76, l2, bm, fr+25067)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fs < 0 {
		goto aD
	}
	if l2 != 0 {
		e = I
		goto j
	}
	if I != 0 {
		e = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 25067
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 99017
	ft = m.G26
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aF+98397, b+48)
	a = m.M
	goto d
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	goto D
aA:
	cb = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cb {
		cc = cb
		goto aB
	}
	bj = 1186
	bk = c
	goto g
aC:
	d = m.Env.PySet_New(m, int32(0))
	a = m.M
	if d == 0 {
		bj = 1190
		bk = c
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = m.G22
	if cg == fG {
		goto aG
	}
	fH = m.G16
	if cg != fH {
		goto aH
	}
aG:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		bo = ch
		f = e
		aK = ch
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
	cj = 0
	bo = cj
	f = e
	aK = cj
I:
	bp = b + 84
	x = bo
	k = 0
k:
	if aK != 0 {
		goto aI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fK = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fJ != fK {
		goto aJ
	}
	if cn <= x {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(fL+x<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bq)))
	if co < 1073741824 {
		cq = co
		bs = bq
		goto J
	}
	bt = bq
K:
	aU = x + 1
	C = bt
aK:
	if k == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	ho = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[110])))
	hp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if eV == 0 {
		goto aL
	}
	hq = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, C, eU)
	a = m.M
	Q = hq
aM:
	if Q != 0 {
		goto aN
	}
	as = 0
	at = C
L:
	bP = 0
	bQ = 1190
	eY = *(*int32)(unsafe.Add(a, uint32(at)))
	if eY <= 1073741823 {
		goto aO
	}
	V = as
	W = d
	X = f
	Y = bQ
	Z = bP
i:
	au = 0
	if W == au {
		a1 = au
		a2 = V
		a3 = X
		a4 = au
		a5 = Y
		a6 = Z
		goto M
	}
	aV = au
	aW = V
	aa = W
	aX = au
	aY = X
	aZ = Y
	a0 = Z
m:
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto N
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e7
	if e7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	a1 = aV
	a2 = aW
	a3 = aY
	a4 = aX
	a5 = aZ
	a6 = a0
M:
	if a3 == 0 {
		av = a1
		aw = a2
		ax = a4
		ay = a5
		az = a6
		goto n
	}
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
aP:
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		av = a7
		aw = a8
		ax = ba
		ay = bb
		az = bc
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e9
	if e9 != 0 {
		av = a7
		aw = a8
		ax = ba
		ay = bb
		az = bc
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	av = a7
	aw = a8
	ax = ba
	ay = bb
	az = bc
n:
	if aw == 0 {
		R = av
		aA = b
		S = ax
		aB = c
		bi = ay
		aC = az
		goto o
	}
	bd = av
	be = aw
	bf = ax
	bg = ay
	bh = az
aQ:
	fa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fa {
		R = bd
		aA = b
		S = bf
		aB = c
		bi = bg
		aC = bh
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fb
	if fb != 0 {
		R = bd
		aA = b
		S = bf
		aB = c
		bi = bg
		aC = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	R = bd
	aA = b
	S = bf
	aB = c
	bi = bg
	aC = bh
o:
	if R == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	fg = m.G1
	Fn4607(m, fg+25040, bi, fg+1913)
	a = m.M
	bV = 0
	if aC == bV {
		w = bV
		o = aA
		D = aB
		goto c
	}
	g = bV
	h = aA
	i = aB
	j = aC
b:
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		w = g
		o = h
		D = i
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fi
	if fi != 0 {
		w = g
		o = h
		D = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = g
	o = h
	D = i
	goto c
O:
	e5 = 0
	aV = e5
	aW = e0
	aa = e1
	aX = e5
	aY = e2
	aZ = e3
	a0 = e4
	goto m
r:
	e0 = 0
	e1 = bR
	e2 = bS
	e3 = bT
	e4 = bU
	goto O
aH:
	ck = 1190
	cl = 0
	aJ = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aJ == 0 {
		bR = d
		bS = 0
		bT = ck
		bU = cl
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	if cm != 0 {
		bo = -1
		f = aJ
		aK = cm
		goto I
	}
	bR = d
	bS = aJ
	bT = ck
	bU = cl
	goto r
a:
	eR = m.G1
	Fn4607(m, eR+25040, l, eR+1913)
	a = m.M
	g = 0
	h = b
	i = c
	j = d
	goto b
s:
	fU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fV = m.G32
	if fU == fV {
		goto aR
	}
	J = y
	E = 0
	aL = -2147483647
	aM = bp
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	cL = 0
	p = Fn4603(m, J, aM, aL, cL)
	a = m.M
	if E == cL {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	if p != 0 {
		goto aS
	}
	l = 1196
	goto a
aT:
	V = bu
	W = d
	X = f
	Y = 1190
	Z = 0
	goto i
aU:
	if cx < 2 {
		goto aV
	}
	cy = m.G33
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		g = cy
		h = b
		i = c
		j = d
		goto b
	}
	cA = m.G33
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	g = cA
	h = b
	i = c
	j = d
	goto b
aW:
	bu = 0
	if k == bu {
		goto aT
	}
	as = bu
	at = k
	goto L
h:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if k == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cx != -1 {
		goto aU
	}
	l = 1192
	goto a
aI:
	cr = m.T0[aK].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cr != 0 {
		aU = x
		C = cr
		goto aK
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto h
	}
	fM = m.G37
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = Fn4642(m, cs, fN)
	a = m.M
	if fO == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cq + 1
	bt = bs
	goto K
aJ:
	if cn <= x {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cp {
		bt = br
		goto K
	}
	cq = cp
	bs = br
	goto J
aV:
	cB = 0
	cC = Fn4912(m, e, cB, cB)
	a = m.M
	if cC == 0 {
		l = 1194
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cC
	cD = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[111])))
	bv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[112])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bv, fQ)
	a = m.M
	if ac == 0 {
		goto aX
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		y = ac
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE + 1
	y = ac
	goto s
aX:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto R
	}
	fR = m.G8
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cF, fS)
	a = m.M
	if fT != 0 {
		goto aY
	}
	l = 1196
	goto a
R:
	cG = Fn4614(m, bv)
	a = m.M
	if cG != 0 {
		y = cG
		goto s
	}
	l = 1196
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aR:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH + 1
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI + 1
a0:
	bw = 2
	bx = b + 80
	cJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cJ {
		J = ad
		E = ae
		aL = bw
		aM = bx
		goto t
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cK
	if cK != 0 {
		J = ad
		E = ae
		aL = bw
		aM = bx
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = ad
	E = ae
	aL = bw
	aM = bx
	goto t
aS:
	fX = m.G33
	if p == fX {
		goto S
	}
	fY = m.G34
	if p == fY {
		goto S
	}
	fZ = m.G5
	if p != fZ {
		goto a1
	}
S:
	f0 = m.G33
	cS = base.B2i32(p == f0)
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if cS == 0 {
		goto U
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	if cW == 0 {
		goto a3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if cX != 0 {
		goto a4
	}
a3:
	f1 = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = m.G1
	f3 = m.G26
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+62991, b)
	a = m.M
a5:
	l = 1199
	goto a
V:
	V = eO
	W = eP
	X = 0
	Y = eQ
	Z = d
	goto i
a1:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto a2
	}
	eO = cQ
	eP = p
	eQ = 1196
	goto V
e:
	bR = ap
	bS = aq
	bT = ar
	bU = d
	goto r
w:
	bd = bM
	be = bN
	bf = 0
	bg = bO
	bh = d
	goto aQ
U:
	gq = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[113])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dr == 0 {
		goto a6
	}
	gs = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, bB, dq)
	a = m.M
	K = gs
a7:
	if K != 0 {
		goto a8
	}
	l = 1203
	goto a
a4:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[114])))
	q = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	if q == 0 {
		goto a5
	}
	cY = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[115])))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[116])))
	if cZ < 1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if f8 != 20 {
		goto W
	}
	c0 = m.G1
	c1 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[116]))) = c1
	T = *(*int32)(unsafe.Add(a, uint32(c0+914436+c1<<2)+4004))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = fo
	*(*int64)(unsafe.Add(a, uint32(T))) = fo
	f9 = m.Env.PyObject_Init(m, T, aN)
	a = m.M
	m.Env.PyObject_GC_Track(m, T)
	a = m.M
	F = T
a9:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c7 + 1
bb:
	gb = m.G2
	af = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[118])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[119])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[120])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121])))
	r = Fn4890(m, gc, gb+2463, gd, F, ge, gf, gg)
	a = m.M
	if r == 0 {
		ag = F
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto X
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c9
	if c9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(gi)
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if gh == by {
		goto bc
	}
	Fn4624(m, r)
	a = m.M
	df = by
bd:
	bM = df
	bN = r
	bO = 1198
	goto w
be:
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dg {
		goto Z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dh
	if dh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	gl = m.G33
	if s == gl {
		goto aa
	}
	gm = m.G34
	if s == gm {
		goto aa
	}
	gn = m.G5
	if s != gn {
		goto bf
	}
aa:
	gp = m.G33
	dk = base.B2i32(s == gp)
bg:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if dk == 0 {
		goto U
	}
	dn = m.G33
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		g = dn
		h = b
		i = c
		j = d
		goto b
	}
	dp = m.G33
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	g = dp
	h = b
	i = c
	j = d
	goto b
bc:
	bA = 0
	gj = m.G5
	gk = Fn4627(m, r, gj, b+80, bA)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(bA)
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s != 0 {
		goto be
	}
	df = bA
	goto bd
x:
	aO = 1198
	dc = m.G1
	Fn4607(m, dc+32254, aO, dc+1913)
	a = m.M
	bz = 0
	dd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dd {
		ap = q
		aq = bz
		ar = aO
		goto e
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = de
	if de != 0 {
		ap = q
		aq = bz
		ar = aO
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ap = q
	aq = bz
	ar = aO
	goto e
W:
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+152))
	c2 = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aN, 0)
	a = m.M
	if c2 != 0 {
		F = c2
		goto a9
	}
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		ag = c3
		goto x
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	ag = c5
	goto x
bf:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if di <= dj {
		dk = dj
		goto bg
	}
	eO = di
	eP = s
	eQ = 1198
	goto V
a6:
	gt = m.Env.PyObject_GetAttr(m, bB, dq)
	a = m.M
	K = gt
	goto a7
a8:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[122])))
	gw = m.Env.PyObject_GetOptionalAttr(m, K, gv, b+80)
	a = m.M
	if gw != 0 {
		goto bh
	}
	gx = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < ds {
		goto bi
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = ds + 1
bi:
	gz = m.G5
	t = gz
bj:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	gA = m.G33
	if t == gA {
		goto ad
	}
	gB = m.G34
	if t == gB {
		goto ad
	}
	gC = m.G5
	if t != gC {
		goto bk
	}
ad:
	gD = m.G33
	dy = base.B2i32(t == gD)
bl:
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dz {
		goto ae
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if dy == 0 {
		goto bm
	}
	dB = m.G33
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		g = dB
		h = b
		i = c
		j = d
		goto b
	}
	dD = m.G33
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	g = dD
	h = b
	i = c
	j = d
	goto b
bh:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dt != 0 {
		t = dt
		goto bj
	}
	ap = K
	aq = 0
	ar = 1203
	goto e
bk:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bl
	}
	bM = dw
	bN = t
	bO = 1203
	goto w
bm:
	gE = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[113])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dF == 0 {
		goto bn
	}
	gG = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, bC, dE)
	a = m.M
	z = gG
bo:
	if z != 0 {
		goto bp
	}
	l = 1208
	goto a
bn:
	gH = m.Env.PyObject_GetAttr(m, bC, dE)
	a = m.M
	z = gH
	goto bo
bp:
	dG = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[111])))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[123])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bD, gJ)
	a = m.M
	if ah == 0 {
		goto bq
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dH {
		A = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dH + 1
	A = ah
af:
	gN = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[124])))
	gO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dL == 0 {
		goto br
	}
	gP = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, A, dK)
	a = m.M
	L = gP
bs:
	if L != 0 {
		goto bt
	}
	e0 = z
	e1 = A
	e2 = 0
	e3 = 1208
	e4 = d
	goto O
ag:
	bM = 0
	bN = z
	bO = 1208
	goto w
bq:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bu
	}
	gK = m.G8
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dI, gL)
	a = m.M
	if gM == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dJ = Fn4614(m, bD)
	a = m.M
	if dJ == 0 {
		goto ag
	}
	A = dJ
	goto af
br:
	gQ = m.Env.PyObject_GetAttr(m, A, dK)
	a = m.M
	L = gQ
	goto bs
bt:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dO = m.Env.PyObject_IsInstance(m, z, L)
	a = m.M
	if dO == -1 {
		dP = 0
		a7 = dP
		a8 = z
		a9 = L
		ba = dP
		bb = 1208
		bc = d
		goto aP
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if dO == 0 {
		goto y
	}
	dU = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[111])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[125])))
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bE, gS)
	a = m.M
	if ai == 0 {
		goto bv
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		n = ai
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV + 1
	n = ai
ak:
	gW = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[113])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dZ == 0 {
		goto bw
	}
	gY = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, bF, dY)
	a = m.M
	B = gY
bx:
	bG = 1209
	aP = 0
	if B == aP {
		ap = n
		aq = aP
		ar = bG
		goto e
	}
	g0 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[126])))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d1 == 0 {
		goto by
	}
	g2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, B, d0)
	a = m.M
	N = g2
bz:
	if N != 0 {
		goto bA
	}
	d2 = 0
	aV = B
	aW = d2
	aa = n
	aX = d2
	aY = aP
	aZ = bG
	a0 = d
	goto m
al:
	eN = 0
	aV = eN
	aW = eN
	aa = n
	aX = N
	aY = aP
	aZ = bG
	a0 = d
	goto m
am:
	eM = 0
	a1 = eM
	a2 = eJ
	a3 = eK
	a4 = eM
	a5 = eL
	a6 = d
	goto M
y:
	eG = m.G34
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		g = eG
		h = b
		i = c
		j = d
		goto b
	}
	eI = m.G34
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH + 1
	g = eI
	h = b
	i = c
	j = d
	goto b
bv:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto an
	}
	gT = m.G8
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dW, gU)
	a = m.M
	if gV != 0 {
		goto bB
	}
	l = 1209
	goto a
an:
	dX = Fn4614(m, bE)
	a = m.M
	if dX != 0 {
		n = dX
		goto ak
	}
	l = 1209
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bw:
	gZ = m.Env.PyObject_GetAttr(m, bF, dY)
	a = m.M
	B = gZ
	goto bx
by:
	g3 = m.Env.PyObject_GetAttr(m, B, d0)
	a = m.M
	N = g3
	goto bz
bA:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	d5 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[111])))
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[127])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bH, g5)
	a = m.M
	if aj == 0 {
		goto bC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d6 {
		U = aj
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6 + 1
	U = aj
ap:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ha = m.G32
	if g9 == ha {
		goto bD
	}
	G = 0
	aQ = -2147483646
	O = n
	aR = bp
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	ed = 0
	u = Fn4603(m, O, aR, aQ, ed)
	a = m.M
	if G == ed {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto aq
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	if u != 0 {
		goto bE
	}
	l = 1209
	goto a
bC:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto bF
	}
	g6 = m.G8
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d7, g7)
	a = m.M
	if g8 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d8 = Fn4614(m, bH)
	a = m.M
	if d8 == 0 {
		goto al
	}
	U = d8
	goto ap
bD:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = d9 + 1
bG:
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ea + 1
bH:
	bI = 3
	bJ = b + 80
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		G = al
		aQ = bI
		O = ak
		aR = bJ
		goto z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	if ec != 0 {
		G = al
		aQ = bI
		O = ak
		aR = bJ
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = al
	aQ = bI
	O = ak
	aR = bJ
	goto z
bE:
	hb = m.G33
	if u == hb {
		goto at
	}
	hc = m.G34
	if u == hc {
		goto at
	}
	hd = m.G5
	if u != hd {
		goto bI
	}
at:
	he = m.G33
	eo = base.B2i32(u == he)
bJ:
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	if eo != 0 {
		goto y
	}
	er = 1210
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[112])))
	H = Fn4602(m, hg)
	a = m.M
	if H == 0 {
		l = er
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hi = m.G32
	if hh == hi {
		goto bK
	}
	P = H
	ao = 0
	aS = -2147483647
	aT = bp
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hj
	v = Fn4603(m, P, aT, aS, 0)
	a = m.M
	Fn4564(m, ao)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if v == 0 {
		l = er
		goto a
	}
	hk = m.G33
	if v == hk {
		goto aw
	}
	hl = m.G34
	if v == hl {
		goto aw
	}
	hm = m.G5
	if v != hm {
		goto bL
	}
aw:
	hn = m.G33
	eA = base.B2i32(v == hn)
bM:
	eB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	if eA != 0 {
		goto y
	}
	eD = m.G33
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		g = eD
		h = b
		i = c
		j = d
		goto b
	}
	eF = m.G33
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	g = eF
	h = b
	i = c
	j = d
	goto b
bI:
	em = 0
	en = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if em <= en {
		eo = en
		goto bJ
	}
	eJ = em
	eK = u
	eL = 1209
	goto am
bK:
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
bN:
	et = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < et {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = et + 1
bO:
	bK = 2
	bL = b + 80
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		P = am
		ao = an
		aS = bK
		aT = bL
		goto B
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		P = am
		ao = an
		aS = bK
		aT = bL
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	P = am
	ao = an
	aS = bK
	aT = bL
	goto B
bL:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if ey <= ez {
		eA = ez
		goto bM
	}
	eJ = ey
	eK = v
	eL = 1210
	goto am
aL:
	hr = m.Env.PyObject_GetAttr(m, C, eU)
	a = m.M
	Q = hr
	goto aM
aN:
	hs = m.Env.PySet_Add(m, d, Q)
	a = m.M
	if hs != 0 {
		as = Q
		at = C
		goto L
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eW {
		x = aU
		k = C
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eX
	if eX != 0 {
		x = aU
		k = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = aU
	k = C
	goto k
aO:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eZ
	if eZ != 0 {
		V = as
		W = d
		X = f
		Y = bQ
		Z = bP
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	V = as
	W = d
	X = f
	Y = bQ
	Z = bP
	goto i
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, ed, b, a8, a9, bB, ee, ef, W, eg, bC, eh, bD, ba, bE, ei int32
	var bF, ej, bG, bb, bH, ek, bI, el, bJ, bc, bK, em, bL, en, bM, bd int32
	var bN, eo, bO, ep, bP, eq, s, er, bQ, es, bR, et, bS, eu, bT, ev int32
	var X, ar, ew, ex, ey, bU, bV, as, bW, bX, at, bY, bZ, au, b0, b1 int32
	var av, b2, b3, b4, aw, ax, n, o, p, b5, c, b6, ez, b7, eA, be int32
	var eB, af, b8, b9, eC, eD, eE, ca, w, eF, eG, bf, bg, cb, cc, cd int32
	var ce, cf, ag, Y, cg, k, ch, ci, cj, ck, cl, eH, eI, cm, cn, co int32
	var cp, bh, ay, eJ, cq, eK, bi, az, aA, aB, cr, e, aC, ah, q, x int32
	var eL, eM, cs, eN, bj, ct, bk, cu, bl, cv, bm, cw, cx, eO, eP, eQ int32
	var cy, cz, f, aD, cA, cB, bn, eR, cC, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, aE, R, e3, e4, y, cD, cE, cF, aF, cG, e5, e6 int32
	var cH, cI, i, e7, bo, e8, cJ, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, aG, S, fk, fl, z, cK, cL, cM, aH, cN, fm, fn, cO, cP int32
	var fo, cQ, fp, bp, fq, ai, cR, cS, fr, fs, ft, cT, A, fu, fv, bq int32
	var br, cU, cV, cW, cX, Z, aj, cY, cZ, l, c0, c1, c2, c3, c4, fw int32
	var fx, c5, c6, c7, aI, fy, c8, fz, aJ, bs, aK, aL, c9, g, aM, ak int32
	var r, B, fA, fB, da, fC, bt, db, bu, dc, bv, dd, bw, de, df, fD int32
	var fE, fF, dg, dh, h, aN, di, dj, bx, fG, dk, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, aO, dl, T, dm, fS, fT, C, dn, do, dp int32
	var aP, dq, fU, fV, dr, ds, d, fW, by, fX, dt, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, aQ, U, f9, ga, D, du, dv, dw, dx, aR int32
	var dy, gb, gc, dz, dA, gd, bz, ge, dB, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, aS, V, gr, gs, E, dC, dD, dE, aT, dF, gt, gu int32
	var dG, dH, dI, aU, gv, aV, dJ, dK, gw, gx, gy, al, dL, gz, aW, dM int32
	var gA, gB, gC, gD, aa, aX, dN, dO, aY, aZ, a0, dP, t, F, G, H int32
	var I, dQ, dR, ab, ac, ad, ae, dS, dT, am, an, ao, J, K, L, dU int32
	var dV, u, v, dW, a1, a2, dX, N, O, P, dY, dZ, d0, d1, j, Q int32
	var a3, d2, d3, a4, d4, d5, a5, d6, d7, a6, d8, d9, a7, ea, eb, ap int32
	var aq int32
	var ec, gE, gF, gG int64
	_ = ey
	bA = 0
	ed = m.G0
	b = ed - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ec
	a8 = m.G1
	gE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	if l3 == bA {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 <= -1 {
		goto c
	}
	if a9 == 0 {
		goto J
	}
	if l2 != 0 {
		goto K
	}
	bB = 0
	ee = m.G1
	ef = Fn6781(m, l3, l1+l2<<2, b+32, b+64, bB, a9, ee+8697)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ef < bB {
		goto ay
	}
	if W != 0 {
		ba = W
		goto az
	}
	eg = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto aA
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
aA:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ba = bD
az:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bE != 0 {
		bb = bE
		goto aB
	}
	ei = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bF {
		goto aC
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bF + 1
aC:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bb = bG
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH != 0 {
		bc = bH
		goto aD
	}
	ek = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bI {
		goto aE
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bI + 1
aE:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bc = bJ
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bK != 0 {
		bd = bK
		goto aF
	}
	em = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bL {
		goto aG
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bL + 1
aG:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bd = bM
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bN != 0 {
		aw = bN
		ax = ba
		n = bb
		o = bc
		p = bd
		goto L
	}
	eo = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bO {
		goto aH
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bO + 1
aH:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	aw = bP
	ax = ba
	n = bb
	o = bc
	p = bd
L:
	b5 = 0
	c = m.Env.PyList_New(m, b5)
	a = m.M
	if c != 0 {
		goto aI
	}
	b6 = m.G1
	Fn6741(m, b6+8685, 212, b6+2879)
	a = m.M
	j = b
	Q = 0
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if a3 == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if a4 == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if a5 == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if a6 == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d8 {
		goto t
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d9
	if d9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if a7 == 0 {
		ap = j
		aq = Q
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ea {
		ap = j
		aq = Q
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eb
	if eb != 0 {
		ap = j
		aq = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ap = j
	aq = Q
f:
	m.G0 = ap + 96
	return aq
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	b4 = m.G1
	Fn6741(m, b4+8685, 165, b4+2879)
	a = m.M
	ap = b
	aq = 0
	goto f
ay:
	if W == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 8697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 26280
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ar+98397, b)
	a = m.M
	goto c
J:
	if l2 != 0 {
		goto K
	}
	eq = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(eq)))
	if s < 1073741824 {
		goto aJ
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
aK:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
aL:
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = et
aM:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
M:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	aw = X
	ax = X
	n = X
	o = X
	p = X
	goto L
aN:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = s + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	if 1073741819 < s {
		goto M
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = s + 5
	goto M
aO:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = s + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	if s != 1073741821 {
		goto aN
	}
	goto aM
aP:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if s < 1073741822 {
		goto aO
	}
	goto aL
aJ:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	if s != 1073741823 {
		goto aP
	}
	goto aK
aI:
	ez = m.G5
	if aw == ez {
		i = b5
		goto g
	}
	b7 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[131])))
	be = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132])))
	eB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eA, be, eB)
	a = m.M
	if af == 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		w = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b8 + 1
	w = af
N:
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = m.G32
	if eF == eG {
		goto aR
	}
	cf = b + 36
	ag = w
	Y = 0
	cg = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	k = Fn6740(m, ag, cf, cg)
	a = m.M
	if Y == 0 {
		goto y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eH = m.G22
	if cl == eH {
		goto aT
	}
	eI = m.G16
	if cl != eI {
		goto aU
	}
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cm <= 1073741823 {
		goto aV
	}
	e = k
	aC = 0
	ah = 0
A:
	q = 0
	x = aC
B:
	if ah != 0 {
		goto aW
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eL != eM {
		goto aX
	}
	if cs <= x {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(eN+x<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ct < 1073741824 {
		bl = bj
		cv = ct
		goto P
	}
	bm = bj
Q:
	f = bm
	aD = x + 1
aY:
	if q == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G15
	if bn != eR {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		R = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
	R = f
R:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[133])))
	y = m.Env.PyUnicode_Concat(m, e4, R)
	a = m.M
	if y != 0 {
		goto a0
	}
	t = R
	F = 0
	G = f
	H = e
	I = 216
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto S
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if F == 0 {
		am = G
		an = H
		ao = I
		goto D
	}
	ab = F
	ac = G
	ad = H
	ae = I
E:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		am = ac
		an = ad
		ao = ae
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT
	if dT != 0 {
		am = ac
		an = ad
		ao = ae
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	am = ac
	an = ad
	ao = ae
D:
	if an == 0 {
		u = am
		v = ao
		goto a
	}
	J = am
	K = an
	L = ao
d:
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dU {
		u = J
		v = L
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dV
	if dV != 0 {
		u = J
		v = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = J
	v = L
a:
	dW = m.G1
	Fn6741(m, dW+8685, v, dW+2879)
	a = m.M
	N = b
	O = 0
	P = u
i:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto T
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if P == 0 {
		j = N
		Q = O
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		j = N
		Q = O
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		j = N
		Q = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = N
	Q = O
	goto e
j:
	dX = m.G1
	Fn6741(m, dX+8685, a1, dX+2879)
	a = m.M
	N = b
	O = 0
	P = a2
	goto i
z:
	a1 = 215
	a2 = 0
	goto j
k:
	dP = 0
	t = aY
	F = dP
	G = aZ
	H = dP
	I = a0
	goto b
g:
	e7 = m.G5
	if n == e7 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e8 = m.G15
	if bo != e8 {
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		S = n
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ + 1
	S = n
U:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[134])))
	z = m.Env.PyUnicode_Concat(m, fl, S)
	a = m.M
	if z != 0 {
		goto a2
	}
	J = i
	K = S
	L = 219
	goto d
aQ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	eC = m.G8
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b9, eD)
	a = m.M
	if eE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ca = Fn6743(m, be)
	a = m.M
	if ca == 0 {
		goto z
	}
	w = ca
	goto N
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	cf = b + 32
	ag = bf
	Y = bg
	cg = 2
	goto aS
W:
	if 1073741823 < bi {
		e = az
		aC = aA
		ah = aB
		goto A
	}
	cr = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		e = az
		aC = aA
		ah = aB
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = az
	aC = aA
	ah = aB
	goto A
aU:
	cp = 215
	bh = 0
	ay = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if ay == bh {
		aY = k
		aZ = bh
		a0 = cp
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+112))
	if cq != 0 {
		goto a6
	}
	t = k
	F = 0
	G = bh
	H = ay
	I = cp
	goto b
aV:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	co = 0
	bi = cn
	az = k
	aA = co
	aB = co
	goto W
a6:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = eK
	az = ay
	aA = -1
	aB = cq
	goto W
h:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		i = q
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cz
	if cz != 0 {
		i = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = q
	goto g
aW:
	cw = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cw != 0 {
		f = cw
		aD = x
		goto aY
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eO = m.G37
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn6792(m, cx, eP)
	a = m.M
	if eQ != 0 {
		goto a7
	}
	J = q
	K = e
	L = 215
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
	bm = bl
	goto Q
aX:
	if cs <= x {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16+x<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cu {
		bm = bk
		goto Q
	}
	bl = bk
	cv = cu
	goto P
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aZ:
	eS = m.G11
	if bn != eS {
		goto a8
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+44))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aE = eV
X:
	if aE != 0 {
		R = aE
		goto R
	}
	J = f
	K = e
	L = 216
	goto d
a8:
	eW = m.G12
	if bn == eW {
		eX = m.G12
		eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
		eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = eZ
		goto X
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[135])))
	e2 = m.Env.PyObject_Format(m, f, e1)
	a = m.M
	aE = e2
	goto X
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF <= aF {
		goto Z
	}
	if aF <= cF>>1 {
		goto Z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5+aF<<2))) = y
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		q = f
		x = aD
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cI
	if cI != 0 {
		q = f
		x = aD
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = f
	x = aD
	goto B
Z:
	e6 = m.Env.PyList_Append(m, c, y)
	a = m.M
	if e6 != -1 {
		goto ba
	}
	ab = y
	ac = f
	ad = e
	ae = 216
	goto E
l:
	fo = m.G5
	if ax == fo {
		d = i
		goto m
	}
	cQ = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[131])))
	bp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[132])))
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bp, fq)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		A = ai
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR + 1
	A = ai
aa:
	fu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fv = m.G32
	if fu == fv {
		goto bc
	}
	Z = 0
	aj = A
	cY = b + 36
	cZ = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	l = Fn6740(m, aj, cY, cZ)
	a = m.M
	if Z == 0 {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	if l != 0 {
		goto be
	}
	u = i
	v = 222
	goto a
a1:
	e9 = m.G11
	if bo != e9 {
		goto bf
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
	fc = m.T0[fb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aG = fc
ac:
	if aG != 0 {
		S = aG
		goto U
	}
	u = i
	v = 219
	goto a
bf:
	fd = m.G12
	if bo == fd {
		fe = m.G12
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aG = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[135])))
	fj = m.Env.PyObject_Format(m, n, fi)
	a = m.M
	aG = fj
	goto ac
a2:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM <= aH {
		goto ae
	}
	if aH <= cM>>1 {
		goto ae
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fm+aH<<2))) = z
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto l
ae:
	fn = m.Env.PyList_Append(m, c, z)
	a = m.M
	if fn != -1 {
		goto bh
	}
	ab = z
	ac = i
	ad = 0
	ae = 219
	goto E
m:
	fW = m.G5
	if o == fW {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fX = m.G15
	if by != fX {
		goto bi
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		U = o
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dt + 1
	U = o
af:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[136])))
	D = m.Env.PyUnicode_Concat(m, ga, U)
	a = m.M
	if D != 0 {
		goto bj
	}
	du = 0
	t = U
	F = du
	G = d
	H = du
	I = 226
	goto b
bb:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ag
	}
	fr = m.G8
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cS, fs)
	a = m.M
	if ft != 0 {
		goto bk
	}
	u = i
	v = 222
	goto a
ag:
	cT = Fn6743(m, bp)
	a = m.M
	if cT != 0 {
		A = cT
		goto aa
	}
	u = i
	v = 222
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bc:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
bl:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cV + 1
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	Z = br
	aj = bq
	cY = b + 32
	cZ = 2
	goto bd
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fw = m.G22
	if c4 == fw {
		goto bn
	}
	fx = m.G16
	if c4 != fx {
		goto bo
	}
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c5 <= 1073741823 {
		goto bp
	}
	g = l
	aM = 0
	ak = 0
G:
	r = i
	B = aM
H:
	if ak != 0 {
		goto bq
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = m.G22
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fA != fB {
		goto br
	}
	if da <= B {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fC+B<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	if db < 1073741824 {
		bv = bt
		dd = db
		goto ai
	}
	bw = bt
aj:
	h = bw
	aN = B + 1
bs:
	if r == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fG = m.G15
	if bx != fG {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		T = h
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dk + 1
	T = h
ak:
	dm = 223
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[137])))
	C = m.Env.PyUnicode_Concat(m, fT, T)
	a = m.M
	if C != 0 {
		goto bu
	}
	t = g
	F = T
	G = h
	H = 0
	I = dm
	goto b
al:
	if 1073741823 < bs {
		g = aJ
		aM = aK
		ak = aL
		goto G
	}
	c9 = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		g = aJ
		aM = aK
		ak = aL
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = aJ
	aM = aK
	ak = aL
	goto G
bo:
	aI = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aI != 0 {
		goto bv
	}
	ab = l
	ac = i
	ad = 0
	ae = 222
	goto E
bp:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	c7 = 0
	aJ = l
	bs = c6
	aK = c7
	aL = c7
	goto al
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fy)+112))
	if c8 == 0 {
		t = aI
		F = l
		G = i
		H = 0
		I = 222
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = aI
	bs = fz
	aK = -1
	aL = c8
	goto al
o:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		d = r
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		d = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = r
	goto m
bq:
	de = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if de != 0 {
		h = de
		aN = B
		goto bs
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto o
	}
	fD = m.G37
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = Fn6792(m, df, fE)
	a = m.M
	if fF != 0 {
		goto bw
	}
	aY = g
	aZ = r
	a0 = 222
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	bw = bv
	goto aj
br:
	if da <= B {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+B<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		bw = bu
		goto aj
	}
	bv = bu
	dd = dc
	goto ai
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bt:
	fH = m.G11
	if bx != fH {
		goto bx
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aO = fK
am:
	if aO != 0 {
		T = aO
		goto ak
	}
	dl = 0
	t = g
	F = dl
	G = h
	H = dl
	I = 223
	goto b
bx:
	fL = m.G12
	if bx == fL {
		fM = m.G12
		fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
		fO = m.T0[fN].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aO = fO
		goto am
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[135])))
	fR = m.Env.PyObject_Format(m, h, fQ)
	a = m.M
	aO = fR
	goto am
bu:
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp <= aP {
		goto ao
	}
	if aP <= dp>>1 {
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dq + 1
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP + 1
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aP<<2))) = C
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		r = h
		B = aN
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		r = h
		B = aN
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = h
	B = aN
	goto H
ao:
	fV = m.Env.PyList_Append(m, c, C)
	a = m.M
	if fV != -1 {
		goto bz
	}
	t = g
	F = 0
	G = h
	H = C
	I = dm
	goto b
n:
	gd = m.G5
	if p == gd {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ge = m.G15
	if bz != ge {
		goto bA
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		V = p
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dB + 1
	V = p
ap:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[138])))
	E = m.Env.PyUnicode_Concat(m, gs, V)
	a = m.M
	if E != 0 {
		goto bB
	}
	J = d
	K = V
	L = 229
	goto d
bi:
	fY = m.G11
	if by != fY {
		goto bC
	}
	fZ = m.G11
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
	f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aQ = f1
aq:
	if aQ != 0 {
		U = aQ
		goto af
	}
	u = d
	v = 226
	goto a
bC:
	f2 = m.G12
	if by == f2 {
		f3 = m.G12
		f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
		f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		aQ = f5
		goto aq
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[135])))
	f8 = m.Env.PyObject_Format(m, o, f7)
	a = m.M
	aQ = f8
	goto aq
bj:
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dx <= aR {
		goto as
	}
	if aR <= dx>>1 {
		goto as
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aR<<2))) = D
bE:
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto n
as:
	gc = m.Env.PyList_Append(m, c, D)
	a = m.M
	if gc != -1 {
		goto bE
	}
	J = d
	K = D
	L = 226
	goto d
p:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gv = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[139])))
	if dI <= aU {
		goto at
	}
	if aU <= dI>>1 {
		goto at
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dJ + 1
bF:
	dK = aU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+aU<<2))) = aV
	al = dK
bG:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[139])))
	if dL <= al {
		goto au
	}
	if al <= dL>>1 {
		goto au
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dM + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al + 1
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gA+al<<2))) = aW
bI:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[140])))
	aa = m.Env.PyUnicode_Join(m, gD, c)
	a = m.M
	if aa != 0 {
		goto bJ
	}
	a1 = 233
	a2 = d
	goto j
bA:
	gf = m.G11
	if bz != gf {
		goto bK
	}
	gg = m.G11
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+44))
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aS = gi
av:
	if aS != 0 {
		V = aS
		goto ap
	}
	u = d
	v = 229
	goto a
bK:
	gj = m.G12
	if bz == gj {
		gk = m.G12
		gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
		gm = m.T0[gl].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aS = gm
		goto av
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[135])))
	gq = m.Env.PyObject_Format(m, p, gp)
	a = m.M
	aS = gq
	goto av
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE <= aT {
		goto ax
	}
	if aT <= dE>>1 {
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gt+aT<<2))) = E
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto p
ax:
	gu = m.Env.PyList_Append(m, c, E)
	a = m.M
	if gu != -1 {
		goto bM
	}
	aY = E
	aZ = d
	a0 = 229
	goto k
at:
	gx = m.Env.PyList_Append(m, c, aV)
	a = m.M
	if gx == -1 {
		a1 = 231
		a2 = d
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = gy
	goto bG
au:
	gB = m.Env.PyList_Append(m, c, aW)
	a = m.M
	if gB != -1 {
		goto bI
	}
	a1 = 232
	a2 = d
	goto j
bJ:
	aX = m.Env.PyUnicode_AsUTF8String(m, aa)
	a = m.M
	if aX == 0 {
		aY = aa
		aZ = d
		a0 = 233
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		N = b
		O = aX
		P = d
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		N = b
		O = aX
		P = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = b
	O = aX
	P = d
	goto i
}
func Fn7627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eQ, b, bF, eR, aF, bG, a7, bH, a8, bI, eS, eT, a9, bJ, ba, bK int32
	var aG, eU, eV, eW, eX, eY, bL, bb, bc, bM, eZ, bN, bO, bd, N, O int32
	var e0, e1, e2, e3, bP, e4, G, P, e5, e6, e7, bQ, bR, bS, e8, e9 int32
	var r, bT, bU, bV, bW, fa, fb, fc, bX, bY, aH, s, bZ, b0, b1, e int32
	var b2, b3, j, b4, be, fd, b5, ac, fe, f, b6, b7, ff, b8, fg, b9 int32
	var fh, fi, c, fj, ca, fk, cb, fl, fm, d, cc, cd, fn, fo, Q, bf int32
	var ce, cf, cg, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, ch, ci, fH, R, ad, cj, fI, fJ, ck, cl, cm int32
	var aI, fK, cn, co, i, aJ, bg, ae, h, l, p, fL, fM, cp, fN, bh int32
	var cq, bi, cr, bj, cs, bk, ct, cu, fO, fP, fQ, cv, cw, cx, fR, fS int32
	var af, ag, cy, cz, bl, bm, cA, cB, t, H, aK, aL, fT, fU, aM, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, bn, fV, cK, cL, ah, fW, ai, cM, cN int32
	var fX, fY, aj, ak, cO, cP, bo, bp, cQ, cR, I, u, aN, aO, aP, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, fZ, f0, al, f1, f2, f3, n, c1 int32
	var c2, f4, f5, f6, c3, c4, c5, c6, c7, c8, c9, da, f7, f8, f9, ga int32
	var gb, bq, br, bs, g, aQ, db, dc, dd, gc, gd, am, an, de, df, bt int32
	var bu, dg, dh, J, v, aR, aS, ge, gf, aT, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, bv, gg, bw, gh, ao, gi, ap, dr, ds, gj, gk, aq, ar int32
	var dt, du, bx, by, dv, dw, K, w, aU, aV, aW, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, gl, gm, as, at, dH, dI, bz, bA, dJ, dK, L int32
	var x, aX, aY, gn, gp, aZ, dL, dM, dN, dO, dP, dQ, dR, dS, gq, gr int32
	var S, bB, dT, dU, dV, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, bC, dW, dX, gF, T, au, dY, dZ, d0, a0, d1, d2, d3, d4 int32
	var d5, y, o, z, A, k, B, C, D, E, F, d6, d7, d8, d9, bD int32
	var bE, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, a1, U, V int32
	var W, X, Y, Z, aa, ab, em, av, aw, ax, ay, az, aA, aB, aC, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, q int32
	var a2, eD, eE, a3, eF, eG, aD, a4, gG, gH, gI, a5, eH, eI, a6, eJ int32
	var eK, eL, aE int32
	var gJ, gK, gL, eM, eN, gM, gN, eO, eP int64
	var gO, gP float64
	_, _, _, _, _, _ = eW, fB, fG, gb, gE, gI
	eQ = m.G0
	b = eQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	gJ = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gJ
	if l3 == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto g
	}
	if aF == 0 {
		goto M
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto N
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 14402
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 26280
	eU = m.G26
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aG+98397, b+64)
	a = m.M
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	eL = m.G1
	Fn7522(m, eL+14394, 186, eL+2806)
	a = m.M
	aE = 0
i:
	m.G0 = b + 144
	return aE
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4 + 14402
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 26280
	gG = m.G26
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, a4+98397, b+96)
	a = m.M
	goto g
ay:
	aD = N + 2
	goto b
az:
	aD = N + 3
	goto b
j:
	e4 = m.G33
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e4 == P {
		goto O
	}
	e5 = m.G34
	if P == e5 {
		goto O
	}
	e6 = m.G5
	if P != e6 {
		goto aA
	}
O:
	e7 = m.G33
	bS = base.B2i32(P == e7)
aB:
	if bS != 0 {
		goto aC
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[143])))
	r = m.Env.PyUnicode_Join(m, e9, G)
	a = m.M
	if r != 0 {
		goto aD
	}
	bT = 0
	bU = 188
aE:
	bV = 0
	ei = bV
	ej = bT
	ek = bU
	el = bV
aF:
	a1 = 0
	U = a1
	V = a1
	W = a1
	X = a1
	Y = ei
	Z = ej
	aa = ek
	ab = el
c:
	em = m.G1
	Fn7522(m, em+14394, aa, em+2806)
	a = m.M
	av = U
	aw = V
	ax = 0
	ay = W
	az = X
	aA = Y
	aB = Z
	aC = ab
aG:
	if aB == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < en {
		goto m
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo
	if eo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	if az == 0 {
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		goto n
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eq
	if eq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	if aC == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < er {
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = es
	if es != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	if aA == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < et {
		goto p
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu
	if eu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if av == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if ay == 0 {
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ex {
		goto r
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ey
	if ey != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if aw == 0 {
		q = ax
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ez {
		q = ax
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eA
	if eA != 0 {
		q = ax
		goto d
	}
	eB = aw
	eC = ax
aH:
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	q = eC
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a3 == 0 {
		aE = q
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eF {
		aE = q
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eG
	if eG != 0 {
		aE = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aE = q
	goto i
P:
	bL = (2 - l2) & 3
	if bL == 0 {
		bd = l2
		goto aI
	}
	bb = l2
	bc = b + 120 + l2<<2
	bM = bL
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eZ == 0 {
		aD = bb
		goto b
	}
	bN = bb + 1
	bO = bM + -1
	if bO != 0 {
		bb = bN
		bc = bc + 4
		bM = bO
		goto aJ
	}
	bd = bN
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	N = bd
	O = b + 120 + bd<<2
aK:
	e0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if e0 == 0 {
		aD = N
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if e1 != 0 {
		goto aL
	}
	aD = N + 1
	goto b
av:
	eX = m.G1
	eY = Fn7597(m, l3, bG, b+128, b+120, l2, aF, eX+14402)
	a = m.M
	if eY < 0 {
		goto g
	}
	goto P
M:
	if l2 != 2 {
		goto ax
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bJ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bK {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bK + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bI + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	eS = m.G1
	eT = Fn7597(m, l3, bG, b+128, b+120, l2, aF, eS+14402)
	a = m.M
	if eT < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto P
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	goto N
aL:
	e2 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if e2 == 0 {
		goto ay
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if e3 == 0 {
		goto az
	}
	bP = N + 4
	if bP != 2 {
		N = bP
		O = O + 16
		goto aK
	}
	goto j
Q:
	ei = b1
	ej = eg
	ek = eh
	el = 0
	goto aF
R:
	eg = e
	eh = 190
	goto Q
S:
	U = eb
	V = ec
	W = 0
	X = j
	Y = ed
	Z = e
	aa = ee
	ab = ef
	goto c
t:
	ea = 0
	eb = ea
	ec = ea
	ed = b1
	ee = bD
	ef = bE
	goto S
T:
	bD = 191
	bE = 0
	goto t
a:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if k == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	U = y
	V = E
	W = F
	X = A
	Y = z
	Z = B
	aa = C
	ab = D
	goto c
aC:
	b1 = 0
	e = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if e != 0 {
		goto aQ
	}
	eg = 0
	eh = 189
	goto Q
aD:
	bW = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bX = 7
	bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aH = Fn7622(m, b+128, fc+bX, bY<<25>>31+int32(uint32(bY)>>2)&bX)
	a = m.M
	if aH != 0 {
		goto aR
	}
	s = 0
	y = s
	o = r
	z = s
	A = s
	k = s
	B = s
	C = 188
	D = s
	E = s
	F = s
	goto a
aA:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aB
	}
	bT = bQ
	bU = 187
	goto aE
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		q = aH
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		q = aH
		goto d
	}
	eB = r
	eC = aH
	goto aH
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+112))
	if b3 == 0 {
		goto aS
	}
	j = m.T0[b3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto aT
	}
	Fn7628(m)
	a = m.M
	goto R
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d4 {
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d5
	if d5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
W:
	U = d
	V = 0
	W = d3
	X = d1
	Y = d0
	Z = e
	aa = d2
	ab = f
	goto c
v:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = m.G22
	if cj == fI {
		goto aU
	}
	fJ = m.G16
	if cj != fJ {
		goto aV
	}
aU:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		i = e
		aJ = ck
		bg = ck
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
	cm = 0
	i = e
	aJ = cm
	bg = cm
X:
	ae = b + 132
	h = ad
	l = j
	p = bg
w:
	if aJ != 0 {
		goto aW
	}
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fM = m.G22
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fL != fM {
		goto aX
	}
	if cp <= p {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(fN+p<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cq < 1073741824 {
		bj = bh
		cs = cq
		goto Y
	}
	bk = bh
Z:
	g = bk
	aQ = p + 1
aY:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G32
	if gc == gd {
		goto a0
	}
	J = c
	v = 0
	aR = -2147483647
	aS = ae
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gf
	aT = Fn7521(m, J, aS, aR)
	a = m.M
	if v == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto ab
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	dm = 0
	if aT != 0 {
		goto a1
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 202
	D = f
	E = dm
	F = h
	goto a
e:
	if R != 0 {
		ad = R
		goto v
	}
	eb = d
	ec = 0
	ed = c
	ee = 193
	ef = f
	goto S
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cf != 0 {
		goto a3
	}
	ci = ch
a4:
	fH = m.Env.PyLong_FromLong(m, ci+1)
	a = m.M
	R = fH
	goto e
ac:
	fC = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	fD = m.G1
	fE = m.G26
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, fD+62991, b+16)
	a = m.M
	bD = 191
	bE = 0
	goto t
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = m.G1
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+35421, b)
	a = m.M
	goto R
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	if be == 0 {
		goto ac
	}
	fd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if fd == 0 {
		goto ac
	}
	b5 = m.G5
	ac = m.Env.PySlice_New(m, b5, j, b5)
	a = m.M
	if ac == 0 {
		goto T
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	f = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, G, ac)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		goto ad
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if f == 0 {
		goto T
	}
	ff = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[147])))
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b9 == 0 {
		goto a5
	}
	fh = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	c = fh
a6:
	if c != 0 {
		goto a7
	}
	bD = 192
	bE = f
	goto t
a5:
	fi = m.Env.PyObject_GetAttr(m, f, b8)
	a = m.M
	c = fi
	goto a6
a7:
	fj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[148])))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cb == 0 {
		goto a8
	}
	fl = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, f, ca)
	a = m.M
	d = fl
a9:
	if d != 0 {
		goto ba
	}
	cc = 0
	d0 = cc
	a0 = c
	d1 = j
	d2 = 192
	d3 = cc
	goto V
a8:
	fm = m.Env.PyObject_GetAttr(m, f, ca)
	a = m.M
	d = fm
	goto a9
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fn = m.G11
	fo = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[149])))
	if cd != fn {
		goto bb
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bf&1 == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		ad = Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce + 1
	ad = Q
	goto v
bb:
	fu = m.G12
	if cd != fu {
		goto bd
	}
	gO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fv = m.Env.PyFloat_FromDouble(m, base.F64_add(gO, float64(1)))
	a = m.M
	R = fv
	goto e
bc:
	cf = bf & 2
	cg = int32(uint32(bf) >> 3)
	if cg == 1 {
		goto a2
	}
	if cg != 2 {
		goto be
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eM = gK<<30 | gL
	if cf != 0 {
		goto bf
	}
	eN = eM
bg:
	fp = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	R = fp
	goto e
be:
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	R = ft
	goto e
bf:
	eN = 0 - eM
	goto bg
bd:
	fw = m.Env.PyNumber_Add(m, j, Q)
	a = m.M
	R = fw
	goto e
a3:
	ci = 0 - ch
	goto a4
aV:
	aI = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aI == 0 {
		U = d
		V = 0
		W = ad
		X = j
		Y = c
		Z = e
		aa = 194
		ab = f
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fK)+112))
	if cn != 0 {
		i = aI
		aJ = cn
		bg = -1
		goto X
	}
	co = 0
	y = d
	o = aI
	z = c
	A = j
	k = co
	B = e
	C = 194
	D = f
	E = co
	F = ad
	goto a
z:
	U = d
	V = br
	W = h
	X = l
	Y = c
	Z = e
	aa = bs
	ab = f
	goto c
A:
	av = d
	aw = al
	ax = c5
	ay = h
	az = l
	aA = c
	aB = e
	aC = f
	goto aG
B:
	d0 = c
	a0 = d
	d1 = l
	d2 = bq
	d3 = h
	goto V
ae:
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = m.G1
	f9 = m.G26
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+62991, b+48)
	a = m.M
	bq = 207
	goto B
bh:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto A
af:
	y = d
	o = c6
	z = c
	A = l
	k = 0
	B = e
	C = c7
	D = f
	E = c8
	F = h
	goto a
k:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
bi:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G32
	if fR == fS {
		goto bj
	}
	t = 0
	H = c
	aK = -2147483647
	aL = ae
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fU
	aM = Fn7521(m, H, aL, aK)
	a = m.M
	if t == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if aM != 0 {
		goto bk
	}
	br = 0
	bs = 206
	goto z
aW:
	ct = m.T0[aJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ct != 0 {
		g = ct
		aQ = p
		goto aY
	}
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto k
	}
	fO = m.G37
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn7543(m, cu, fP)
	a = m.M
	if fQ != 0 {
		goto bl
	}
	c6 = i
	c7 = 194
	c8 = 0
	goto af
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cs + 1
	bk = bj
	goto Z
aX:
	if cp <= p {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+16+p<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cr {
		bk = bi
		goto Z
	}
	bj = bi
	cs = cr
	goto Y
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bj:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy + 1
bm:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
bn:
	bl = 2
	bm = b + 128
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		t = ag
		H = af
		aK = bl
		aL = bm
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		t = ag
		H = af
		aK = bl
		aL = bm
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = ag
	H = af
	aK = bl
	aL = bm
	goto C
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
bo:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if bn == 0 {
		goto ae
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if fV == 0 {
		goto ae
	}
	cK = 207
	cL = m.G5
	ah = m.Env.PySlice_New(m, h, cL, cL)
	a = m.M
	if ah == 0 {
		bq = cK
		goto B
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ai = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	if ai == 0 {
		bq = cK
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fY = m.G32
	if fX == fY {
		goto bp
	}
	I = d
	u = 0
	aN = -2147483647
	aO = ae
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	aP = Fn7521(m, I, aO, aN)
	a = m.M
	if u == 0 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	cY = 0
	if aP != 0 {
		goto bq
	}
	br = cY
	bs = 207
	goto z
bp:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cO {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO + 1
br:
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
bs:
	bo = 2
	bp = b + 128
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		I = aj
		u = ak
		aN = bo
		aO = bp
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		I = aj
		u = ak
		aN = bo
		aO = bp
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = aj
	u = ak
	aN = bo
	aO = bp
	goto E
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[143])))
	al = m.Env.PyUnicode_Join(m, f0, f)
	a = m.M
	if al == 0 {
		br = cY
		bs = 208
		goto z
	}
	f1 = m.G5
	if al != f1 {
		n = al
		goto bt
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[151])))
	n = f3
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c1 + 1
bu:
	c2 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c3 = 7
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c5 = Fn7622(m, b+128, f6+c3, c4<<25>>31+int32(uint32(c4)>>2)&c3)
	a = m.M
	if c5 != 0 {
		goto bh
	}
	c6 = n
	c7 = 209
	c8 = al
	goto af
a0:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = de + 1
bv:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = df + 1
bw:
	bt = 2
	bu = b + 128
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		J = am
		v = an
		aR = bt
		aS = bu
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		J = am
		v = an
		aR = bt
		aS = bu
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = am
	v = an
	aR = bt
	aS = bu
	goto x
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+56))
	if bv == 0 {
		goto ao
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gg == 0 {
		goto ao
	}
	bw = 203
	gh = m.G5
	ao = m.Env.PySlice_New(m, h, g, gh)
	a = m.M
	if ao == 0 {
		bC = bw
		goto G
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ap = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, G, ao)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	if ap == 0 {
		bC = bw
		goto G
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = m.G32
	if gj == gk {
		goto by
	}
	K = d
	w = 0
	aU = -2147483647
	aV = ae
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	aW = Fn7521(m, K, aV, aU)
	a = m.M
	if w == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aq:
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if aW != 0 {
		goto bz
	}
	dD = 0
	y = d
	o = i
	z = c
	A = g
	k = dD
	B = e
	C = bw
	D = f
	E = dD
	F = h
	goto a
J:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		h = au
		l = g
		p = aQ
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		h = au
		l = g
		p = aQ
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	h = au
	l = g
	p = aQ
	goto w
f:
	if T != 0 {
		au = T
		goto J
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 205
	D = f
	E = dP
	F = h
	goto a
bA:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dU != 0 {
		goto bB
	}
	dX = dW
bC:
	gF = m.Env.PyLong_FromLong(m, dX+1)
	a = m.M
	T = gF
	goto f
G:
	y = d
	o = i
	z = c
	A = g
	k = d
	B = e
	C = bC
	D = f
	E = dm
	F = h
	goto a
ao:
	gA = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = m.G1
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+62991, b+32)
	a = m.M
	bC = 203
	goto G
by:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = du + 1
bE:
	bx = 2
	by = b + 128
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		K = aq
		w = ar
		aU = bx
		aV = by
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		K = aq
		w = ar
		aU = bx
		aV = by
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = aq
	w = ar
	aU = bx
	aV = by
	goto H
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
as:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bF:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = m.G32
	if gl == gm {
		goto bG
	}
	L = c
	x = 0
	aX = -2147483647
	aY = ae
K:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gp
	aZ = Fn7521(m, L, aY, aX)
	a = m.M
	if x == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	dN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	dP = 0
	if aZ != 0 {
		goto bH
	}
	y = d
	o = i
	z = c
	A = g
	k = 0
	B = e
	C = 204
	D = f
	E = dP
	F = h
	goto a
bG:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dH + 1
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
bJ:
	bz = 2
	bA = b + 128
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		L = as
		x = at
		aX = bz
		aY = bA
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		L = as
		x = at
		aX = bz
		aY = bA
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = as
	x = at
	aX = bz
	aY = bA
	goto K
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dQ {
		goto au
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dR
	if dR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
au:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gq = m.G11
	gr = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[149])))
	if dS != gq {
		goto bK
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bB&1 == 0 {
		goto bL
	}
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		au = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dT + 1
	au = S
	goto J
bK:
	gx = m.G12
	if dS != gx {
		goto bM
	}
	gP = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gy = m.Env.PyFloat_FromDouble(m, base.F64_add(gP, float64(1)))
	a = m.M
	T = gy
	goto f
bL:
	dU = bB & 2
	dV = int32(uint32(bB) >> 3)
	if dV == 1 {
		goto bA
	}
	if dV != 2 {
		goto bN
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	eO = gM<<30 | gN
	if dU != 0 {
		goto bO
	}
	eP = eO
bP:
	gs = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	T = gs
	goto f
bN:
	gt = m.G11
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	T = gw
	goto f
bO:
	eP = 0 - eO
	goto bP
bM:
	gz = m.Env.PyNumber_Add(m, g, S)
	a = m.M
	T = gz
	goto f
bB:
	dX = 0 - dW
	goto bC
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, ch, fe, aQ, ci, bo, cj, bp, ck, bq, ff, fg, br, cl, bs int32
	var cm, aR, fh, fi, fj, bt, fk, fl, cn, bu, bv, co, fm, cp, cq, bw int32
	var H, I, fn, fo, fp, fq, cr, h, fr, fs, cs, ft, fu, aS, fv, fw int32
	var W, bx, ct, cu, e, cv, cw, cx, J, fx, fy, X, K, cy, cz, fz int32
	var fA, Y, cA, cB, aT, by, cC, cD, cE, fB, fC, cF, cG, aU, cH, fD int32
	var bz, aV, cI, fE, bA, aW, cJ, fF, cK, aX, cL, cM, Z, fG, fH, fI int32
	var fJ, cN, cO, cP, fK, fL, fM, aY, cQ, aZ, cR, a0, cS, a1, cT, j int32
	var fN, fO, aa, ab, bB, fP, cU, ac, fQ, a2, fR, bC, cV, fS, fT, bD int32
	var cW, cX, a3, a4, ad, ae, cY, cZ, fU, fV, fW, fX, fY, c0, l, i int32
	var c1, c, k, f, d, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, bE int32
	var f9, ga, c2, gb, gc, af, ag, c3, c4, c5, gd, ge, gf, gg, c6, c7 int32
	var c8, L, c9, gh, bF, gi, ah, da, db, gj, gk, gl, dc, N, dd, de int32
	var df, dg, bG, gm, gn, dh, gp, gq, ai, aj, di, dj, dk, dl, dm, dn int32
	var gr, bH, gs, ak, do, dp, gt, gu, gv, dq, r, gw, gx, bI, bJ, dr int32
	var ds, dt, du, al, dv, dw, O, g, dx, dy, dz, dA, dB, gy, gz, dC int32
	var dD, a5, dE, gA, dF, bK, dG, dH, am, gB, gC, gD, gE, bL, dI, dJ int32
	var dK, gF, gG, gH, a6, dL, bM, dM, dN, dO, bN, an, ao, dP, dQ, n int32
	var dR, dS, gI, bO, w, ap, dT, gJ, gK, dU, dV, dW, dX, dY, o, p int32
	var gL, gM, dZ, d0, d1, gN, a7, bP, d2, s, gO, gP, a8, gQ, d3, gR int32
	var d4, gS, gT, gU, a9, d5, d6, d7, t, gV, gW, d8, gX, d9, gY, ea int32
	var gZ, q, g0, eb, g1, ec, g2, g3, ed, g4, ee, g5, ef, g6, g7, eg int32
	var g8, eh, g9, ei, ha, hb, ej, hc, ek, hd, el, he, hf, em, hg, en int32
	var hh, eo, hi, hj, ep, hk, eq, hl, er, hm, hn, es, et, eu, ev, ew int32
	var y, z, ex, ey, ez, eA, eB, ho, eC, eD, hp, hq, hr, bQ, bR, eE int32
	var bS, A, B, P, Q, R, S, T, U, eF, eG, bT, bU, bV, bW, bX int32
	var aq, bY, bZ, b0, b1, eH, eI, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, eJ, eK, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, eL, eM, C, D, E int32
	var F, u, v, V, eN, eO, eP, eQ, eR, G, cb, aH, cc, cd, ce, cf int32
	var cg, eS, eT, aI, aJ, aK, aL, aM, aN, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, x, bj, e4, e5, bk, e6, e7, aO, bl, hs, ht, hu, bm int32
	var e8, e9, bn, fa, fb, fc, aP int32
	var hv int64
	_, _, _, _, _, _, _, _ = fj, fJ, fM, fY, gE, gH, hr, hu
	fd = m.G0
	b = fd - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	ch = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fe
	hv = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hv
	if l3 == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto i
	}
	if aQ == 0 {
		goto H
	}
	ci = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto I
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR + 86592
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 26280
	fh = m.G26
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aR+98397, b+96)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fa {
		goto p
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb
	if fb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
p:
	fc = m.G1
	Fn7935(m, fc+86574, 404, fc+1860)
	a = m.M
	aP = 0
k:
	m.G0 = b + 176
	return aP
i:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bm == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e9
	if e9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 86592
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 26280
	hs = m.G26
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, bl+98397, b+128)
	a = m.M
	goto i
au:
	aO = H + 2
	goto f
av:
	aO = H + 3
	goto f
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+87)))
	if fs&4 != 0 {
		goto aw
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	aS = 406
	fv = m.G26
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	W = Fn7923(m, fw, b+156, -2147483647)
	a = m.M
	if W == cs {
		i = aS
		goto a
	}
	bx = 0
	Fn7968(m, W, bx, bx, bx)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		i = aS
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		i = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	i = aS
a:
	c1 = m.G1
	Fn7935(m, c1+86574, i, c1+1860)
	a = m.M
	x = 0
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bj == 0 {
		goto q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e4 {
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e5
	if e5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		aP = x
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e6 {
		aP = x
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e7
	if e7 != 0 {
		aP = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aP = x
	goto k
J:
	cn = (2 - l2) & 3
	if cn == 0 {
		bw = l2
		goto ax
	}
	bu = l2
	bv = b + 168 + l2<<2
	co = cn
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fm == 0 {
		aO = bu
		goto f
	}
	cp = bu + 1
	cq = co + -1
	if cq != 0 {
		bu = cp
		bv = bv + 4
		co = cq
		goto ay
	}
	bw = cp
ax:
	if uint32(l2+1) < 3 {
		goto l
	}
	H = bw
	I = b + 168 + bw<<2
az:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if fn == 0 {
		aO = H
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if fo != 0 {
		goto aA
	}
	aO = H + 1
	goto f
ar:
	bt = 0
	fk = m.G1
	fl = Fn8095(m, l3, ci, b+152, bt, b+168, l2, aQ, fk+86592, bt)
	a = m.M
	if fl < bt {
		goto i
	}
	goto J
H:
	if l2 != 2 {
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	goto l
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = 0
	ff = m.G1
	fg = Fn8095(m, l3, ci, b+152, bq, b+168, l2, aQ, ff+86592, bq)
	a = m.M
	if fg < bq {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto J
as:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bo
	goto I
aA:
	fp = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if fp == 0 {
		goto au
	}
	fq = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if fq == 0 {
		goto av
	}
	cr = H + 4
	if cr != 2 {
		H = cr
		I = I + 16
		goto az
	}
	goto l
K:
	if aI == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	if aL == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	if aM == 0 {
		x = aN
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		x = aN
		goto m
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e3
	if e3 != 0 {
		x = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	x = aN
	goto m
v:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto L
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = cb
	aJ = cc
	aK = cd
	aL = ce
	aM = cg
	aN = cf
	goto K
b:
	if u == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto w
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	eP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eP {
		goto x
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ
	if eQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	eR = m.G1
	Fn7935(m, eR+86574, V, eR+1860)
	a = m.M
	G = 0
	if D == G {
		aI = C
		aJ = E
		aK = F
		aL = G
		aM = G
		aN = G
		goto K
	}
	cb = C
	aH = D
	cc = E
	cd = F
	ce = G
	cf = G
	cg = G
	goto v
y:
	eL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eL {
		C = az
		D = aA
		E = aB
		F = aC
		u = aD
		v = aE
		V = aG
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eM
	if eM != 0 {
		C = az
		D = aA
		E = aB
		F = aC
		u = aD
		v = aE
		V = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	C = az
	D = aA
	E = aB
	F = aC
	u = aD
	v = aE
	V = aG
	goto b
n:
	if ax == 0 {
		C = ar
		D = as
		E = at
		F = au
		u = av
		v = aw
		V = ay
		goto b
	}
	az = ar
	aA = as
	aB = at
	aC = au
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto y
M:
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eJ {
		ar = ba
		as = bb
		at = bc
		au = bd
		av = be
		aw = bf
		ax = bh
		ay = bi
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eK
	if eK != 0 {
		ar = ba
		as = bb
		at = bc
		au = bd
		av = be
		aw = bf
		ax = bh
		ay = bi
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ar = ba
	as = bb
	at = bc
	au = bd
	av = be
	aw = bf
	ax = bh
	ay = bi
	goto n
N:
	if b8 == 0 {
		ar = b2
		as = b3
		at = b4
		au = b5
		av = b6
		aw = b7
		ax = b9
		ay = ca
		goto n
	}
	ba = b2
	bb = b3
	bc = b4
	bd = b5
	be = b6
	bf = b7
	bg = b8
	bh = b9
	bi = ca
	goto M
z:
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	b2 = bZ
	b3 = bT
	b4 = b1
	b5 = b0
	b6 = bU
	b7 = bX
	b8 = bV
	b9 = bY
	ca = bW
	goto N
g:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if f0 == 0 {
		goto A
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto A
	}
	f3 = m.G5
	if d == f3 {
		goto aF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+87)))
	if f5&32 == 0 {
		goto A
	}
aF:
	f6 = m.G5
	if f == f6 {
		goto P
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+87)))
	if f8&32 != 0 {
		goto P
	}
A:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ga
	c2 = 413
	gb = m.G26
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	af = Fn7923(m, gc, b+156, -2147483647)
	a = m.M
	if af == bE {
		A = bE
		B = c2
		goto c
	}
	ag = 0
	Fn7968(m, af, ag, ag, ag)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		A = ag
		B = c2
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	c5 = 413
	if c4 == 0 {
		dl = c5
		dm = af
		goto Q
	}
	A = ag
	B = c5
c:
	P = c
	Q = f
	R = d
	S = A
	T = B
	U = 0
h:
	eF = m.G1
	Fn7935(m, eF+86574, T, eF+1860)
	a = m.M
	cb = P
	aH = k
	cc = Q
	cd = R
	ce = S
	cf = 0
	cg = U
	goto v
aw:
	e = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cv = m.Env.PyObject_Size(m, h)
	a = m.M
	if cv == 4 {
		goto aG
	}
	if cv != -1 {
		goto aH
	}
	i = 407
	goto a
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fB = m.G16
	if cE == fB {
		goto aI
	}
	fC = m.G22
	if cE != fC {
		goto aJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF != 4 {
		Z = cF
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cH {
		bz = cG
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH + 1
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = fD
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cI {
		bA = bz
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	fE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = fE
aL:
	aW = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cJ {
		cK = bA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ + 1
	fF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cK = fF
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cL {
		c = aV
		k = aU
		f = aX
		d = aW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
	c = aV
	k = aU
	f = aX
	d = aW
	goto g
aH:
	cw = 408
	cx = m.Env.PyObject_Size(m, h)
	a = m.M
	if cx == -1 {
		i = cw
		goto a
	}
	J = Fn8171(m, cx)
	a = m.M
	if J == 0 {
		i = cw
		goto a
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[157])))
	X = m.Env.PyUnicode_Concat(m, fy, J)
	a = m.M
	if X == 0 {
		K = 0
		az = K
		aA = K
		aB = K
		aC = K
		aD = K
		aE = K
		aF = J
		aG = 408
		goto y
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	Y = Fn7923(m, fA, b+156, -2147483647)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	aT = 408
	if Y == 0 {
		i = aT
		goto a
	}
	by = 0
	Fn7968(m, Y, by, by, by)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		i = aT
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	i = aT
	goto a
aJ:
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j != 0 {
		goto aN
	}
	i = 409
	goto a
aO:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cQ + 1
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cR + 1
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cS + 1
aR:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		c = aZ
		k = aY
		f = a1
		d = a0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cT + 1
	c = aZ
	k = aY
	f = a1
	d = a0
	goto g
R:
	if Z < 5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	fG = m.G1
	fH = m.G39
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+98481, b+48)
	a = m.M
	i = 409
	goto a
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cM == 4 {
		goto aO
	}
	Z = cM
	goto R
aS:
	cN = 409
	if Z < 0 {
		i = cN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	cO = m.G1
	if Z == 1 {
		goto aT
	}
	cP = 26280
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO + cP
	fK = m.G39
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, cO+49410, b+64)
	a = m.M
	i = cN
	goto a
aT:
	cP = 99017
	goto aU
aN:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(fO)+112))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab != 0 {
		goto aV
	}
	bB = 0
	a3 = fN + 26280
	a4 = bB
	ad = bB
	ae = bB
B:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	fU = Fn8130(m)
	a = m.M
	if fU != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	fV = m.G1
	fW = m.G39
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+49410, b+80)
	a = m.M
aW:
	c0 = 409
	l = 0
	if ab == l {
		b2 = l
		b3 = l
		b4 = l
		b5 = l
		b6 = ad
		b7 = l
		b8 = ae
		b9 = l
		ca = c0
		goto N
	}
	bT = l
	bU = ad
	bV = ae
	bW = c0
	bX = l
	aq = ab
	bY = l
	bZ = l
	b0 = l
	b1 = l
	goto z
aV:
	fP = m.G1
	cU = 0
	ac = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ac == 0 {
		a3 = fP + 99017
		a4 = 1
		ad = 0
		ae = cU
		goto B
	}
	fQ = m.G1
	a2 = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a2 == 0 {
		a3 = fQ + 26280
		a4 = 2
		ad = ac
		ae = cU
		goto B
	}
	fR = m.G1
	bC = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bC == 0 {
		a3 = fR + 26280
		a4 = 3
		ad = ac
		ae = a2
		goto B
	}
	cV = 0
	fS = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fT = Fn8128(m, fS, 4)
	a = m.M
	if !(cV <= fT) {
		bD = 0
		bT = cV
		bU = ac
		bV = a2
		bW = 409
		bX = j
		aq = ab
		bY = bC
		bZ = bD
		b0 = bD
		b1 = bD
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	c = ac
	k = ab
	f = bC
	d = a2
	goto g
W:
	eG = 0
	az = c
	aA = k
	aB = f
	aC = d
	aD = eG
	aE = eG
	aF = L
	aG = 415
	goto y
C:
	A = 0
	B = bS
	goto c
X:
	dn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	bH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[159])))
	gs = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bH, gs)
	a = m.M
	if ak == 0 {
		goto aX
	}
	do = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < do {
		r = ak
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = do + 1
	r = ak
Y:
	gw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gx = m.G32
	if gw == gx {
		goto aY
	}
	al = r
	dv = b + 156
	dw = -2147483647
	O = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	g = Fn7923(m, al, dv, dw)
	a = m.M
	if O == 0 {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dx {
		goto D
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dy
	if dy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto Z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	if g == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gy = m.G16
	if dB == gy {
		goto a0
	}
	gz = m.G22
	if dB != gz {
		goto a1
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC != 2 {
		am = dC
		goto aa
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		dF = dD
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
	gA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dF = gA
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dG <= 1073741823 {
		dN = a5
		dO = dG
		bN = bK
		goto ab
	}
	an = a5
	ao = bK
ac:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		o = an
		p = ao
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ == 0 {
		dW = an
		dX = g
		dY = ao
		goto ad
	}
	o = an
	p = ao
o:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G16
	if gL != gM {
		goto a3
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto a4
	}
	s = c
F:
	gO = m.G5
	if d != gO {
		goto a5
	}
	gP = m.G5
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto a6
	}
	P = s
	Q = f
	R = gP
	S = o
	T = 421
	U = p
	goto h
Q:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	bS = dl
	goto C
P:
	gd = m.G33
	if c == gd {
		goto ae
	}
	ge = m.G34
	if c == ge {
		goto ae
	}
	gf = m.G5
	if c != gf {
		goto a7
	}
ae:
	gg = m.G33
	c8 = base.B2i32(c == gg)
a8:
	if c8 == 0 {
		goto X
	}
	L = Fn8132(m, c, -1, 1)
	a = m.M
	if L != 0 {
		goto a9
	}
	bS = 415
	goto C
a7:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto a8
	}
	P = c
	Q = f
	R = d
	S = c6
	T = 415
	U = 0
	goto h
a9:
	c9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[158])))
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[160])))
	gi = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bF, gi)
	a = m.M
	if ah == 0 {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < da {
		N = ah
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = da + 1
	N = ah
af:
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if L != N {
		goto X
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gn
	dh = 416
	gp = m.G26
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ai = Fn7923(m, gq, b+156, -2147483647)
	a = m.M
	if ai == bG {
		A = bG
		B = dh
		goto c
	}
	aj = 0
	Fn7968(m, ai, aj, aj, aj)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		A = aj
		B = dh
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	dk = 416
	if dj != 0 {
		A = aj
		B = dk
		goto c
	}
	dl = dk
	dm = ai
	goto Q
ba:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bb
	}
	gj = m.G8
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, db, gk)
	a = m.M
	if gl == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	dc = Fn7933(m, bF)
	a = m.M
	if dc == 0 {
		goto W
	}
	N = dc
	goto af
E:
	bS = 417
	goto C
aX:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bc
	}
	gt = m.G8
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dp, gu)
	a = m.M
	if gv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	dq = Fn7933(m, bH)
	a = m.M
	if dq == 0 {
		goto E
	}
	r = dq
	goto Y
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bd:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
be:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	al = bI
	dv = b + 152
	dw = 2
	O = bJ
	goto aZ
G:
	eE = 0
	ba = c
	bb = k
	bc = f
	bd = d
	be = bQ
	bf = eE
	bg = g
	bh = eE
	bi = bR
	goto M
aj:
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ey {
		goto ak
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ez
	if ez != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	eA = 0
	eB = 417
	ho = Fn8130(m)
	a = m.M
	if ho != 0 {
		C = c
		D = k
		E = f
		F = d
		u = w
		v = eA
		V = eB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ex
	eC = m.G1
	if w != 0 {
		goto bf
	}
	eD = 26280
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC + eD
	hp = m.G39
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, eC+49410, b+32)
	a = m.M
	C = c
	D = k
	E = f
	F = d
	u = w
	v = eA
	V = eB
	goto b
ad:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	o = dW
	p = dY
	goto o
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto al
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	w = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if w != 0 {
		goto bi
	}
	ex = 0
	goto aj
am:
	bQ = 0
	bR = 417
	goto G
a1:
	n = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if n != 0 {
		goto bh
	}
	goto am
ab:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dO + 1
	an = dN
	ao = bN
	goto ac
bj:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dL + 1
bk:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741824 <= dM {
		an = a6
		ao = bM
		goto ac
	}
	dN = a6
	dO = dM
	bN = bM
	goto ab
aa:
	if am < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gB = m.G1
	gC = m.G39
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+98481, b)
	a = m.M
	goto am
a0:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH == 2 {
		goto bj
	}
	am = dH
	goto aa
bl:
	bL = 0
	dI = 417
	if am < bL {
		bQ = bL
		bR = dI
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	dJ = m.G1
	if am == 1 {
		goto bm
	}
	dK = 26280
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ + dK
	gF = m.G39
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dJ+49410, b+16)
	a = m.M
	bQ = bL
	bR = dI
	goto G
bm:
	dK = 99017
	goto bn
bi:
	ap = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		ex = 1
		goto aj
	}
	dT = 0
	gJ = m.T0[bO].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gK = Fn8128(m, gJ, 2)
	a = m.M
	if !(dT <= gK) {
		bT = k
		bU = w
		bV = 0
		bW = 417
		bX = dT
		aq = n
		bY = ap
		bZ = c
		b0 = d
		b1 = f
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		o = w
		p = ap
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		o = w
		p = ap
		goto o
	}
	dW = w
	dX = n
	dY = ap
	goto ad
an:
	if 1073741823 < bP {
		s = a7
		goto F
	}
	d2 = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		s = a7
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = a7
	goto F
a3:
	d1 = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if d1 != 0 {
		goto bo
	}
	P = c
	Q = f
	R = d
	S = o
	T = 419
	U = p
	goto h
a4:
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	a7 = c
	bP = d0
	goto an
bo:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = d1
	bP = gN
	goto an
d:
	gV = m.G5
	if f != gV {
		q = f
		goto ao
	}
	gW = m.G5
	d8 = m.Env.PyDict_New(m)
	a = m.M
	if d8 != 0 {
		goto bp
	}
	y = gW
	z = 425
e:
	P = s
	Q = y
	R = t
	S = o
	T = z
	U = p
	goto h
ap:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = d7
	goto d
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G23
	if gS != gT {
		goto bq
	}
	t = d
	goto d
a6:
	gQ = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < d3 {
		t = a8
		goto d
	}
	gR = m.G5
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = d4
	if d4 == 0 {
		d7 = a8
		goto ap
	}
	t = a8
	goto d
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gU = m.G23
	a9 = Fn7923(m, gU, b+156, -2147483647)
	a = m.M
	if a9 == 0 {
		P = s
		Q = f
		R = d
		S = o
		T = 423
		U = p
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		t = a9
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		t = a9
		goto d
	}
	d7 = a9
	goto ap
ao:
	g0 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[162])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g1)+76))
	if ec == 0 {
		goto br
	}
	g2 = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, e, eb, q)
	a = m.M
	ed = g2
bs:
	if 0 <= ed {
		goto bt
	}
	y = q
	z = 427
	goto e
bp:
	gX = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < d9 {
		goto aq
	}
	gY = m.G5
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = ea
	if ea != 0 {
		goto aq
	}
	gZ = m.G5
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
aq:
	q = d8
	goto ao
br:
	g3 = m.Env.PyObject_SetAttr(m, e, eb, q)
	a = m.M
	ed = g3
	goto bs
bt:
	g4 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[163])))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if ef == 0 {
		goto bu
	}
	g6 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, e, ee, k)
	a = m.M
	eg = g6
bv:
	if 0 <= eg {
		goto bw
	}
	y = q
	z = 428
	goto e
bu:
	g7 = m.Env.PyObject_SetAttr(m, e, ee, k)
	a = m.M
	eg = g7
	goto bv
bw:
	g8 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[164])))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ei == 0 {
		goto bx
	}
	ha = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, e, eh, s)
	a = m.M
	ej = ha
by:
	if 0 <= ej {
		goto bz
	}
	y = q
	z = 429
	goto e
bx:
	hb = m.Env.PyObject_SetAttr(m, e, eh, s)
	a = m.M
	ej = hb
	goto by
bz:
	hc = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[165])))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hd)+76))
	if el == 0 {
		goto bA
	}
	he = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, e, ek, t)
	a = m.M
	em = he
bB:
	if 0 <= em {
		goto bC
	}
	y = q
	z = 430
	goto e
bA:
	hf = m.Env.PyObject_SetAttr(m, e, ek, t)
	a = m.M
	em = hf
	goto bB
bC:
	hg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[166])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if eo == 0 {
		goto bD
	}
	hi = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, e, en, o)
	a = m.M
	ep = hi
bE:
	if 0 <= ep {
		goto bF
	}
	y = q
	z = 431
	goto e
bD:
	hj = m.Env.PyObject_SetAttr(m, e, en, o)
	a = m.M
	ep = hj
	goto bE
bF:
	hk = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[167])))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if er == 0 {
		goto bG
	}
	hm = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, e, eq, p)
	a = m.M
	es = hm
bH:
	if 0 <= es {
		goto bI
	}
	y = q
	z = 432
	goto e
bG:
	hn = m.Env.PyObject_SetAttr(m, e, eq, p)
	a = m.M
	es = hn
	goto bH
bI:
	et = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < eu {
		ew = et
		goto bJ
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu + 1
	ew = ev
bJ:
	cb = s
	aH = k
	cc = q
	cd = t
	ce = o
	cf = ew
	cg = p
	goto v
bf:
	eD = 99017
	goto bg
}
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, aU, fs, aq, bL, aV, bM, aW, bN, aX, bO, aY, bP, ft, fu int32
	var aZ, bQ, a0, bR, a1, bS, a2, bT, ar, fv, fw, fx, fy, fz, bU, bV int32
	var a3, bW, a4, fA, bX, bY, a5, L, N, fB, fC, fD, fE, bZ, b0, b1 int32
	var O, a6, a7, e, fF, a8, fG, R, b2, b3, fH, fI, fJ, b4, n, fK int32
	var fL, fM, fN, b5, b6, a9, b7, b8, b9, ca, fO, ba, fP, S, cb, cc int32
	var fQ, fR, fS, cd, A, fT, fU, fV, ce, cf, cg, ch, y, fW, bb, J int32
	var fX, ci, bc, cj, bd, ck, fY, as, h, i, cl, fZ, f0, at, cm, cn int32
	var co, cp, f1, cq, f2, cr, au, cs, ct, cu, cv, f3, cw, f4, cx, f5 int32
	var B, cy, T, cz, U, cA, c, o, cB, f6, be, f7, V, cC, cD, f8 int32
	var f9, ga, cE, C, gb, cF, gc, cG, gd, ge, f, cH, cI, gf, gg, gh int32
	var gi, cJ, gj, cK, bf, cL, bg, bh, cM, cN, bi, cO, gk, W, cP, bj int32
	var bk, cQ, gl, cR, bl, P, gm, gn, gp, av, bm, cS, bn, cT, gq, cU int32
	var bo, cV, gr, cW, X, bp, gs, aw, cX, cY, gt, gu, ax, cZ, c0, c1 int32
	var c2, c3, c4, bq, ay, c5, c6, c7, c8, az, c9, da, db, dc, dd, de int32
	var df, gv, br, gw, Y, dg, dh, gx, gy, gz, di, p, gA, gB, gC, gD int32
	var dj, dk, dl, dm, dn, gE, gF, z, gG, bs, K, gH, do, bt, dp, bu int32
	var dq, gI, aA, j, k, dr, gJ, gK, aB, ds, dt, du, dv, gL, dw, gM int32
	var dx, aC, dy, dz, dA, dB, gN, dC, gO, dD, gP, D, dE, Z, dF, aa int32
	var dG, q, d, dH, gQ, bv, gR, ab, dI, dJ, gS, gT, gU, dK, E, gV int32
	var dL, gW, dM, gX, gY, g, dN, dO, gZ, g0, g1, g2, dP, g3, dQ, bw int32
	var dR, bx, by, dS, dT, bz, dU, g4, ac, dV, bA, bB, dW, g5, dX, bC int32
	var Q, g6, g7, g8, aD, bD, dY, bE, dZ, g9, d0, bF, d1, ha, d2, ad int32
	var bG, hb, aE, d3, d4, hc, hd, aF, d5, d6, d7, d8, d9, ea, bH, aG int32
	var eb, ec, ed, ee, aH, ef, eg, eh, ei, ej, ek, el, he, hf, aI, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ae, af, ag, ah, ai, ex int32
	var aJ, ey, ez, eA, eB, bI, eC, eD, bJ, eE, eF, eG, eH, aj, ak, al int32
	var am, an, eI, aK, eJ, eK, eL, eM, bK, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, r, s, t, u, v, w, eX, eY, eZ, e0, F, G, H int32
	var I, e1, e2, e3, e4, e5, e6, x, e7, e8, hg, l, aL, e9, fa, aM int32
	var fb, fc, aN, fd, fe, aO, ff, fg, ao, aP, hh, hi, hj, aQ, fh, fi int32
	var aR, fj, fk, aS, fl, fm, aT, fn, fo, fp, ap int32
	var fq, hk, hl int64
	_, _, _, _ = fx, gu, hd, hj
	fr = m.G0
	b = fr - 112
	m.G0 = b
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fq
	aU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	hk = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	if l3 == 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto n
	}
	if aq == 0 {
		goto ab
	}
	bL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 10571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 26280
	fv = m.G26
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ar+98397, b)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	fp = m.G1
	Fn8772(m, fp+10561, 110, fp+3194)
	a = m.M
	ap = 0
p:
	m.G0 = b + 112
	return ap
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 10571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 26280
	hh = m.G26
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aP+98397, b+32)
	a = m.M
	goto n
aU:
	ao = N + 2
	goto e
aV:
	ao = N + 3
	goto e
q:
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[171])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[172])))
	fG = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a8, fG)
	a = m.M
	if R == 0 {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		n = R
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b2 + 1
	n = R
af:
	fK = m.G33
	if n == fK {
		goto ag
	}
	fL = m.G34
	if n == fL {
		goto ag
	}
	fM = m.G5
	if n != fM {
		goto aX
	}
ag:
	fN = m.G33
	b7 = base.B2i32(n == fN)
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto ah
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if b7 == 0 {
		goto f
	}
	ca = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[171])))
	ba = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[173])))
	fP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fO, ba, fP)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		A = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cb + 1
	A = S
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+87)))
	if fU&16 != 0 {
		goto a0
	}
	fV = m.Env.PyObject_IsInstance(m, O, A)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto aj
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if fV != 0 {
		goto r
	}
f:
	df = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[171])))
	br = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[174])))
	gw = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gv, br, gw)
	a = m.M
	if Y == 0 {
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		p = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dg + 1
	p = Y
ak:
	gA = m.G33
	if p == gA {
		goto al
	}
	gB = m.G34
	if p == gB {
		goto al
	}
	gC = m.G5
	if p != gC {
		goto a2
	}
al:
	gD = m.G33
	dl = base.B2i32(p == gD)
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto am
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if dl == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+87)))
	if gF&16 == 0 {
		goto d
	}
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bs = gG
a4:
	K = *(*int32)(unsafe.Add(a, uint32(bs)))
	if K == 0 {
		goto a5
	}
	gH = m.G5
	if K != gH {
		goto a6
	}
a5:
	do = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if do != 0 {
		bs = do
		goto a4
	}
	bt = 0
	aA = bt
	j = bt
	k = bt
a7:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dr + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aB = m.Env.PyObject_VectorcallMethod(m, gK, b+64, int32(-2147483644), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if aB == 0 {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	gL = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < dw {
		goto ba
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = dw + 1
ba:
	dx = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aA
	if aC == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	gN = m.G5
	if j == 0 {
		l = gN
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	gO = m.G5
	if 1073741823 < dC {
		l = gO
		goto b
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	gP = m.G5
	if dD == 0 {
		e8 = j
		goto ap
	}
	l = gP
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e9 {
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fa
	if fa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fb {
		goto y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fc
	if fc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		ap = l
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		ap = l
		goto p
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fg
	if fg != 0 {
		ap = l
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = l
	goto p
aq:
	bU = 0
	bV = (bU - l2) & 3
	if bV == bU {
		a5 = l2
		goto bb
	}
	a3 = b + 96 + l2<<2
	bW = bV
	a4 = l2
bc:
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fA == 0 {
		ao = a4
		goto e
	}
	bX = a4 + 1
	bY = bW + -1
	if bY != 0 {
		a3 = a3 + 4
		bW = bY
		a4 = bX
		goto bc
	}
	a5 = bX
bb:
	if uint32(l2+-1) < 3 {
		goto q
	}
	L = b + 96 + a5<<2
	N = a5
bd:
	fB = *(*int32)(unsafe.Add(a, uint32(L)))
	if fB == 0 {
		ao = N
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fC != 0 {
		goto be
	}
	ao = N + 1
	goto e
aR:
	fy = m.G1
	fz = Fn8873(m, l3, bL, b+64, b+96, l2, aq, fy+10571)
	a = m.M
	if fz < 0 {
		goto n
	}
	goto aq
ab:
	if l2 != 4 {
		goto aT
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	goto q
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	ft = m.G1
	fu = Fn8873(m, l3, bL, b+64, b+96, l2, aq, ft+10571)
	a = m.M
	if fu < 0 {
		goto n
	}
	if 3 < uint32(l2) {
		goto q
	}
	goto aq
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	goto ac
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	goto ad
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	goto ae
be:
	fD = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fD == 0 {
		goto aU
	}
	fE = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fE == 0 {
		goto aV
	}
	bZ = 4
	b0 = N + bZ
	if b0 != bZ {
		L = L + 16
		N = b0
		goto bd
	}
	goto q
ap:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	hg = m.G5
	l = hg
	goto b
a:
	e7 = m.G1
	Fn8772(m, e7+10561, x, e7+3194)
	a = m.M
	l = 0
	goto b
aW:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	fH = m.G8
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, b3, fI)
	a = m.M
	if fJ != 0 {
		goto bn
	}
	x = 111
	goto a
ar:
	b4 = Fn8784(m, a8)
	a = m.M
	if b4 != 0 {
		n = b4
		goto af
	}
	x = 111
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
g:
	if G == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if H == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if I == 0 {
		x = F
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e5 {
		x = F
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e6
	if e6 != 0 {
		x = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = F
	goto a
c:
	if r == 0 {
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if u == 0 {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		F = s
		G = t
		H = v
		I = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = s
	G = t
	H = v
	I = w
	goto g
aX:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aY
	}
	a9 = 0
	r = n
	s = 111
	t = a9
	u = b5
	v = a9
	w = a9
	goto c
as:
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	r = eQ
	s = eR
	t = eS
	u = eT
	v = eU
	w = eV
	goto c
at:
	eI = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = as
	if aK == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto E
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eM
	if eM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bK = 0
	if h == bK {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = bK
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eN {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = bK
		goto c
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eO
	eP = 0
	if eO != 0 {
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = eP
		goto c
	}
	eQ = aj
	eR = ak
	eS = al
	eT = am
	eU = an
	eV = eP
	eW = h
	goto as
au:
	aj = eE
	ak = eF
	al = eG
	am = eH
	an = 0
	goto at
av:
	eE = c
	eF = 115
	eG = o
	eH = B
	goto au
aZ:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aw
	}
	fQ = m.G8
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cc, fR)
	a = m.M
	if fS != 0 {
		goto bo
	}
	x = 111
	goto a
aw:
	cd = Fn8784(m, ba)
	a = m.M
	if cd != 0 {
		A = cd
		goto ai
	}
	x = 111
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
r:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bb = fW
bp:
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if J == 0 {
		goto bq
	}
	fX = m.G5
	if J != fX {
		goto br
	}
bq:
	ci = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ci != 0 {
		bb = ci
		goto bp
	}
	bc = 0
	as = bc
	h = bc
	i = bc
bs:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	at = m.Env.PyObject_VectorcallMethod(m, f0, b+64, int32(-2147483644), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto ax
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	if at == 0 {
		goto bu
	}
	co = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < co {
		goto ay
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cp
	if cp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ay:
	f1 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < cq {
		goto bv
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = cq + 1
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = as
	if au == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	f3 = m.G5
	if h == 0 {
		l = f3
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	f4 = m.G5
	if 1073741823 < cw {
		l = f4
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	f5 = m.G5
	if cx != 0 {
		l = f5
		goto b
	}
	e8 = h
	goto ap
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto r
br:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cj + 1
bw:
	bd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ck {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ck + 1
bx:
	fY = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	as = J
	h = fY
	i = bd
	goto bs
bu:
	B = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	if B != 0 {
		goto by
	}
	cy = 0
	c = cy
	o = cy
H:
	cB = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[171])))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[172])))
	f7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f6, be, f7)
	a = m.M
	if V == 0 {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		C = V
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
	C = V
az:
	gb = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[177])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cG == 0 {
		goto bA
	}
	gd = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, C, cF)
	a = m.M
	f = gd
bB:
	if f != 0 {
		goto bC
	}
	aj = c
	ak = 115
	al = o
	am = B
	an = C
	goto at
by:
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cz + 1
bD:
	U = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if U == 0 {
		c = T
		o = 0
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		c = T
		o = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	c = T
	o = U
	goto H
bz:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bE
	}
	f8 = m.G8
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cD, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cE = Fn8784(m, be)
	a = m.M
	if cE == 0 {
		goto av
	}
	C = cE
	goto az
bA:
	ge = m.Env.PyObject_GetAttr(m, C, cF)
	a = m.M
	f = ge
	goto bB
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aA
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	if c == f {
		aw = 1
		goto I
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto J
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if gh&64 == 0 {
		goto J
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gi)+84))
	if -1 < cJ {
		goto aB
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gj&64 == 0 {
		goto aB
	}
	cK = 1
	if c == f {
		W = cK
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bf == 0 {
		goto bF
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= cL {
		goto bG
	}
	cP = 0
bH:
	aw = cP
I:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto aC
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	if B == 0 {
		goto aD
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if gt == o {
		goto aD
	}
	gu = m.Env.PyException_SetTraceback(m, B, o)
	a = m.M
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = B
	if ax == 0 {
		goto K
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto K
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	if c0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if c == 0 {
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if aw != 0 {
		goto bI
	}
	bq = 0
	eE = bq
	eF = 113
	eG = bq
	eH = bq
	goto au
J:
	gs = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aw = gs
	goto I
aB:
	if cJ&67108864 == 0 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bj {
		goto bJ
	}
	bp = 0
aE:
	aw = bp
	goto I
h:
	cP = W
	goto bH
bF:
	bi = c
bK:
	if bi == 0 {
		goto bL
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cO != f {
		bi = cO
		goto bK
	}
	W = cK
	goto h
bG:
	bg = bf + 16
	bh = cL + -1
bM:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	cN = base.B2i32(cM == f)
	if cM == f {
		W = cN
		goto h
	}
	if bh != 0 {
		bg = bg + 4
		bh = bh + -1
		goto bM
	}
	W = cN
	goto h
bL:
	gk = m.G30
	W = base.B2i32(f == gk)
	goto h
bJ:
	bk = f + 16
	cQ = bj
bN:
	gl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c == gl {
		goto bO
	}
	cR = cQ + -1
	if cR != 0 {
		bk = bk + 4
		cQ = cR
		goto bN
	}
	bl = 0
bP:
	P = *(*int32)(unsafe.Add(a, uint32(f+16+bl<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+84))
	if -1 < gn {
		goto i
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if gp&64 == 0 {
		goto i
	}
	av = 1
	if c == P {
		X = av
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bm == 0 {
		goto bQ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if cS < 1 {
		goto i
	}
	bn = bm + 16
	cT = cS
bR:
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gq == P {
		X = av
		goto j
	}
	cU = cT + -1
	if cU == 0 {
		goto i
	}
	bn = bn + 4
	cT = cU
	goto bR
bO:
	bp = 1
	goto aE
j:
	bp = X
	goto aE
bS:
	X = 0
	goto j
i:
	cW = bl + 1
	if cW != bj {
		bl = cW
		goto bP
	}
	goto bS
bQ:
	bo = c
bT:
	if bo == 0 {
		goto bU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cV != P {
		bo = cV
		goto bT
	}
	X = av
	goto j
bU:
	gr = m.G30
	if P == gr {
		X = av
		goto j
	}
	goto i
bI:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+88))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = c5
	if ay == c5 {
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = as
	if az == 0 {
		goto O
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto O
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if h == 0 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto f
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto f
a1:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aF
	}
	gx = m.G8
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, dh, gy)
	a = m.M
	if gz != 0 {
		goto bV
	}
	x = 117
	goto a
aF:
	di = Fn8784(m, br)
	a = m.M
	if di != 0 {
		p = di
		goto ak
	}
	x = 117
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
a2:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dj <= dk {
		dl = dk
		goto a3
	}
	F = 117
	G = p
	H = dj
	I = 0
	goto g
aG:
	ex = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aA
	if aJ == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto R
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bI = 0
	if j == bI {
		r = ae
		s = af
		t = ag
		u = ah
		v = bI
		w = ai
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		r = ae
		s = af
		t = ag
		u = ah
		v = bI
		w = ai
		goto c
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	bJ = 0
	if eD == bJ {
		eQ = ae
		eR = af
		eS = ag
		eT = ah
		eU = bJ
		eV = ai
		eW = j
		goto as
	}
	r = ae
	s = af
	t = ag
	u = ah
	v = bJ
	w = ai
	goto c
aH:
	ae = et
	af = eu
	ag = ev
	ah = ew
	ai = 0
	goto aG
aI:
	et = q
	eu = 121
	ev = d
	ew = D
	goto aH
d:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = el + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aI = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483644), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aJ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	if aI != 0 {
		goto bX
	}
	x = 123
	goto a
a6:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dp + 1
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
bZ:
	gI = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	aA = K
	j = gI
	k = bu
	goto a7
a9:
	D = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	if D != 0 {
		goto b0
	}
	dE = 0
	q = dE
	d = dE
S:
	dH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[171])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[174])))
	gR = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bv, gR)
	a = m.M
	if ab == 0 {
		goto b1
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		E = ab
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI + 1
	E = ab
aK:
	gV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[179])))
	gW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dM == 0 {
		goto b2
	}
	gX = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, E, dL)
	a = m.M
	g = gX
b3:
	if g != 0 {
		goto b4
	}
	ae = q
	af = 121
	ag = d
	ah = D
	ai = E
	goto aG
b0:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF + 1
b5:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aa == 0 {
		q = 0
		d = Z
		goto S
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		q = aa
		d = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG + 1
	q = aa
	d = Z
	goto S
b1:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto b6
	}
	gS = m.G8
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dJ, gT)
	a = m.M
	if gU == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dK = Fn8784(m, bv)
	a = m.M
	if dK == 0 {
		goto aI
	}
	E = dK
	goto aK
b2:
	gY = m.Env.PyObject_GetAttr(m, E, dL)
	a = m.M
	g = gY
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto aL
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	if d == g {
		aE = 1
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+84))
	if -1 < g0 {
		goto U
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if g1&64 == 0 {
		goto U
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g2)+84))
	if -1 < dP {
		goto aM
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if g3&64 == 0 {
		goto aM
	}
	dQ = 1
	if d == g {
		ac = dQ
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bw == 0 {
		goto b7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if 1 <= dR {
		goto b8
	}
	dV = 0
b9:
	aE = dV
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aN
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	if D == 0 {
		goto aO
	}
	hc = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if hc == q {
		goto aO
	}
	hd = m.Env.PyException_SetTraceback(m, D, q)
	a = m.M
aO:
	aF = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = D
	if aF == 0 {
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto W
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d8
	if d8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if q == 0 {
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d9 {
		goto X
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ea
	if ea != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	if aE != 0 {
		goto ca
	}
	bH = 0
	et = bH
	eu = 119
	ev = bH
	ew = bH
	goto aH
U:
	hb = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	aE = hb
	goto T
aM:
	if dP&67108864 == 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bA {
		goto cb
	}
	bG = 0
aP:
	aE = bG
	goto T
k:
	dV = ac
	goto b9
b7:
	bz = d
cc:
	if bz == 0 {
		goto cd
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dU != g {
		bz = dU
		goto cc
	}
	ac = dQ
	goto k
b8:
	bx = bw + 16
	by = dR + -1
ce:
	dS = *(*int32)(unsafe.Add(a, uint32(bx)))
	dT = base.B2i32(dS == g)
	if dS == g {
		ac = dT
		goto k
	}
	if by != 0 {
		bx = bx + 4
		by = by + -1
		goto ce
	}
	ac = dT
	goto k
cd:
	g4 = m.G30
	ac = base.B2i32(g == g4)
	goto k
cb:
	bB = g + 16
	dW = bA
cf:
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if d == g5 {
		goto cg
	}
	dX = dW + -1
	if dX != 0 {
		bB = bB + 4
		dW = dX
		goto cf
	}
	bC = 0
ch:
	Q = *(*int32)(unsafe.Add(a, uint32(g+16+bC<<2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+84))
	if -1 < g7 {
		goto l
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if g8&64 == 0 {
		goto l
	}
	aD = 1
	if d == Q {
		ad = aD
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bD == 0 {
		goto ci
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if dY < 1 {
		goto l
	}
	bE = bD + 16
	dZ = dY
cj:
	g9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if g9 == Q {
		ad = aD
		goto m
	}
	d0 = dZ + -1
	if d0 == 0 {
		goto l
	}
	bE = bE + 4
	dZ = d0
	goto cj
cg:
	bG = 1
	goto aP
m:
	bG = ad
	goto aP
ck:
	ad = 0
	goto m
l:
	d2 = bC + 1
	if d2 != bA {
		bC = d2
		goto ch
	}
	goto ck
ci:
	bF = d
cl:
	if bF == 0 {
		goto cm
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if d1 != Q {
		bF = d1
		goto cl
	}
	ad = aD
	goto m
cm:
	ha = m.G30
	if Q == ha {
		ad = aD
		goto m
	}
	goto l
ca:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+88))
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = eb
	if aG == eb {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aA
	if aH == 0 {
		goto Z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto Z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if k == 0 {
		goto aa
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto aa
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if j == 0 {
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto d
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
bX:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		goto aQ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	eq = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		l = eq
		goto b
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = er + 1
	l = es
	goto b
}
func Fn10115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a8, b, a9, K, L, R, N, ba, bb, n, D, bc, bd, be, E int32
	var S, k, q, bf, bg, e, T, bh, U, bi, V, bj, F, bk, bl, bm int32
	var W, X, bn, r, Y, bo, bp, c, Z, aa, ab, ac, ad, bq, ae, br int32
	var af, bs, bt, f, ag, ah, ai, bu, bv, d, aj, O, ak, al, am, bw int32
	var an, bx, ao, by, bz, j, ap, bA, aq, bB, ar, bC, bD, as, G, at int32
	var bE, au, bF, av, H, aw, bG, ax, ay, o, bH, bI, az, aA, aB, aC int32
	var aD, aE, aF, p, aG, bJ, w, bK, bL, bM, bN, bO, x, aH, aI, bP int32
	var bQ, aJ, aK, aL, bR, aM, bS, aN, aO, y, I, aP, aQ, bT, aR, bU int32
	var bV, s, t, u, v, aS, aT, aU, aV, aW, aX, g, h, i, aY, z int32
	var A, B, aZ, a0, a1, a2, a3, a4, l, J, a5, a6, a7, C int32
	var bW, P int64
	_, _, _ = be, bm, bH
	Q = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a9 = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == Q {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 45305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 99017
	bk = m.G26
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, F+98397, b)
	a = m.M
b:
	a7 = m.G1
	Fn9809(m, a7+45277, 852, a7+3661)
	a = m.M
	C = 0
d:
	m.G0 = b + 64
	return C
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		C = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		C = l
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if z == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if A == 0 {
		l = B
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = B
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		l = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = B
	goto c
a:
	aY = m.G1
	Fn9809(m, aY+45277, i, aY+3661)
	a = m.M
	z = g
	A = h
	B = 0
	goto l
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	g = aU
	h = aV
	i = aX
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		g = s
		h = t
		i = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		g = s
		h = t
		i = v
		goto a
	}
	aU = s
	aV = t
	aW = u
	aX = v
	goto n
g:
	I = 860
	aP = m.G1
	Fn9809(m, aP+32932, I, aP+3661)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = m.G23
	if 1073741823 < aQ {
		s = c
		t = d
		u = bT
		v = I
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	bU = m.G23
	if aR != 0 {
		s = c
		t = d
		u = bU
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bV = m.G23
	s = c
	t = d
	u = bV
	v = I
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
z:
	bJ = m.G2
	w = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[189])))
	x = Fn10008(m, bK, bJ+5334, bL, p, bM, bN, bO)
	a = m.M
	if x == 0 {
		y = p
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[190])))
	aJ = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto q
	}
	bR = m.G23
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	if aM != 0 {
		goto q
	}
	bS = m.G23
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aK != 0 {
		z = c
		A = d
		B = aK
		goto l
	}
	g = c
	h = d
	i = 860
	goto a
A:
	aF = m.G1
	Fn9809(m, aF+45277, 854, aF+3661)
	a = m.M
	l = q
	goto c
s:
	if r != 0 {
		goto B
	}
	Y = 0
	s = Y
	t = Y
	u = e
	v = 856
	goto e
C:
	bn = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	r = bn
	goto s
D:
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	q = 0
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[181])))
	e = Fn9794(m, bg, q, q, q, q)
	a = m.M
	if e == q {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
E:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[182])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if V == 0 {
		goto C
	}
	bj = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	r = bj
	goto s
j:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	k = E
	goto h
k:
	N = 0
	ba = m.G1
	bb = Fn9997(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, ba+45305, N)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < N {
		goto D
	}
	if l2 != 0 {
		k = n
		goto h
	}
	if n != 0 {
		k = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 45305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 99017
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, D+98397, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	ad = 0
	if c == 0 {
		g = 0
		h = ad
		i = 856
		goto a
	}
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[182])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto H
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bs
I:
	ag = 857
	if f == 0 {
		g = c
		h = ad
		i = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
J:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	O = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		al = O
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d != 0 {
		goto L
	}
	g = c
	h = 0
	i = ag
	goto a
H:
	bt = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bt
	goto I
L:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[191])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto M
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	j = by
N:
	ap = 858
	if j == 0 {
		g = c
		h = d
		i = ap
		goto a
	}
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[191])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, k, aq, j)
	a = m.M
	as = bC
P:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if as < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto v
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bE = m.G23
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < au {
		goto R
	}
	bF = m.G23
	*(*int32)(unsafe.Add(a, uint32(bF))) = au + 1
R:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[192])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[193])))
	if aw < 1 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bG != 28 {
		goto w
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[193]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+977540+ay<<2)+3976))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(o))) = P
	bH = m.Env.PyObject_Init(m, o, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
	goto o
M:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	j = bz
	goto N
O:
	bD = m.Env.PyObject_SetAttr(m, k, aq, j)
	a = m.M
	as = bD
	goto P
Q:
	if 1073741823 < G {
		g = c
		h = d
		i = ap
		goto a
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	aE = 858
	if aD != 0 {
		g = c
		h = d
		i = aE
		goto a
	}
	aU = c
	aV = d
	aW = j
	aX = aE
	goto n
w:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+152))
	az = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if az != 0 {
		p = az
		goto o
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto g
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto g
}
func Fn11090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ex, d, c, ey, ez, bh, eA, eB, eC, bi, eD, aB, eE, U, bj, bk int32
	var eF, eG, eH, bl, eI, eJ, eK, H, eL, bm, bn, bo, aC, bp, bq, q int32
	var br, eM, eN, bs, aD, eO, bt, bu, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var bv, bw, eX, h, eY, bx, aE, eZ, by, e0, e1, w, bz, bA, bB, bC int32
	var bD, bE, bF, e2, x, aF, e3, bG, bH, bI, bJ, e4, aG, e5, V, bK int32
	var bL, e6, e7, e8, bM, y, e9, bN, bO, bP, bQ, fa, fb, an, fc, fd int32
	var W, aH, bR, bS, fe, bT, aI, ff, bU, fg, fh, r, fi, bV, aJ, fj int32
	var bW, fk, fl, z, bX, bY, bZ, b0, b1, b2, b3, fm, b4, ao, fn, fo int32
	var fp, b5, l, fq, aK, b6, fr, ap, fs, ft, fu, b7, b8, s, b9, fv int32
	var fw, ca, fx, fy, cb, cc, cd, ce, cf, X, Y, Z, cg, ch, ci, cj int32
	var ck, cl, fz, fA, aa, cm, cn, aq, aL, co, cp, fB, cq, cr, fC, fD int32
	var ar, fE, fF, ab, aM, cs, ct, fG, cu, aN, fH, cv, fI, fJ, i, fK int32
	var cw, cx, fL, fM, fN, cy, fO, cz, fP, ac, cA, cB, cC, fQ, aO, fR int32
	var as, cD, cE, fS, fT, fU, cF, fV, cG, aP, fW, cH, fX, fY, j, fZ int32
	var cI, cJ, f0, f1, f2, cK, f3, cL, f4, ad, cM, cN, cO, f5, aQ, f6 int32
	var at, cP, cQ, f7, f8, f9, cR, cS, ga, gb, au, gc, gd, ae, aR, cT int32
	var cU, cV, aS, af, ge, cW, aT, gf, cX, gg, gh, aU, gi, cY, aV, gj int32
	var cZ, gk, gl, aW, gm, c0, aX, gn, c1, gp, gq, av, c2, gr, c3, c4 int32
	var gs, gt, f, c5, gu, gv, I, aY, c6, c7, c8, gw, gx, gy, gz, gA int32
	var gB, gC, gD, c9, da, db, dc, dd, gE, J, k, de, df, dg, dh, gF int32
	var gG, g, di, aZ, dj, dk, dl, dm, gH, gI, dn, a0, gJ, do, dp, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, dq, dr, gS, e, ds, dt, du, dv, dw int32
	var dx, gT, a1, gU, ag, dy, dz, gV, gW, gX, dA, p, gY, gZ, a2, a3 int32
	var dB, dC, dD, dE, dF, ah, K, dG, g0, g1, n, dH, dI, dJ, dK, dL int32
	var dM, dN, g2, dO, dP, a4, aw, dQ, t, dR, dS, ai, ax, dT, dU, a5 int32
	var dV, g3, o, dW, g4, g5, a6, A, a7, dX, g6, dY, g7, g8, a8, a9 int32
	var dZ, d0, d1, d2, aj, d3, L, d4, d5, d6, d7, d8, d9, ea, eb, ay int32
	var ec, ed, ba, ee, g9, ef, az, eg, eh, bb, bc, bd, B, C, D, be int32
	var ei, ej, N, O, P, Q, R, S, T, ek, el, E, F, G, ak, al int32
	var am, em, en, u, v, eo, ep, b, bf, ha, eq, aA, bg int32
	var hb, hc, er, es, hd, he, et, eu, hf, hg, ev, ew int64
	var hh, hi, hj, hk, hl float64
	ex = m.G0
	d = ex - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ey {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		bg = 0
	}
A:
	m.G0 = d + 32
	return bg
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10875(m, l0)
	a = m.M
	bg = aA
	goto A
a:
	bf = 0
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ha == bf {
		aA = bf
		goto i
	}
	eq = m.G1
	Fn11071(m)
	a = m.M
	Fn10864(m, eq+63749, b, eq+1359)
	a = m.M
	aA = bf
	goto i
c:
	if v == 0 {
		b = u
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eo {
		b = u
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	if ep != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = u
	goto a
n:
	em = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < em {
		u = al
		v = am
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = en
	if en != 0 {
		u = al
		v = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	u = al
	v = am
	goto c
b:
	if E == 0 {
		u = F
		v = G
		goto c
	}
	ak = E
	al = F
	am = G
	goto n
j:
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		E = Q
		F = S
		G = T
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		E = Q
		F = S
		G = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = Q
	F = S
	G = T
	goto b
d:
	if N == 0 {
		u = O
		v = P
		goto c
	}
	Q = 0
	R = N
	S = O
	T = P
	goto j
e:
	be = 0
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		N = C
		O = D
		P = be
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		N = C
		O = D
		P = be
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = C
	O = D
	P = be
	goto d
o:
	Q = bb
	R = bc
	S = bd
	T = 0
	goto j
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	dx = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[194])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[198])))
	gU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gT, a1, gU)
	a = m.M
	if ag == 0 {
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		p = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	p = ag
C:
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gZ = m.G32
	if gY == gZ {
		goto al
	}
	dF = d + 20
	ah = p
	K = 0
	dG = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g1
	n = Fn10857(m, ah, dF, dG)
	a = m.M
	if K == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if n == 0 {
		goto q
	}
	dL = 0
	dM = Fn11081(m, e, n)
	a = m.M
	if dM < dL {
		Q = e
		R = n
		S = ds
		T = dL
		goto j
	}
	if dM == 0 {
		goto an
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
ao:
	g2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = g2
	aw = e
ap:
	if 1073741823 < a4 {
		t = aw
		goto r
	}
	dQ = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	if dQ != 0 {
		t = aw
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = aw
r:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	if ai == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if ax == 0 {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dV {
		o = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dV + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = g3
aq:
	dW = 245
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a6 = Fn11096(m, g4, g5)
	a = m.M
	if a6 != 0 {
		goto ar
	}
	N = o
	O = dW
	P = 0
	goto d
F:
	bb = 0
	bc = dt
	bd = du
	goto o
u:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dg + 1
as:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dh
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	g = m.Env.PyObject_VectorcallMethod(m, gG, d+16, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto v
	}
	aZ = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		dk = aZ
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj
at:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if g == 0 {
		b = c4
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G11
	gI = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[200])))
	if dm != gH {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0&1 == 0 {
		goto av
	}
	gJ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = gJ
f:
	ds = 244
	if e != 0 {
		goto aj
	}
	dt = g
	du = ds
	goto F
g:
	if J != 0 {
		k = J
		goto u
	}
	B = f
	C = 0
	D = 244
	goto e
aw:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c7 != 0 {
		goto ax
	}
	dd = dc
ay:
	gE = m.Env.PyLong_FromLong(m, dd+1)
	a = m.M
	J = gE
	goto g
H:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		aA = c9
		goto i
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	aA = db
	goto i
I:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = Fn11095(m, gr, c2)
	a = m.M
	if 0 <= c3 {
		goto az
	}
	b = 242
	goto a
w:
	aF = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = m.Env.PyObject_IsInstance(m, e3, x)
	a = m.M
	if bG != -1 {
		goto aA
	}
	B = x
	C = aF
	D = 223
	goto e
ai:
	if l2 != 0 {
		goto aB
	}
	b = 246
	goto a
ah:
	ez = m.G5
	if l2 == ez {
		goto aC
	}
	bh = 197
	if l2 == 0 {
		b = bh
		goto a
	}
	eA = m.G1
	eB = m.G26
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+35711)
	a = m.M
	b = bh
	goto a
aC:
	bi = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[194])))
	aB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[195])))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aB, eE)
	a = m.M
	if U == 0 {
		goto aD
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		x = U
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
	x = U
	goto w
aD:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto J
	}
	eF = m.G8
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bk, eG)
	a = m.M
	if eH != 0 {
		goto aE
	}
	b = 223
	goto a
J:
	bl = Fn10871(m, aB)
	a = m.M
	if bl != 0 {
		x = bl
		goto w
	}
	b = 223
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aB:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[200])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = m.Env.PyNumber_Lshift(m, eJ, eK)
	a = m.M
	if H == 0 {
		b = 247
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = Fn11091(m, eL, H, 1)
	a = m.M
	if bm == 0 {
		ak = H
		al = 247
		am = 0
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	bp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eM = m.G11
	eN = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[200])))
	if br != eM {
		goto aF
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aD&1 == 0 {
		goto aG
	}
	eO = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = eO
h:
	if h != 0 {
		goto aH
	}
	b = 248
	goto a
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bt != 0 {
		goto aJ
	}
	bw = bv
aK:
	eX = m.Env.PyLong_FromLong(m, bw+-1)
	a = m.M
	h = eX
	goto h
aF:
	eU = m.G12
	if br != eU {
		goto aL
	}
	hh = *(*float64)(unsafe.Add(a, uint32(q)+8))
	eV = m.Env.PyFloat_FromDouble(m, base.F64_add(hh, float64(-1)))
	a = m.M
	h = eV
	goto h
aG:
	bt = aD & 2
	bu = int32(uint32(aD) >> 3)
	if bu == 1 {
		goto aI
	}
	if bu != 2 {
		goto aM
	}
	hb = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	er = hb<<30 | hc
	if bt != 0 {
		goto aN
	}
	es = er
aO:
	eP = m.Env.PyLong_FromLongLong(m, es+-1)
	a = m.M
	h = eP
	goto h
aM:
	eQ = m.G11
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eT = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, q, bs)
	a = m.M
	h = eT
	goto h
aN:
	es = 0 - er
	goto aO
aL:
	eW = m.Env.PyNumber_Subtract(m, q, bs)
	a = m.M
	h = eW
	goto h
aJ:
	bw = 0 - bv
	goto aK
aH:
	eY = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[201])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if by == 0 {
		goto aP
	}
	e0 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aE, bx)
	a = m.M
	w = e0
aQ:
	bz = 248
	if w == 0 {
		dt = h
		du = bz
		goto F
	}
	bA = 0
	bB = Fn11092(m, h, w)
	a = m.M
	if bB < bA {
		Q = w
		R = h
		S = bz
		T = bA
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto N
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if bB != 0 {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c2 = e2
	goto I
aP:
	e1 = m.Env.PyObject_GetAttr(m, aE, bx)
	a = m.M
	w = e1
	goto aQ
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	if bG == 0 {
		goto P
	}
	bJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[194])))
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[195])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aG, e5)
	a = m.M
	if V == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		y = V
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	y = V
Q:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = m.Env.PyObject_IsInstance(m, e9, y)
	a = m.M
	if bN != -1 {
		goto aS
	}
	B = y
	C = aF
	D = 224
	goto e
aT:
	fe = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[197])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bU == 0 {
		goto aU
	}
	fg = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aI, bT)
	a = m.M
	r = fg
aV:
	if r != 0 {
		goto aW
	}
	b = 226
	goto a
P:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bQ
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb
	an = 225
	fc = m.G26
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	W = Fn10857(m, fd, d+20, -2147483647)
	a = m.M
	if W == bQ {
		b = an
		goto a
	}
	aH = 0
	Fn10898(m, W, aH, aH, aH)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		b = an
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		b = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	b = an
	goto a
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto R
	}
	e6 = m.G8
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bL, e7)
	a = m.M
	if e8 != 0 {
		goto aX
	}
	b = 224
	goto a
R:
	bM = Fn10871(m, aG)
	a = m.M
	if bM != 0 {
		y = bM
		goto Q
	}
	b = 224
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if bN != 0 {
		goto aT
	}
	goto P
aU:
	fh = m.Env.PyObject_GetAttr(m, aI, bT)
	a = m.M
	r = fh
	goto aV
aW:
	fi = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[197])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bW == 0 {
		goto aY
	}
	fk = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, aJ, bV)
	a = m.M
	z = fk
aZ:
	bX = 226
	if z == 0 {
		B = r
		C = aF
		D = bX
		goto e
	}
	bY = Fn11070(m, r, z)
	a = m.M
	if 0 <= bY {
		goto a0
	}
	B = r
	C = z
	D = bX
	goto e
aY:
	fl = m.Env.PyObject_GetAttr(m, aJ, bV)
	a = m.M
	z = fl
	goto aZ
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY == 0 {
		goto a1
	}
	fm = m.G1
	b4 = 228
	ao = m.Env.PyObject_Str(m, b3)
	a = m.M
	if ao == 0 {
		b = b4
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[202])))
	fo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fp = m.G15
	if fo == fp {
		l = ao
		goto a2
	}
	b5 = Fn11050(m, ao, fn)
	a = m.M
	if b5 == 0 {
		b = b4
		goto a
	}
	l = b5
a2:
	fq = m.G1
	aK = 0
	b6 = 228
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = m.Env.PyObject_Str(m, fr)
	a = m.M
	if ap != 0 {
		goto a3
	}
	Y = 0
	Z = b6
V:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		E = Y
		F = Z
		G = aK
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		E = Y
		F = Z
		G = aK
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	E = Y
	F = Z
	G = aK
	goto b
a1:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cq = Fn11094(m, b3, fB)
	a = m.M
	if 0 <= cq {
		goto a4
	}
	b = 229
	goto a
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aa = Fn10857(m, fA, d+12, -2147483647)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	aq = 227
	if aa == 0 {
		b = aq
		goto a
	}
	aL = 0
	Fn10898(m, aa, aL, aL, aL)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		b = aq
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		b = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	b = aq
	goto a
a3:
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[202])))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = m.G15
	if ft == fu {
		s = ap
		goto a6
	}
	b7 = 0
	b8 = Fn11050(m, ap, fs)
	a = m.M
	if b8 == b7 {
		Y = b7
		Z = b6
		goto V
	}
	s = b8
a6:
	b9 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	fx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cc = 25
	cd = 31
	ce = 2
	cf = 7
	X = Fn11093(m, d+16, 4, fx+fy+33, cb<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(cb)>>(uint(ce)%32))&cf|(ca<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(ca)>>(uint(ce)%32))&cf))
	a = m.M
	if X != 0 {
		goto a5
	}
	Y = s
	Z = 227
	goto V
a4:
	if cq == 0 {
		goto a7
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cr
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fD
	ar = 230
	fE = m.G39
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ab = Fn10857(m, fF, d+20, -2147483647)
	a = m.M
	if ab == cr {
		b = ar
		goto a
	}
	aM = 0
	Fn10898(m, ab, aM, aM, aM)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		b = ar
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	b = ar
	goto a
a7:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[197])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cv == 0 {
		goto a8
	}
	fI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, aN, cu)
	a = m.M
	i = fI
a9:
	if i != 0 {
		goto ba
	}
	b = 232
	goto a
a8:
	fJ = m.Env.PyObject_GetAttr(m, aN, cu)
	a = m.M
	i = fJ
	goto a9
ba:
	fK = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[206])))
	if i != cw {
		goto bb
	}
	ac = 1
k:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if ac == 0 {
		goto bc
	}
	cC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[194])))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[207])))
	fR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aO, fR)
	a = m.M
	if as == 0 {
		goto bd
	}
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741824 <= cD {
		af = as
		goto l
	}
	cV = cD
	aS = as
be:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cV + 1
	af = aS
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ge = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[208])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cX == 0 {
		goto bf
	}
	gg = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, aT, cW)
	a = m.M
	aU = gg
bg:
	if aU != 0 {
		goto bh
	}
	b = 239
	goto a
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fL = m.G11
	if cx != fL {
		goto bi
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fM&-6 != 8 {
		ac = 0
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = base.B2i32(fP == 4)
	goto k
bi:
	fN = m.G12
	if cx == fN {
		hi = *(*float64)(unsafe.Add(a, uint32(i)+8))
		ac = base.F64_eq(hi, float64(4))
		goto k
	}
	cy = 0
	fO = m.Env.PyObject_RichCompare(m, i, cw, int32(2))
	a = m.M
	cz = Fn11078(m, fO)
	a = m.M
	if cy <= cz {
		ac = cz
		goto k
	}
	bb = cy
	bc = i
	bd = 232
	goto o
bc:
	fV = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[197])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cH == 0 {
		goto bj
	}
	fX = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, aP, cG)
	a = m.M
	j = fX
bk:
	if j != 0 {
		goto bl
	}
	b = 234
	goto a
bd:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto aa
	}
	fS = m.G8
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cE, fT)
	a = m.M
	if fU != 0 {
		goto bm
	}
	b = 233
	goto a
aa:
	cF = Fn10871(m, aO)
	a = m.M
	if cF != 0 {
		af = cF
		goto l
	}
	b = 233
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bj:
	fY = m.Env.PyObject_GetAttr(m, aP, cG)
	a = m.M
	j = fY
	goto bk
bl:
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[209])))
	if j != cI {
		goto bn
	}
	ad = 1
m:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	if ad == 0 {
		goto bo
	}
	cO = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[194])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[210])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, f5, aQ, f6)
	a = m.M
	if at == 0 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(at)))
	if cP < 1073741824 {
		cV = cP
		aS = at
		goto be
	}
	af = at
	goto l
bn:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f0 = m.G11
	if cJ != f0 {
		goto bq
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f1&-6 != 8 {
		ad = 0
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = base.B2i32(f4 == 6)
	goto m
bq:
	f2 = m.G12
	if cJ == f2 {
		hj = *(*float64)(unsafe.Add(a, uint32(j)+8))
		ad = base.F64_eq(hj, float64(6))
		goto m
	}
	cK = 0
	f3 = m.Env.PyObject_RichCompare(m, j, cI, int32(2))
	a = m.M
	cL = Fn11078(m, f3)
	a = m.M
	if cK <= cL {
		ad = cL
		goto m
	}
	bb = cK
	bc = j
	bd = 234
	goto o
bo:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cS
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb
	au = 237
	gc = m.G39
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ae = Fn10857(m, gd, d+20, -2147483647)
	a = m.M
	if ae == cS {
		b = au
		goto a
	}
	aR = 0
	Fn10898(m, ae, aR, aR, aR)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		b = au
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		b = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b = au
	goto a
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto ac
	}
	f7 = m.G8
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f8)
	a = m.M
	if f9 != 0 {
		goto br
	}
	b = 235
	goto a
ac:
	cR = Fn10871(m, aQ)
	a = m.M
	if cR != 0 {
		af = cR
		goto l
	}
	b = 235
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bf:
	gh = m.Env.PyObject_GetAttr(m, aT, cW)
	a = m.M
	aU = gh
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[212])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto bs
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aV, cY)
	a = m.M
	aW = gk
bt:
	if aW != 0 {
		goto bu
	}
	b = 240
	goto a
bs:
	gl = m.Env.PyObject_GetAttr(m, aV, cY)
	a = m.M
	aW = gl
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	gm = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[212])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if c1 == 0 {
		goto bv
	}
	gp = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, aX, c0)
	a = m.M
	av = gp
bw:
	if av != 0 {
		goto bx
	}
	b = 241
	goto a
bv:
	gq = m.Env.PyObject_GetAttr(m, aX, c0)
	a = m.M
	av = gq
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	c2 = av
	goto I
az:
	if c3 == 0 {
		goto H
	}
	c4 = 244
	gs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn11096(m, gs, gt)
	a = m.M
	if f == 0 {
		b = c4
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = m.G11
	gv = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[200])))
	if c5 != gu {
		goto by
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aY&1 == 0 {
		goto bz
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		k = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 + 1
	k = I
	goto u
by:
	gB = m.G12
	if c5 != gB {
		goto bA
	}
	hk = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gC = m.Env.PyFloat_FromDouble(m, base.F64_add(hk, float64(1)))
	a = m.M
	J = gC
	goto g
bz:
	c7 = aY & 2
	c8 = int32(uint32(aY) >> 3)
	if c8 == 1 {
		goto aw
	}
	if c8 != 2 {
		goto bB
	}
	hd = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	he = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	et = hd<<30 | he
	if c7 != 0 {
		goto bC
	}
	eu = et
bD:
	gw = m.Env.PyLong_FromLongLong(m, eu+1)
	a = m.M
	J = gw
	goto g
bB:
	gx = m.G11
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+48))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	J = gA
	goto g
bC:
	eu = 0 - et
	goto bD
bA:
	gD = m.Env.PyNumber_Add(m, f, I)
	a = m.M
	J = gD
	goto g
ax:
	dd = 0 - dc
	goto ay
bE:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if do != 0 {
		goto bF
	}
	dr = dq
bG:
	gS = m.Env.PyLong_FromLong(m, dr+-1)
	a = m.M
	e = gS
	goto f
au:
	gP = m.G12
	if dm != gP {
		goto bH
	}
	hl = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gQ = m.Env.PyFloat_FromDouble(m, base.F64_add(hl, float64(-1)))
	a = m.M
	e = gQ
	goto f
av:
	do = a0 & 2
	dp = int32(uint32(a0) >> 3)
	if dp == 1 {
		goto bE
	}
	if dp != 2 {
		goto bI
	}
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	ev = hf<<30 | hg
	if do != 0 {
		goto bJ
	}
	ew = ev
bK:
	gK = m.Env.PyLong_FromLongLong(m, ew+-1)
	a = m.M
	e = gK
	goto f
bI:
	gL = m.G11
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gO = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, g, dn)
	a = m.M
	e = gO
	goto f
bJ:
	ew = 0 - ev
	goto bK
bH:
	gR = m.Env.PyNumber_Subtract(m, g, dn)
	a = m.M
	e = gR
	goto f
bF:
	dr = 0 - dq
	goto bG
q:
	ak = e
	al = 243
	am = 0
	goto n
ak:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bL
	}
	gV = m.G8
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dz, gW)
	a = m.M
	if gX == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dA = Fn10871(m, a1)
	a = m.M
	if dA == 0 {
		goto q
	}
	p = dA
	goto C
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB + 1
bM:
	dC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dC + 1
bN:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto ad
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	dF = d + 16
	ah = a2
	K = a3
	dG = 3
	goto am
an:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(dO <= 1073741823) {
		t = n
		goto r
	}
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	a4 = dP
	aw = n
	goto ap
ar:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		N = o
		O = dW
		P = a6
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dX {
		dY = a7
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dX + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = g6
bO:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dY
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g8 = m.G32
	if g7 == g8 {
		goto bP
	}
	aj = o
	d3 = d + 20
	L = 0
	d4 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	d5 = Fn10857(m, aj, d3, d4)
	a = m.M
	if L == 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	if d5 != 0 {
		goto bR
	}
	b = 245
	goto a
bP:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dZ + 1
bS:
	d0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d0 + 1
bT:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto ag
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	aj = a8
	d3 = d + 16
	L = a9
	d4 = 2
	goto bQ
bR:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d5
	if ay == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ee {
		ef = ba
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ef = g9
bU:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eg {
		goto z
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eh
	if eh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = ef
	goto A
}
