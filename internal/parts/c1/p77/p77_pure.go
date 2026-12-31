//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p76"
	"unsafe"
)

func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 4615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 29282
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a7+107279, b)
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
	Fn277(m, gv+4611, 219, gv+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf + 4615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cf + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf + 29282
	io = m.G16
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, cf+107279, b+32)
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
	gM = m.G26
	if az == gM {
		goto W
	}
	gN = m.G14
	if az == gN {
		goto W
	}
	gO = m.G5
	if az != gO {
		goto aK
	}
W:
	gP = m.G26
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
	Fn277(m, ga+4611, aU, ga+2009)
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
	gG = Fn411(m, l3, da, b+64, cn, b+56, l2, a6, gF+4615, cn)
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
	gB = Fn411(m, l3, da, b+64, ck, b+56, l2, a6, gA+4615, ck)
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
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = Fn276(m, fL, ij)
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
	gX = m.G41
	ct = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gW != ct {
		goto a5
	}
	dr = 24
a6:
	g0 = m.G41
	ds = *(*int32)(unsafe.Add(a, uint32(g0+dr)))
	if ds == 0 {
		goto ag
	}
	g1 = m.G41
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
	g3 = m.G41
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
	g7 = m.G27
	if g6 == g7 {
		e = bb
		goto B
	}
	dA = 0
	g8 = Fn439(m, b+92)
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
	he = m.G27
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
	d4 = Fn440(m, h, V)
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
		hc = Fn430(m, c, e)
		a = m.M
		h = hc
		goto ak
	}
bf:
	hd = Fn431(m, c, e)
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
	hl = m.G25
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
	hh = m.G27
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
		hr = Fn430(m, c, v)
		a = m.M
		j = hr
		goto an
	}
bn:
	hs = Fn431(m, c, v)
	a = m.M
	j = hs
	goto an
bd:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bo
	}
	hv = m.G20
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, d1, hw)
	a = m.M
	if hx == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	d2 = Fn278(m, cy)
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
	B = Fn261(m, aF, el, ek, em)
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
	ez = m.G26
	cE = base.B2i32(B == ez)
	if B == ez {
		be = cE
		goto K
	}
	hI = m.G14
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
	hL = m.G34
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
	hD = m.G20
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, ed, hE)
	a = m.M
	if hF == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	ee = Fn278(m, cC)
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
	hQ = m.G23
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
	hR = m.G23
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
	hS = m.G23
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
func Fn2796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2602(m, l0)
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
	Fn2761(m)
	a = m.M
	Fn2591(m, ej+4358, d, ej+2886)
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
	gs = Fn2729(m)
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
	ee = 29282
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	gt = m.G34
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, ed+56102, b+48)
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
	dZ = Fn2798(m, l0, ab, b+76)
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
	dN = Fn2708(m, gj, dM, dM)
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
	fl = m.G11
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
	cI = Fn2798(m, l0, X, b+76)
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
	ca = Fn2797(m, e1, e2)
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
	Fn2567(m, ag)
	a = m.M
	if r == aO {
		d = b9
		goto a
	}
	e5 = m.G26
	if r == e5 {
		goto M
	}
	e6 = m.G14
	if r == e6 {
		goto M
	}
	e7 = m.G5
	if r != e7 {
		goto aL
	}
M:
	e8 = m.G26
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
	Fn2567(m, e9)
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
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+38944)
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
	es = m.G26
	if p == es {
		goto S
	}
	et = m.G14
	if p == et {
		goto S
	}
	eu = m.G5
	if p != eu {
		goto aU
	}
S:
	ev = m.G26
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
	eD = m.G13
	if bC == eD {
		goto aY
	}
	eE = m.G11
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
	bZ = Fn2740(m, H, eR)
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
	eH = m.G34
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+107363, b+16)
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
	bL = 29282
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + bL
	eK = m.G34
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, bK+56102, b+32)
	a = m.M
	l = bJ
	n = aI
	o = e
	goto c
a7:
	bL = 107899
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
	eP = Fn2728(m, eO, 2)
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
	Fn2567(m, ae)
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
	Fn2613(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aD = b
	aE = af
	goto n
aN:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[18])))
	ci = Fn2797(m, fc, fd)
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
	Fn2567(m, ah)
	a = m.M
	if i == 0 {
		d = 1032
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fg = m.G11
	if cl == fg {
		goto bf
	}
	fh = m.G13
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
	Fn2567(m, fq)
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
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = Fn2615(m, cw, fo)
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
	Fn2567(m, ao)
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
	Fn2613(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aD = b
	aE = ap
	goto n
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	fH = m.G26
	if C == fH {
		goto ac
	}
	fI = m.G14
	if C == fI {
		goto ac
	}
	fJ = m.G5
	if C != fJ {
		goto bn
	}
ac:
	fK = m.G26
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
	fN = m.G11
	if c6 == fN {
		goto bt
	}
	fO = m.G13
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
	fS = m.G11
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
	fX = m.G9
	fY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[29])))
	if do == fX {
		goto bA
	}
	fZ = m.G10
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
	f3 = m.G21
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
	fU = m.G15
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = Fn2615(m, dh, fV)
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
	f6 = m.G21
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetObject(m, f7, Z)
	a = m.M
	goto j
bD:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ds = Fn2716(m, t, ga)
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
	gf = m.G26
	if E == gf {
		goto am
	}
	gg = m.G14
	if E == gg {
		goto am
	}
	gh = m.G5
	if E != gh {
		goto bI
	}
am:
	gi = m.G26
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
	ee = 107899
	goto at
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 68356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 29282
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aA+107279, b)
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
	Fn3061(m, eJ+68344, 230, eJ+1860)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 68356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 29282
	hq = m.G16
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, aP+107279, b+32)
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
	Fn3045(m, l)
	a = m.M
	Fn3045(m, n)
	a = m.M
	Fn3045(m, i)
	a = m.M
	Fn3045(m, k)
	a = m.M
	Fn3045(m, j)
	a = m.M
	Fn3045(m, o)
	a = m.M
	Fn3045(m, q)
	a = m.M
	Fn3045(m, r)
	a = m.M
	eA = m.G1
	Fn3061(m, eA+68344, p, eA+1860)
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
	eU = Fn3150(m, l3, bG, b+64, b+56, l2, az, eT+68356)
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
	eP = Fn3150(m, l3, bG, b+64, b+56, l2, az, eO+68356)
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
	D = Fn3182(m, L, 6, bc)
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
		fu = Fn3187(m, s, D)
		a = m.M
		E = fu
		goto B
	}
aG:
	fv = Fn3188(m, s, D)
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
	fz = m.G33
	if fy == fz {
		d = aB
		goto aH
	}
	cg = Fn3161(m, aB, fx)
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
	y = Fn3182(m, L, 2, aj)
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
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	m.Env.PyErr_SetString(m, hp, hn+78107)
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
	z = Fn3182(m, L, 1, aE)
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
	fC = m.G27
	if fB == fC {
		O = aC
		goto m
	}
	co = Fn3189(m, aC)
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
	gs = m.G27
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
	gA = m.G25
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
	gw = m.G27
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
	gL = m.G33
	if gK == gL {
		c = aF
		goto ba
	}
	dc = Fn3161(m, aF, gJ)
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
	u = Fn3182(m, L, an, an)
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
		gG = Fn3187(m, f, A)
		a = m.M
		F = gG
		goto N
	}
bc:
	gH = Fn3188(m, f, A)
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
	x = Fn3182(m, L, 5, 0)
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
	v = Fn3182(m, L, 3, dp)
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
	gO = m.G27
	if gN == gO {
		P = aG
		goto r
	}
	dj = Fn3189(m, aG)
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
	w = Fn3182(m, L, 4, 0)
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
	gU = m.G27
	if gT == gU {
		Q = aH
		goto t
	}
	du = Fn3189(m, aH)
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
	g0 = m.G27
	if gZ == g0 {
		R = aI
		goto p
	}
	dJ = Fn3189(m, aI)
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
	g6 = m.G27
	if g5 == g6 {
		S = aJ
		goto o
	}
	dV = Fn3189(m, aJ)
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
	hd = m.G33
	if hc == hd {
		G = aK
		goto Z
	}
	d2 = Fn3161(m, aK, hb)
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
	ec = Fn3162(m, b+64, 15, hf+hg+hh+hi+hj+hk+hl+hm+8, d5<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d5)>>(uint(J)%32))&K|(d4<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d4)>>(uint(J)%32))&K)|(d6<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d6)>>(uint(J)%32))&K)|(d7<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d7)>>(uint(J)%32))&K)|(d8<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d8)>>(uint(J)%32))&K)|(d9<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(d9)>>(uint(J)%32))&K)|(ea<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(ea)>>(uint(J)%32))&K)|(eb<<(uint(H)%32)>>(uint(I)%32)+int32(uint32(eb)>>(uint(J)%32))&K))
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
func Fn3710(m *base.Module, l0 int32) int32 {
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
	Fn3724(m, ca+17937, d, ca+1218)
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
	m.Env.PyErr_SetString(m, fh, ff+101526)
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
	ch = m.Env.PyImport_AddModuleRef(m, cg+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[60]))) = ch
	if ch == 0 {
		c = bn
		d = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+69297)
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
	fk = m.Env.PyObject_SetAttrString(m, fi, bo+89047, fj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq + 17942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq + 58501
	cm = b + 48
	fm = m.Env.PyOS_snprintf(m, cm, int32(200), bq+80033, b+cl)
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
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+107899, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[63]))) = cs
	if cs == 0 {
		c = cq
		d = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+107899, ct)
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
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+285344+bt))))
	T = cx
	aJ = fq | 65280
	C = bt + 1
