//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p75"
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 29060
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a7+106803, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf + 29060
	io = m.G16
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, cf+106803, b+32)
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
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, bq, et, ao, br, aU, bs, aV, eu, ev, aW, ew, ex, ey, ez int32
	var ap, eA, eB, eC, aX, eD, eE, eF, aq, eG, eH, eI, bt, bu, eJ, eK int32
	var eL, eM, eN, ar, bv, bw, as, bx, by, bz, bA, p, eO, aY, eP, Y int32
	var bB, bC, eQ, eR, eS, bD, q, eT, bE, eU, bF, eV, eW, d, bG, aZ int32
	var bH, bI, bJ, eX, a0, eY, Z, bK, bL, eZ, e0, e1, bM, r, e2, bN int32
	var e3, bO, e4, e5, e, at, bP, bQ, bR, e6, a1, e7, aa, bS, bT, e8 int32
	var e9, fa, bU, s, fb, bV, fc, bW, fd, fe, n, bX, bY, ff, bZ, fg int32
	var b0, fh, fi, O, fj, fk, a2, a3, b1, b2, b3, b4, ab, b5, P, b6 int32
	var fl, fm, b7, E, b8, b9, ca, cb, cc, cd, ac, a4, ce, fn, a5, fo int32
	var ad, cf, cg, fp, fq, fr, ch, t, fs, ci, ft, cj, fu, fv, o, ck int32
	var cl, fw, cm, fx, cn, fy, fz, a6, co, fA, fB, fC, fD, a7, cp, a8 int32
	var cq, cr, Q, cs, fE, fF, a9, ba, ct, cu, cv, cw, ae, cx, R, cy int32
	var cz, bb, cA, cB, cC, cD, cE, cF, cG, S, cH, fG, fH, fI, bc, bd int32
	var cI, cJ, cK, cL, cM, T, cN, af, cO, c, cP, cQ, cR, cS, cT, cU int32
	var fJ, cV, fK, cW, fL, fM, j, fN, fO, fP, fQ, cX, cY, cZ, c0, c1 int32
	var c2, fR, be, fS, ag, c3, c4, fT, fU, fV, c5, u, fW, c6, fX, c7 int32
	var fY, fZ, f, c8, c9, da, db, f0, bf, f1, ah, dc, dd, f2, f3, f4 int32
	var de, v, f5, df, f6, dg, f7, f8, g, U, dh, di, f9, dj, ga, dk int32
	var gb, gc, bg, dl, gd, ge, gf, gg, bh, dm, bi, dn, do, V, gh, gi int32
	var gj, bj, bk, dp, dq, dr, ds, W, dt, ai, du, dv, k, dw, dx, dy int32
	var dz, dA, dB, gk, gl, dC, au, dD, gm, gn, gp, gq, av, dE, dF, dG int32
	var dH, gr, dI, gs, dJ, gt, gu, h, gv, gw, dK, aw, dL, gx, gy, gz int32
	var gA, ax, dM, dN, dO, dP, dQ, gB, F, dR, gC, gD, dS, dT, dU, dV int32
	var dW, bl, bm, bn, G, H, C, I, dX, dY, ay, az, aj, aA, aB, aC int32
	var dZ, d0, X, J, K, d1, d2, w, d3, bo, d4, d5, d6, d7, d8, d9 int32
	var aD, aE, aF, aG, ea, x, y, z, i, A, l, B, eb, ec, ed, ee int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ef, eg, L, ak, N, aR int32
	var eh, ei, ej, ek, el, bp, al, am, em, en, D, aS, eo, ep, aT, eq int32
	var er, an int32
	var gE int64
	_, _, _, _ = ez, eC, eI, eN
	es = m.G0
	b = es - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	if l3 == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 76119
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 107423
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ap+106803, b+16)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bz = m.G1
	Fn2266(m, bz+76017, 225, bz+777)
	a = m.M
	an = 0
g:
	m.G0 = b + 112
	return an
aA:
	bA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19])))
	eP = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aY, eP)
	a = m.M
	if Y == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
A:
	eT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bF == 0 {
		goto aC
	}
	eV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	d = eV
aD:
	bG = 242
	if d != 0 {
		goto aE
	}
	aZ = 0
	az = aZ
	aj = q
	aA = aZ
	aB = aZ
	aC = bG
B:
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	X = 0
	if aB == X {
		aH = az
		aI = X
		aJ = aA
		aK = X
		aL = aC
		goto D
	}
	x = az
	y = X
	z = X
	i = X
	A = aA
	l = aB
	B = aC
b:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if i == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aH = x
	aI = y
	aJ = A
	aK = z
	aL = B
D:
	if aH == 0 {
		L = aI
		ak = aJ
		N = aK
		aR = aL
		goto o
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aN
	ak = aO
	N = aP
	aR = aQ
o:
	if L == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	el = m.G1
	Fn2266(m, el+76017, aR, el+777)
	a = m.M
	bp = 0
	if ak == bp {
		D = bp
		goto h
	}
	al = bp
	am = ak
F:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		D = al
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		D = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	D = al
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT == 0 {
		an = D
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eq {
		an = D
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = er
	if er != 0 {
		an = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	an = D
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt != 0 {
		goto aA
	}
	bu = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 76119
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bu+96915, b+48)
	a = m.M
	goto c
ax:
	aX = 0
	eD = m.G1
	eE = Fn2356(m, l3, br, b+96, aX, b+88, l2, ao, eD+76119, aX)
	a = m.M
	if eE < aX {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 76119
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 107423
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+106803, b+64)
	a = m.M
	goto c
z:
	if l2 != 1 {
		goto az
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 76119
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = m.G16
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, aW+96915, b)
	a = m.M
	goto c
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = 0
	eu = m.G1
	ev = Fn2356(m, l3, br, b+96, aV, b+88, l2, ao, eu+76119, aV)
	a = m.M
	if ev < aV {
		goto c
	}
	goto G
i:
	ea = 0
	x = aD
	y = aE
	z = aF
	i = ea
	A = ea
	l = d
	B = aG
	goto b
H:
	aD = 0
	aE = d7
	aF = d8
	aG = d9
	goto i
I:
	d6 = 0
	d7 = d6
	d8 = d6
	d9 = 243
	goto H
J:
	d5 = 0
	aD = e
	aE = d5
	aF = d5
	aG = 244
	goto i
K:
	d4 = 0
	x = e
	y = d4
	z = d4
	i = E
	A = ac
	l = d
	B = 245
	goto b
s:
	x = e
	y = o
	z = bo
	i = E
	A = 0
	l = d
	B = 245
	goto b
a:
	d3 = m.G1
	Fn2266(m, d3+76017, w, d3+777)
	a = m.M
	al = 0
	am = c
	goto F
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d1 {
		w = K
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d2
	if d2 != 0 {
		w = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto a
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if cZ == 0 {
		goto j
	}
	c2 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[18])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[19])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if ag == 0 {
		goto aH
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		u = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	u = ag
N:
	fW = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[21])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c7 == 0 {
		goto aI
	}
	fY = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, u, c6)
	a = m.M
	f = fY
aJ:
	if f != 0 {
		goto aK
	}
	c8 = 0
	aM = u
	aN = c8
	aO = c
	aP = c8
	aQ = 249
	goto aF
t:
	cY = m.G1
	Fn2266(m, cY+76017, 242, cY+777)
	a = m.M
	D = 0
	goto h
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aL
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, bC, eR)
	a = m.M
	if eS == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bD = Fn2273(m, aY)
	a = m.M
	if bD == 0 {
		goto t
	}
	q = bD
	goto A
aC:
	eW = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	d = eW
	goto aD
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bJ = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a0, eY)
	a = m.M
	if Z == 0 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		r = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bK + 1
	r = Z
P:
	e2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[22])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bO == 0 {
		goto aN
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	e = e4
aO:
	if e != 0 {
		goto aP
	}
	at = 0
	x = at
	y = at
	z = at
	i = r
	A = at
	l = d
	B = 243
	goto b
aM:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aQ
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bL, e0)
	a = m.M
	if e1 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bM = Fn2273(m, a0)
	a = m.M
	if bM == 0 {
		goto I
	}
	r = bM
	goto P
aN:
	e5 = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	e = e5
	goto aO
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bR = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a1, e7)
	a = m.M
	if aa == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		s = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS + 1
	s = aa
R:
	fb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[23])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bW == 0 {
		goto aS
	}
	fd = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, s, bV)
	a = m.M
	n = fd
aT:
	if n != 0 {
		goto aU
	}
	aD = e
	aE = s
	aF = 0
	aG = 244
	goto i
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aV
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bT, e9)
	a = m.M
	if fa == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bU = Fn2273(m, a1)
	a = m.M
	if bU == 0 {
		goto J
	}
	s = bU
	goto R
aS:
	fe = m.Env.PyObject_GetAttr(m, s, bV)
	a = m.M
	n = fe
	goto aT
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[24])))
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aW
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	O = fh
aX:
	if O != 0 {
		goto aY
	}
	aD = e
	aE = 0
	aF = n
	aG = 244
	goto i
aW:
	fi = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	O = fi
	goto aX
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fk = m.G32
	if fj == fk {
		goto aZ
	}
	ab = n
	b5 = b + 100
	P = 0
	b6 = -2147483646
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	b7 = 0
	E = Fn2257(m, ab, b5, b6, b7)
	a = m.M
	if P == b7 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ac = 0
	if E != 0 {
		goto a1
	}
	a4 = 0
	x = e
	y = a4
	z = a4
	i = a4
	A = ac
	l = d
	B = 244
	goto b
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b2 + 1
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	ab = a2
	b5 = b + 96
	P = a3
	b6 = 3
	goto a0
a1:
	ce = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[19])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if ad == 0 {
		goto a4
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		t = ad
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	t = ad
W:
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[23])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cj == 0 {
		goto a5
	}
	fu = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	o = fu
a6:
	if o != 0 {
		goto a7
	}
	x = e
	y = 0
	z = t
	i = E
	A = ac
	l = d
	B = 245
	goto b
a4:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a8
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cg, fq)
	a = m.M
	if fr == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	ch = Fn2273(m, a5)
	a = m.M
	if ch == 0 {
		goto K
	}
	t = ch
	goto W
a5:
	fv = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	o = fv
	goto a6
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[26])))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if cn == 0 {
		goto a9
	}
	fy = m.G1
	fz = m.Env.Py_EnterRecursiveCall(m, fy+14034)
	a = m.M
	if fz == 0 {
		goto ba
	}
	x = e
	y = o
	z = 0
	i = E
	A = ac
	l = d
	B = 245
	goto b
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto bb
	}
	x = e
	y = 0
	z = a8
	i = E
	A = ac
	l = d
	B = 243
	goto b
a9:
	a7 = 0
	cp = m.Env.PyObject_Call(m, o, cm, a7)
	a = m.M
	if cp == a7 {
		bo = a7
		goto s
	}
	a8 = cp
	goto Y
ba:
	a6 = 0
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, o, cm, a6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		a8 = co
		goto Y
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA != 0 {
		bo = a6
		goto s
	}
	fB = m.G1
	fC = m.G24
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.Env.PyErr_SetString(m, fD, fB+53319)
	a = m.M
	bo = a6
	goto s
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = m.G32
	if fE == fF {
		goto bc
	}
	ae = e
	cx = b + 100
	R = 0
	cy = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	cz = 0
	bb = Fn2257(m, ae, cx, cy, cz)
	a = m.M
	if R == cz {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	if bb != 0 {
		goto be
	}
	cG = 0
	d7 = cG
	d8 = cG
	d9 = 243
	goto H
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bg:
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
	ae = a9
	cx = b + 96
	R = ba
	cy = 2
	goto bd
be:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		cH = 0
		az = cH
		aj = bb
		aA = cH
		aB = d
		aC = bG
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bb
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = m.G32
	if fH == fI {
		goto bh
	}
	cM = -2147483647
	T = 0
	cN = b + 100
	af = d
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	cO = 0
	c = Fn2257(m, af, cN, cM, cO)
	a = m.M
	if T == cO {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if c == 0 {
		goto t
	}
	fJ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[27])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cW == 0 {
		goto bj
	}
	fL = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, p, cV)
	a = m.M
	j = fL
bk:
	if j != 0 {
		goto bl
	}
	w = 247
	goto a
bh:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bn:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cM = 2
	T = bd
	cN = b + 96
	af = bc
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, p, cV)
	a = m.M
	j = fM
	goto bk
bl:
	fN = m.G26
	if j == fN {
		goto ag
	}
	fO = m.G14
	if j == fO {
		goto ag
	}
	fP = m.G5
	if j != fP {
		goto bo
	}
ag:
	fQ = m.G26
	cZ = base.B2i32(j == fQ)
	goto L
bo:
	cX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cX {
		cZ = cX
		goto L
	}
	J = j
	K = 247
	goto e
d:
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	ay = 0
	if H == ay {
		aH = G
		aI = ay
		aJ = c
		aK = ay
		aL = I
		goto D
	}
	az = G
	aj = H
	aA = c
	aB = ay
	aC = I
	goto B
x:
	G = 0
	H = bl
	C = bm
	I = bn
	goto d
ai:
	bl = 0
	bm = f
	bn = 249
	goto x
j:
	gr = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[27])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dJ == 0 {
		goto bp
	}
	gt = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, p, dI)
	a = m.M
	h = gt
bq:
	if h != 0 {
		goto br
	}
	w = 250
	goto a
aH:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aj
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c4, fU)
	a = m.M
	if fV != 0 {
		goto bs
	}
	w = 249
	goto a
aj:
	c5 = Fn2273(m, be)
	a = m.M
	if c5 != 0 {
		u = c5
		goto N
	}
	w = 249
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aI:
	fZ = m.Env.PyObject_GetAttr(m, u, c6)
	a = m.M
	f = fZ
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	db = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[19])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bf, f1)
	a = m.M
	if ah == 0 {
		goto bt
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		v = ah
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	v = ah
al:
	f5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[28])))
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dg == 0 {
		goto bu
	}
	f7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, v, df)
	a = m.M
	g = f7
bv:
	U = 249
	if g != 0 {
		goto bw
	}
	G = v
	H = 0
	C = f
	I = U
	goto d
bt:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dd, f3)
	a = m.M
	if f4 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	de = Fn2273(m, bf)
	a = m.M
	if de == 0 {
		goto ai
	}
	v = de
	goto al
bu:
	f8 = m.Env.PyObject_GetAttr(m, v, df)
	a = m.M
	g = f8
	goto bv
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	f9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[29])))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ga)+64))
	if dk == 0 {
		goto by
	}
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+14034)
	a = m.M
	if gc != 0 {
		bl = g
		bm = f
		bn = U
		goto x
	}
	bg = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, g, dj, bg)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		bi = dl
		goto an
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		G = bg
		H = g
		C = f
		I = U
		goto d
	}
	ge = m.G1
	gf = m.G24
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+53319)
	a = m.M
	G = bg
	H = g
	C = f
	I = U
	goto d
an:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bz
	}
	G = bi
	H = 0
	C = f
	I = U
	goto d
by:
	bh = 0
	dm = m.Env.PyObject_Call(m, g, dj, bh)
	a = m.M
	if dm == bh {
		G = bh
		H = g
		C = f
		I = U
		goto d
	}
	bi = dm
	goto an
bz:
	gh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bi
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G32
	if gi == gj {
		goto bA
	}
	W = 0
	dt = b + 100
	ai = f
	du = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	dv = 0
	k = Fn2257(m, ai, dt, du, dv)
	a = m.M
	if W == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	if k != 0 {
		goto bC
	}
	w = 249
	goto a
bA:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
bD:
	dq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dq + 1
bE:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	W = bk
	dt = b + 96
	ai = bj
	du = 2
	goto bB
bC:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = m.G11
	if gk != gl {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dC <= au {
		goto as
	}
	if au <= dC>>1 {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gm+au<<2))) = k
k:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dH
	if dH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
bF:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gq, b+96, int32(-2147483646), int32(0))
	a = m.M
	if av != 0 {
		goto bH
	}
	J = k
	K = 248
	goto e
as:
	gn = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= gn {
		goto k
	}
	J = k
	K = 248
	goto e
bH:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto k
bp:
	gu = m.Env.PyObject_GetAttr(m, p, dI)
	a = m.M
	h = gu
	goto bq
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G11
	if gv != gw {
		goto bI
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK <= aw {
		goto at
	}
	if aw <= dK>>1 {
		goto at
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+aw<<2))) = h
l:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	gB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[31])))
	if F == 0 {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dR + 1
bM:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[32])))
	dS = m.Env.PyObject_VectorcallMethod(m, gD, b+96, int32(-2147483647), F)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if dS != 0 {
		al = dS
		am = c
		goto F
	}
	w = 251
	goto a
bI:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, gA, b+96, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto bN
	}
	J = h
	K = 250
	goto e