at:
	if aJ&1 == 0 {
		goto au
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+285344+C))))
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
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+285120+aN))))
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
	cA = ft + 285344 + C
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
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+285344+C+2))))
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
	m.Env.PyErr_SetString(m, hu, hs+78537)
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
	*(*int32)(unsafe.Add(a, uint32(fz+943492+aN+92))) = aP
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB+943492+bD)))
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
	fE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	cM = 1
	ak = m.Env.PyTuple_Pack(m, cM, b)
	a = m.M
	if ak == 0 {
		goto aF
	}
	cN = m.G1
	cO = Fn3711(m, 0, cN+761104, ak)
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
	fQ = m.Env.PyDict_GetItemString(m, bF, fP+17942)
	a = m.M
	if fQ != 0 {
		goto aK
	}
	cS = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	fS = m.Env.PyDict_SetItemString(m, bF, cS+17942, fR)
	a = m.M
	if fS < 0 {
		goto d
	}
aK:
	y = m.G1
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72]))) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73]))) = y + 943792
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74]))) = y + 943756
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75]))) = y + 943732
	fT = Fn3712(m)
	a = m.M
	if fT < 0 {
		goto d
	}
	fU = Fn3713(m)
	a = m.M
	if fU < 0 {
		goto d
	}
	fV = Fn3714(m)
	a = m.M
	if fV < 0 {
		goto d
	}
	cT = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	cU = 1
	fX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[77])))
	D = Fn3715(m, fX, b+48, cU)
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
	U = Fn3716(m, D, cW)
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
	E = Fn3715(m, f3, b+48, bH)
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
	V = Fn3716(m, E, c4)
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
	i = Fn3715(m, ga, b+48, da)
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
	W = Fn3716(m, i, de)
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
	X = Fn3716(m, i, dd)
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
	Y = Fn3716(m, i, dc)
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
	Z = Fn3716(m, i, db)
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
	F = Fn3715(m, gp, b+48, bI)
	a = m.M
	if F == 0 {
		c = bI
		d = 5
		goto a
	}
	du = 5
	gq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[85])))
	aa = Fn3716(m, F, dv)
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
	ab = Fn3717(m, gv)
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
	e = Fn3718(m, f)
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
	gy = m.G14
	gz = m.Env.PyDict_SetItem(m, g, gx, gy)
	a = m.M
	if gz < bK {
		goto P
	}
	j = Fn3719(m, e, g)
	a = m.M
	if j == 0 {
		goto P
	}
	bL = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[88])))
	gA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[89])))
	gB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[90])))
	h = Fn3720(m, j, e, dH, dH, g, gA, gB)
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
	gD = m.Env.PyDict_SetItemString(m, h, gC+89379, f)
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
	gO = m.G9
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
	l = Fn3721(m, j, gT, e, h, g)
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
	A = Fn3717(m, gW)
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
	ad = Fn3717(m, gY)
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
	gZ = m.G26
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
	ao = Fn3722(m, A, b+52, -2147483647, d4)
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
	ae = Fn3722(m, ao, b+52, -2147483647, bP)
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
	af = Fn3717(m, g5)
	a = m.M
	if af == 0 {
		c = bQ
		d = 23
		goto a
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[88])))
	ap = Fn3717(m, g7)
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
	ag = Fn3722(m, af, b+52, -2147483647, ep)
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
	B = Fn3723(m, hh, hi, hj, hk)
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
	m.Env.PyErr_SetString(m, hC, hA+17937)
	a = m.M
	goto c
ao:
	fc = 0
	goto ap
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, dK, b, d, dL, dM, a3, dN, dO, dP, dQ, a4, au, dR, a5, dS int32
	var dT, j, dU, dV, dW, dX, a6, a7, a8, a9, dY, ba, av, dZ, bb, d0 int32
	var d1, H, d2, d3, d4, d5, bc, bd, aw, be, d6, d7, bf, d8, d9, ea int32
	var f, eb, V, ec, ed, ax, ee, ef, eg, bg, v, eh, ei, ej, ek, el int32
	var ay, bh, bi, em, W, bj, bk, bl, en, eo, R, ep, eq, I, bm, bn int32
	var bo, bp, bq, az, br, er, i, es, bs, aA, et, bt, eu, ev, n, aB int32
	var bu, aj, J, ew, ex, ey, bv, ez, eA, eB, E, bw, bx, by, eC, bz int32
	var eD, bA, eE, eF, F, bB, bC, eG, eH, aC, aD, bD, bE, bF, bG, K int32
	var bH, X, bI, eI, eJ, eK, eL, L, bJ, Y, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, aE, bW, bX, bY, bZ, eM, aF, b0, eN, eO int32
	var b1, eP, eQ, eR, e, eS, Z, eT, eU, aG, eV, eW, eX, eY, b2, b3 int32
	var w, eZ, e0, e1, e2, e3, aH, b4, b5, b6, e4, aa, e5, e6, aI, e7 int32
	var e8, e9, b7, x, fa, fb, fc, fd, fe, aJ, b8, b9, ff, ab, ca, cb int32
	var cc, cd, fg, fh, fi, ce, fj, cf, aK, fk, cg, fl, fm, k, ch, ci int32
	var cj, fn, fo, o, ck, aL, cl, cm, cn, fp, fq, fr, fs, co, cp, cq int32
	var cr, N, ft, fu, fv, cs, fw, ct, cu, ak, aM, fx, fy, fz, cv, cw int32
	var fA, fB, y, cx, cy, aN, cz, fC, fD, fE, ac, cA, cB, cC, cD, cE int32
	var aO, cF, cG, cH, cI, fF, fG, cJ, aP, fH, cK, fI, fJ, S, cL, cM int32
	var fK, al, cN, cO, fL, fM, O, fN, cP, aQ, fO, cQ, fP, fQ, cR, cS int32
	var cT, fR, fS, fT, fU, fV, l, cU, P, fW, fX, fY, cV, cW, am, fZ int32
	var f0, f1, G, cX, cY, cZ, f2, c0, f3, c1, f4, f5, p, c2, c3, f6 int32
	var f7, z, f8, c4, aR, f9, c5, ga, gb, T, an, ao, ap, aq, ar, aS int32
	var c6, c7, gc, gd, aT, aU, c8, c9, da, db, dc, aV, ad, dd, U, de int32
	var df, dg, dh, ge, gf, Q, di, gg, gh, ae, dj, dk, dl, dm, dn, do int32
	var aW, aX, aY, aZ, dp, dq, dr, ds, dt, a0, du, dv, dw, dx, gi, af int32
	var ag, ah, ai, as, at, a1, q, r, s, t, u, dy, dz, A, B, C int32
	var D, dA, dB, dC, dD, dE, dF, g, h, dG, dH, c, gj, dI, gk, dJ int32
	var gl, gm int64
	a2 = 0
	dK = m.G0
	b = dK - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dL {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	default:
		dJ = a2
	}
ap:
	m.G0 = b + 32
	return dJ
g:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dJ = gk
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	goto g
a:
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gj == 0 {
		goto c
	}
	dI = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, dI+95387, c, dI+1634)
	a = m.M
	goto c
b:
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		c = h
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
e:
	if C == 0 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if D == 0 {
		c = B
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dE {
		c = B
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF
	if dF != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	goto a
d:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		A = r
		B = s
		C = t
		D = u
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		A = r
		B = s
		C = t
		D = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	A = r
	B = s
	C = t
	D = u
	goto e
v:
	a1 = 0
	if i == a1 {
		A = as
		B = at
		C = n
		D = a1
		goto e
	}
	q = i
	r = as
	s = at
	t = n
	u = a1
	goto d
f:
	q = af
	r = 0
	s = ag
	t = ah
	u = ai
	goto d
h:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < dx {
		goto c
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = dx + 1
	goto c
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gd = m.G32
	if gc == gd {
		goto ar
	}
	dc = b + 4
	aV = 0
	ad = z
	dd = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	U = Fn3796(m, ad, dc, dd)
	a = m.M
	Fn3769(m, aV)
	a = m.M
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
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if U != 0 {
		goto at
	}
	af = l
	ag = 1236
	ah = 0
	ai = p
	goto f
A:
	aS = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		q = an
		r = aS
		s = ao
		t = ap
		u = aq
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c7
	if c7 != 0 {
		q = an
		r = aS
		s = ao
		t = ap
		u = aq
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	q = an
	r = aS
	s = ao
	t = ap
	u = aq
	goto d
au:
	fG = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[109])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cK == 0 {
		goto av
	}
	fI = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, aP, cJ)
	a = m.M
	S = fI
aw:
	if S != 0 {
		goto ax
	}
	c = 1228
	goto a
ay:
	Fn3832(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto g
i:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		goto c
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = cI + 1
	goto c
w:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N != 0 {
		goto az
	}
	ft = m.G1
	fu = m.G6
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+53379)
	a = m.M
	c = 1226
	goto a
j:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[110])))
	ce = m.Env.PySequence_Contains(m, fh, fi)
	a = m.M
	if 0 <= ce {
		goto aA
	}
	c = 1223
	goto a
k:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto j
B:
	if b6 == 0 {
		goto k
	}
	e4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[111])))
	e5 = m.G5
	if aa != e5 {
		goto aB
	}
	e6 = m.G5
	if e != e6 {
		goto l
	}
	ab = 0
m:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if ab != 0 {
		goto w
	}
	goto j
n:
	b3 = 1222
	w = m.Env.PyObject_RichCompare(m, e, Z, int32(3))
	a = m.M
	if w == 0 {
		g = e
		h = b3
		goto b
	}
	eZ = m.G26
	if w == eZ {
		goto D
	}
	e0 = m.G14
	if w == e0 {
		goto D
	}
	e1 = m.G5
	if w != e1 {
		goto aC
	}
D:
	e2 = m.G26
	aH = base.B2i32(w == e2)
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if aH < 0 {
		g = e
		h = b3
		goto b
	}
	b6 = aH
	goto B
aE:
	b2 = 1213
	if X != 0 {
		an = K
		ao = b2
		ap = n
		aq = F
		ar = X
		goto A
	}
	af = K
	ag = b2
	ah = n
	ai = F
	goto f
aF:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eN = m.G9
	eO = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[108])))
	if b0 == eN {
		goto aG
	}
	eP = m.G10
	if b0 != eP {
		goto aH
	}
aG:
	eQ = Fn4005(m, aF, b1)
	a = m.M
	e = eQ
aI:
	if e != 0 {
		goto aJ
	}
	c = 1222
	goto a
aK:
	Fn3832(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
o:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		goto c
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bZ + 1
	goto c
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if a7 == 0 {
		goto p
	}
	dY = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[107])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bb == 0 {
		goto aL
	}
	d0 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, av, ba)
	a = m.M
	H = d0
aM:
	if H != 0 {
		goto aN
	}
	c = 1209
	goto a
ao:
	if l2 != 0 {
		goto h
	}
	c = 1231
	goto a
an:
	if l2 != 0 {
		goto i
	}
	c = 1226
	goto a
am:
	if l2 != 0 {
		goto o
	}
	c = 1213
	goto a
al:
	dM = m.G5
	if l2 == dM {
		goto aO
	}
	a3 = 1207
	if l2 == 0 {
		c = a3
		goto a
	}
	dN = m.G1
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+68829)
	a = m.M
	c = a3
	goto a
aO:
	dQ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[107])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if a5 == 0 {
		goto aP
	}
	dS = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, au, a4)
	a = m.M
	j = dS
aQ:
	if j != 0 {
		goto aR
	}
	c = 1208
	goto a
aP:
	dT = m.Env.PyObject_GetAttr(m, au, a4)
	a = m.M
	j = dT
	goto aQ
aR:
	dU = m.G26
	if j == dU {
		goto H
	}
	dV = m.G14
	if j == dV {
		goto H
	}
	dW = m.G5
	if j != dW {
		goto aS
	}
H:
	dX = m.G26
	a7 = base.B2i32(j == dX)
	goto F
aS:
	a6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto F
	}
	g = j
	h = 1208
	goto b
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d6 = m.G9
	d7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[108])))
	if be == d6 {
		goto aT
	}
	d8 = m.G10
	if be != d8 {
		goto aU
	}
aT:
	d9 = Fn4005(m, aw, bf)
	a = m.M
	f = d9
aV:
	if f != 0 {
		goto aW
	}
	c = 1210
	goto a
aL:
	d1 = m.Env.PyObject_GetAttr(m, av, ba)
	a = m.M
	H = d1
	goto aM
aN:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[107])))
	d5 = m.Env.PyObject_SetItem(m, d3, d4, H)
	a = m.M
	if !(0 <= d5) {
		g = H
		h = 1209
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto p
aU:
	ea = m.Env.PyObject_GetItem(m, aw, bf)
	a = m.M
	f = ea
	goto aV
aW:
	eb = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[112])))
	ec = m.G5
	if V != ec {
		goto aX
	}
	ed = m.G5
	if f != ed {
		goto q
	}
	W = 1
r:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if W == 0 {
		goto aF
	}
	bl = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[113])))
	R = Fn3789(m, eo, b, 1)
	a = m.M
	if R != 0 {
		goto aY
	}
	c = 1211
	goto a
aZ:
	em = m.Env.PyUnicode_Equal(m, f, V)
	a = m.M
	W = base.B2i32(em != 0)
	goto r
q:
	bg = 1210
	v = m.Env.PyObject_RichCompare(m, f, V, int32(2))
	a = m.M
	if v == 0 {
		g = f
		h = bg
		goto b
	}
	eh = m.G26
	if v == eh {
		goto J
	}
	ei = m.G14
	if v == ei {
		goto J
	}
	ej = m.G5
	if v != ej {
		goto a0
	}
J:
	ek = m.G26
	ay = base.B2i32(v == ek)
a1:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if ay < 0 {
		g = f
		h = bg
		goto b
	}
	W = ay
	goto r
aX:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ee = m.G25
	if ax == ee {
		goto q
	}
	ef = m.G27
	if ax != ef {
		goto a2
	}
	if f != V {
		goto q
	}
	W = 1
	goto r
a2:
	eg = m.G33
	if ax != eg {
		goto q
	}
	if f != V {
		goto aZ
	}
	W = 1
	goto r
a0:
	el = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ay = el
	goto a1
aY:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[112])))
	I = Fn3790(m, R, eq)
	a = m.M
	if I == 0 {
		g = R
		h = 1211
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bm + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		i = az
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br + 1
	er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = er
a4:
	es = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[114])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	et = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bt == 0 {
		goto a5
	}
	eu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, aA, bs)
	a = m.M
	n = eu
a6:
	aB = 0
	if n != 0 {
		goto a7
	}
	bu = 1214
	aj = 0
	if i != 0 {
		q = i
		r = aB
		s = bu
		t = aj
		u = aj
		goto d
	}
	A = aB
	B = bu
	C = aj
	D = aj
	goto e
a5:
	ev = m.Env.PyObject_GetAttr(m, aA, bs)
	a = m.M
	n = ev
	goto a6
a7:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		ew = m.G1
		ex = m.G6
		ey = *(*int32)(unsafe.Add(a, uint32(ex)))
		m.Env.PyErr_SetString(m, ey, ew+53379)
		a = m.M
		as = aB
		at = 1215
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bv + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	E = Fn3796(m, eB, b+4, -2147483646)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	by = 1215
	if E == 0 {
		as = 0
		at = by
		goto v
	}
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[116])))
	eD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto a9
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, E, bz)
	a = m.M
	F = eE
ba:
	if F == 0 {
		as = E
		at = by
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	eG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eH = m.G32
	if eG == eH {
		goto bb
	}
	K = i
	bH = b | 4
	X = 0
	bI = -2147483648
bc:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK
	eL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[117])))
	if L == 0 {
		goto aE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ + 1
bd:
	Y = m.Env.PyObject_Vectorcall(m, K, bH, bI, L)
	a = m.M
	Fn3769(m, X)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	bS = 1213
	if Y == 0 {
		c = bS
		goto a
	}
	bT = Fn4006(m, l0, Y, b+28)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	if bT == 1 {
		goto aK
	}
	if bT != 0 {
		c = bS
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto o
a9:
	eF = m.Env.PyObject_GetAttr(m, E, bz)
	a = m.M
	F = eF
	goto ba
bb:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
be:
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bE + 1
bf:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	K = aC
	bH = b
	X = aD
	bI = 1
	goto bc
aH:
	eR = m.Env.PyObject_GetItem(m, aF, b1)
	a = m.M
	e = eR
	goto aI
aJ:
	eS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[118])))
	eT = m.G5
	if Z != eT {
		goto bg
	}
	eU = m.G5
	if e != eU {
		goto n
	}
	goto k
bg:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eV = m.G25
	if aG == eV {
		goto n
	}
	eW = m.G27
	if aG != eW {
		goto bh
	}
	if e == Z {
		goto k
	}
	goto n
bh:
	eX = m.G33
	if aG != eX {
		goto n
	}
	if e == Z {
		goto k
	}
	eY = m.Env.PyUnicode_Equal(m, e, Z)
	a = m.M
	b6 = base.B2i32(eY == 0)
	goto B
aC:
	e3 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aH = e3
	goto aD
bi:
	ff = m.Env.PyUnicode_Equal(m, e, aa)
	a = m.M
	ab = base.B2i32(ff == 0)
	goto m
l:
	b7 = 1222
	x = m.Env.PyObject_RichCompare(m, e, aa, int32(3))
	a = m.M
	if x == 0 {
		g = e
		h = b7
		goto b
	}
	fa = m.G26
	if x == fa {
		goto V
	}
	fb = m.G14
	if x == fb {
		goto V
	}
	fc = m.G5
	if x != fc {
		goto bj
	}