at:
	gy = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= gy {
		goto l
	}
	J = h
	K = 250
	goto e
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bL:
	bl = 0
	bm = c
	bn = 251
	goto x
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fu, b, bQ, aq, bR, a4, bS, a5, bT, a6, bU, a7, fv, fw, a8 int32
	var bV, a9, bW, ba, bX, ar, fx, fy, fz, bb, fA, fB, bY, bZ, bc, bd int32
	var fC, be, bf, K, L, fD, fE, fF, fG, b0, fH, N, b1, z, fI, fJ int32
	var b2, c, b3, b4, b5, fK, fL, fM, T, fN, fO, b6, b7, A, b8, fP int32
	var fQ, fR, b9, ca, cb, fS, fT, cc, fU, fV, fW, f, cd, fX, ce, fY int32
	var cf, fZ, f0, O, U, f1, f2, as, cg, ch, ci, cj, ck, cl, cm, cn int32
	var f3, co, f4, cp, f5, f6, P, cq, cr, f7, e, cs, f8, f9, ga, ct int32
	var cu, gb, cv, gc, cw, gd, ge, g, bg, at, cx, gf, gg, cy, cz, cA int32
	var au, gh, cB, gi, bh, av, aw, ax, cC, ay, j, V, cD, cE, h, q int32
	var i, gj, gk, cF, gl, bi, cG, bj, cH, bk, cI, bl, cJ, cK, gm, gn int32
	var gp, bm, cL, cM, cN, cO, cP, cQ, cR, gq, gr, gs, cS, cT, d, az int32
	var cU, gt, gu, cV, cW, aA, cX, gv, cY, bn, cZ, c0, W, gw, gx, gy int32
	var gz, bo, c1, c2, gA, gB, gC, aB, c3, bp, c4, c5, c6, bq, X, Y int32
	var c7, c8, k, c9, da, db, gD, br, B, Z, dc, gE, gF, dd, de, df int32
	var dg, dh, r, s, di, dj, dk, dl, dm, gG, bs, gH, aa, dn, do, gI int32
	var gJ, gK, dp, t, gL, dq, gM, dr, gN, gO, u, bt, ds, dt, gP, gQ int32
	var bu, bv, du, dv, dw, dx, ab, dy, Q, dz, dA, l, dB, dC, dD, dE int32
	var aC, dF, dG, gR, gS, v, dH, bw, dI, dJ, dK, dL, gT, bx, gU, ac int32
	var dM, dN, gV, gW, gX, dO, w, gY, dP, gZ, dQ, g0, g1, x, dR, dS int32
	var g2, g3, by, bz, dT, dU, dV, dW, R, dX, ad, dY, dZ, S, d0, d1 int32
	var d2, d3, d4, d5, g4, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, aD, ae, af, ag, ah, ai, em, en, eo, ep, g5 int32
	var eq, er, g6, g7, g8, es, aE, aF, aG, aH, aI, aJ, aK, aj, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, aL, eC, eD, eE, eF, ak, eG, eH, eI int32
	var eJ, eK, eL, eM, bA, bB, bC, bD, bE, bF, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, aM, bG, bH, bI, aN, bJ, bK, bL, bM, bN, bO int32
	var eY, eZ, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e0, e1, C, D, E int32
	var F, G, H, I, J, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, n, o, p, fe, al, am, y, ff, fg, aX, fh, fi, aY, fj, fk int32
	var aZ, fl, fm, an, a0, g9, ha, hb, a1, fn, fo, a2, fp, fq, a3, fr int32
	var fs, ft, ao, ap int32
	var hc, hd int64
	_, _, _, _, _ = fz, gz, gC, g8, hb
	bP = 0
	fu = m.G0
	b = fu - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bQ = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hd
	if l3 == bP {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto J
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29060
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ar+106803, b+48)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto l
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fq
	if fq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 == 0 {
		goto m
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto m
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	ft = m.G1
	Fn2266(m, ft+65036, 444, ft+777)
	a = m.M
	ao = 0
	ap = b
g:
	m.G0 = ap + 144
	return ao
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0 + 65124
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0 + 29060
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, a0+106803, b+80)
	a = m.M
	goto e
aF:
	an = L + 2
	goto b
aG:
	an = L + 3
	goto b
aH:
	an = l2 + bd
	goto b
h:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b1 + 1
aI:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fH
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	b2 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fJ, b+112, int32(-2147483646), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if c != 0 {
		goto aJ
	}
	n = b2
	o = b
	p = 446
a:
	fe = m.G1
	Fn2266(m, fe+65036, p, fe+777)
	a = m.M
	al = 0
	am = n
	y = o
aK:
	if am == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ff {
		goto n
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fg
	if fg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if aX == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+132))
	if aY == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if aZ == 0 {
		ao = al
		ap = y
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fl {
		ao = al
		ap = y
		goto g
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fm
	if fm != 0 {
		ao = al
		ap = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ao = al
	ap = y
	goto g
N:
	bY = 3
	bZ = l2 & bY
	if bZ == bY {
		bf = l2
		goto aL
	}
	bc = b + 128 + l2<<2
	bd = 0
aM:
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fC == 0 {
		goto aH
	}
	be = bd + 1
	if bZ^be != 3 {
		bc = bc + 4
		bd = be
		goto aM
	}
	bf = l2 + be
aL:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 128 + bf<<2
	L = bf
aN:
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if fD == 0 {
		an = L
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fE != 0 {
		goto aO
	}
	an = L + 1
	goto b
aC:
	bb = 0
	fA = m.G1
	fB = Fn2356(m, l3, bR, b+112, bb, b+128, l2, aq, fA+65124, bb)
	a = m.M
	if fB < bb {
		goto e
	}
	goto N
J:
	if l2 != 3 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	goto h
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = 0
	fv = m.G1
	fw = Fn2356(m, l3, bR, b+112, a7, b+128, l2, aq, fv+65124, a7)
	a = m.M
	if fw < a7 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto N
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	goto K
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a4
	goto L
aO:
	fF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fF == 0 {
		goto aF
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fG == 0 {
		goto aG
	}
	b0 = L + 4
	if b0 != 3 {
		K = K + 16
		L = b0
		goto aN
	}
	goto h
aJ:
	b5 = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[36])))
	fM = m.Env.PyObject_SetItem(m, z, fL, c)
	a = m.M
	if b5 <= fM {
		goto aV
	}
	bC = b5
	bD = c
	bE = 0
	bF = 446
O:
	eN = 0
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
aW:
	eS = eN
	eT = eO
	eU = eP
	eV = eQ
	eW = eR
	eX = 0
aX:
	aM = 0
	bG = eS
	bH = aM
	bI = eT
	aN = eU
	bJ = eV
	bK = aM
	bL = eW
	bM = aM
	bN = aM
	bO = eX
aY:
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		goto P
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	if eZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	if bJ == 0 {
		C = bG
		D = bH
		E = bI
		F = bK
		G = bL
		H = bM
		I = bN
		J = bO
		goto q
	}
	aO = bG
	aP = bH
	aQ = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	aV = bN
	aW = bO
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e1
	if e1 != 0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = aO
	D = aP
	E = aQ
	F = aS
	G = aT
	H = aU
	I = aV
	J = aW
q:
	if C == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto s
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e6 {
		goto t
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	if e7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if D == 0 {
		n = E
		o = b
		p = G
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		n = E
		o = b
		p = G
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		n = E
		o = b
		p = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
	o = b
	p = G
	goto a
aV:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	if T == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G33
	if fN != fO {
		goto a0
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		A = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	A = c
Q:
	b8 = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[37])))
	fR = m.Env.PyObject_SetItem(m, z, fQ, A)
	a = m.M
	if b8 <= fR {
		goto a1
	}
	bC = c
	bD = A
	bE = b8
	bF = 447
	goto O
a0:
	b7 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b7 != 0 {
		A = b7
		goto Q
	}
	n = c
	o = b
	p = 447
	goto a
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = m.G9
	fT = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[38])))
	if cb == fS {
		goto a2
	}
	fU = m.G10
	if cb != fU {
		goto a3
	}
a2:
	fV = Fn2392(m, z, cc)
	a = m.M
	f = fV
a4:
	if f == 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
a5:
	fX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[39])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cf == 0 {
		goto a6
	}
	fZ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	O = fZ
a7:
	if O != 0 {
		goto a8
	}
	U = 0
	aO = f
	aP = U
	aQ = c
	aR = f
	aS = U
	aT = 448
	aU = U
	aV = U
	aW = U
	goto aZ
a3:
	fW = m.Env.PyObject_GetItem(m, z, cc)
	a = m.M
	f = fW
	goto a4
S:
	n = c
	o = b
	p = 448
	goto a
a6:
	f0 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	O = f0
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	as = m.Env.PyObject_VectorcallMethod(m, f2, b+112, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if as == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	f3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[41])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cp == 0 {
		goto a9
	}
	f5 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	P = f5
ba:
	if P != 0 {
		goto bb
	}
	n = c
	o = b
	p = 449
	goto a
a9:
	f6 = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	P = f6
	goto ba
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	f7 = m.G5
	e = m.Env.PyDict_New(m)
	a = m.M
	if P != f7 {
		goto bc
	}
	if e != 0 {
		goto bd
	}
	n = c
	o = b
	p = 450
	goto a
x:
	bC = c
	bD = e
	bE = bA
	bF = bB
	goto O
Y:
	if ak == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	bG = eE
	bH = eF
	bI = c
	aN = e
	bJ = eG
	bK = eH
	bL = eI
	bM = eJ
	bN = eK
	bO = j
	goto aY
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto aa
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eE = eu
	eF = ev
	ak = ex
	eG = ey
	eH = ez
	eI = eA
	eJ = eB
	eK = ew
	goto Y
z:
	aj = 0
	et = 455
	if i == aj {
		eE = aH
		eF = aj
		ak = h
		eG = aI
		eH = aJ
		eI = et
		eJ = aK
		eK = aj
		goto Y
	}
	eu = aH
	ev = aj
	ew = aj
	ex = h
	ey = aI
	ez = aJ
	eA = et
	eB = aK
	aL = i
	goto Z
i:
	aH = aE
	aI = 0
	aJ = aF
	aK = aG
	goto z
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto ac
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	g5 = Fn2359(m)
	a = m.M
	if g5 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	eq = m.G1
	if B != 0 {
		goto bf
	}
	er = 29060
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq + er
	g6 = m.G34
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eq+55889, b+32)
	a = m.M
be:
	es = 0
	aH = es
	aI = B
	aJ = 0
	aK = es
	goto z
c:
	em = 0
	eu = ae
	ev = af
	ew = ag
	ex = s
	ey = ah
	ez = em
	eA = ai
	eB = em
	aL = r
	goto Z
ad:
	aD = 0
	ae = aD
	af = aD
	ag = aD
	ah = aD
	ai = 453
	goto c
ae:
	ae = ei
	af = 0
	ag = ej
	ah = ek
	ai = el
	goto c
af:
	ei = ef
	ej = eg
	ek = 0
	el = eh
	goto ae
ag:
	ee = 0
	ei = ee
	ej = aC
	ek = ee
	el = bt
	goto ae
ah:
	ef = v
	eg = aC
	eh = 454
	goto af
d:
	ea = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < eb {
		ed = ea
		goto bh
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = eb + 1
	ed = ec
bh:
	al = ed
	am = c
	y = b
	goto aK
ai:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
bc:
	if e != 0 {
		goto bi
	}
	n = c
	o = b
	p = 453
	goto a
bd:
	cs = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[41])))
	ga = m.Env.PyObject_SetItem(m, z, f9, e)
	a = m.M
	if !(cs <= ga) {
		bA = cs
		bB = 450
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		goto ai
	}
	goto d
bi:
	gb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[41])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cw == 0 {
		goto bj
	}
	gd = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	g = gd
bk:
	bg = 455
	at = 0
	if g == at {
		bA = at
		bB = bg
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G11
	if cx == gf {
		goto bl
	}
	gg = m.G13
	if cx != gg {
		goto bm
	}
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy <= 1073741823 {
		goto bn
	}
	ay = 0
	j = g
	V = 0
A:
	cD = b + 116
	cE = 0
	h = cE
	q = ay
	i = cE
B:
	if V != 0 {
		goto bo
	}
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gk = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gj != gk {
		goto bp
	}
	if cF <= q {
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gl+q<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cG < 1073741824 {
		bk = bi
		cI = cG
		goto aj
	}
	bl = bi
ak:
	d = bl
	az = q + 1
bq:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G13
	if cU == gt {
		goto br
	}
	gu = m.G11
	if cU != gu {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != 2 {
		W = cV
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		cY = cW
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX + 1
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gv
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cZ <= 1073741823 {
		c5 = cZ
		c6 = aA
		bq = bn
		goto am
	}
	X = aA
	Y = bn
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		r = X
		s = Y
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 == 0 {
		df = d
		dg = X
		dh = Y
		goto ao
	}
	r = X
	s = Y
k:
	if i == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dm = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[18])))
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[42])))
	gH = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bs, gH)
	a = m.M
	if aa == 0 {
		goto bu
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		t = aa
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn + 1
	t = aa
ap:
	gL = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[43])))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dr == 0 {
		goto bv
	}
	gN = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, t, dq)
	a = m.M
	u = gN
bw:
	bt = 453
	if u != 0 {
		goto bx
	}
	ef = 0
	eg = t
	eh = bt
	goto af
bj:
	ge = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	g = ge
	goto bk
aq:
	if 1073741823 < bh {
		ay = av
		j = aw
		V = ax
		goto A
	}
	cC = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		ay = av
		j = aw
		V = ax
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = av
	j = aw
	V = ax
	goto A
bm:
	au = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if au != 0 {
		goto by
	}
	eN = g
	eO = c
	eP = e
	eQ = at
	eR = bg
	goto aW
bn:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	cA = 0
	bh = cz
	av = cA
	aw = g
	ax = cA
	goto aq
by:
	gh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cB == 0 {
		eS = g
		eT = c
		eU = e
		eV = at
		eW = bg
		eX = au
		goto aX
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = gi
	av = -1
	aw = au
	ax = cB
	goto aq
j:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	if i == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cR = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[41])))
	gs = m.Env.PyObject_SetItem(m, z, gr, e)
	a = m.M
	if cR <= gs {
		goto bz
	}
	bA = cR
	bB = 453
	goto x
bo:
	cJ = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cJ != 0 {
		d = cJ
		az = q
		goto bq
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto j
	}
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = Fn2288(m, cK, gn)
	a = m.M
	if gp != 0 {
		goto bA
	}
	bm = 0
	aE = bm
	aF = bm
	aG = bm
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cI + 1
	bl = bk
	goto ak
bp:
	if cF <= q {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+16+q<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		bl = bj
		goto ak
	}
	bk = bj
	cI = cH
	goto aj
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto d
	}
	goto ai
ao:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	r = dg
	s = dh
	goto k
bB:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	B = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if B != 0 {
		goto bC
	}
	en = 0
	goto ab
at:
	c9 = 0
	aE = d
	aF = c9
	aG = c9
	goto i
bs:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bB
	}
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
	X = c6
	Y = bq
	goto an
bD:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3 + 1
bE:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= c4 {
		X = aB
		Y = bp
		goto an
	}
	c5 = c4
	c6 = aB
	bq = bp
	goto am
al:
	if W < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gw = m.G1
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+106887, b)
	a = m.M
	goto at
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 2 {
		goto bD
	}
	W = c0
	goto al
bF:
	bo = 0
	if !(bo <= W) {
		aE = d
		aF = bo
		aG = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	c1 = m.G1
	if W != 0 {
		goto bG
	}
	c2 = 29060
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1 + c2
	gA = m.G34
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, c1+55889, b+16)
	a = m.M
	aE = d
	aF = bo
	aG = 0
	goto i
bG:
	c2 = 107423
	goto bH
bC:
	Z = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Z == 0 {
		en = 1
		goto ab
	}
	dc = 0
	gE = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gF = Fn2357(m, gE)
	a = m.M
	if gF < dc {
		aH = dc
		aI = B
		aJ = Z
		aK = k
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		r = B
		s = Z
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		r = B
		s = Z
		goto k
	}
	df = k
	dg = B
	dh = Z
	goto ao
bu:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bI
	}
	gI = m.G20
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, do, gJ)
	a = m.M
	if gK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dp = Fn2273(m, bs)
	a = m.M
	if dp == 0 {
		goto ad
	}
	t = dp
	goto ap
bv:
	gO = m.Env.PyObject_GetAttr(m, t, dq)
	a = m.M
	u = gO
	goto bw
bx:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	gP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gQ = m.G32
	if gP == gQ {
		goto bJ
	}
	ab = u
	dy = -2147483647
	Q = 0
	dz = cD
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	dA = 0
	l = Fn2257(m, ab, dz, dy, dA)
	a = m.M
	if Q == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	aC = 0
	if l == aC {
		goto ag
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dF + 1
bL:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	v = m.Env.PyObject_VectorcallMethod(m, gS, b+112, int32(-2147483647), dG)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dH {
		goto H
	}
	bw = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dJ = bw
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto H
	}
	dJ = dI