V:
	fd = m.G26
	aJ = base.B2i32(x == fd)
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	if aJ < 0 {
		g = e
		h = b7
		goto b
	}
	ab = aJ
	goto m
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G25
	if aI == e7 {
		goto l
	}
	e8 = m.G27
	if aI != e8 {
		goto bl
	}
	if e != aa {
		goto l
	}
	ab = 0
	goto m
bl:
	e9 = m.G33
	if aI != e9 {
		goto l
	}
	if e != aa {
		goto bi
	}
	ab = 0
	goto m
bj:
	fe = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aJ = fe
	goto bk
aA:
	if ce == 1 {
		goto w
	}
	fj = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[119])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cg == 0 {
		goto bm
	}
	fl = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, aK, cf)
	a = m.M
	k = fl
bn:
	ch = 1224
	if k == 0 {
		c = ch
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ci + 1
bo:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	o = m.Env.PyObject_VectorcallMethod(m, fo, b, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto x
	}
	aL = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		cm = aL
		goto bp
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl
bp:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if o == 0 {
		c = ch
		goto a
	}
	fp = m.G26
	if o == fp {
		goto X
	}
	fq = m.G14
	if o == fq {
		goto X
	}
	fr = m.G5
	if o != fr {
		goto bq
	}
X:
	fs = m.G26
	cp = base.B2i32(o == fs)
br:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto Y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if cp != 0 {
		goto au
	}
	goto w
bm:
	fm = m.Env.PyObject_GetAttr(m, aK, cf)
	a = m.M
	k = fm
	goto bn
bq:
	co = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= co {
		cp = co
		goto br
	}
	g = o
	h = 1224
	goto b
az:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cs + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	ct = b + 4
	cu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[115])))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[121])))
	if aM != fx {
		goto bt
	}
	cv = 24
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(ak+cv)))
	if cw == 0 {
		goto Z
	}
	fA = m.T0[cw].(func(*base.Module, int32, int32, int32, int32) int32)(m, ak, ct, -2147483646, 0)
	a = m.M
	y = fA
bv:
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	aN = 1226
	if y == 0 {
		c = aN
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cz + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	gl = *(*int64)(unsafe.Add(a, uint32(d)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(gl, int64(32))
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[116])))
	ac = m.Env.PyObject_VectorcallMethod(m, fE, b, int32(-2147483644), int32(0))
	a = m.M
	Fn3769(m, y)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto ab
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	if ac == 0 {
		c = aN
		goto a
	}
	cC = Fn4006(m, l0, ac, b+28)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	if cC == 1 {
		goto ay
	}
	if cC != 0 {
		c = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto i
Z:
	fB = m.Env.PyObject_VectorcallDict(m, ak, ct, int32(-2147483646), int32(0))
	a = m.M
	y = fB
	goto bv
bt:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+85)))
	if fy&8 == 0 {
		goto Z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	cv = fz
	goto bu
av:
	fJ = m.Env.PyObject_GetAttr(m, aP, cJ)
	a = m.M
	S = fJ
	goto aw
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	fK = m.G5
	if S != fK {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cN + 1
bx:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[122])))
	O = m.Env.PyObject_VectorcallMethod(m, fM, b, int32(-2147483647), cO)
	a = m.M
	Fn3769(m, al)
	a = m.M
	if O != 0 {
		goto by
	}
	c = 1229
	goto a
s:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[123])))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fV = m.Env.PyObject_SetItem(m, fS, fT, fU)
	a = m.M
	if 0 <= fV {
		goto bz
	}
	c = 1230
	goto a
by:
	fN = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[109])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if cQ == 0 {
		goto bA
	}
	fP = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, aQ, cP, O)
	a = m.M
	cR = fP
bB:
	if 0 <= cR {
		goto bC
	}
	g = O
	h = 1229
	goto b
bA:
	fQ = m.Env.PyObject_SetAttr(m, aQ, cP, O)
	a = m.M
	cR = fQ
	goto bB
bC:
	cS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto s
bz:
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cU + 1
bD:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == 0 {
		fW = m.G1
		fX = m.G6
		fY = *(*int32)(unsafe.Add(a, uint32(fX)))
		m.Env.PyErr_SetString(m, fY, fW+53379)
		a = m.M
		cV = 0
		af = l
		ag = 1232
		ah = cV
		ai = cV
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cW + 1
bE:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	G = Fn3796(m, f1, b+4, -2147483646)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto ae
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cZ = 1232
	if G == 0 {
		af = l
		ag = cZ
		ah = am
		ai = 0
		goto f
	}
	f2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[116])))
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if c1 == 0 {
		goto bF
	}
	f4 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, G, c0)
	a = m.M
	p = f4
bG:
	if p != 0 {
		goto bH
	}
	q = l
	r = G
	s = cZ
	t = am
	u = 0
	goto d
bF:
	f5 = m.Env.PyObject_GetAttr(m, G, c0)
	a = m.M
	p = f5
	goto bG
bH:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[124])))
	z = Fn3791(m, f7)
	a = m.M
	if z == 0 {
		af = l
		ag = 1236
		ah = am
		ai = p
		goto f
	}
	f8 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[109])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if c5 == 0 {
		goto bI
	}
	ga = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, aR, c4)
	a = m.M
	T = ga
bJ:
	if T != 0 {
		goto aq
	}
	an = l
	ao = 1236
	ap = 0
	aq = p
	ar = z
	goto A
bI:
	gb = m.Env.PyObject_GetAttr(m, aR, c4)
	a = m.M
	T = gb
	goto bJ
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c8 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c8 + 1
bK:
	c9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c9 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c9 + 1
bL:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	dc = b
	aV = aU
	ad = aT
	dd = 2
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	gm = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	ge = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(gm, int64(32))
	gf = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[125])))
	if Q == 0 {
		aX = l
		aY = U
		aZ = p
		goto bM
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = di + 1
bN:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[119])))
	ae = m.Env.PyObject_VectorcallMethod(m, gh, b, int32(-2147483647), Q)
	a = m.M
	Fn3769(m, l)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ai
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	dn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dn {
		goto aj
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = do
	if do != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	if ae != 0 {
		goto bO
	}
	aW = 0
	aX = aW
	aY = aW
	aZ = aW
bM:
	dp = 0
	dq = 1231
	if aX != 0 {
		q = aX
		r = aY
		s = dq
		t = dp
		u = aZ
		goto d
	}
	A = aY
	B = dq
	C = dp
	D = aZ
	goto e
bO:
	dr = Fn4006(m, l0, ae, b+28)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ak:
	if dr == 1 {
		goto bP
	}
	if dr != 0 {
		c = 1231
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	du = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < du {
		goto h
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dv
	if dv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto h
bP:
	Fn3832(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, V, a9, v, W, E, X, F, Y, ba, bb, G, Z, H, aa int32
	var w, bc, bd, be, bf, bg, ab, I, J, ac, bh, ad, ae, K, g, h int32
	var bi, bj, bk, bl, af, c, L, ag, ah, bm, bn, ai, aj, bo, N, bp int32
	var n, ak, al, bq, br, bs, am, d, bt, bu, O, P, an, ao, ap, aq int32
	var o, ar, i, as, at, j, au, av, aw, ax, ay, az, aA, bv, Q, bw int32
	var p, aB, aC, bx, by, bz, aD, e, bA, bB, R, S, aE, aF, aG, aH int32
	var q, aI, k, aJ, aK, l, aL, aM, aN, aO, aP, aQ, bC, bD, bE, T int32
	var r, aR, aS, aT, aU, bF, aV, U, aW, aX, bG, s, x, y, aY, f int32
	var z, aZ, a0, A, a1, a2, t, B, bH, bI, bJ, C, a3, a4, D, a5 int32
	var a6, a7, u int32
	var bK int64
	_, _ = be, bJ
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bK = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 49480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29282
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+107279, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	a7 = m.G1
	Fn4659(m, a7+49453, 298, a7+1823)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, B+107279, b+32)
	a = m.M
	goto b
C:
	t = g + 2
	goto a
D:
	t = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		ah = L
		goto E
	}
	ag = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = ag
E:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+87)))
	if bn&16 == 0 {
		T = ah
		r = c
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[128])))
	N = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[129])))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, N, bp)
	a = m.M
	if n == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		d = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	d = n
p:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G32
	if bt == bu {
		goto H
	}
	o = d
	ar = b + 68
	i = 0
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	at = 0
	j = Fn4655(m, o, ar, as, at)
	a = m.M
	if i == at {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[128])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[130])))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bv, Q, bw)
	a = m.M
	if p == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		e = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	e = p
s:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = m.G32
	if bA == bB {
		goto K
	}
	q = e
	aI = b + 64 | 4
	k = 0
	aJ = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aK = 0
	l = Fn4655(m, q, aI, aJ, aK)
	a = m.M
	if k == aK {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if l == bD {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	T = bE
	r = l
F:
	if T <= 1073741823 {
		goto N
	}
	f = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = f
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = f
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		u = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = f
	goto d
v:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	ac = ab
P:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh == 0 {
		t = I
		goto a
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto P
	}
	K = ad
O:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 56 + K<<2
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi == 0 {
		t = g
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 0 {
		goto R
	}
	t = g + 1
	goto a
z:
	bf = m.G1
	bg = Fn4926(m, l3, W, b+64, b+56, l2, v, bf+49480)
	a = m.M
	if bg < 0 {
		goto b
	}
	goto v
n:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ba = m.G1
	bb = Fn4926(m, l3, W, b+64, b+56, l2, v, ba+49480)
	a = m.M
	if bb < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
R:
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bk == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bl == 0 {
		goto D
	}
	af = g + 4
	if af != 2 {
		g = af
		h = h + 16
		goto Q
	}
	goto e
m:
	if 1073741823 < y {
		f = s
		goto k
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		f = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = s
	goto k
w:
	aX = m.G1
	Fn4659(m, aX+49453, aW, aX+1823)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	s = 0
	x = U
	y = bG
	goto m
h:
	U = c
	aW = 300
	goto w
j:
	U = j
	aW = 301
	goto w
N:
	aV = T + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	s = r
	x = r
	y = aV
	goto m
M:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto W
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
W:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	s = aU
	x = l
	y = bF
	goto m
G:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto X
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	am = Fn4666(m, N)
	a = m.M
	if am == 0 {
		goto h
	}
	d = am
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	o = O
	ar = b + 64
	i = P
	as = 2
	goto I
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aa
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aC, by)
	a = m.M
	if bz == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aD = Fn4666(m, Q)
	a = m.M
	if aD == 0 {
		goto j
	}
	e = aD
	goto s
K:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	q = R
	aI = b + 64
	k = S
	aJ = 4
	goto L
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ht = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 28039
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 107899
	fy = m.G16
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aI+107279, b+16)
	a = m.M
d:
	ca = m.G1
	Fn4659(m, ca+28012, 1185, ca+1823)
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
	Fn4659(m, fj+28012, bj, fj+1823)
	a = m.M
	w = 0
	o = b
	D = bk
	goto c
F:
	fC = m.G26
	if e == fC {
		goto G
	}
	fD = m.G14
	if e == fD {
		goto G
	}
	fE = m.G5
	if e != fE {
		goto aA
	}
G:
	fF = m.G26
	cc = base.B2i32(e == fF)
aB:
	if cc != 0 {
		goto aC
	}
	cd = m.G14
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		w = cd
		o = b
		D = c
		goto c
	}
	cf = m.G14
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
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
	if b0 < 1 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fw != 12 {
		goto H
	}
	b1 = m.G1
	b2 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[133]))) = b2
	ab = *(*int32)(unsafe.Add(a, uint32(b1+950452+b2<<2)+3968))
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
	fs = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bm, fr+28039)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 28039
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 107899
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aF+107279, b+48)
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
	fG = m.G11
	if cg == fG {
		goto aG
	}
	fH = m.G13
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
	fK = m.G11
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
	eU = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[134])))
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
	Fn4659(m, fg+28012, bi, fg+1823)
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
	Fn4659(m, eR+28012, l, eR+1823)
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
	p = Fn4655(m, J, aM, aL, cL)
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
	cy = m.G26
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		g = cy
		h = b
		i = c
		j = d
		goto b
	}
	cA = m.G26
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
	fM = m.G15
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = Fn4694(m, cs, fN)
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
	cC = Fn4965(m, e, cB, cB)
	a = m.M
	if cC == 0 {
		l = 1194
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cC
	cD = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[128])))
	bv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[135])))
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
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cF, fS)
	a = m.M
	if fT != 0 {
		goto aY
	}
	l = 1196
	goto a
R:
	cG = Fn4666(m, bv)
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
	fX = m.G26
	if p == fX {
		goto S
	}
	fY = m.G14
	if p == fY {
		goto S
	}
	fZ = m.G5
	if p != fZ {
		goto a1
	}
S:
	f0 = m.G26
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
	f3 = m.G16
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+72199, b)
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
	dq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[136])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[137])))
	q = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	if q == 0 {
		goto a5
	}
	cY = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[138])))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[139])))
	if cZ < 1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if f8 != 20 {
		goto W
	}
	c0 = m.G1
	c1 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[139]))) = c1
	T = *(*int32)(unsafe.Add(a, uint32(c0+950452+c1<<2)+4004))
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
	gc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[141])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[142])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	r = Fn4943(m, gc, gb+2561, gd, F, ge, gf, gg)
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
	Fn4676(m, r)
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
	gl = m.G26
	if s == gl {
		goto aa
	}
	gm = m.G14
	if s == gm {
		goto aa
	}
	gn = m.G5
	if s != gn {
		goto bf
	}
aa:
	gp = m.G26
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
	dn = m.G26
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		g = dn
		h = b
		i = c
		j = d
		goto b
	}
	dp = m.G26
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	g = dp
	h = b
	i = c
	j = d
	goto b
bc:
	bA = 0
	gj = m.G5
	gk = Fn4679(m, r, gj, b+80, bA)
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
	Fn4659(m, dc+35090, aO, dc+1823)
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[145])))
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
	gA = m.G26
	if t == gA {
		goto ad
	}
	gB = m.G14
	if t == gB {
		goto ad
	}
	gC = m.G5
	if t != gC {
		goto bk
	}
ad:
	gD = m.G26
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
	dB = m.G26
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		g = dB
		h = b
		i = c
		j = d
		goto b
	}
	dD = m.G26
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
	dE = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[136])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[128])))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[146])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[147])))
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
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dI, gL)
	a = m.M
	if gM == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dJ = Fn4666(m, bD)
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
	gR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[128])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[148])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[136])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[149])))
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
	eG = m.G14
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		g = eG
		h = b
		i = c
		j = d
		goto b
	}
	eI = m.G14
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
	gT = m.G20
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dW, gU)
	a = m.M
	if gV != 0 {
		goto bB
	}
	l = 1209
	goto a
an:
	dX = Fn4666(m, bE)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[128])))
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[150])))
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
	u = Fn4655(m, O, aR, aQ, ed)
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
	g6 = m.G20
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d7, g7)
	a = m.M
	if g8 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d8 = Fn4666(m, bH)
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
	hb = m.G26
	if u == hb {
		goto at
	}
	hc = m.G14
	if u == hc {
		goto at
	}
	hd = m.G5
	if u != hd {
		goto bI
	}
at:
	he = m.G26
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[135])))
	H = Fn4654(m, hg)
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
	v = Fn4655(m, P, aT, aS, 0)
	a = m.M
	Fn4616(m, ao)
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
	hk = m.G26
	if v == hk {
		goto aw
	}
	hl = m.G14
	if v == hl {
		goto aw
	}
	hm = m.G5
	if v != hm {
		goto bL
	}
aw:
	hn = m.G26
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
	eD = m.G26
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		g = eD
		h = b
		i = c
		j = d
		goto b
	}
	eF = m.G26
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
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[153])))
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
	ef = Fn7665(m, l3, l1+l2<<2, b+32, b+64, bB, a9, ee+9755)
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
	Fn7625(m, b6+9743, 212, b6+2777)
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
	Fn7625(m, b4+9743, 165, b4+2777)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 9755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 29282
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ar+107279, b)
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
	eA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[154])))
	be = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[155])))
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
	k = Fn7624(m, ag, cf, cg)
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
	eH = m.G11
	if cl == eH {
		goto aT
	}
	eI = m.G13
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
	eM = m.G11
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
	eR = m.G33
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[156])))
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
	Fn7625(m, dW+9743, v, dW+2777)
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
	Fn7625(m, dX+9743, a1, dX+2777)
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
	e8 = m.G33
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[157])))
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
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b9, eD)
	a = m.M
	if eE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ca = Fn7627(m, be)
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
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn7676(m, cx, eP)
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
	eS = m.G27
	if bn != eS {
		goto a8
	}
	eT = m.G27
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
	eW = m.G25
	if bn == eW {
		eX = m.G25
		eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
		eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = eZ
		goto X
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[158])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[154])))
	bp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[155])))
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
	l = Fn7624(m, aj, cY, cZ)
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
	e9 = m.G27
	if bo != e9 {
		goto bf
	}
	fa = m.G27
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
	fd = m.G25
	if bo == fd {
		fe = m.G25
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
		fg = m.T0[ff].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aG = fg
		goto ac
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[158])))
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
	fX = m.G33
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[159])))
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
	fr = m.G20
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
	cT = Fn7627(m, bp)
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
	fw = m.G11
	if c4 == fw {
		goto bn
	}
	fx = m.G13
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
	fB = m.G11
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
	fG = m.G33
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
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[160])))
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
	fD = m.G15
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = Fn7676(m, df, fE)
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
	fH = m.G27
	if bx != fH {
		goto bx
	}
	fI = m.G27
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
	fL = m.G25
	if bx == fL {
		fM = m.G25
		fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
		fO = m.T0[fN].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aO = fO
		goto am
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[158])))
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
	ge = m.G33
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[161])))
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
	fY = m.G27
	if by != fY {
		goto bC
	}
	fZ = m.G27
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
	f2 = m.G25
	if by == f2 {
		f3 = m.G25
		f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
		f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		aQ = f5
		goto aq
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[158])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[162])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[162])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[163])))
	aa = m.Env.PyUnicode_Join(m, gD, c)
	a = m.M
	if aa != 0 {
		goto bJ
	}
	a1 = 233
	a2 = d
	goto j