bM:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if v == 0 {
		goto ag
	}
	dL = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[18])))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[42])))
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bx, gU)
	a = m.M
	if ac == 0 {
		goto bN
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dM {
		w = ac
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM + 1
	w = ac
aw:
	gY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[43])))
	gZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dQ == 0 {
		goto bO
	}
	g0 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, w, dP)
	a = m.M
	x = g0
bP:
	if x != 0 {
		goto bQ
	}
	ae = v
	af = w
	ag = aC
	ah = 0
	ai = 454
	goto c
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bR:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	ab = bu
	dy = 2
	Q = bv
	dz = b + 112
	goto bK
bN:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bT
	}
	gV = m.G20
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dN, gW)
	a = m.M
	if gX == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dO = Fn2273(m, bx)
	a = m.M
	if dO == 0 {
		goto ah
	}
	w = dO
	goto aw
bO:
	g1 = m.Env.PyObject_GetAttr(m, w, dP)
	a = m.M
	x = g1
	goto bP
bQ:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g3 = m.G32
	if g2 == g3 {
		goto bU
	}
	R = 0
	dX = -2147483647
	ad = x
	dY = cD
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dZ = 0
	S = Fn2257(m, ad, dY, dX, dZ)
	a = m.M
	if R == dZ {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	d4 = 0
	if S != 0 {
		goto bW
	}
	d5 = 0
	ae = v
	af = d4
	ag = d5
	ah = d5
	ai = 454
	goto c
bU:
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dT + 1
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	R = bz
	dX = 2
	ad = by
	dY = b + 112
	goto bV
bW:
	g4 = m.Env.PyDict_SetItem(m, e, v, S)
	a = m.M
	if g4 != 0 {
		ae = v
		af = d4
		ag = 0
		ah = S
		ai = bt
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		h = s
		q = az
		i = r
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		h = s
		q = az
		i = r
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = s
	q = az
	i = r
	goto B
bf:
	er = 107423
	goto bg
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, bj, fG, bk, bl, b6, bm, b7, bn, b8, bo, b9, bp, fH, fI int32
	var ca, fJ, aO, cb, aP, cc, fK, cd, fL, ce, aQ, fM, bq, fN, br, aR int32
	var cf, cg, aS, ch, bs, bt, bu, ci, bv, cj, fO, aT, ck, bw, fP, cl int32
	var fQ, cm, az, fR, cn, co, fS, fT, fU, p, B, ac, q, g, cp, bx int32
	var cq, cr, cs, fV, by, ct, fW, fX, aA, cu, fY, C, cv, fZ, f0, l int32
	var cw, cx, cy, cz, cA, bz, cB, f1, f2, cC, cD, cE, cF, cG, aU, cH int32
	var f3, cI, f4, bA, aV, aW, aX, cJ, aY, e, aB, cK, cL, ad, ae, c int32
	var af, h, D, i, f5, f6, cM, f7, bB, cN, bC, cO, cP, bD, bE, cQ int32
	var cR, f8, f9, ga, cS, cT, cU, cV, gb, gc, ag, cW, cX, cY, cZ, c0 int32
	var c1, gd, ge, c2, c3, c4, f, E, c5, gf, gg, c6, c7, aZ, c8, gh int32
	var c9, bF, da, db, aC, gi, gj, gk, gl, dc, dd, de, gm, gn, gp, a0 int32
	var df, bG, dg, dh, di, bH, aD, aE, dj, dk, n, dl, dm, gq, bI, F int32
	var aF, gr, gs, dn, do, dp, dq, dr, d, j, ds, dt, du, dv, dw, dx int32
	var gt, gu, G, dy, dz, dA, dB, gv, gw, ah, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, gx, gy, gz, gA, dL, dM, dN, gB, dO, gC, bJ, gD, aG int32
	var dP, dQ, gE, gF, gG, dR, r, gH, gI, bK, bL, dS, dT, dU, dV, aH int32
	var ai, dW, dX, a1, dY, dZ, d0, d1, d2, d3, gJ, bM, gK, aI, d4, d5 int32
	var gL, gM, gN, d6, s, gO, d7, gP, d8, gQ, gR, o, d9, ea, eb, ec int32
	var gS, bN, gT, aJ, ed, ee, gU, gV, gW, ef, t, gX, gY, bO, bP, eg int32
	var eh, ei, ej, ek, aK, aj, el, bQ, em, en, eo, ep, ak, eq, er, gZ int32
	var g0, bR, bS, es, et, eu, ev, al, ew, ex, aL, a2, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bT, eO, eP, eQ int32
	var eR, eS, g1, eT, eU, g2, g3, g4, bU, bV, bW, bX, bY, bZ, eV, am int32
	var an, ao, ap, aq, ar, as, at, eW, eX, b0, b1, b2, b3, b4, b5, a3 int32
	var a4, a5, a6, a7, a8, a9, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, e9 int32
	var fa, W, X, Y, Z, aa, ab, fb, fc, fd, fe, v, w, x, y, z int32
	var A, ff, au, av, aw, ax, ay, fg, fh, fi, fj, fk, fl, k, u, ba int32
	var fm, fn, bb, fo, fp, bc, fq, fr, bd, fs, ft, fu, be, g5, g6, g7 int32
	var bf, fv, fw, bg, fx, fy, bh, fz, fA, bi, fB, fC, fD, aM, aN int32
	var fE, g8, g9 int64
	_, _, _, _, _, _ = fR, fU, gl, gp, g4, g7
	fF = m.G0
	b = fF - 160
	m.G0 = b
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	bj = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	g8 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g9
	if l3 == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 52172
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29060
	fR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aC
	}
	cn = az + 7696
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	if l2 < 2 {
		goto aE
	}
	co = 4
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, az+106803, b)
	a = m.M
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bh == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bi == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	fD = m.G1
	Fn2591(m, fD+52150, 796, fD+2886)
	a = m.M
	aM = b
	aN = 0
g:
	m.G0 = aM + 160
	return aN
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 52172
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 29060
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, be+106803, b+80)
	a = m.M
	goto l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cp = m.Env.PySequence_Contains(m, g, p)
	a = m.M
	if q <= cp {
		goto aG
	}
	bx = 0
	v = b
	w = q
	x = 804
	y = bx
	z = bx
	A = bx
a:
	ff = m.G1
	Fn2591(m, ff+52150, x, ff+2886)
	a = m.M
	au = v
	av = w
	aw = y
	ax = z
	ay = A
M:
	if aw == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if ax == 0 {
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	if ay == 0 {
		k = au
		u = av
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		k = au
		u = av
		goto c
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fl
	if fl != 0 {
		k = au
		u = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = au
	u = av
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if ba == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if bb == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+152))
	if bc == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bd == 0 {
		aM = k
		aN = u
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fs {
		aM = k
		aN = u
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft
	if ft != 0 {
		aM = k
		aN = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aM = k
	aN = u
	goto g
G:
	br = 0
	switch l2 + -2 {
	case 0:
		bs = br
		bt = br
		goto N
	case 1:
		cg = br
		goto O
	case 2:
		goto aH
	default:
		goto aB
	}
H:
	bp = 0
	fH = m.G1
	fI = Fn2694(m, l3, l1+l2<<2, b+112, bp, b+144, l2, bk, fH+52172, bp)
	a = m.M
	if fI < bp {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		aP = ca
		goto aI
	}
	fJ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[48])))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = aO
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc != 0 {
		aQ = cc
		goto aK
	}
	fK = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cd {
		goto aL
	}
	fL = m.G26
	*(*int32)(unsafe.Add(a, uint32(fL))) = cd + 1
aL:
	ce = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	aQ = ce
aK:
	if 1 < uint32(l2) {
		p = aP
		B = aQ
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fM == 0 {
		fu = l2
		goto L
	}
	bq = l2 + 1
	if bq == 2 {
		p = aP
		B = aQ
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+144+bq<<2)))
	if fN == 0 {
		fu = bq
		goto L
	}
	p = aP
	B = aQ
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b8 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	goto J
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	goto K
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if bs != 0 {
		bw = bs
		goto aS
	}
	fO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[48])))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	bw = aT
aS:
	if bt != 0 {
		p = bw
		B = bt
		goto b
	}
	fP = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cl {
		goto aU
	}
	fQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cl + 1
aU:
	cm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	p = bw
	B = cm
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ch {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ch + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	bs = aS
	bt = cg
	goto N
aH:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	cg = aR
	goto O
aC:
	cn = az + 8377
	goto aD
aE:
	co = 2
	goto aF
aG:
	if cp != 0 {
		goto aX
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		k = b
		u = cq
		goto c
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	k = b
	u = cs
	goto c
aX:
	fV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[49])))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		aA = by
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[49])))
	aA = fX
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[50])))
	if C != 0 {
		goto a0
	}
	cA = g
a1:
	bz = 0
	b0 = cA
	b1 = bz
	b2 = bz
	b3 = bz
	b4 = aA
a2:
	b5 = 0
	if b0 == b5 {
		goto a3
	}
	a3 = b0
	a4 = 0
	a5 = b1
	a6 = b4
	a7 = b2
	a8 = b3
	a9 = b5
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eY <= 1073741823 {
		goto a5
	}
	H = a4
	I = a5
	J = 807
	K = a6
	L = a7
	N = a8
	O = a9
d:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		goto u
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
h:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	W = P
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
u:
	if W == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if ab == 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = b
	w = q
	x = X
	y = Y
	z = Z
	A = aa
	goto a
a3:
	H = 0
	I = b1
	J = 807
	K = b4
	L = b2
	N = b3
	O = b5
	goto d
P:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	H = e2
	I = e3
	J = e4
	K = e5
	L = e6
	N = e7
	O = e8
	goto d
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G11
	if cB == f1 {
		goto a7
	}
	f2 = m.G13
	if cB != f2 {
		goto a8
	}
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if cC <= 1073741823 {
		goto a9
	}
	aY = 0
	e = l
	aB = 0
w:
	cK = b + 112 | 4
	cL = 0
	ad = cL
	ae = aY
	c = aA
	af = cL
e:
	h = ad
	D = ae
	i = af
ba:
	if aB != 0 {
		goto bb
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f5 != f6 {
		goto bc
	}
	if cM <= D {
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f7+D<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cN < 1073741824 {
		cP = cN
		bD = bB
		goto Q
	}
	bE = bB
R:
	f = bE
	E = D + 1
bd:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G13
	if c5 == gf {
		goto be
	}
	gg = m.G11
	if c5 != gg {
		goto bf
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c6 != 2 {
		aC = c6
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		c9 = c7
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c8 + 1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = gh
bg:
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bF)))
	if da <= 1073741823 {
		dh = aZ
		di = da
		bH = bF
		goto T
	}
	aD = aZ
	aE = bF
U:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		d = aD
		j = aE
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk == 0 {
		dp = aD
		dq = f
		dr = aE
		goto V
	}
	d = aD
	j = aE
j:
	if h == 0 {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dw + 1
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	G = m.Env.PyObject_VectorcallMethod(m, gu, b+112, int32(-2147483647), dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if G != 0 {
		goto bi
	}
	bT = 808
X:
	eO = 0
	eP = bT
bj:
	P = eO
	Q = e
	R = eP
	S = c
	T = d
	U = j
	V = 0
	goto h
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cv + 1
bk:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[52])))
	l = m.Env.PyObject_VectorcallMethod(m, f0, b+112, int32(-2147483647), C)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	if l != 0 {
		goto a6
	}
	cA = 0
	goto a1
k:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		H = an
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX == 0 {
		e1 = am
		e2 = an
		e3 = ao
		e4 = ap
		e5 = aq
		e6 = ar
		e7 = as
		e8 = at
		goto P
	}
	H = an
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	goto d
z:
	eV = 0
	am = bU
	an = eV
	ao = bV
	ap = bW
	aq = bX
	ar = bY
	as = bZ
	at = eV
	goto k
aa:
	if 1073741823 < bA {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	cJ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aY = aV
	e = aW
	aB = aX
	goto w
a8:
	cF = 807
	cG = 0
	aU = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aU != 0 {
		goto bl
	}
	cH = 0
	bU = l
	bV = cH
	bW = cF
	bX = aA
	bY = cG
	bZ = cH
	goto z
a9:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 0
	bA = cD
	aV = cE
	aW = l
	aX = cE
	goto aa
bl:
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	if cI == 0 {
		bU = l
		bV = aU
		bW = cF
		bX = aA
		bY = cG
		bZ = 0
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = f4
	aV = -1
	aW = aU
	aX = cI
	goto aa
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	g1 = Fn2729(m)
	a = m.M
	if g1 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eT = m.G1
	if F != 0 {
		goto bn
	}
	eU = 29060
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT + eU
	g2 = m.G34
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eT+55889, b+64)
	a = m.M
bm:
	b0 = F
	b1 = e
	b2 = h
	b3 = i
	b4 = c
	goto a2
ad:
	eN = 0
	am = eL
	an = eN
	ao = e
	ap = eM
	aq = c
	ar = d
	as = j
	at = eN
	goto k
ae:
	am = eH
	an = eI
	ao = e
	ap = eJ
	aq = c
	ar = d
	as = j
	at = eK
	goto k
A:
	bT = 810
	goto X
B:
	bT = 812
	goto X
bp:
	P = 0
	Q = e
	R = 813
	S = c
	T = d
	U = j
	V = o
	goto h
bq:
	gx = m.G26
	if c == gx {
		goto af
	}
	gy = m.G14
	if c == gy {
		goto af
	}
	gz = m.G5
	if c != gz {
		goto br
	}
af:
	gA = m.G26
	dN = base.B2i32(c == gA)
bs:
	gB = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[53])))
	if dN != 0 {
		goto bt
	}
	gC = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[54])))
	gD = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bJ, gD)
	a = m.M
	if aG == 0 {
		goto bu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		r = aG
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dP + 1
	r = aG
ag:
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gI = m.G32
	if gH == gI {
		goto bv
	}
	aH = r
	ai = 0
	dW = -2147483645
	dX = cK
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	a1 = Fn2583(m, aH, dX, dW)
	a = m.M
	if ai == 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	if a1 == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	eG = a1
bx:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = d
	ae = E
	c = eG
	af = j
	goto e
i:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, gc, b+112, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if ag != 0 {
		goto bz
	}
	v = b
	w = q
	x = 814
	y = c
	z = h
	A = i
	goto a
bb:
	cQ = m.T0[aB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cQ != 0 {
		f = cQ
		E = D
		goto bd
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto i
	}
	f8 = m.G15
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn2615(m, cR, f9)
	a = m.M
	if ga != 0 {
		goto bA
	}
	cS = 0
	P = cS
	Q = e
	R = 807
	S = c
	T = h
	U = i
	V = cS
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
	bE = bD
	goto R
bc:
	if cM <= D {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+16+D<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		bE = bC
		goto R
	}
	cP = cO
	bD = bC
	goto Q
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bz:
	cY = 0
	cZ = Fn2746(m, c, ag)
	a = m.M
	if !(cY <= cZ) {
		P = cY
		Q = ag
		R = 814
		S = c
		T = h
		U = i
		V = 0
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ak:
	if cZ == 0 {
		goto al
	}
	gd = m.Env.PyObject_DelItem(m, g, p)
	a = m.M
	if 0 <= gd {
		goto bB
	}
	v = b
	w = q
	x = 815
	y = c
	z = h
	A = i
	goto a
al:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		au = b
		av = c2
		aw = c
		ax = h
		ay = i
		goto M
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	au = b
	av = c4
	aw = c
	ax = h
	ay = i
	goto M
bB:
	ge = m.Env.PyObject_SetItem(m, g, p, c)
	a = m.M
	if 0 <= ge {
		goto al
	}
	v = b
	w = q
	x = 816
	y = c
	z = h
	A = i
	goto a
V:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	d = dp
	j = dr
	goto j
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	gq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	F = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F != 0 {
		goto bD
	}
	eQ = 0
	goto ab
an:
	bU = f
	bV = e
	bW = 807
	bX = c
	bY = h
	bZ = i
	goto z
bf:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bC
	}
	goto an
T:
	*(*int32)(unsafe.Add(a, uint32(bH))) = di + 1
	aD = dh
	aE = bH
	goto U
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df + 1
bF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= dg {
		aD = a0
		aE = bG
		goto U
	}
	dh = a0
	di = dg
	bH = bG
	goto T
S:
	if aC < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gi = m.G1
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+106887, b+32)
	a = m.M
	goto an
be:
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if db == 2 {
		goto bE
	}
	aC = db
	goto S
bG:
	dc = 0
	if aC < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dd = m.G1
	if aC == 1 {
		goto bI
	}
	de = 29060
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd + de
	gm = m.G34
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dd+55889, b+48)
	a = m.M
bH:
	am = f
	an = dc
	ao = e
	ap = 807
	aq = c
	ar = h
	as = i
	at = 0
	goto k
bI:
	de = 107423
	goto bJ
bD:
	aF = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aF == 0 {
		eQ = 1
		goto ab
	}
	gr = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gs = Fn2728(m, gr, 2)
	a = m.M
	if !(0 <= gs) {
		a3 = F
		a4 = aF
		a5 = e
		a6 = c
		a7 = h
		a8 = i
		a9 = n
		goto a4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		d = F
		j = aF
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		d = F
		j = aF
		goto j
	}
	dp = F
	dq = n
	dr = aF
	goto V
bi:
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA + 1
bK:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	ah = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dE = 808
	if ah == 0 {
		eL = G
		eM = dE
		goto ad
	}
	dF = 0
	dG = Fn2746(m, G, ah)
	a = m.M
	if dG < dF {
		eH = G
		eI = ah
		eJ = dE
		eK = dF
		goto ae
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	if dG == 0 {
		h = d
		D = E
		i = j
		goto ba
	}
	goto bq
br:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bs
	}
	eO = dL
	eP = 809
	goto bj
D:
	goto bp
bt:
	gJ = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[56])))
	gK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bM, gK)
	a = m.M
	if aI == 0 {
		goto bL
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		s = aI
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4 + 1
	s = aI
ar:
	gO = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[57])))
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d8 == 0 {
		goto bM
	}
	gQ = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, s, d7)
	a = m.M
	o = gQ
bN:
	d9 = 812
	if o == 0 {
		eL = s
		eM = d9
		goto ad
	}
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	ec = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[53])))
	bN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[54])))
	gT = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bN, gT)
	a = m.M
	if aJ == 0 {
		goto bO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ed {
		t = aJ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed + 1
	t = aJ
at:
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gY = m.G32
	if gX == gY {
		goto bP
	}
	ek = -2147483645
	aK = t
	aj = 0
	el = cK
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	bQ = Fn2583(m, aK, el, ek)
	a = m.M
	if aj == 0 {
		goto E
	}
	em = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < em {
		goto E
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = en
	if en != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto au
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	if bQ == 0 {
		goto D
	}
	ak = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto bR
	}
	eH = bQ
	eI = 0
	eJ = d9
	eK = o
	goto ae
bu:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bS
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dQ, gF)
	a = m.M
	if gG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dR = Fn2594(m, bJ)
	a = m.M
	if dR == 0 {
		goto A
	}
	r = dR
	goto ag
bv:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dS + 1
bT:
	dT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dT + 1
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	aH = bK
	ai = bL
	dW = 4
	dX = b + 112
	goto bw
bL:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bV
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, d5, gM)
	a = m.M
	if gN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d6 = Fn2594(m, bM)
	a = m.M
	if d6 == 0 {
		goto B
	}
	s = d6
	goto ar
bM:
	gR = m.Env.PyObject_GetAttr(m, s, d7)
	a = m.M
	o = gR
	goto bN
bO:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bW
	}
	gU = m.G20
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, ee, gV)
	a = m.M
	if gW == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ef = Fn2594(m, bN)
	a = m.M
	if ef == 0 {
		goto D
	}
	t = ef
	goto at
bP:
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eg + 1
bX:
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eh + 1
bY:
	ei = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ek = 4
	aK = bO
	aj = bP
	el = b + 112
	goto bQ
bR:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eq + 1
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(er))) = c
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g0 = m.G32
	if gZ == g0 {
		goto b0
	}
	al = 0
	ew = -2147483647
	ex = b + 116
	aL = o
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	a2 = Fn2583(m, aL, ex, ew)
	a = m.M
	if al == 0 {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto ay
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	if a2 == 0 {
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eG = a2
	goto bx
b0:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	al = bS
	ew = 2
	ex = b + 112
	aL = bR
	goto b1
bn:
	eU = 107423
	goto bo
a5:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eZ
	e0 = 807
	if eZ != 0 {
		H = a4
		I = a5
		J = e0
		K = a6
		L = a7
		N = a8
		O = a9
		goto d
	}
	e1 = a3
	e2 = a4
	e3 = a5
	e4 = e0
	e5 = a6
	e6 = a7
	e7 = a8
	e8 = a9
	goto P
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, eW, b, eX, aQ, aR, bE, eY, eZ, H, aA, e0, e1, e2, aB, bF int32
	var I, bG, e3, aS, e4, af, bH, aC, e5, e6, e7, bI, bJ, bK, e8, e9 int32
	var fa, bL, v, fb, fc, aT, aU, bM, bN, bO, bP, ag, bQ, O, bR, r int32
	var bS, bT, bU, bV, aD, fd, fe, ff, fg, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, fh, aV, fi, ah, b5, b6, fj, fk, fl, b7, w, fm, fn, aW int32
	var aX, b8, b9, ca, cb, P, ai, cc, cd, c, ce, cf, cg, ch, J, ci int32
	var fo, aY, fp, aj, cj, ck, cl, fq, fr, fs, aZ, ft, a0, ak, cm, cn int32
	var fu, a1, fv, al, co, cp, cq, fw, fx, fy, a2, fz, a3, am, cr, cs int32
	var fA, a4, fB, an, ct, cu, fC, fD, fE, cv, x, fF, fG, a5, a6, cw int32
	var cx, cy, cz, ao, cA, Q, cB, g, cC, cD, cE, cF, cG, fH, fI, cH int32
	var cI, cJ, cK, cL, aE, cM, cN, cO, cP, cQ, fJ, cR, fK, aF, a7, aG int32
	var aH, cS, e, aI, ap, K, y, fL, fM, cT, fN, a8, cU, a9, cV, cW int32
	var ba, bb, cX, cY, fO, fP, fQ, cZ, c0, c1, F, c2, c3, c4, fR, bc int32
	var fS, aq, c5, c6, fT, fU, fV, c7, z, fW, fX, bd, be, c8, c9, da int32
	var db, dc, ar, R, dd, s, de, df, dg, dh, fY, fZ, f0, f1, di, dj int32
	var dk, dl, dm, f2, dn, f3, do, bf, f4, dp, f5, f6, d, dq, f7, bg int32
	var f8, as, dr, ds, f9, ga, gb, dt, A, gc, gd, bh, bi, du, dv, dw int32
	var dx, dy, at, S, dz, t, dA, dB, dC, dD, ge, gf, gg, gh, dE, dF int32
	var dG, dH, dI, dJ, gi, bj, gj, au, dK, dL, gk, gl, gm, dM, B, gn int32
	var gp, bk, bl, dN, dO, dP, dQ, dR, av, T, dS, h, dT, dU, dV, dW int32
	var dX, gq, gr, dY, dZ, d0, aJ, gs, d1, gt, bm, aK, aL, aM, d2, f int32
	var aN, aw, C, L, gu, gv, d3, gw, bn, d4, bo, d5, d6, bp, bq, d7 int32
	var d8, gx, gy, gz, d9, ea, N, eb, ec, ed, ee, gA, br, gB, ax, ef int32
	var eg, gC, gD, gE, eh, D, gF, gG, bs, bt, ei, ej, ek, el, ay, em int32
	var U, en, u, eo, ep, eq, er, es, gH, gI, gJ, gK, et, eu, ev, ew int32
	var gL, ex, gM, ey, gN, ez, gO, gP, aO, eA, eB, eC, eD, bu, bv, V int32
	var G, W, X, Y, Z, eE, eF, bw, bx, by, bz, bA, aa, ab, ac, ad int32
	var ae, eG, eH, bB, bC, eI, eJ, eK, eL, i, j, k, l, eM, n, o int32
	var p, q, eN, eO, eP, eQ, eR, eS, E, aP, eT, eU, eV, az int32
	var gQ int64
	_, _ = e2, e7
	bD = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	eX = m.G1
	gQ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	if l3 == bD {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 98098
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 107423
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aC+106803, b)
	a = m.M
c:
	eV = m.G1
	Fn3396(m, eV+98075, 210, eV+2957)
	a = m.M
	az = 0
h:
	m.G0 = b + 64
	return az
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		az = E
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eT {
		az = E
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eU
	if eU != 0 {
		az = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	az = E
	goto h
b:
	if q == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		E = n
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		E = n
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	E = n
	goto d
a:
	eM = m.G1
	Fn3396(m, eM+98075, l, eM+2957)
	a = m.M
	n = 0
	o = i
	p = j
	q = k
	goto b
K:
	eL = 0
	i = eL
	j = eJ
	k = eL
	l = eK
	goto a
L:
	eJ = eI
	eK = 211
	goto K
M:
	eI = 0
	goto L
p:
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fc = m.G32
	if fb == fc {
		goto aG
	}
	ag = v
	bQ = b + 60
	O = 0
	bR = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	r = Fn3393(m, ag, bQ, bR)
	a = m.M
	if O == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	aD = 0
	if r == aD {
		eI = aD
		goto L
	}
	fd = m.G26
	if r == fd {
		goto O
	}
	fe = m.G14
	if r == fe {
		goto O
	}
	ff = m.G5
	if r != ff {
		goto aI
	}
O:
	fg = m.G26
	bY = base.B2i32(r == fg)
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bY == 0 {
		goto aK
	}
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		E = b1
		goto d
	}
	b3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	E = b3
	goto d
aL:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bK, e9)
	a = m.M
	if fa == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn3399(m, aS)
	a = m.M
	if bL == 0 {
		goto M
	}
	v = bL
	goto p
aN:
	if H == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	bG = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[60])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aS, e4)
	a = m.M
	if af == 0 {
		goto aL
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		v = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
	v = af
	goto p
I:
	if l2 != 1 {
		goto aF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	I = aB
	goto r
J:
	eY = m.G1
	eZ = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aQ, eY+98098)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eZ < 0 {
		goto aN
	}
	if l2 != 0 {
		I = H
		goto r
	}
	if H != 0 {
		I = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 98098
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 107423
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aA+106803, b+32)
	a = m.M
	goto c
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	goto J
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
aQ:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ag = aT
	bQ = b + 56
	O = aU
	bR = 2
	goto aH
s:
	eJ = bC
	eK = 213
	goto K
t:
	i = 0
	j = bB
	k = c
	l = 215
	goto a
i:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = ab
	j = ac
	k = ad
	l = ae
	goto a
u:
	aa = e
	ab = F
	ac = 0
	ad = c
	ae = 216
	goto i
R:
	if bw == 0 {
		i = bx
		j = by
		k = bz
		l = bA
		goto a
	}
	aa = bw
	ab = bx
	ac = by
	ad = bz
	ae = bA
	goto i
e:
	eE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bw = V
	bx = Y
	by = Z
	bz = W
	bA = X
	goto R
f:
	dq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[59])))
	bg = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[61])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bg, f8)
	a = m.M
	if as == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		A = as
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dr + 1
	A = as
T:
	gc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = m.G32
	if gc == gd {
		goto aT
	}
	dy = b + 60
	at = A
	S = 0
	dz = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	t = Fn3393(m, at, dy, dz)
	a = m.M
	if S == 0 {
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto v
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto U
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if t != 0 {
		goto aV
	}
	i = d
	j = 0
	k = c
	l = 218
	goto a
j:
	K = aI
	y = 0
aW:
	if ap != 0 {
		goto aX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL != fM {
		goto aY
	}
	if cT <= K {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fN+K<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cU < 1073741824 {
		cW = cU
		ba = a8
		goto V
	}
	bb = a8
W:
	c1 = K + 1
	F = bb
aZ:
	if y == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	c4 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[59])))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[60])))
	fS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bc, fS)
	a = m.M
	if aq == 0 {
		goto a0
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		z = aq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c5 + 1
	z = aq
X:
	fW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fX = m.G32
	if fW == fX {
		goto a1
	}
	dc = -2147483647
	ar = z
	R = 0
	dd = b + 60
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	s = Fn3393(m, ar, dd, dc)
	a = m.M
	if R == 0 {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	if s == 0 {
		goto u
	}
	fY = m.G26
	if s == fY {
		goto Z
	}
	fZ = m.G14
	if s == fZ {
		goto Z
	}
	f0 = m.G5
	if s != f0 {
		goto a3
	}
Z:
	f1 = m.G26
	dk = base.B2i32(s == f1)
a4:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dk == 0 {
		K = c1
		y = F
		goto aW
	}
	f2 = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dn {
		goto a5
	}
	f3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(f3))) = dn + 1
a5:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 0
	f4 = m.G26
	if do <= 1073741823 {
		goto a6
	}
	n = f4
	o = F
	p = bf
	q = c
	goto b
ab:
	if 1073741823 < a7 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	cS = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = aF
	aI = aG
	ap = aH
	goto j
a7:
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	if cR != 0 {
		goto a8
	}
	V = aE
	G = g
	W = c
	X = cK
	Y = cL
	Z = 0
	goto e
ac:
	cQ = 0
	V = cQ
	G = cM
	W = cN
	X = cO
	Y = cP
	Z = cQ
	goto e
aI:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aJ
	}
	cM = r
	cN = bW
	cO = 211
	cP = 0
	goto ac
aK:
	b4 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[59])))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aV, fi)
	a = m.M
	if ah == 0 {
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b5 {
		w = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5 + 1
	w = ah
ad:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G32
	if fm == fn {
		goto ba
	}
	P = 0
	ai = w
	cc = b + 60
	cd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	c = Fn3393(m, ai, cc, cd)
	a = m.M
	if P == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	J = 0
	if c == J {
		bC = J
		goto s
	}
	ci = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[59])))
	aY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[63])))
	fp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fo, aY, fp)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj < 1073741824 {
		goto bd
	}
	if c != aj {
		goto z
	}
g:
	cs = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[59])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	fB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a4, fB)
	a = m.M
	if an == 0 {
		goto be
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		x = an
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ct + 1
	x = an
af:
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fG = m.G32
	if fF == fG {
		goto bf
	}
	ao = x
	cA = b + 60
	Q = 0
	cB = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	g = Fn3393(m, ao, cA, cB)
	a = m.M
	if Q == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	if g != 0 {
		goto bh
	}
	bB = 0
	goto t
a9:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bi
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, b6, fk)
	a = m.M
	if fl == 0 {
		bC = aD
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	b7 = Fn3399(m, aV)
	a = m.M
	if b7 == 0 {
		bC = aD
		goto s
	}
	w = b7
	goto ad
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
bj:
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 + 1
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = aX
	ai = aW
	cc = b + 56
	cd = 2
	goto bb
l:
	i = 0
	j = J
	k = c
	l = 214
	goto a
z:
	cn = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[59])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[65])))
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a1, fv)
	a = m.M
	if al == 0 {
		goto bl
	}
	co = *(*int32)(unsafe.Add(a, uint32(al)))
	if co < 1073741824 {
		goto bm
	}
	if c == al {
		goto g
	}
	d = 0
	goto f
ai:
	if 1073741823 < a0 {
		goto aj
	}
	cm = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	if c == ak {
		goto g
	}
	goto z
bc:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bn
	}
	fq = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cl, fr)
	a = m.M
	if fs == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aZ = Fn3399(m, aY)
	a = m.M
	if aZ == 0 {
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = ft
	ak = aZ
	goto ai
bd:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	a0 = ck
	ak = aj
	goto ai
aj:
	if c == ak {
		goto g
	}
	goto z
ak:
	if 1073741823 < a3 {
		goto al
	}
	cr = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	if c == am {
		goto g
	}
	d = 0
	goto f
bl:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bo
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cq, fx)
	a = m.M
	if fy == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	a2 = Fn3399(m, a1)
	a = m.M
	if a2 == 0 {
		goto l
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = fz
	am = a2
	goto ak
bm:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cp
	a3 = cp
	am = al
	goto ak
al:
	if c == am {
		goto g
	}
	d = 0
	goto f
be:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bp
	}
	fC = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cu, fD)
	a = m.M
	if fE == 0 {
		bB = J
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cv = Fn3399(m, a4)
	a = m.M
	if cv == 0 {
		bB = J
		goto t
	}
	x = cv
	goto af
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cx + 1
br:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto am
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ao = a5
	cA = b + 56
	Q = a6
	cB = 2
	goto bg
bh:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fH = m.G11
	if cG == fH {
		goto bs
	}
	fI = m.G13
	if cG != fI {
		goto bt
	}
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto bu
	}
	e = g
	aI = 0
	ap = 0
	goto j
bt:
	cK = 215
	cL = 0
	aE = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aE != 0 {
		goto a7
	}
	cM = g
	cN = c
	cO = cK
	cP = cL
	goto ac
bu:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cJ = 0
	aF = g
	a7 = cI
	aG = cJ
	aH = cJ
	goto ab
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = aE
	a7 = fK
	aG = -1
	aH = cR
	goto ab
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		d = y
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		d = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = y
	goto f