bA:
	gf = m.G27
	if bz != gf {
		goto bK
	}
	gg = m.G27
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
	gj = m.G25
	if bz == gj {
		gk = m.G25
		gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
		gm = m.T0[gl].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aS = gm
		goto av
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[158])))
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
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, eH, b, d, bH, bI, e, bJ, bK, bL, aT, aU, bM, bN, eI, eJ int32
	var eK, al, bO, am, aV, F, bP, bQ, an, bR, eL, eM, eN, ao, eO, eP int32
	var eQ, ap, bS, bT, eR, bU, eS, bV, eT, eU, c, X, eV, eW, eX, eY int32
	var bW, bX, bY, aq, eZ, aW, x, e0, bZ, aX, b0, aY, b1, e1, G, o int32
	var p, i, b2, e2, e3, e4, b3, b4, b5, e5, e6, e7, ar, e8, b6, e9 int32
	var b7, fa, fb, y, H, b8, b9, fc, fd, I, ca, cb, cc, cd, ce, cf int32
	var aZ, cg, a0, fe, ff, fg, ch, ci, cj, ck, fh, Y, a1, cl, cm, J int32
	var fi, fj, a2, K, Z, cn, co, cp, cq, cr, a3, cs, ct, cu, aa, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, a4, cE, as, a5, a6, cF, at, cG int32
	var fk, fl, fm, fn, cH, fo, cI, fp, fq, au, g, s, av, cJ, fr, fs int32
	var ft, fu, cK, fv, cL, fw, fx, f, L, aw, fy, fz, fA, fB, fC, fD int32
	var fE, ab, cM, cN, a7, fF, a8, cO, cP, t, a9, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, cQ, cR, cS, ax, cT, fQ, fR, fS, fT, cU, fU int32
	var cV, fV, fW, ba, ac, cW, bb, cX, fX, fY, cY, bc, cZ, fZ, N, bd int32
	var c0, c1, c2, be, c3, c4, z, c5, c6, c7, u, O, f0, c8, f1, f2 int32
	var bf, f3, f4, f5, f6, c9, bg, da, db, dc, dd, de, df, dg, P, Q int32
	var R, A, B, dh, ad, ae, di, dj, dk, ay, dl, dm, q, af, az, dn int32
	var do, v, dp, f7, C, w, f8, dq, f9, ga, gb, gc, gd, bh, dr, ds int32
	var bi, ge, dt, bj, du, gf, gg, bk, dv, bl, gh, dw, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, aA, h, bm, bn, ag, aB, gu, dx, dy int32
	var dz, dA, aC, gv, dB, dC, gw, bo, dD, bp, gx, aD, j, bq, aE, D int32
	var aF, dE, dF, gy, aG, dG, aH, aI, aJ, gz, dH, gA, dI, gB, dJ, gC int32
	var br, bs, bt, bu, dK, gD, dL, dM, gE, dN, r, dO, gF, gG, dP, dQ int32
	var gH, gI, ah, dR, dS, dT, dU, dV, gJ, gK, ai, dW, dX, S, dY, dZ int32
	var aK, k, l, n, d0, aL, d1, d2, d3, d4, d5, d6, d7, d8, d9, bv int32
	var bw, bx, by, bz, bA, bB, bC, T, bD, bE, U, bF, V, bG, aM, ea int32
	var eb, aN, ec, ed, ee, ef, aO, eg, eh, ei, ej, ek, el, em, aj, aP int32
	var ak, aQ, aR, en, eo, ep, eq, er, es, et, eu, aS, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, E int32
	_, _, _, _, _, _, _, _, _ = eN, eQ, e4, e7, fm, ft, fP, fS, gw
	W = 0
	eH = m.G0
	b = eH - 176
	m.G0 = b
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == W {
		E = W
		goto b
	}
	bH = 1
	if bH < l2 {
		goto as
	}
	bI = bH
at:
	e = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if e != 0 {
		goto au
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		E = W
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK == 0 {
		eB = W
		goto G
	}
	E = W
b:
	m.G0 = b + 176
	return E
c:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	eG = m.G1
	Fn8953(m, eG+75618, 454, eG+1770)
	a = m.M
	E = 0
	goto b
G:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = eB
	goto b
au:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	if l3 == bL {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT <= -1 {
		goto c
	}
	if aT == 0 {
		goto J
	}
	if l2 == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	bN = 0
	eI = m.G1
	eJ = Fn9114(m, l3, l1+l2<<2, b+144, d, b+132, bN, aT, eI+75663, 1)
	a = m.M
	if eJ < bN {
		goto aw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = eK
ax:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 1
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
az:
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if an != 0 {
		goto aA
	}
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 59937
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bR+68239, b+32)
	a = m.M
aB:
	X = 0
	bw = X
	bx = X
	by = X
	bz = X
	bA = 455
	bB = X
L:
	bC = bw
	T = bx
	bD = d
	bE = by
	U = bz
	bF = bA
	V = bB
	bG = e
M:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aM == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aO == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	em = m.G1
	Fn8953(m, em+75618, bF, em+1770)
	a = m.M
	aj = bC
	aP = bD
	ak = bE
	aQ = 0
	aR = bG
aC:
	en = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < en {
		goto N
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eo
	if eo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	if ak == 0 {
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < er {
		goto r
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = es
	if es != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aS == 0 {
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ev {
		goto t
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew
	if ew != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto P
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		E = aQ
		goto b
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		E = aQ
		goto b
	}
	eB = aQ
	goto G
as:
	bI = l2
	goto at
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eV = m.G26
	if c == eV {
		goto Q
	}
	eW = m.G14
	if c == eW {
		goto Q
	}
	eX = m.G5
	if c != eX {
		goto aE
	}
Q:
	eY = m.G26
	bY = base.B2i32(c == eY)
aF:
	if bY == 0 {
		goto aG
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aW = eZ
aH:
	x = *(*int32)(unsafe.Add(a, uint32(aW)))
	if x == 0 {
		goto aI
	}
	e0 = m.G5
	if x != e0 {
		goto aJ
	}
aI:
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bZ != 0 {
		aW = bZ
		goto aH
	}
	aX = 0
	G = aX
	o = aX
	p = aX
aK:
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if i != 0 {
		goto aL
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2 + 59937
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, b2+68239, b+112)
	a = m.M
	a5 = 458
	a6 = 0
R:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	q = a5
	af = a6
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	f7 = m.G19
	if dp != 0 {
		goto aM
	}
	k = v
	l = q
	n = 0
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = G
	if aL == 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto w
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	d5 = 0
	if p == d5 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d6 {
		goto x
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bw = af
	bx = d5
	by = c
	bz = k
	bA = l
	bB = n
	goto L
aA:
	eR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[164])))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bV == 0 {
		goto aN
	}
	eT = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, an, bU)
	a = m.M
	c = eT
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto aD
	}
	goto aB
aw:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 75663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 107899
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ao+107279, b)
	a = m.M
	goto c
J:
	if l2 < 1 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	am = al
	goto ax
aN:
	eU = m.Env.PyObject_GetAttr(m, an, bU)
	a = m.M
	c = eU
	goto aO
S:
	bv = 0
	bw = bv
	bx = d8
	by = c
	bz = bv
	bA = d9
	bB = bv
	goto L
aE:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aF
	}
	d8 = bW
	d9 = 456
	goto S
T:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	ay = 458
	if ad == dk {
		q = ay
		af = ae
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		q = ay
		af = ae
		goto g
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		q = ay
		af = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	q = ay
	af = ae
	goto g
V:
	ad = 0
	goto T
e:
	av = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if av != 0 {
		goto aQ
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ + 59937
	fr = m.G17
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, cJ+68239, b+64)
	a = m.M
	A = 0
	B = 466
d:
	dh = 0
	bC = g
	T = A
	bD = d
	bE = c
	U = dh
	bF = B
	V = dh
	bG = s
	goto M
aG:
	at = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if at != 0 {
		goto aR
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 59937
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, cG+68239, b+48)
	a = m.M
aS:
	d8 = 0
	d9 = 465
	goto S
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1 + 1
aU:
	e1 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	G = x
	o = aY
	p = e1
	goto aK
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		ar = i
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b4 != 0 {
		ar = b4
		goto W
	}
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5 + 59937
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, b5+68239, b+128)
	a = m.M
	goto V
W:
	e8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[165])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b7 == 0 {
		goto aV
	}
	fa = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, ar, b6)
	a = m.M
	y = fa