aX:
	cX = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cX != 0 {
		c1 = K
		F = cX
		goto aZ
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto k
	}
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn3420(m, cY, fP)
	a = m.M
	if fQ != 0 {
		goto bv
	}
	aa = e
	ab = y
	ac = 0
	ad = c
	ae = 215
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cW + 1
	bb = ba
	goto W
aY:
	if cT <= K {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16+K<<2)))
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		bb = a9
		goto W
	}
	cW = cV
	ba = a9
	goto V
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a0:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bw
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c6, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c7 = Fn3399(m, bc)
	a = m.M
	if c7 == 0 {
		goto u
	}
	z = c7
	goto X
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	dc = 2
	ar = bd
	R = be
	dd = b + 56
	goto a2
a3:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if di <= dj {
		dk = dj
		goto a4
	}
	V = e
	G = s
	W = c
	X = 216
	Y = F
	Z = di
	goto e
a6:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	f5 = m.G26
	if dp != 0 {
		n = f5
		o = F
		p = bf
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f6 = m.G26
	n = f6
	o = F
	p = bf
	q = c
	goto b
aS:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ao
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, ds, ga)
	a = m.M
	if gb != 0 {
		goto bz
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
ao:
	dt = Fn3399(m, bg)
	a = m.M
	if dt != 0 {
		A = dt
		goto T
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = du + 1
bA:
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dv + 1
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	dy = b + 56
	at = bh
	S = bi
	dz = 2
	goto aU
aV:
	ge = m.G26
	if t == ge {
		goto aq
	}
	gf = m.G14
	if t == gf {
		goto aq
	}
	gg = m.G5
	if t != gg {
		goto bC
	}
aq:
	gh = m.G26
	dG = base.B2i32(t == gh)
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if dG != 0 {
		goto bE
	}
	aO = 0
B:
	eA = m.G14
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < eB {
		eD = eA
		goto bF
	}
	eC = m.G14
	*(*int32)(unsafe.Add(a, uint32(eC))) = eB + 1
	eD = eC
bF:
	n = eD
	o = d
	p = aO
	q = c
	goto b
bC:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bD
	}
	bw = t
	bx = d
	by = dE
	bz = c
	bA = 218
	goto R
C:
	i = d
	j = 0
	k = c
	l = 219
	goto a
D:
	V = bu
	G = f
	W = c
	X = bv
	Y = d
	Z = N
	goto e
as:
	bu = 0
	bv = 220
	goto D
bE:
	dJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[59])))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[64])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bj, gj)
	a = m.M
	if au == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		B = au
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	B = au
at:
	gn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G32
	if gn == gp {
		goto bH
	}
	dR = b + 60
	av = B
	T = 0
	dS = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	h = Fn3393(m, av, dR, dS)
	a = m.M
	if T == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto au
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	if h == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gq = m.G11
	if dX == gq {
		goto bJ
	}
	gr = m.G13
	if dX != gr {
		goto bK
	}
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if dY <= 1073741823 {
		goto bL
	}
	f = h
	aN = 0
	aw = 0
F:
	C = 0
	L = aN
bM:
	if aw != 0 {
		goto bN
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto bO
	}
	if d3 <= L {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(gw+L<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if d4 < 1073741824 {
		d6 = d4
		bp = bn
		goto av
	}
	bq = bn
aw:
	N = bq
	eb = L + 1
bP:
	if C == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ee = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[59])))
	br = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[66])))
	gB = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gA, br, gB)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		D = ax
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	D = ax
ax:
	gF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gG = m.G32
	if gF == gG {
		goto bR
	}
	ay = D
	em = -2147483647
	U = 0
	en = b + 60
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	u = Fn3393(m, ay, en, em)
	a = m.M
	if U == 0 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	eq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eq {
		goto ay
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = er
	if er != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	es = 220
	if u != 0 {
		goto bT
	}
	bu = 0
	bv = es
	goto D
bG:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bU
	}
	gk = m.G20
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dL, gl)
	a = m.M
	if gm == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dM = Fn3399(m, bj)
	a = m.M
	if dM == 0 {
		goto C
	}
	B = dM
	goto at
bH:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
bV:
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dO + 1
bW:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	dR = b + 56
	av = bk
	T = bl
	dS = 2
	goto bI
aA:
	if 1073741823 < bm {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	d2 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = aK
	aN = aL
	aw = aM
	goto F
bK:
	aJ = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aJ != 0 {
		goto bX
	}
	aa = h
	ab = d
	ac = 0
	ad = c
	ae = 219
	goto i
bL:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	d0 = 0
	bm = dZ
	aK = h
	aL = d0
	aM = d0
	goto aA
bX:
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if d1 == 0 {
		V = h
		G = aJ
		W = c
		X = 219
		Y = d
		Z = 0
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = gt
	aK = aJ
	aL = -1
	aM = d1
	goto aA
bY:
	gL = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < ex {
		goto bZ
	}
	gM = m.G26
	*(*int32)(unsafe.Add(a, uint32(gM))) = ex + 1
bZ:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	gN = m.G26
	if 1073741823 < ey {
		n = gN
		o = d
		p = N
		q = c
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	gO = m.G26
	if ez != 0 {
		n = gO
		o = d
		p = N
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	gP = m.G26
	n = gP
	o = d
	p = N
	q = c
	goto b
m:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		aO = C
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		aO = C
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aO = C
	goto B
bN:
	d7 = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if d7 != 0 {
		N = d7
		eb = L
		goto bP
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto m
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn3420(m, d8, gy)
	a = m.M
	if gz != 0 {
		goto b0
	}
	V = 0
	G = f
	W = c
	X = 219
	Y = d
	Z = C
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(bp))) = d6 + 1
	bq = bp
	goto aw
bO:
	if d3 <= L {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+L<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d5 {
		bq = bo
		goto aw
	}
	d6 = d5
	bp = bo
	goto av
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bQ:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto b1
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, eg, gD)
	a = m.M
	if gE == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eh = Fn3399(m, br)
	a = m.M
	if eh == 0 {
		goto as
	}
	D = eh
	goto ax
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ei + 1
b2:
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ej {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej + 1
b3:
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ay = bs
	em = 2
	U = bt
	en = b + 56
	goto bS
bT:
	gH = m.G26
	if u == gH {
		goto aC
	}
	gI = m.G14
	if u == gI {
		goto aC
	}
	gJ = m.G5
	if u != gJ {
		goto b4
	}
aC:
	gK = m.G26
	eu = base.B2i32(u == gK)
b5:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	if eu == 0 {
		C = N
		L = eb
		goto bM
	}
	goto bY
b4:
	et = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if et < 0 {
		bu = u
		bv = es
		goto D
	}
	eu = et
	goto b5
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
	ht = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 27817
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 107423
	fy = m.G16
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aI+106803, b+16)
	a = m.M
d:
	ca = m.G1
	Fn4659(m, ca+27790, 1185, ca+1823)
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
	Fn4659(m, fj+27790, bj, fj+1823)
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
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[68])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[69])))
	if b0 < 1 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fw != 12 {
		goto H
	}
	b1 = m.G1
	b2 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[69]))) = b2
	ab = *(*int32)(unsafe.Add(a, uint32(b1+946148+b2<<2)+3968))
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
	fs = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bm, fr+27817)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 27817
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 107423
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aF+106803, b+48)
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
	eU = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[70])))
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
	Fn4659(m, fg+27790, bi, fg+1823)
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
	Fn4659(m, eR+27790, l, eR+1823)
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
	fP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[71])))
	bv = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[72])))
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
	f5 = m.Env.PyErr_Format(m, f4, f2+71830, b)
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
	dq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[73])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[74])))
	q = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	if q == 0 {
		goto a5
	}
	cY = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[75])))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[76])))
	if cZ < 1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if f8 != 20 {
		goto W
	}
	c0 = m.G1
	c1 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[76]))) = c1
	T = *(*int32)(unsafe.Add(a, uint32(c0+946148+c1<<2)+4004))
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
	gc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[77])))
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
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
	Fn4659(m, dc+34914, aO, dc+1823)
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[82])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[73])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[71])))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[84])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[71])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[85])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[73])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[86])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[71])))
	bH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[87])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[72])))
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
func Fn5516(m *base.Module, l0 int32) int32 {
	a := m.M
	var d8, g, d9, a2, ea, eb, ec, a3, a4, ai, aw, a5, a6, a7, a8, a9 int32
	var ba, ax, ed, ee, ef, eg, ay, bb, az, bc, eh, bd, aA, ei, be, ej int32
	var bf, bg, bh, bi, bj, bk, bl, aB, r, W, bm, bn, aC, ek, el, O int32
	var aj, G, em, en, bo, bp, eo, bq, br, aD, X, ep, eq, aE, ak, aF int32
	var aG, al, am, aH, an, aI, aJ, er, es, bs, bt, ao, et, ap, bu, bv int32
	var eu, bw, bx, ev, aq, by, ew, bz, ex, bA, ey, bB, bC, bD, aK, ez int32
	var eA, eB, bE, eC, eD, bF, Y, bG, bH, bI, bJ, eE, eF, bK, eG, eH int32
	var eI, eJ, aL, eK, eL, eM, eN, aM, eO, eP, bL, eQ, eR, v, aN, eS int32
	var eT, eU, eV, eW, aO, P, aP, bM, eX, eY, eZ, bN, bO, bP, bQ, e0 int32
	var t, bR, bS, ar, bT, Q, bU, e1, e2, e3, bV, bW, R, bX, e4, e5 int32
	var e6, bY, bZ, b0, b1, b2, e7, b3, e8, H, b4, e9, b5, S, b6, fa int32
	var fb, fc, b7, b8, b9, ca, cb, fd, cc, fe, I, cd, ff, ce, T, cf int32
	var fg, fh, fi, cg, ch, ci, cj, ck, fj, J, fk, K, cl, fl, cm, U int32
	var cn, fm, fn, fo, co, cp, cq, cr, s, cs, aQ, ct, fp, fq, fr, aR int32
	var cu, fs, ft, fu, Z, fv, fw, fx, fy, C, fz, aa, cv, cw, fA, fB int32
	var fC, cx, cy, q, cz, ab, cA, fD, fE, fF, cB, cC, fG, fH, fI, cD int32
	var fJ, fK, fL, fM, cE, fN, fO, fP, fQ, cF, fR, fS, fT, fU, cG, cH int32
	var fV, fW, fX, cI, cJ, b, cK, L, cL, fY, fZ, f0, cM, cN, f1, f2 int32
	var f3, cO, cP, f4, f5, f6, cQ, f7, f8, f9, ga, cR, gb, gc, gd, ge int32
	var aS, gf, gg, gh, gi, e, cS, u, cT, gj, gk, gl, cU, cV, gm, gn int32
	var gp, cW, cX, gq, gr, gs, cY, cZ, gt, gu, gv, c0, c1, gw, gx, gy int32
	var c2, c3, gz, gA, gB, c4, c5, gC, gD, gE, c6, c7, gF, gG, gH, aT int32
	var c8, gI, gJ, gK, ac, gL, gM, gN, gO, w, gP, c9, da, db, dc, dd int32
	var de, df, gQ, gR, gS, dg, dh, k, as, di, gT, gU, gV, dj, gW, gX int32
	var gY, gZ, g0, g1, g2, l, dk, N, dl, g3, g4, g5, dm, dn, g6, g7 int32
	var g8, do, dp, g9, ha, hb, dq, dr, hc, hd, he, ds, dt, hf, hg, hh int32
	var du, hi, hj, hk, ad, hl, hm, hn, ho, x, hp, dv, dw, dx, dy, dz int32
	var dA, dB, dC, hq, hr, hs, dD, dE, y, aU, dF, dG, ht, hu, hv, ae int32
	var hw, hx, hy, hz, D, hA, af, dH, dI, hB, hC, hD, dJ, dK, V, dL int32
	var dM, hE, hF, hG, dN, dO, at, au, dP, dQ, z, A, B, f, h, i int32
	var j, dR, dS, n, o, p, dT, dU, ag, ah, E, F, aV, dV, dW, dX int32
	var dY, aW, aX, dZ, d0, hH, hI, hJ, aY, aZ, d1, d2, c, d, hK, d3 int32
	var hL, hM, a0, d4, av, hN, d5, d6, hO, hP, hQ, hR, hS, hT, d7, a1 int32
	var hU int64
	_, _, _, _, _ = eh, fz, gP, hp, hA
	d8 = m.G0
	g = d8 - 256
	m.G0 = g
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[88])))
	if a2 == 0 {
		goto O
	}
	if a2 != l0 {
		goto P
	}
	a1 = 0
n:
	m.G0 = g + 256
	return a1
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
Q:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89]))) = ai
	aw = 0
	if ai != 0 {
		goto R
	}
	c = aw
	d = 1
a:
	hK = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[88])))
	if d3 == 0 {
		goto S
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[89])))
	if c^1|base.B2i32(hM == 0) != 0 {
		av = d3
		goto T
	}
	a0 = m.G1
	Fn5524(m, a0+28287, d, a0+2186)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[88])))
	if d4 == 0 {
		goto f
	}
	av = d4
T:
	hN = m.G1
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[88]))) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[88])))
	if hT != 0 {
		goto U
	}
	d7 = -1
V:
	a1 = d7
	goto n
P:
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+103270)
	a = m.M
	a1 = -1
	goto n
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
W:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90]))) = a7
	if a7 == 0 {
		c = aw
		d = 1
		goto a
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[91]))) = a9
	if a9 == 0 {
		c = aw
		d = 1
		goto a
	}
	ba = 0
	ax = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[88])))
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[90])))
	ef = m.Env.PyObject_SetAttrString(m, ed, ax+88571, ee)
	a = m.M
	if !(ba <= ef) {
		c = ba
		d = 1
		goto a
	}
	eg = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(eg)))
	if ay&-65536 == 51314688 {
		goto X
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(ay)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = az + 28292
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = az + 58132
	bc = g + 48
	eh = m.Env.PyOS_snprintf(m, bc, int32(200), az+79590, g+bb)
	a = m.M
	bd = 1
	aA = 0
	ei = m.Env.PyErr_WarnEx(m, aA, bc, bd)
	a = m.M
	if ei < aA {
		c = aA
		d = bd
		goto a
	}
X:
	be = 0
	ej = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[92]))) = bf
	if bf == 0 {
		c = be
		d = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+107423, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[93]))) = bi
	if bi == 0 {
		c = bg
		d = 1
		goto a
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyUnicode_FromStringAndSize(m, bk+107423, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[94]))) = bl
	if bl == 0 {
		c = bj
		d = 1
		goto a
	}
	aB = 0
	r = m.Env.PyBytes_FromStringAndSize(m, aB, int32(9057))
	a = m.M
	if r == aB {
		c = aB
		d = 1
		goto a
	}
	W = r + 16
	bm = 0
	bn = bm
	aC = bm
Y:
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+348560+aC))))
	O = bn
	aj = el | 65280
	G = aC + 1
Z:
	if aj&1 == 0 {
		goto aa
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+348560+G))))
	*(*uint8)(unsafe.Add(a, uint32(W+O))) = uint8(en)
	bo = 1
	al = O + bo
	am = G + bo
ab:
	if 9057 <= uint32(al) {
		goto ac
	}
	if aj&512 == 0 {
		bn = al
		aC = am
		goto Y
	}
	O = al
	aj = int32(uint32(aj) >> 1)
	G = am
	goto Z
ac:
	if am != 3747 {
		goto ad
	}
	aH = 0
	an = aH
	aI = aH
	aJ = aH
ae:
	er = m.G1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er+348128+an))))
	bs = es & 4095
	bt = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, W+aI, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ao
	if ao == bt {
		ap = ao
		goto o
	}
	if uint32(aJ) < 47 {
		ap = ao
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ap = et
o:
	if ap != 0 {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	c = 0
	d = 1
	goto a
aa:
	bp = G + 2
	eo = m.G1
	bq = eo + 348560 + G
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aD = br & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br <= -1 {
		goto ag
	}
	aE = bp
	ak = X
	aF = aD
p:
	aG = ak + 3
	if aG == 0 {
		goto ah
	}
	base.MemoryCopy(m, W+O, W+(O-(aF+ak))+-3, aG)
ah:
	al = aG + O
	am = aE
	goto ab
ag:
	if !(base.I32_extend8_s(X) < 0) {
		aE = bp
		ak = X & 31
		aF = X<<2&384 + aD
		goto p
	}
	ep = m.G1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+348560+G+2))))
	aE = G + 3
	ak = eq
	aF = X<<7&16256 + aD
	goto p
ad:
	hH = m.G1
	hI = m.G6
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+78094)
	a = m.M
	aY = 1
	aZ = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		c = aZ
		d = aY
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		c = aZ
		d = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aZ
	d = aY
	goto a
ai:
	ev = m.G1
	aq = W + bw
	by = m.Env.PyBytes_FromStringAndSize(m, aq, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[95]))) = by
	if by == 0 {
		goto h
	}
	ew = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, aq+97, int32(225))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[96]))) = bz
	if bz == 0 {
		goto h
	}
	ex = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, aq+322, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[97]))) = bA
	if bA == 0 {
		goto h
	}
	ey = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, aq+370, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[98]))) = bB
	if bB == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aK = 116
aj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez+954740+aK)))
	eB = m.Env.PyObject_Hash(m, eA)
	a = m.M
	if eB == -1 {
		goto k
	}
	bE = aK + 4
	if bE != 556 {
		aK = bE
		goto aj
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto d
	}
	eD = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	bF = 1
	Y = m.Env.PyTuple_Pack(m, bF, g)
	a = m.M
	if Y == 0 {
		goto ak
	}
	bG = m.G1
	bH = Fn5517(m, 0, bG+790640, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[99]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		bK = bH
		goto al
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[99])))
	bK = eF
al:
	if bK != 0 {
		goto r
	}
ak:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto r
	}
	c = bF
	d = 1
	goto a
af:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(eu+954740+an+116))) = ap
	bw = aI + bs
	bx = aJ + 1
	if bx != 106 {
		an = an + 4
		aI = bw
		aJ = bx
		goto ae
	}
	goto ai
h:
	aW = 1
	aX = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		c = aX
		d = aW
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		c = aX
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aX
	d = aW
	goto a
d:
	dY = 1
	c = dY
	d = dY
	goto a
r:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto d
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[100])))
	if eJ == 0 {
		goto an
	}
	aL = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[88])))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[101])))
	eM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[102])))
	eN = m.Env.PyObject_SetAttr(m, eK, eL, eM)
	a = m.M
	if eN < 0 {
		goto d
	}
an:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto d
	}
	eO = m.G1
	eP = m.Env.PyDict_GetItemString(m, aM, eO+28292)
	a = m.M
	if eP != 0 {
		goto ao
	}
	bL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[88])))
	eR = m.Env.PyDict_SetItemString(m, aM, bL+28292, eQ)
	a = m.M
	if eR < 0 {
		goto d
	}
ao:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106]))) = v + 955272
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = v + 955196
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108]))) = v + 955168
	eS = Fn5518(m)
	a = m.M
	if eS < 0 {
		goto d
	}
	eT = Fn5519(m)
	a = m.M
	if eT < 0 {
		goto d
	}
	eU = Fn5520(m)
	a = m.M
	if eU < 0 {
		goto d
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[109])))
	aO = 0
	P = Fn5521(m, eW, aO, aO)
	a = m.M
	if P == aO {
		goto d
	}
	aP = 0
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[89])))
	eY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[109])))
	eZ = m.Env.PyDict_SetItem(m, eX, eY, P)
	a = m.M
	if eZ < aP {
		dP = P
		dQ = aP
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	bP = m.G1
	hU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = hU
	bQ = 2
	e0 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[111])))
	t = Fn5521(m, e0, g+48, bQ)
	a = m.M
	if t == 0 {
		dX = bQ
		goto u
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[112])))
	ar = 2
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110])))
	Q = Fn5522(m, t, bT)
	a = m.M
	if Q == 0 {
		z = t
		A = ar
		B = aP
		goto e
	}
	bU = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[89])))
	e3 = m.Env.PyDict_SetItem(m, e2, bT, Q)
	a = m.M
	if e3 < bU {
		f = t
		h = ar
		i = bU
		j = Q
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = Fn5522(m, t, bS)
	a = m.M
	if R == 0 {
		at = t
		au = ar
		goto i
	}
	bX = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[89])))
	e6 = m.Env.PyDict_SetItem(m, e5, bS, R)
	a = m.M
	if e6 < bX {
		f = t
		h = ar
		i = bX
		j = R
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	b2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = e7
	b3 = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[114])))
	H = Fn5521(m, e8, g+48, b3)
	a = m.M
	if H != 0 {
		goto ap
	}
	c = b3
	d = 4
	goto a
u:
	c = 1
	d = dX
	goto a
g:
	aV = 1
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		c = aV
		d = E
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		c = aV
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = aV
	d = E
	goto a
j:
	if ah == 0 {
		dX = ag
		goto u
	}
	E = ag
	F = ah
	goto g
c:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		ag = n
		ah = o
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		ag = n
		ah = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ag = n
	ah = o
	goto j
b:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if j == 0 {
		ag = h
		ah = i
		goto j
	}
	n = h
	o = i
	p = j
	goto c
e:
	f = z
	h = A
	i = B
	j = 0
	goto b
s:
	z = dP
	A = 1
	B = dQ
	goto e
i:
	z = at
	A = au
	B = 0
	goto e
ap:
	b4 = 4
	e9 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[113])))
	S = Fn5522(m, H, b5)
	a = m.M
	if S == 0 {
		at = H
		au = b4
		goto i
	}
	b6 = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[89])))
	fc = m.Env.PyDict_SetItem(m, fb, b5, S)
	a = m.M
	if fc < b6 {
		f = H
		h = b4
		i = b6
		j = S
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fd
	cc = 1
	fe = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[116])))
	I = Fn5521(m, fe, g+48, cc)
	a = m.M
	if I == 0 {
		c = cc
		d = 5
		goto a
	}
	cd = 5
	ff = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[115])))
	T = Fn5522(m, I, ce)
	a = m.M
	if T == 0 {
		at = I
		au = cd
		goto i
	}
	cf = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[89])))
	fi = m.Env.PyDict_SetItem(m, fh, ce, T)
	a = m.M
	if fi < cf {
		f = I
		h = cd
		i = cf
		j = T
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	ck = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fj
	J = 1
	fk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[118])))
	K = Fn5521(m, fk, g+48, J)
	a = m.M
	if K == 0 {
		c = J
		d = 6
		goto a
	}
	cl = 6
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[117])))
	U = Fn5522(m, K, cm)
	a = m.M
	if U == 0 {
		at = K
		au = cl
		goto i
	}
	cn = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[89])))
	fo = m.Env.PyDict_SetItem(m, fn, cm, U)
	a = m.M
	if fo < cn {
		f = K
		h = cl
		i = cn
		j = U
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto D
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto E
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = J
		d = 9
		goto a
	}
	cs = 0
	aQ = 9
	ct = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[119])))
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[112])))
	fr = m.Env.PyDict_SetItem(m, s, fp, fq)
	a = m.M
	if fr < cs {
		z = s
		A = aQ
		B = cs
		goto e
	}
	aR = 0
	cu = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[120])))
	ft = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[121])))
	fu = m.Env.PyDict_SetItem(m, s, fs, ft)
	a = m.M
	if fu < aR {
		z = s
		A = aQ
		B = aR
		goto e
	}
	Z = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[89])))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	C = Fn5523(m, Z+790576, fv, fw, fx, fy)
	a = m.M
	if C == 0 {
		z = s
		A = aQ
		B = aR
		goto e
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	cv = 0
	cw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[89])))
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[122])))
	fC = m.Env.PyDict_SetItem(m, fA, fB, C)
	a = m.M
	if !(cv <= fC) {
		n = 9
		o = cv
		p = C
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = J
		d = 32
		goto a
	}
	cz = 0
	ab = 32
	cA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[125])))
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[126])))
	fF = m.Env.PyDict_SetItem(m, q, fD, fE)
	a = m.M
	if fF < cz {
		n = ab
		o = cz
		p = q
		goto c
	}
	cB = 0
	cC = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[127])))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[128])))
	fI = m.Env.PyDict_SetItem(m, q, fG, fH)
	a = m.M
	if fI < cB {
		n = ab
		o = cB
		p = q
		goto c
	}
	cD = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[129])))
	fL = m.G26
	fM = m.Env.PyDict_SetItem(m, q, fK, fL)
	a = m.M
	if fM < cD {
		n = ab
		o = cD
		p = q
		goto c
	}
	cE = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[130])))
	fP = m.G26
	fQ = m.Env.PyDict_SetItem(m, q, fO, fP)
	a = m.M
	if fQ < cE {
		n = ab
		o = cE
		p = q
		goto c
	}
	cF = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[131])))
	fT = m.G26
	fU = m.Env.PyDict_SetItem(m, q, fS, fT)
	a = m.M
	if fU < cF {
		n = ab
		o = cF
		p = q
		goto c
	}
	cG = 0
	cH = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[89])))
	fW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[132])))
	fX = m.Env.PyDict_SetItem(m, fV, fW, q)
	a = m.M
	if !(cG <= fX) {
		n = 22
		o = cG
		p = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		c = J
		d = 40
		goto a
	}
	cK = 0
	L = 40
	cL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[133])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[134])))
	f0 = m.Env.PyDict_SetItem(m, b, fY, fZ)
	a = m.M
	if f0 < cK {
		n = L
		o = cK
		p = b
		goto c
	}
	cM = 0
	cN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[135])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[136])))
	f3 = m.Env.PyDict_SetItem(m, b, f1, f2)
	a = m.M
	if f3 < cM {
		n = L
		o = cM
		p = b
		goto c
	}
	cO = 0
	cP = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[137])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[138])))
	f6 = m.Env.PyDict_SetItem(m, b, f4, f5)
	a = m.M
	if f6 < cO {
		n = L
		o = cO
		p = b
		goto c
	}
	cQ = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[139])))
	f9 = m.G5
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < cQ {
		n = L
		o = cQ
		p = b
		goto c
	}
	cR = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[140])))
	gd = m.G5
	ge = m.Env.PyDict_SetItem(m, b, gc, gd)
	a = m.M
	if ge < cR {
		n = L
		o = cR
		p = b
		goto c
	}
	aS = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[141])))
	gh = m.G5
	gi = m.Env.PyDict_SetItem(m, b, gg, gh)
	a = m.M
	if gi < aS {
		n = L
		o = aS
		p = b
		goto c
	}
	e = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if e == 0 {
		n = L
		o = aS
		p = b
		goto c
	}
	cS = 0
	u = 40
	cT = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[142])))
	gk = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[143])))
	gl = m.Env.PyDict_SetItem(m, e, gj, gk)
	a = m.M
	if gl < cS {
		f = e
		h = u
		i = cS
		j = b
		goto b
	}
	cU = 0
	cV = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[144])))
	gn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[145])))
	gp = m.Env.PyDict_SetItem(m, e, gm, gn)
	a = m.M
	if gp < cU {
		f = e
		h = u
		i = cU
		j = b
		goto b
	}
	cW = 0
	cX = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[133])))
	gr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[146])))
	gs = m.Env.PyDict_SetItem(m, e, gq, gr)
	a = m.M
	if gs < cW {
		f = e
		h = u
		i = cW
		j = b
		goto b
	}
	cY = 0
	cZ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[135])))
	gu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[147])))
	gv = m.Env.PyDict_SetItem(m, e, gt, gu)
	a = m.M
	if gv < cY {
		f = e
		h = u
		i = cY
		j = b
		goto b
	}
	c0 = 0
	c1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[137])))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[148])))
	gy = m.Env.PyDict_SetItem(m, e, gw, gx)
	a = m.M
	if gy < c0 {
		f = e
		h = u
		i = c0
		j = b
		goto b
	}
	c2 = 0
	c3 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[139])))
	gA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[149])))
	gB = m.Env.PyDict_SetItem(m, e, gz, gA)
	a = m.M
	if gB < c2 {
		f = e
		h = u
		i = c2
		j = b
		goto b
	}
	c4 = 0
	c5 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[140])))
	gD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[150])))
	gE = m.Env.PyDict_SetItem(m, e, gC, gD)
	a = m.M
	if gE < c4 {
		f = e
		h = u
		i = c4
		j = b
		goto b
	}
	c6 = 0
	c7 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[141])))
	gG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[151])))
	gH = m.Env.PyDict_SetItem(m, e, gF, gG)
	a = m.M
	if gH < c6 {
		f = e
		h = u
		i = c6
		j = b
		goto b
	}
	aT = 0
	c8 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[120])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[117])))
	gK = m.Env.PyDict_SetItem(m, e, gI, gJ)
	a = m.M
	if gK < aT {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	ac = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[152])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	gO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[153])))
	w = Fn5523(m, ac+790592, gL, gM, gN, gO)
	a = m.M
	if w == 0 {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	gP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = b
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = e
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	df = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[89])))
	gR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[152])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, w)
	a = m.M
	if !(0 <= gS) {
		E = 40
		F = w
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = J
		d = 197
		goto a
	}
	as = 197
	di = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[154])))
	gU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[155])))
	gV = m.Env.PyDict_SetItem(m, k, gT, gU)
	a = m.M
	if !(0 <= gV) {
		E = as
		F = k
		goto g
	}
	dj = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[156])))
	gX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[138])))
	gY = m.Env.PyDict_SetItem(m, k, gW, gX)
	a = m.M
	if !(0 <= gY) {
		E = as
		F = k
		goto g
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[157])))
	g1 = m.G26
	g2 = m.Env.PyDict_SetItem(m, k, g0, g1)
	a = m.M
	if !(0 <= g2) {
		E = as
		F = k
		goto g
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		E = as
		F = k
		goto g
	}
	dk = 0
	N = 197
	dl = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[142])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[158])))
	g5 = m.Env.PyDict_SetItem(m, l, g3, g4)
	a = m.M
	if g5 < dk {
		f = l
		h = N
		i = k
		j = dk
		goto b
	}
	dm = 0
	dn = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[144])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[145])))
	g8 = m.Env.PyDict_SetItem(m, l, g6, g7)
	a = m.M
	if g8 < dm {
		f = l
		h = N
		i = k
		j = dm
		goto b
	}
	do = 0
	dp = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[154])))
	ha = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[159])))
	hb = m.Env.PyDict_SetItem(m, l, g9, ha)
	a = m.M
	if hb < do {
		f = l
		h = N
		i = k
		j = do
		goto b
	}
	dq = 0
	dr = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[156])))
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[148])))
	he = m.Env.PyDict_SetItem(m, l, hc, hd)
	a = m.M
	if he < dq {
		f = l
		h = N
		i = k
		j = dq
		goto b
	}
	ds = 0
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[157])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[160])))
	hh = m.Env.PyDict_SetItem(m, l, hf, hg)
	a = m.M
	if hh < ds {
		f = l
		h = N
		i = k
		j = ds
		goto b
	}
	du = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[120])))
	hj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[117])))
	hk = m.Env.PyDict_SetItem(m, l, hi, hj)
	a = m.M
	if hk < 0 {
		z = l
		A = N
		B = k
		goto e
	}
	ad = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[89])))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	x = Fn5523(m, ad+790608, hl, hm, hn, ho)
	a = m.M
	if x == 0 {
		z = l
		A = N
		B = k
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = k
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dv + 1
as:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = l
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
at:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dB = 0
	dC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[89])))
	hr = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[161])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, x)
	a = m.M
	if !(dB <= hs) {
		n = 197
		o = dB
		p = x
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = J
		d = 301
		goto a
	}
	aU = 0
	dF = 301
	dG = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[120])))
	hu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[117])))
	hv = m.Env.PyDict_SetItem(m, y, ht, hu)
	a = m.M
	if hv < aU {
		n = dF
		o = aU
		p = y
		goto c
	}
	ae = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	hx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[123])))
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
	hz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	D = Fn5523(m, ae+790624, hw, hx, hy, hz)
	a = m.M
	if D == 0 {
		n = dF
		o = aU
		p = y
		goto c
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = y
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
	if af == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dH = 0
	dI = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[89])))
	hC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[163])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, D)
	a = m.M
	if !(dH <= hD) {
		z = D
		A = 301
		B = dH
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto d
	}
	dL = 0
	dM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[89])))
	hF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[165])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, V)
	a = m.M
	if hG < dL {
		dP = V
		dQ = dL
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
S:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		goto f
	}
	hP = m.G1
	hQ = m.G3
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+28287)
	a = m.M
	goto f
U:
	d7 = 0
	goto V
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, aH, b, d, aI, aJ, C, aK, aL, aM, D, aN, t, aO, k, E int32
	var F, aP, aQ, aR, G, e, aS, aT, u, v, H, I, J, K, g, l int32
	var L, N, aU, O, P, Q, R, S, T, U, aV, w, aW, n, V, W int32
	var aX, aY, aZ, X, f, a0, Y, q, Z, a1, aa, x, a2, ab, a3, a4 int32
	var h, a5, ac, ad, i, ae, a6, a7, a8, o, af, ag, ah, ai, aj, ak int32
	var y, al, am, an, ao, a9, r, ap, aq, j, ar, ba, bb, bc, p, as int32
	var at, au, av, aw, ax, z, ay, az, aA, aB, bd, s, aC, aD, A, aE int32
	var c, be, aF, bf, aG int32
	var bg, bh int64
	B = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aG = B
	}
y:
	m.G0 = b + 32
	return aG
e:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = bf
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto e
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	aF = m.G1
	Fn6255(m, aF+71397, c, aF+2714)
	a = m.M
	goto b