aW:
	if y == 0 {
		goto V
	}
	H = m.Env.PyNumber_Add(m, y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	if H == 0 {
		ad = y
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto X
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	I = m.Env.PyObject_VectorcallMethod(m, fd, b+144, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	if I != 0 {
		goto aX
	}
	a5 = 458
	a6 = ce
	goto R
aV:
	fb = m.Env.PyObject_GetAttr(m, ar, b6)
	a = m.M
	y = fb
	goto aW
aX:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		a0 = aZ
		goto aY
	}
	cg = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	a0 = cg
aY:
	fe = m.G5
	if c == fe {
		K = cf
		Z = a0
		goto y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+87)))
	if fg&1 == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = int32(uint32(ch) >> 3)
	switch ci {
	case 0:
		K = ci
		Z = a0
		goto y
	case 1:
		goto a0
	default:
	}
	fh = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	J = fh
h:
	if J == -1 {
		goto aa
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	K = J
	Z = fi
y:
	if 1073741823 < Z {
		goto ab
	}
	cn = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = co + K
	cq = 0
	if cq < cp {
		goto a1
	}
	cr = cq
a2:
	if K < 0 {
		goto a3
	}
	a3 = K
a4:
	cs = co - a3
	ct = 0
	if ct < cs {
		goto a5
	}
	cu = ct
a6:
	aa = m.Env.PyTuple_FromArray(m, e+a3<<2+16, cu)
	a = m.M
	if aa != 0 {
		goto a7
	}
	as = 459
z:
	a5 = as
	a6 = I
	goto R
a8:
	a4 = 459
	if 1073741823 < a2 {
		as = a4
		goto z
	}
	cE = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		as = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = a4
	goto z
aa:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if fj != 0 {
		goto a8
	}
	K = -1
	Z = a2
	goto y
aZ:
	Y = m.Env.PyNumber_Index(m, c)
	a = m.M
	if Y == 0 {
		goto aa
	}
	a1 = Fn9150(m, Y)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		J = a1
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		J = a1
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = a1
	goto h
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ch&2 != 0 {
		goto a9
	}
	ck = cj
ba:
	J = ck
	goto h
a9:
	ck = 0 - cj
	goto ba
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	if o == cx {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if p == 0 {
		g = I
		s = aa
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		g = I
		s = aa
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		g = I
		s = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = I
	s = aa
	goto e
a1:
	cr = cp
	goto a2
a3:
	a3 = cr
	goto a4
a5:
	cu = cs
	goto a6
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g = au
	s = e
	goto e
aR:
	fn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[165])))
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cI == 0 {
		goto bc
	}
	fp = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, at, cH)
	a = m.M
	au = fp
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	if au != 0 {
		goto bb
	}
	goto aS
bc:
	fq = m.Env.PyObject_GetAttr(m, at, cH)
	a = m.M
	au = fq
	goto bd
aQ:
	fu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[167])))
	fv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cL == 0 {
		goto be
	}
	fw = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, av, cK)
	a = m.M
	f = fw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	L = 466
	aw = 0
	if f == aw {
		A = aw
		B = L
		goto d
	}
	fy = m.G5
	if f != fy {
		goto bg
	}
	fz = m.G1
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+67955)
	a = m.M
	A = aw
	B = L
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, av, cK)
	a = m.M
	f = fx
	goto bf
bg:
	fC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fD = m.G9
	if fC != fD {
		goto bh
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if fE != 1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	t = f
i:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	fG = m.Env.PyDict_Update(m, t, d)
	a = m.M
	if -1 < fG {
		goto bj
	}
	fH = m.G4
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_ExceptionMatches(m, fI)
	a = m.M
	if fJ == 0 {
		A = a9
		B = L
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = m.G1
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, fM+59551, b+80)
	a = m.M
	A = a9
	B = L
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	fF = m.G9
	a8 = Fn8941(m, fF, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	if a8 == a7 {
		A = a7
		B = L
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	t = a8
	goto i
bi:
	ab = m.Env.PyDict_Copy(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	if ab == 0 {
		A = aw
		B = L
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cM <= 1073741823) {
		t = ab
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		t = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = ab
	goto i
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	ax = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ax != 0 {
		goto bk
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT + 59937
	fQ = m.G17
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cT+68239, b+96)
	a = m.M
	P = cS
	Q = 467
	R = 0
f:
	bC = g
	T = P
	bD = t
	bE = c
	U = 0
	bF = Q
	V = R
	bG = s
	goto M
bk:
	fT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[168])))
	fU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cV == 0 {
		goto bl
	}
	fV = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, ax, cU)
	a = m.M
	ba = fV
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	ac = 467
	cW = 0
	if ba == cW {
		goto j
	}
	bb = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	if bb == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = am
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = m.G13
	if fX != fY {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cY + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	cZ = g
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	N = m.Env.PyNumber_Add(m, fZ, cZ)
	a = m.M
	if N == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	be = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	z = m.Env.PyNumber_Add(m, N, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	if z != 0 {
		goto br
	}
	P = N
	Q = ac
	R = c2
	goto f
bl:
	fW = m.Env.PyObject_GetAttr(m, ax, cU)
	a = m.M
	ba = fW
	goto bm
j:
	P = cW
	Q = ac
	R = 0
	goto f
bo:
	bc = m.Env.PySequence_Tuple(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	if bc == 0 {
		goto j
	}
	cZ = bc
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	c7 = 0
	u = m.Env.PyDict_Copy(m, t)
	a = m.M
	if u == 0 {
		P = 0
		Q = ac
		R = c7
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c8 == 0 {
		goto bs
	}
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+14230)
	a = m.M
	if f2 != 0 {
		goto C
	}
	bf = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, O, z, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	da = bf
bu:
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	aj = g
	aP = t
	ak = c
	aQ = da
	aR = s
	goto aC
bs:
	bg = m.Env.PyObject_Call(m, O, z, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	if bg == 0 {
		P = u
		Q = ac
		R = c7
		goto f
	}
	da = bg
	goto bu
C:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c9
	P = u
	Q = ac
	R = c9
	goto f
bt:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		goto C
	}
	f4 = m.G1
	f5 = m.G24
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+53532)
	a = m.M
	goto C
aM:
	C = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f7)))
	if C == w {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if dq&67108864 == 0 {
		goto bv
	}
	f9 = Fn8960(m, C, w)
	a = m.M
	bk = f9
al:
	if bk == 0 {
		k = v
		l = q
		n = 0
		goto a
	}
D:
	dv = m.G1
	Fn8953(m, dv+75618, q, dv+1770)
	a = m.M
	Fn9165(m, aq, b+172, b+164, b+168)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G33
	if bl != gh {
		goto bw
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		h = c
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
	h = c
am:
	bm = 463
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == -1 {
		k = v
		l = bm
		n = h
		goto a
	}
	ag = b + 159
	aB = bn
bx:
	gu = m.G1
	dx = 100
	dy = base.I32_div_s(aB, dx)
	dz = aB - dy*dx
	dA = dz >> 31
	aC = dz ^ dA - dA
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(gu+494592+aC<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ag+-3))) = uint16(gv)
	dB = ag + -2
	if 198 < uint32(aB+99) {
		ag = dB
		aB = dy
		goto bx
	}
	dC = ag + -3
	gw = base.B2i32(uint32(aC) < 10)
	if uint32(aC) < 10 {
		goto by
	}
	bo = dC
bz:
	dD = b + 158 - bo
	if -1 < bn {
		aD = bo
		j = dD
		goto bA
	}
	if uint32(aC) < 10 {
		goto bB
	}
	bp = ag + -4
bC:
	gx = 45
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gx)
	aD = bp
	j = dD + 1
bA:
	if j == 1 {
		goto bD
	}
	bq = 0
	if bq < j {
		goto bE
	}
	aE = bq
bF:
	D = m.Env.PyUnicode_New(m, aE, int32(127))
	a = m.M
	if D == 0 {
		k = bq
		l = bm
		n = h
		goto a
	}
	aF = aE - j
	dE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dE&32 == 0 {
		goto bG
	}
	if dE&64 != 0 {
		goto bH
	}
	dF = 28
bI:
	aG = D + dF
bJ:
	if aF < 1 {
		goto an
	}
	if aF == 0 {
		goto an
	}
	base.MemoryFill(m, aG, int32(32), aF)
an:
	if j < 1 {
		r = D
		goto E
	}
	dG = j & 3
	if uint32(j) < 4 {
		bs = 0
		goto bK
	}
	aH = 0
bL:
	aI = aG + aF + aH
	aJ = aD + aH
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(gz)
	dH = 1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dH))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dH))) = uint8(gA)
	dI = 2
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dI))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dI))) = uint8(gB)
	dJ = 3
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI+dJ))) = uint8(gC)
	br = aH + 4
	if j&2147483644 != br {
		aH = br
		goto bL
	}
	if dG == 0 {
		r = D
		goto E
	}
	bs = br
bK:
	bt = aG + (bs + aE - j)
	bu = aD + bs
	dK = dG
bM:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(gD)
	dL = 1
	dM = dK + -1
	if dM != 0 {
		bt = bt + dL
		bu = bu + dL
		dK = dM
		goto bM
	}
	r = D
E:
	dO = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	dP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	dQ = 461
	gH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = Fn9168(m, b+144, 4, gH+gI+78, dP<<25>>31+int32(uint32(dP)>>2)&7)
	a = m.M
	if ah != 0 {
		goto bN
	}
	k = r
	l = dQ
	n = h
	goto a