z:
	A = 3298
	if 1073741823 < q {
		c = A
		goto a
	}
	aE = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = A
	goto a
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
c:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto b
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = aB + 1
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
B:
	bh = *(*int64)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bh, int64(32))
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = m.Env.PyObject_VectorcallMethod(m, bc, b, int32(-2147483644), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	au = 3303
	if p == 0 {
		c = au
		goto a
	}
	av = Fn6701(m, l0, p, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if av == 1 {
		goto A
	}
	if av != 0 {
		c = au
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
d:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		goto b
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ao + 1
	goto b
h:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G32
	if aS == aT {
		goto D
	}
	g = 0
	l = e
	L = -2147483647
	N = b + 4
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	O = 0
	P = Fn6235(m, l, N, L, O)
	a = m.M
	if g == O {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if P != 0 {
		goto F
	}
	c = 3296
	goto a
x:
	if l2 != 0 {
		goto c
	}
	c = 3303
	goto a
w:
	if l2 != 0 {
		goto d
	}
	c = 3301
	goto a
v:
	aJ = m.G5
	if l2 == aJ {
		goto G
	}
	C = 3295
	if l2 == 0 {
		c = C
		goto a
	}
	aK = m.G1
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+68460)
	a = m.M
	c = C
	goto a
G:
	D = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, t, aO)
	a = m.M
	if k == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		e = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	e = k
	goto h
H:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto n
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, F, aQ)
	a = m.M
	if aR != 0 {
		goto I
	}
	c = 3296
	goto a
n:
	G = Fn6258(m, t)
	a = m.M
	if G != 0 {
		e = G
		goto h
	}
	c = 3296
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
D:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
K:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	g = v
	l = u
	L = 2
	N = b
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	U = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[166])))
	w = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[168])))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, w, aW)
	a = m.M
	if n == 0 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		f = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	f = n
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = m.Env.PyObject_IsInstance(m, a0, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y == -1 {
		goto z
	}
	if 1073741823 < q {
		goto q
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if Y == 0 {
		goto j
	}
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[170])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto M
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, x, aa)
	a = m.M
	h = a3
N:
	if h != 0 {
		goto O
	}
	c = 3299
	goto a
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto r
	}
	aX = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, W, aY)
	a = m.M
	if aZ != 0 {
		goto P
	}
	c = 3298
	goto a
r:
	X = Fn6258(m, w)
	a = m.M
	if X != 0 {
		f = X
		goto p
	}
	c = 3298
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	a4 = m.Env.PyObject_GetAttr(m, x, aa)
	a = m.M
	h = a4
	goto N
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if h != a5 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
Q:
	bg = *(*int64)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bg, int64(32))
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	o = m.Env.PyObject_VectorcallMethod(m, a8, b, int32(-2147483644), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	ah = 3301
	if o == 0 {
		c = ah
		goto a
	}
	ai = Fn6701(m, l0, o, b+28)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ai == 1 {
		goto C
	}
	if ai != 0 {
		c = ah
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8882(m, eG+75175, 454, eG+1770)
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
	eJ = Fn9043(m, l3, l1+l2<<2, b+144, d, b+132, bN, aT, eI+75220, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 59568
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bR+67870, b+32)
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
	Fn8882(m, em+75175, bF, em+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2 + 59568
	e2 = m.G17
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, b2+67870, b+112)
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
	bU = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 75220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 107423
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ao+106803, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ + 59568
	fr = m.G17
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, cJ+67870, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 59568
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, cG+67870, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5 + 59568
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, b5+67870, b+128)
	a = m.M
	goto V
W:
	e8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[173])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[174])))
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
	a1 = Fn9079(m, Y)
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
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[173])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[175])))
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
	m.Env.PyErr_SetString(m, fB, fz+67586)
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
	fP = m.Env.PyErr_Format(m, fO, fM+59182, b+80)
	a = m.M
	A = a9
	B = L
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	fF = m.G9
	a8 = Fn8870(m, fF, b+148, -2147483647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT + 59568
	fQ = m.G17
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cT+67870, b+96)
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
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[176])))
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
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+14034)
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
	m.Env.PyErr_SetString(m, f6, f4+53319)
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
	f9 = Fn8889(m, C, w)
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
	Fn8882(m, dv+75175, q, dv+1770)
	a = m.M
	Fn9094(m, aq, b+172, b+164, b+168)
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
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(gu+492160+aC<<1))))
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
	gF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	dP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	dQ = 461
	gH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = Fn9097(m, b+144, 4, gH+gI+78, dP<<25>>31+int32(uint32(dP)>>2)&7)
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[179])))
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
	ai = Fn8870(m, gK, b+140, -2147483647)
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
	Fn8915(m, ai, S, S, S)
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
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fh, d, fi, bf, bg, cg, bh, fj, fk, ac, aE, fl, fm, fn, aF int32
	var ch, ad, ci, bi, p, cj, bj, aG, fo, fp, fq, ck, cl, cm, aH, b int32
	var bk, Q, bl, t, bm, R, bn, S, bo, g, bp, cn, fr, fs, co, cp int32
	var cq, cr, cs, aI, ft, ct, bq, k, aJ, T, u, fu, fv, cu, fw, br int32
	var cv, bs, cw, bt, cx, bu, cy, cz, fx, fy, fz, cA, cB, cC, cD, cE int32
	var cF, fA, fB, fC, fD, cG, cH, cI, cJ, cK, fE, fF, cL, cM, cN, aK int32
	var fG, cO, h, aL, bv, K, L, C, U, fH, fI, cP, fJ, bw, cQ, bx int32
	var cR, cS, by, bz, cT, cU, fK, fL, fM, cV, cW, cX, fN, fO, fP, D int32
	var aM, cY, cZ, al, N, c0, c1, c2, fQ, fR, c3, c4, c5, c6, aN, fS int32
	var c7, bA, i, aO, ae, af, fT, fU, c8, fV, bB, c9, bC, da, bD, db int32
	var bE, dc, dd, fW, fX, fY, de, df, dg, dh, di, O, dj, dk, dl, dm int32
	var dn, fZ, f0, f1, f2, f3, do, f4, f5, am, dp, dq, dr, f6, ds, f7 int32
	var dt, du, dv, f8, dw, f9, ga, q, r, c, gb, dx, gc, gd, ge, gf int32
	var ao, aP, gg, bF, dy, gh, dz, gi, gj, dA, aQ, dB, gk, gl, dC, gm int32
	var gn, dD, dE, dF, aR, gp, dG, bG, l, aS, dH, aT, Z, V, gq, gr int32
	var dI, gs, bH, dJ, bI, dK, bJ, dL, bK, dM, dN, gt, gu, gv, dO, dP int32
	var dQ, bL, v, dR, dS, dT, an, e, ap, gw, dU, gx, gy, bM, dV, gz int32
	var dW, W, gA, gB, gC, gD, gE, aU, dX, dY, gF, dZ, gG, aV, bN, d0 int32
	var d1, d2, d3, d4, aq, d5, bO, bP, bQ, gH, gI, d6, d7, gJ, bR, d8 int32
	var gK, d9, X, gL, gM, gN, gO, gP, aW, ea, eb, gQ, gR, gS, gT, gU int32
	var ec, gV, bS, gW, gX, gY, bT, gZ, g0, bU, g1, g2, ed, g3, bV, g4 int32
	var g5, bW, ee, g6, aX, g7, ef, g8, eg, g9, bX, ha, hb, aY, hc, eh int32
	var hd, he, bY, hf, Y, hg, hh, hi, hj, hk, aZ, ei, ej, bZ, b0, aa int32
	var ek, hl, hm, f, el, em, a0, hn, en, eo, ep, b1, ar, b2, eq, er int32
	var es, et, eu, ho, ev, ew, b3, as, b4, ex, ey, b5, at, b6, ez, eA int32
	var P, eB, a1, a2, eC, eD, b7, b8, b9, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, a3, j, eP, eQ, hp, hq, hr, hs, eR, eS, ht, ca int32
	var eT, hu, hv, cb, a4, cc, cd, eU, eV, au, av, aw, n, E, s, F int32
	var G, H, I, o, J, eW, eX, eY, eZ, e0, e1, w, x, y, z, A int32
	var B, e2, hw, ce, a5, a6, a7, a8, a9, ba, e3, ax, ay, ag, az, ah int32
	var ai, aj, e4, e5, e6, e7, e8, e9, fa, fb, bb, bc, bd, fc, fd, ak int32
	var ab, be, fe, ff, fg, aA, aB int32
	var hx int64
	var hy, hz, aC, aD float64
	_, _, _, _ = fn, fq, fP, f3
	cf = 0
	fh = m.G0
	d = fh - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cf
	fi = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = hx
	if l3 == cf {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto g
	}
	if bf == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG + 72382
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG + 107423
	fo = m.G16
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aG+106803, d+32)
	a = m.M
g:
	fg = m.G1
	Fn8882(m, fg+72372, 756, fg+1770)
	a = m.M
	aA = 0
	aB = d
j:
	m.G0 = aB + 96
	return aA
k:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if be == 0 {
		aA = ak
		aB = ab
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		aA = ak
		aB = ab
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		aA = ak
		aB = ab
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = ak
	aB = ab
	goto j
N:
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		ak = bb
		ab = bc
		goto k
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		ak = bb
		ab = bc
		goto k
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ak = bb
	ab = bc
	goto k
l:
	if ah == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if az == 0 {
		ak = ax
		ab = ay
		goto k
	}
	bb = ax
	bc = ay
	bd = az
	goto N
O:
	if 1073741823 < ce {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	e3 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = a5
	ay = d
	ag = a6
	az = a7
	ah = a8
	ai = a9
	aj = ba
	goto l
c:
	e2 = m.G1
	Fn8882(m, e2+72372, B, e2+1770)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = hw
	a5 = 0
	a6 = w
	a7 = x
	a8 = y
	a9 = z
	ba = A
	goto O
aA:
	aH = 0
	bk = cj
	bl = aH
	bm = ad
	bn = aH
	bo = aH
	bp = aH
	b = bk
	Q = bl
	t = bm
	R = bn
	S = bo
	g = bp
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fr = m.G11
	if cn == fr {
		goto aC
	}
	fs = m.G13
	if cn != fs {
		goto aD
	}
aC:
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		bq = co
		k = t
		aJ = co
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cp + 1
	cq = 0
	bq = cq
	k = t
	aJ = cq
P:
	T = bq
	u = 0
v:
	if aJ != 0 {
		goto aE
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fv = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fu != fv {
		goto aF
	}
	if cu <= T {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fw+T<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(br)))
	if cv < 1073741824 {
		bt = br
		cx = cv
		goto Q
	}
	bu = br
R:
	a3 = T + 1
	j = bu
aG:
	if u == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	hp = m.G26
	if j == hp {
		goto S
	}
	hq = m.G14
	if j == hq {
		goto S
	}
	hr = m.G5
	if j != hr {
		goto aH
	}
S:
	hs = m.G26
	eS = base.B2i32(j == hs)
aI:
	if eS == 0 {
		T = a3
		u = j
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ht <= ca {
		goto aJ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca + 1
	hu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hu+ca<<2))) = j
	T = a3
	u = j
	goto v
aL:
	cm = m.G1
	Fn8882(m, cm+72372, 762, cm+1770)
	a = m.M
	bb = 0
	bc = d
	bd = ad
	goto N
aM:
	if ac == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto g
x:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci + 1
aN:
	bi = 0
	p = m.Env.PyList_New(m, bi)
	a = m.M
	if p == bi {
		goto aL
	}
	cj = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cj != 0 {
		goto aA
	}
	bj = 0
	w = bj
	x = ad
	y = bi
	z = bj
	A = bj
	B = 764
	goto c
L:
	if l2 != 1 {
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ch {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ch + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aF
	ad = aF
	goto x
M:
	bh = 0
	fj = m.G1
	fk = Fn9043(m, l3, l1+l2<<2, d+88, bh, d+84, l2, bf, fj+72382, bh)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if fk < bh {
		goto aM
	}
	if l2 != 0 {
		ad = ac
		goto x
	}
	if ac != 0 {
		ad = ac
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aE + 72382
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aE + 107423
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aE+106803, d+64)
	a = m.M
	goto g
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cg + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	goto M
d:
	eW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eW {
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	if eX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if n == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	w = E
	x = H
	y = J
	z = I
	A = F
	B = G
	goto c
i:
	n = au
	E = Q
	s = b
	F = g
	G = av
	H = t
	I = S
	o = aw
	J = R
	goto d
U:
	cc = 764
	cd = 0
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eU {
		au = k
		av = cc
		aw = cd
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eV
	if eV != 0 {
		au = k
		av = cc
		aw = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	au = k
	av = cc
	aw = cd
	goto i
aQ:
	if cb != 0 {
		a4 = cb
		goto U
	}
	au = k
	av = 764
	aw = 0
	goto i
aD:
	cr = 764
	cs = 0
	aI = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aI == 0 {
		n = 0
		E = Q
		s = b
		F = g
		G = cr
		H = t
		I = S
		o = cs
		J = R
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	if ct == 0 {
		au = aI
		av = cr
		aw = cs
		goto i
	}
	bq = -1
	k = aI
	aJ = ct
	goto P
V:
	goto aQ
m:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	if u == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fA = m.G26
	if b == fA {
		goto Y
	}
	fB = m.G14
	if b == fB {
		goto Y
	}
	fC = m.G5
	if b != fC {
		goto aR
	}
Y:
	fD = m.G26
	cH = base.B2i32(b == fD)
aS:
	if cH != 0 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if cI <= 1073741823 {
		goto aU
	}
	ax = p
	ay = d
	ag = Q
	az = b
	ah = R
	ai = S
	aj = g
	goto l
aE:
	cy = m.T0[aJ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cy != 0 {
		a3 = T
		j = cy
		goto aG
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto m
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn8906(m, cz, fy)
	a = m.M
	if fz != 0 {
		goto aV
	}
	cb = u
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cx + 1
	bu = bt
	goto R
aF:
	if cu <= T {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cw {
		bu = bs
		goto R
	}
	bt = bs
	cx = cw
	goto Q
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aR:
	cG = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto aS
	}
	w = Q
	x = b
	y = R
	z = S
	A = g
	B = 765
	goto c
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = m.G11
	if cK == fE {
		goto aW
	}
	fF = m.G13
	if cK != fF {
		goto aX
	}
aW:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		h = b
		aL = cL
		bv = cL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 1
	cN = 0
	h = b
	aL = cN
	bv = cN
Z:
	K = Q
	L = R
	C = S
	U = bv
B:
	if aL != 0 {
		goto aY
	}
	fH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fI = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != fI {
		goto aZ
	}
	if cP <= U {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(fJ+U<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cQ < 1073741824 {
		cS = cQ
		by = bw
		goto aa
	}
	bz = bw
ab:
	D = bz
	aM = U + 1
a0:
	if L == 0 {
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	al = 0
	N = Fn9080(m, D, al, al)
	a = m.M
	if N != 0 {
		goto a1
	}
	n = 0
	E = K
	s = h
	F = g
	G = 768
	H = b
	I = C
	o = al
	J = D
	goto d
aU:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	ce = cJ
	a5 = p
	a6 = Q
	a7 = b
	a8 = R
	a9 = S
	ba = g
	goto O
ac:
	eO = 0
	n = eO
	E = eI
	s = eJ
	F = eM
	G = eN
	H = b
	I = eL
	o = eO
	J = eK
	goto d
ad:
	eI = eE
	eJ = eF
	eK = eG
	eL = eH
	eM = g
	eN = 767
	goto ac
aX:
	aK = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aK == 0 {
		w = Q
		x = b
		y = R
		z = S
		A = g
		B = 767
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	if cO == 0 {
		eE = Q
		eF = aK
		eG = R
		eH = S
		goto ad
	}
	h = aK
	aL = cO
	bv = -1
	goto Z
D:
	n = b7
	E = b8
	s = h
	F = g
	G = b9
	H = b
	I = N
	o = al
	J = D
	goto d
ae:
	gb = m.G5
	if c != gb {
		goto a2
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dx
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	ge = m.G6
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ao = Fn8870(m, gf, d+92, -2147483647)
	a = m.M
	aP = 776
	gg = m.G5
	if ao == dx {
		w = q
		x = b
		y = r
		z = gg
		A = g
		B = aP
		goto c
	}
	bF = 0
	Fn8915(m, ao, bF, bF, bF)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	gh = m.G5
	if 1073741823 < dy {
		w = q
		x = b
		y = r
		z = gh
		A = g
		B = aP
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	gi = m.G5
	if dz != 0 {
		w = q
		x = b
		y = r
		z = gi
		A = g
		B = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	gj = m.G5
	w = q
	x = b
	y = r
	z = gj
	A = g
	B = aP
	goto c
n:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if C != 0 {
		q = K
		r = L
		c = C
		goto ae
	}
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cX + 64012
	fN = m.G43
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cX+10539, d+16)
	a = m.M
	w = K
	x = b
	y = L
	z = 0
	A = g
	B = 775
	goto c
aY:
	cT = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cT != 0 {
		D = cT
		aM = U
		goto a0
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto n
	}
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = Fn8906(m, cU, fL)
	a = m.M
	if fM == 0 {
		eE = K
		eF = h
		eG = L
		eH = C
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(by))) = cS + 1
	bz = by
	goto ab
aZ:
	if cP <= U {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h+16+U<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cR {
		bz = bx
		goto ab
	}
	cS = cR
	by = bx
	goto aa
a1:
	if C == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fQ = m.G11
	if c2 == fQ {
		goto a3
	}
	fR = m.G13
	if c2 != fR {
		goto a4
	}
a3:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		bA = c3
		i = b
		aO = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c4 + 1
	c5 = 0
	bA = c5
	i = b
	aO = c5
ag:
	ae = bA
	af = K
a5:
	if aO != 0 {
		goto a6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fU = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fT != fU {
		goto a7
	}
	if c8 <= ae {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fV+ae<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c9 < 1073741824 {
		bD = bB
		db = c9
		goto ah
	}
	bE = bB
ai:
	di = ae + 1
	O = bE
a8:
	if af == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+56))
	if dm == 0 {
		goto a9
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn != 0 {
		goto ba
	}
a9:
	fZ = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	f0 = m.G1
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+71830, d)
	a = m.M
	b7 = i
	b8 = O
	b9 = 770
	goto D
a4:
	c6 = 769
	aN = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aN == 0 {
		n = 0
		E = K
		s = h
		F = g
		G = c6
		H = b
		I = N
		o = al
		J = D
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if c7 == 0 {
		b7 = aN
		b8 = K
		b9 = c6
		goto D
	}
	bA = -1
	i = aN
	aO = c7
	goto ag
bb:
	f6 = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ds {
		goto bc
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = ds + 1
bc:
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = m.G5
	if 1073741823 < dv {
		K = O
		L = D
		C = f8
		U = aM
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	f9 = m.G5
	if dw != 0 {
		K = O
		L = D
		C = f9
		U = aM
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ga = m.G5
	K = O
	L = D
	C = ga
	U = aM
	goto B
o:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	q = af
	r = D
	c = N
	goto ae
a6:
	dc = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dc != 0 {
		di = ae
		O = dc
		goto a8
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto o
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn8906(m, dd, fX)
	a = m.M
	if fY != 0 {
		goto bd
	}
	n = i
	E = af
	s = h
	F = g
	G = 769
	H = b
	I = N
	o = al
	J = D
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(bD))) = db + 1
	bE = bD
	goto ai
a7:
	if c8 <= ae {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i+16+ae<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < da {
		bE = bC
		goto ai
	}
	bD = bC
	db = da
	goto ah
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ba:
	do = 770
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[182])))
	am = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	if am == 0 {
		b7 = i
		b8 = O
		b9 = do
		goto D
	}
	dp = m.Env.PySequence_Contains(m, am, N)
	a = m.M
	if !(0 <= dp) {
		n = i
		E = O
		s = h
		F = g
		G = do
		H = b
		I = N
		o = am
		J = D
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if dp != 1 {
		ae = di
		af = O
		goto a5
	}
	goto bb
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dA <= aQ {
		goto an
	}
	if aQ <= dA>>1 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ + 1
	gk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aQ<<2))) = c
bf:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = m.G11
	if dC == gm {
		goto bg
	}
	gn = m.G13
	if dC != gn {
		goto bh
	}
bg:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		bG = dD
		l = b
		aS = dD
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dE + 1
	dF = 0
	bG = dF
	l = b
	aS = dF
ao:
	dH = 16
	aT = c + dH
	Z = bG
	V = g
ap:
	if aS != 0 {
		goto bi
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gr = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gq != gr {
		goto bj
	}
	if dI <= Z {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gs+Z<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dJ < 1073741824 {
		bJ = bH
		dL = dJ
		goto aq
	}
	bK = bH
ar:
	bL = Z + 1
	v = bK
bk:
	if V == 0 {
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dT = 780
	an = 0
	e = Fn9080(m, v, an, an)
	a = m.M
	if e != 0 {
		goto bl
	}
	n = 0
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = an
	J = r
	goto d
an:
	gl = m.Env.PyList_Append(m, p, c)
	a = m.M
	if gl != -1 {
		goto bf
	}
	w = q
	x = b
	y = r
	z = c
	A = g
	B = 777
	goto c
as:
	eI = q
	eJ = eC
	eK = r
	eL = c
	eM = eD
	eN = 779
	goto ac
bh:
	aR = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aR == 0 {
		w = q
		x = b
		y = r
		z = c
		A = g
		B = 779
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gp)+112))
	if dG == 0 {
		eC = aR
		eD = g
		goto as
	}
	bG = -1
	l = aR
	aS = dG
	goto ao
q:
	n = e
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = a2
	J = r
	goto d
bm:
	n = a1
	E = q
	s = l
	F = v
	G = 781
	H = b
	I = c
	o = 0
	J = r
	goto d
p:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto at
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	dQ = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dQ != 0 {
		bk = dQ
		bl = q
		bm = b
		bn = r
		bo = c
		bp = V
		b = bk
		Q = bl
		t = bm
		R = bn
		S = bo
		g = bp
		goto aB
	}
	w = q
	x = b
	y = r
	z = c
	A = V
	B = 764
	goto c
bi:
	dM = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dM != 0 {
		bL = Z
		v = dM
		goto bk
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto p
	}
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = Fn8906(m, dN, gu)
	a = m.M
	if gv == 0 {
		eC = l
		eD = V
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
	bK = bJ
	goto ar
bj:
	if dI <= Z {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+dH+Z<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dK {
		bK = bI
		goto ar
	}
	bJ = bI
	dL = dK
	goto aq
bl:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gw = m.G25
	if ap != gw {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G25
	if dU != gx {
		goto bo
	}
	hy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(hy, hz) != 0 {
		goto a
	}
	f = 1
b:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if f == 0 {
		Z = bL
		V = v
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	en = hn & 96
	if en == 32 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if eo == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if ep == 0 {
		goto H
	}
	b1 = 0
	ar = m.Env.PyLong_FromSsize_t(m, b1)
	a = m.M
	if ar == b1 {
		a1 = b1
		goto I
	}
	b2 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, v, ar, 0)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eq {
		P = b2
		goto e
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = er
	if er != 0 {
		P = b2
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	P = b2
e:
	eB = 0
	if eB <= P {
		Z = bL
		V = v
		goto ap
	}
	a1 = eB
I:
	goto bm
bp:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(hl-hm == 0)
	goto b
f:
	ek = 0
	if aa < ek {
		a2 = ek
		goto q
	}
	f = aa
	goto b
J:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aa = bZ
	goto f
h:
	Y = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if Y == 0 {
		a2 = an
		goto q
	}
	hg = m.G26
	if Y == hg {
		goto av
	}
	hh = m.G14
	if Y == hh {
		goto av
	}
	hi = m.G5
	if Y != hi {
		goto bq
	}
av:
	hj = m.G26
	aZ = base.B2i32(Y == hj)
br:
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ei {
		aa = aZ
		goto f
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej
	if ej != 0 {
		aa = aZ
		goto f
	}
	bZ = aZ
	b0 = Y
	goto J
a:
	f = 0
	goto b
bn:
	gF = m.G27
	if ap != gF {
		goto bs
	}
	if e == c {
		f = 1
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = m.G27
	if dZ != gG {
		goto bt
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != bN {
		goto bu
	}
	aq = int32(uint32(aV) >> 3)
bv:
	if aq == 0 {
		f = 1
		goto b
	}
	if aq == 1 {
		goto bp
	}
	d5 = aq << 2
	bO = c + 8 + d5
	bP = e + d5 + 8
	bQ = aq
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(bP)))
	gI = *(*int32)(unsafe.Add(a, uint32(bO)))
	d6 = gH - gI
	if uint32(bQ) < 2 {
		goto bx
	}
	d7 = -4
	if d6 == 0 {
		bO = bO + d7
		bP = bP + d7
		bQ = bQ + -1
		goto bw
	}
bx:
	f = base.B2i32(d6 == 0)
	goto b
bo:
	gy = m.G27
	if dU != gy {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bM) {
		goto by
	}
	dV = 1
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aC, base.F64_convert_i32_s(gz*(dV-bM&3))) != 0 {
		goto a
	}
	f = dV
	goto b
by:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto a
	}
	dW = bM & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(dW) {
		goto a
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto a
	}
bA:
	W = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if W == 0 {
		a2 = an
		goto q
	}
	gA = m.G26
	if W == gA {
		goto aw
	}
	gB = m.G14
	if W == gB {
		goto aw
	}
	gC = m.G5
	if W != gC {
		goto bB
	}
aw:
	gD = m.G26
	aU = base.B2i32(W == gD)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		aa = aU
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY == 0 {
		bZ = aU
		b0 = W
		goto J
	}
	aa = aU
	goto f
bz:
	if dW == 0 {
		goto a
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	gE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	aU = gE
	goto bC
bs:
	gQ = m.G33
	if ap != gQ {
		goto bD
	}
	if e != c {
		goto bE
	}
	f = 1
	goto b
bt:
	gJ = m.G25
	if dZ != gJ {
		goto h
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bR) {
		goto bF
	}
	d8 = 1
	gK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(aD, base.F64_convert_i32_s(gK*(d8-bR&3))) != 0 {
		goto a
	}
	f = d8
	goto b
bu:
	d0 = 3
	d1 = aV & d0
	if d1 != bN&d0 {
		f = 0
		goto b
	}
	d2 = 0
	d3 = 3
	d4 = int32(uint32(aV) >> (uint(d3) % 32))
	if base.B2i32(d4-int32(uint32(bN)>>(uint(d3)%32)) != d2)&base.B2i32(d1 != 1) != 0 {
		f = d2
		goto b
	}
	aq = d4
	goto bv
bF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aD)<<1) {
		goto a
	}
	d9 = bR & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bG
	}
	if 1 < uint32(d9) {
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		goto a
	}
bH:
	X = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if X == 0 {
		a2 = an
		goto q
	}
	gL = m.G26
	if X == gL {
		goto ax
	}
	gM = m.G14
	if X == gM {
		goto ax
	}
	gN = m.G5
	if X != gN {
		goto bI
	}
ax:
	gO = m.G26
	aW = base.B2i32(X == gO)
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		aa = aW
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb == 0 {
		bZ = aW
		b0 = X
		goto J
	}
	aa = aW
	goto f
bG:
	if d9 == 0 {
		goto a
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bH
bI:
	gP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	aW = gP
	goto bJ
bD:
	gU = m.G42
	if ap != gU {
		goto bK
	}
	if e != c {
		goto bL
	}
	f = 1
	goto b
bE:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G33
	if gR != gS {
		goto h
	}
	gT = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(gT != 0)
	goto b
bK:
	g5 = m.G38
	if ap != g5 {
		goto h
	}
	bW = 1
	if e == c {
		f = bW
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = m.G38
	if ee != g6 {
		goto bM
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX != g7 {
		goto a
	}
	if aX == 0 {
		f = bW
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if g8 != g9 {
		goto a
	}
	bX = 1
	if aX == bX {
		f = bX
		goto b
	}
	ha = m.Env.Memcmp(m, ef, eg, aX)
	a = m.M
	if ha != 0 {
		goto a
	}
	f = bX
	goto b
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G42
	if ec != gV {
		goto bN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != gW {
		goto a
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gX != gY {
		goto a
	}
	bT = 1
	if bS == bT {
		f = bT
		goto b
	}
	gZ = m.Env.Memcmp(m, e+16, aT, bS)
	a = m.M
	if gZ != 0 {
		goto a
	}
	f = bT
	goto b
bN:
	g0 = m.G38
	if ec != g0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bU != g1 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if g2 != g3 {
		goto a
	}
	bV = 1
	if bU == bV {
		f = bV
		goto b
	}
	g4 = m.Env.Memcmp(m, e+16, ed, bU)
	a = m.M
	if g4 != 0 {
		goto a
	}
	f = bV
	goto b
bM:
	hb = m.G42
	if ee != hb {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != hc {
		goto a
	}
	if aY == 0 {
		f = bW
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hd != he {
		goto a
	}
	bY = 1
	if aY == bY {
		f = bY
		goto b
	}
	hf = m.Env.Memcmp(m, eh, aT, aY)
	a = m.M
	if hf == 0 {
		f = bY
		goto b
	}
	goto a
bq:
	hk = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	aZ = hk
	goto br
H:
	es = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if es == 0 {
		goto bO
	}
	et = *(*int32)(unsafe.Add(a, uint32(es)+20))
	if et != 0 {
		eu = 0
		ho = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, v, eu, eu)
		a = m.M
		P = ho
		goto e
	}
bO:
	if en != 32 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if ev == 0 {
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if ew == 0 {
		goto K
	}
	b3 = 0
	as = m.Env.PyLong_FromSsize_t(m, b3)
	a = m.M
	if as == b3 {
		a1 = b3
		goto I
	}
	b4 = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, v, as, 0)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		P = b4
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ey
	if ey != 0 {
		P = b4
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	P = b4
	goto e
K:
	b5 = 0
	at = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	if at == b5 {
		a1 = b5
		goto I
	}
	b6 = m.Env.PyObject_DelItem(m, v, at)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		P = b6
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		P = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	P = b6
	goto e
aH:
	eR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if eR < 0 {
		cb = j
		goto V
	}
	eS = eR
	goto aI
aJ:
	hv = m.Env.PyList_Append(m, b, j)
	a = m.M
	if hv == 0 {
		T = a3
		u = j
		goto v
	}
	a4 = j
	goto U
}
func Fn12046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11830(m, l0)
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
	Fn12027(m)
	a = m.M
	Fn11819(m, eq+72469, b, eq+1278)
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
	gT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[183])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[187])))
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
	n = Fn11812(m, ah, dF, dG)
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
	dM = Fn12037(m, e, n)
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
	a6 = Fn12052(m, g4, g5)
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[188])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[189])))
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
	c3 = Fn12051(m, gr, c2)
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
	m.Env.PyErr_SetString(m, eC, eA+38801)
	a = m.M
	b = bh
	goto a
aC:
	bi = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[183])))
	aB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[184])))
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
	bl = Fn11826(m, aB)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[189])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = m.Env.PyNumber_Lshift(m, eJ, eK)
	a = m.M
	if H == 0 {
		b = 247
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = Fn12047(m, eL, H, 1)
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
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[189])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[190])))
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
	bB = Fn12048(m, h, w)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[183])))
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[184])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[186])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb
	an = 225
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	W = Fn11812(m, fd, d+20, -2147483647)
	a = m.M
	if W == bQ {
		b = an
		goto a
	}
	aH = 0
	Fn11853(m, W, aH, aH, aH)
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
	bM = Fn11826(m, aG)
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
	bV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[186])))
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
	bY = Fn12026(m, r, z)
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[191])))
	fo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fp = m.G33
	if fo == fp {
		l = ao
		goto a2
	}
	b5 = Fn12006(m, ao, fn)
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
	cq = Fn12050(m, b3, fB)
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
	aa = Fn11812(m, fA, d+12, -2147483647)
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
	Fn11853(m, aa, aL, aL, aL)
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
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[191])))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = m.G33
	if ft == fu {
		s = ap
		goto a6
	}
	b7 = 0
	b8 = Fn12006(m, ap, fs)
	a = m.M
	if b8 == b7 {
		Y = b7
		Z = b6
		goto V
	}
	s = b8
a6:
	b9 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[193])))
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
	X = Fn12049(m, d+16, 4, fx+fy+33, cb<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(cb)>>(uint(ce)%32))&cf|(ca<<(uint(cc)%32)>>(uint(cd)%32)+int32(uint32(ca)>>(uint(ce)%32))&cf))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fD
	ar = 230
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ab = Fn11812(m, fF, d+20, -2147483647)
	a = m.M
	if ab == cr {
		b = ar
		goto a
	}
	aM = 0
	Fn11853(m, ab, aM, aM, aM)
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
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[186])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[195])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[183])))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[196])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[197])))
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
	cz = Fn12034(m, fO)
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
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[186])))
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
	cF = Fn11826(m, aO)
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
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[198])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[183])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[199])))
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
	cL = Fn12034(m, f3)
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb
	au = 237
	gc = m.G34
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ae = Fn11812(m, gd, d+20, -2147483647)
	a = m.M
	if ae == cS {
		b = au
		goto a
	}
	aR = 0
	Fn11853(m, ae, aR, aR, aR)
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
	cR = Fn11826(m, aQ)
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
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[201])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[201])))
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
	f = Fn12052(m, gs, gt)
	a = m.M
	if f == 0 {
		b = c4
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = m.G27
	gv = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[189])))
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
	dA = Fn11826(m, a1)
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
	d5 = Fn11812(m, aj, d3, d4)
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