bv:
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+84))
	if -1 < gb {
		goto k
	}
	if -1 < dq {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if gc&1073741824 == 0 {
		goto k
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if gd&64 == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bh == 0 {
		goto bO
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 1 <= dr {
		goto bP
	}
	k = v
	l = q
	n = 0
	goto a
k:
	gg = m.Env.PyErr_GivenExceptionMatches(m, C, w)
	a = m.M
	bk = gg
	goto al
bO:
	bj = C
bQ:
	if bj == 0 {
		goto bR
	}
	du = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if du == w {
		goto D
	}
	bj = du
	goto bQ
bP:
	ds = dr
	bi = bh + 16
bS:
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ge == w {
		goto D
	}
	dt = ds + -1
	if dt != 0 {
		ds = dt
		bi = bi + 4
		goto bS
	}
	k = v
	l = q
	n = 0
	goto a
bR:
	gf = m.G23
	bk = base.B2i32(w == gf)
	goto al
bw:
	gi = m.G27
	if bl != gi {
		goto bT
	}
	gj = m.G27
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+44))
	gl = m.T0[gk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aA = gl
ao:
	if aA != 0 {
		h = aA
		goto am
	}
	k = v
	l = 463
	n = 0
	goto a
bT:
	gm = m.G25
	if bl == gm {
		gn = m.G25
		gp = *(*int32)(unsafe.Add(a, uint32(gn)+44))
		gq = m.T0[gp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aA = gq
		goto ao
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[171])))
	gt = m.Env.PyObject_Format(m, c, gs)
	a = m.M
	aA = gt
	goto ao
by:
	bo = dB
	goto bz
bB:
	bp = dC
	goto bC
bD:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	dN = m.Env.PyUnicode_FromOrdinal(m, gE)
	a = m.M
	if dN == 0 {
		k = v
		l = bm
		n = h
		goto a
	}
	r = dN
	goto E
bE:
	aE = j
	goto bF
bG:
	gy = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aG = gy
	goto bJ
bH:
	dF = 20
	goto bI
bN:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	gJ = m.G16
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ai = Fn8941(m, gK, b+140, -2147483647)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if ai == 0 {
		aK = dV
		goto F
	}
	S = 0
	Fn8986(m, ai, S, S, S)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		aK = S
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		aK = S
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aK = S
F:
	k = 0
	l = dQ
	n = aK
	goto a
}
func Fn9908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	hk = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 11660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 29282
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ar+107279, b)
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
	Fn9793(m, fp+11650, 110, fp+3039)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 11660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 29282
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aP+107279, b+32)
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
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[175])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[176])))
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
	fK = m.G26
	if n == fK {
		goto ag
	}
	fL = m.G14
	if n == fL {
		goto ag
	}
	fM = m.G5
	if n != fM {
		goto aX
	}
ag:
	fN = m.G26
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
	fO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[175])))
	ba = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[177])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[175])))
	br = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[178])))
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
	gA = m.G26
	if p == gA {
		goto al
	}
	gB = m.G14
	if p == gB {
		goto al
	}
	gC = m.G5
	if p != gC {
		goto a2
	}
al:
	gD = m.G26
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[179])))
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
	fz = Fn9895(m, l3, bL, b+64, b+96, l2, aq, fy+11660)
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
	fu = Fn9895(m, l3, bL, b+64, b+96, l2, aq, ft+11660)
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
	Fn9793(m, e7+11650, x, e7+3039)
	a = m.M
	l = 0
	goto b
aW:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	fH = m.G20
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, b3, fI)
	a = m.M
	if fJ != 0 {
		goto bn
	}
	x = 111
	goto a
ar:
	b4 = Fn9805(m, a8)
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
	fQ = m.G20
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cc, fR)
	a = m.M
	if fS != 0 {
		goto bo
	}
	x = 111
	goto a
aw:
	cd = Fn9805(m, ba)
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[180])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[175])))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[176])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[181])))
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
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cD, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cE = Fn9805(m, be)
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
	gk = m.G23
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
	gr = m.G23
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
	gx = m.G20
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, dh, gy)
	a = m.M
	if gz != 0 {
		goto bV
	}
	x = 117
	goto a
aF:
	di = Fn9805(m, br)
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[182])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[175])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[178])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[183])))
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
	gS = m.G20
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dJ, gT)
	a = m.M
	if gU == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dK = Fn9805(m, bv)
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
	g4 = m.G23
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
	ha = m.G23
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
func Fn12117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11901(m, l0)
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
	Fn12098(m)
	a = m.M
	Fn11890(m, eq+72838, b, eq+1278)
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
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[184])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[188])))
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
	n = Fn11883(m, ah, dF, dG)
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
	dM = Fn12108(m, e, n)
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
	a6 = Fn12123(m, g4, g5)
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[189])))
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
	gH = m.G27
	gI = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[190])))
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
	c3 = Fn12122(m, gr, c2)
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
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+38944)
	a = m.M
	b = bh
	goto a
aC:
	bi = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[184])))
	aB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[185])))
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
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bk, eG)
	a = m.M
	if eH != 0 {
		goto aE
	}
	b = 223
	goto a
J:
	bl = Fn11897(m, aB)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[190])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = m.Env.PyNumber_Lshift(m, eJ, eK)
	a = m.M
	if H == 0 {
		b = 247
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = Fn12118(m, eL, H, 1)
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
	eM = m.G27
	eN = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[190])))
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
	eU = m.G25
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
	eQ = m.G27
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
	bx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[191])))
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
	bB = Fn12119(m, h, w)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[184])))
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[185])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[187])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb
	an = 225
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	W = Fn11883(m, fd, d+20, -2147483647)
	a = m.M
	if W == bQ {
		b = an
		goto a
	}
	aH = 0
	Fn11924(m, W, aH, aH, aH)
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
	e6 = m.G20
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bL, e7)
	a = m.M
	if e8 != 0 {
		goto aX
	}
	b = 224
	goto a
R:
	bM = Fn11897(m, aG)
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
	bV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[187])))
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
	bY = Fn12097(m, r, z)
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[192])))
	fo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fp = m.G33
	if fo == fp {
		l = ao
		goto a2
	}
	b5 = Fn12077(m, ao, fn)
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
	cq = Fn12121(m, b3, fB)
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
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aa = Fn11883(m, fA, d+12, -2147483647)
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
	Fn11924(m, aa, aL, aL, aL)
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
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[192])))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = m.G33
	if ft == fu {
		s = ap
		goto a6
	}
	b7 = 0
	b8 = Fn12077(m, ap, fs)
	a = m.M
	if b8 == b7 {
		Y = b7
		Z = b6
		goto V
	}
	s = b8
a6:
	b9 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[194])))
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
	X = Fn12120(m, d+16, 4, fx+fy+33, cb<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(cb)>>(uint(ce)%32))&cf|(ca<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(ca)>>(uint(ce)%32))&cf))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fD
	ar = 230
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ab = Fn11883(m, fF, d+20, -2147483647)
	a = m.M
	if ab == cr {
		b = ar
		goto a
	}
	aM = 0
	Fn11924(m, ab, aM, aM, aM)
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
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[187])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[196])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[184])))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[197])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[198])))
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
	fL = m.G27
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
	fN = m.G25
	if cx == fN {
		hi = *(*float64)(unsafe.Add(a, uint32(i)+8))
		ac = base.F64_eq(hi, float64(4))
		goto k
	}
	cy = 0
	fO = m.Env.PyObject_RichCompare(m, i, cw, int32(2))
	a = m.M
	cz = Fn12105(m, fO)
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
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[187])))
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
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cE, fT)
	a = m.M
	if fU != 0 {
		goto bm
	}
	b = 233
	goto a
aa:
	cF = Fn11897(m, aO)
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
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[199])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[184])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[200])))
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
	f0 = m.G27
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
	f2 = m.G25
	if cJ == f2 {
		hj = *(*float64)(unsafe.Add(a, uint32(j)+8))
		ad = base.F64_eq(hj, float64(6))
		goto m
	}
	cK = 0
	f3 = m.Env.PyObject_RichCompare(m, j, cI, int32(2))
	a = m.M
	cL = Fn12105(m, f3)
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb
	au = 237
	gc = m.G34
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ae = Fn11883(m, gd, d+20, -2147483647)
	a = m.M
	if ae == cS {
		b = au
		goto a
	}
	aR = 0
	Fn11924(m, ae, aR, aR, aR)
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
	f7 = m.G20
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f8)
	a = m.M
	if f9 != 0 {
		goto br
	}
	b = 235
	goto a
ac:
	cR = Fn11897(m, aQ)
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
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[202])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[202])))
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
	f = Fn12123(m, gs, gt)
	a = m.M
	if f == 0 {
		b = c4
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = m.G27
	gv = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[190])))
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
	gB = m.G25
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
	gx = m.G27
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
	gP = m.G25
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
	gL = m.G27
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
	gV = m.G20
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dz, gW)
	a = m.M
	if gX == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dA = Fn11897(m, a1)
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
	d5 = Fn11883(m, aj, d3, d4)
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
