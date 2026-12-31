//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p68"
	"unsafe"
)

func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fa, b, a3, fb, a4, a5, bN, a6, bO, a7, bP, a8, bQ, fc, fd, bR int32
	var fe, av, bS, a9, bT, ff, bU, fg, bV, ba, bW, fh, aw, bX, bb, fi int32
	var ax, fj, fk, fl, ay, bY, bZ, L, az, b0, b1, aA, b2, b3, b4, aB int32
	var b5, bc, bd, be, bf, b6, fm, aC, b7, bg, fn, b8, fo, b9, bh, fp int32
	var aD, ca, u, d, q, z, cb, cc, fq, X, fr, fs, N, ft, cd, ce int32
	var cf, fu, fv, fw, aE, cg, ch, aF, ci, cj, aG, ck, cl, cm, bi, fx int32
	var fy, fz, fA, cn, A, fB, fC, fD, fE, fF, bj, co, cp, cq, fG, cr int32
	var fH, cs, fI, fJ, r, fK, ct, fL, cu, cv, fM, fN, cw, cx, cy, fO int32
	var fP, fQ, fR, cz, cA, aH, cB, cC, cD, fS, fT, cE, cF, cG, v, fU int32
	var cH, fV, bk, fW, Y, cI, cJ, fX, fY, fZ, f0, f1, cK, cL, cM, cN int32
	var cO, B, cP, f2, f3, cQ, f4, f5, f6, C, cR, cS, cT, f7, f8, bl int32
	var bm, cU, cV, cW, cX, O, cY, cZ, Z, c, c0, c1, c2, c3, bn, f9 int32
	var c4, c5, ga, bo, gb, aa, c6, c7, gc, gd, ge, gf, gg, c8, D, c9 int32
	var gh, gi, da, gj, gk, gl, E, P, ab, ac, aI, db, dc, dd, Q, de int32
	var df, gm, gn, bp, bq, dg, dh, di, dj, dk, R, dl, ad, e, dm, dn int32
	var do, dp, ae, gp, dq, gq, aJ, gr, gs, gt, dr, gu, ds, dt, gv, gw int32
	var gx, gy, gz, du, dv, gA, dw, dx, gB, dy, gC, dz, gD, dA, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, br, gO, dB, dC, gP, dD, dE, gQ int32
	var gR, gS, dF, gT, dG, dH, gU, gV, dI, gW, gX, gY, dJ, dK, gZ, dL int32
	var g0, dM, g1, dN, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, w int32
	var hd, bs, l, he, F, hf, bt, dO, hg, bu, dP, hh, dQ, dR, G, hi int32
	var hj, hk, hl, hm, aK, dS, dT, hn, af, bv, dU, bw, dV, dW, dX, dY int32
	var ag, dZ, bx, by, bz, ho, hp, bA, d0, hq, hr, ah, hs, ht, ai, d1 int32
	var aL, x, d2, d3, d4, bB, d5, d6, bC, d7, d8, d9, ea, hu, aj, hv int32
	var eb, hw, ec, hx, n, o, p, ed, hy, bD, hz, ak, ee, ef, hA, hB int32
	var hC, eg, s, eh, ei, ej, ek, hD, hE, hF, hG, y, aM, el, hH, hI int32
	var bE, bF, em, en, eo, ep, S, al, eq, er, H, es, et, eu, ev, hJ int32
	var hK, hL, hM, ew, bG, bH, ex, ey, hN, hO, aN, ez, eA, I, hP, T int32
	var eB, hQ, hR, J, eC, eD, eE, hS, eF, eG, hT, hU, hV, hW, eH, eI int32
	var hX, am, an, ao, ap, eJ, hY, eK, hZ, h0, f, g, h, i, j, k int32
	var eL, U, aO, aP, aQ, aR, aS, aT, eM, eN, aq, bI, bJ, bK, ar, as int32
	var eO, eP, eQ, eR, eS, eT, aU, eU, aV, aW, aX, aY, eV, eW, t, V int32
	var K, eX, eY, aZ, eZ, e0, a0, e1, e2, a1, e3, e4, a2, e5, e6, at int32
	var au int32
	var e7, h1, h2 int64
	var h3, h4, e8, bL, h5, e9, bM, h6, W float64
	_, _, _, _, _, _ = fl, ft, fw, gM, ha, hW
	fa = m.G0
	b = fa - 160
	m.G0 = b
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e7
	a3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fb
	h1 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h2
	if l3 == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto u
	}
	if a4 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 73086
	ft = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aJ
	}
	cd = N + 7868
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	if l2 < 1 {
		goto aL
	}
	ce = 4
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	if l2 < 1 {
		goto aN
	}
	cf = N + 29262
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	fu = m.G16
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, N+106450, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		goto w
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj
	if cj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG == 0 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ck {
		goto x
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cl
	if cl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
x:
	cm = m.G1
	Fn619(m, cm+73038, 204, cm+2155)
	a = m.M
	at = b
	au = 0
f:
	m.G0 = at + 160
	return au
g:
	eX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eX {
		goto W
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eY
	if eY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if aZ == 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eZ {
		goto y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e0
	if e0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+116))
	if a0 == 0 {
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+120))
	if a1 == 0 {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e3 {
		goto A
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e4
	if e4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+124))
	if a2 == 0 {
		at = t
		au = K
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e5 {
		at = t
		au = K
		goto f
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e6
	if e6 != 0 {
		at = t
		au = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	at = t
	au = K
	goto f
X:
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eV {
		t = aW
		V = aX
		K = aY
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW
	if eW != 0 {
		t = aW
		V = aX
		K = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	t = aW
	V = aX
	K = aY
	goto g
h:
	eU = m.G1
	Fn619(m, eU+73038, aU, eU+2155)
	a = m.M
	aV = u
	aW = b
	aX = d
	aY = 0
	goto X
Y:
	if ar == 0 {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	if as == 0 {
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eQ {
		goto C
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eR
	if eR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	if aq == 0 {
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eS {
		goto D
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eT
	if eT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	if bI == 0 {
		t = b
		V = bJ
		K = bK
		goto g
	}
	aV = bI
	aW = b
	aX = bJ
	aY = bK
	goto X
i:
	eM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eM {
		goto Z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eN
	if eN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	aq = aT
	bI = aO
	bJ = aP
	bK = aS
	ar = aQ
	as = aR
	goto Y
a:
	eL = m.G1
	Fn619(m, eL+73038, h, eL+2155)
	a = m.M
	U = v
	aO = f
	aP = g
	aQ = i
	aR = j
	aS = 0
	aT = k
	goto i
E:
	eJ = *(*int32)(unsafe.Add(a, uint32(am)))
	hY = m.G5
	if eJ <= 1073741823 {
		goto aP
	}
	f = hY
	g = d
	h = an
	i = ao
	j = ap
	k = 0
	goto a
aa:
	hX = m.G5
	f = hX
	g = d
	h = 229
	i = c
	j = e
	k = ae
	goto a
j:
	ed = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[3])))
	bD = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	hz = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bD, hz)
	a = m.M
	if ak == 0 {
		goto aQ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ee {
		s = ak
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee + 1
	s = ak
ab:
	eh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+52))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	if ej == 0 {
		goto ac
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if ek == 0 {
		goto ac
	}
	hD = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, s, n)
	a = m.M
	y = hD
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if y == 0 {
		goto aR
	}
	if 1073741823 < aM {
		goto ae
	}
	el = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	hH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hI = m.G32
	if hH == hI {
		goto aS
	}
	S = 0
	al = y
	eq = b + 132
	er = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	H = Fn611(m, al, eq, er)
	a = m.M
	if S == 0 {
		goto F
	}
	es = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < es {
		goto F
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = et
	if et != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	eu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eu {
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ev
	if ev != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	if H == 0 {
		goto G
	}
	hJ = m.G26
	if d == hJ {
		goto ag
	}
	hK = m.G14
	if d == hK {
		goto ag
	}
	hL = m.G5
	if d != hL {
		goto aU
	}
ag:
	hM = m.G26
	ey = base.B2i32(d == hM)
aV:
	if ey != 0 {
		goto aW
	}
	I = d
H:
	hP = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[5])))
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	J = m.Env.PyObject_VectorcallMethod(m, hR, b+128, int32(-2147483643), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	if J == 0 {
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hS = m.G33
	if eE != hS {
		goto aY
	}
	U = v
	aO = n
	aP = I
	aQ = o
	aR = p
	aS = J
	aT = H
	goto i
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto ai
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	gm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gn = m.G32
	if gm == gn {
		goto a0
	}
	dk = b + 132
	R = 0
	dl = -2147483647
	ad = E
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	e = Fn611(m, ad, dk, dl)
	a = m.M
	if R == 0 {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	do = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	ae = 0
	gp = m.G5
	if e != 0 {
		goto a2
	}
	f = gp
	g = d
	h = 227
	i = c
	j = 0
	k = ae
	goto a
l:
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	dd = m.G1
	Fn619(m, dd+73038, aI, dd+2155)
	a = m.M
	Q = 0
	if ab != 0 {
		U = ab
		aO = u
		aP = d
		aQ = ac
		aR = Q
		aS = Q
		aT = Q
		goto i
	}
	aq = Q
	bI = u
	bJ = d
	bK = Q
	ar = ac
	as = Q
	goto Y
m:
	fU = m.G5
	if u == fU {
		goto a3
	}
	n = u
	o = 0
	p = 0
	goto j
a4:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cD + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	cE = m.Env.PyObject_VectorcallMethod(m, fT, b+128, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	if cE != 0 {
		v = cE
		goto m
	}
	aU = 224
	goto h
n:
	fG = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[7])))
	fH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cs == 0 {
		goto a6
	}
	fI = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, z, cr)
	a = m.M
	r = fI
a7:
	if r != 0 {
		goto a8
	}
	aU = 222
	goto h
am:
	if cq == 0 {
		goto a4
	}
	goto n
o:
	cn = 221
	A = m.Env.PyObject_RichCompare(m, q, X, int32(2))
	a = m.M
	if A == 0 {
		aU = cn
		goto h
	}
	fB = m.G26
	if A == fB {
		goto an
	}
	fC = m.G14
	if A == fC {
		goto an
	}
	fD = m.G5
	if A != fD {
		goto a9
	}
an:
	fE = m.G26
	bj = base.B2i32(A == fE)
ba:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	if bj < 0 {
		aU = cn
		goto h
	}
	cq = bj
	goto am
bb:
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fx = m.G25
	if bi == fx {
		goto o
	}
	fy = m.G27
	if bi != fy {
		goto bc
	}
	if q == X {
		goto n
	}
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cb + 1
bd:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
be:
	fq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[8])))
	fr = m.G5
	if X != fr {
		goto bb
	}
	fs = m.G5
	if q != fs {
		goto o
	}
	goto n
R:
	L = 0
	switch l2 + -1 {
	case 0:
		bc = L
		bd = L
		be = L
		goto ap
	case 1:
		b3 = L
		b4 = L
		goto aq
	case 2:
		b1 = L
		goto ar
	case 3:
		goto bf
	default:
		goto aI
	}
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
S:
	fc = m.G1
	fd = Fn705(m, l3, l1+l2<<2, b+128, b+112, l2, a4, fc+73086)
	a = m.M
	if fd < 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bR != 0 {
		a9 = bR
		goto bg
	}
	fe = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[9])))
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	a9 = av
bg:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bT != 0 {
		ba = bT
		goto bi
	}
	ff = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < bU {
		goto bj
	}
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(fg))) = bU + 1
bj:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	ba = bV
bi:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bW != 0 {
		bb = bW
		goto bk
	}
	fh = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[10])))
	bX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bX {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bX + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	bb = aw
bk:
	if l2 != 0 {
		u = ba
		d = bb
		q = a9
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fi != 0 {
		u = ba
		d = bb
		q = a9
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 73086
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 107070
	fj = m.G16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, ax+106450, b+80)
	a = m.M
	goto u
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bQ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bQ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto S
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bP + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	goto T
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	goto U
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bN {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bN + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	goto V
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b6 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	if be != 0 {
		bg = be
		goto br
	}
	fm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[9])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b7 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	bg = aC
br:
	if bc != 0 {
		bh = bc
		goto bt
	}
	fn = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < b8 {
		goto bu
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = b8 + 1
bu:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	bh = b9
bt:
	if bd != 0 {
		u = bh
		d = bd
		q = bg
		goto p
	}
	fp = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[10])))
	ca = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ca {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ca + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	u = bh
	d = aD
	q = bg
	goto p
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b5 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	bc = b4
	bd = b3
	be = aB
	goto ap
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	b3 = b1
	b4 = aA
	goto aq
bf:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b0 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	b1 = az
	goto ar
aJ:
	cd = N + 8549
	goto aK
aL:
	ce = 1
	goto aM
aN:
	cf = N + 107070
	goto aO
bc:
	fz = m.G33
	if bi != fz {
		goto o
	}
	if q == X {
		goto n
	}
	fA = m.Env.PyUnicode_Equal(m, q, X)
	a = m.M
	cq = base.B2i32(fA != 0)
	goto am
a9:
	fF = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bj = fF
	goto ba
a6:
	fJ = m.Env.PyObject_GetAttr(m, z, cr)
	a = m.M
	r = fJ
	goto a7
a8:
	fK = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[11])))
	fL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fL)+64))
	if cu == 0 {
		goto bz
	}
	cv = 222
	fM = m.G1
	fN = m.Env.Py_EnterRecursiveCall(m, fM+14230)
	a = m.M
	if fN == 0 {
		goto bA
	}
	cw = 0
	P = r
	ab = cw
	ac = cw
	aI = cv
	goto l
as:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		v = aH
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		v = aH
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	v = aH
	goto m
bz:
	cz = 0
	cA = m.Env.PyObject_Call(m, r, ct, cz)
	a = m.M
	if cA != 0 {
		aH = cA
		goto as
	}
	P = r
	ab = 0
	ac = cz
	aI = 222
	goto l
bA:
	cx = 0
	cy = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, r, ct, cx)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cy != 0 {
		aH = cy
		goto as
	}
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO != 0 {
		goto bB
	}
	fP = m.G1
	fQ = m.G24
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m.Env.PyErr_SetString(m, fR, fP+53042)
	a = m.M
bB:
	P = r
	ab = 0
	ac = cx
	aI = cv
	goto l
a3:
	cH = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[12])))
	fW = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bk, fW)
	a = m.M
	if Y == 0 {
		goto bC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cI {
		B = Y
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI + 1
	B = Y
at:
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f2 = m.G9
	f3 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
	if cP == f2 {
		goto bD
	}
	f4 = m.G10
	if cP != f4 {
		goto bE
	}
bD:
	f5 = Fn743(m, B, cQ)
	a = m.M
	C = f5
bF:
	if C != 0 {
		goto bG
	}
	cR = 0
	am = B
	an = 226
	ao = cR
	ap = cR
	goto E
bC:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto au
	}
	fX = m.G20
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.G5
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cJ, fY)
	a = m.M
	if f0 != 0 {
		goto bH
	}
	cL = fZ
	cM = 226
	cN = 0
bI:
	cO = 0
	f = cL
	g = d
	h = cM
	i = cN
	j = cO
	k = cO
	goto a
au:
	f1 = m.G5
	cK = Fn622(m, bk)
	a = m.M
	if cK != 0 {
		B = cK
		goto at
	}
	cL = f1
	cM = 226
	cN = 0
	goto bI
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bE:
	f6 = m.Env.PyObject_GetItem(m, B, cQ)
	a = m.M
	C = f6
	goto bF
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto av
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f8 = m.G32
	if f7 == f8 {
		goto bJ
	}
	O = 0
	cY = b + 132
	cZ = -2147483647
	Z = C
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	c = Fn611(m, Z, cY, cZ)
	a = m.M
	if O == 0 {
		goto J
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto aw
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	bn = 0
	f9 = m.G5
	if c != 0 {
		goto bL
	}
	c4 = 0
	f = f9
	g = d
	h = 226
	i = c4
	j = bn
	k = c4
	goto a
bJ:
	bl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cU + 1
bM:
	cV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cV + 1
bN:
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ax
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	O = bm
	cY = b + 128
	cZ = 2
	Z = bl
	goto bK
bL:
	c5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[12])))
	gb = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bo, gb)
	a = m.M
	if aa == 0 {
		goto bO
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		D = aa
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6 + 1
	D = aa
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gh = m.G9
	gi = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[14])))
	if c9 == gh {
		goto bP
	}
	gj = m.G10
	if c9 != gj {
		goto bQ
	}
bP:
	gk = Fn743(m, D, da)
	a = m.M
	E = gk
bR:
	if E != 0 {
		goto aZ
	}
	P = D
	ab = v
	ac = c
	aI = 227
	goto l
bO:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto az
	}
	gc = m.G20
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.G5
	gf = m.Env.PyErr_GivenExceptionMatches(m, c7, gd)
	a = m.M
	if gf != 0 {
		goto bS
	}
	f = ge
	g = d
	h = 227
	i = c
	j = bn
	k = 0
	goto a
az:
	gg = m.G5
	c8 = Fn622(m, bo)
	a = m.M
	if c8 != 0 {
		D = c8
		goto ay
	}
	f = gg
	g = d
	h = 227
	i = c
	j = bn
	k = 0
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bQ:
	gl = m.Env.PyObject_GetItem(m, D, da)
	a = m.M
	E = gl
	goto bR
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dg {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dg + 1
bT:
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh + 1
bU:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto aA
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	dk = b + 128
	R = bq
	dl = 2
	ad = bp
	goto a1
a2:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = m.G25
	if dq != gq {
		goto bV
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = m.G25
	if aJ != gr {
		goto bW
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gs = m.Env.PyFloat_FromDouble(m, base.F64_sub(h3, h4))
	a = m.M
	w = gs
c:
	hd = m.G5
	if w != 0 {
		l = w
		goto d
	}
	f = hd
	g = d
	h = 229
	i = c
	j = e
	k = ae
	goto a
d:
	he = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[15])))
	hf = m.G5
	if F == hf {
		goto aB
	}
	bt = 0
	if l == F {
		x = bt
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hg = m.G25
	if dO != hg {
		goto bX
	}
	W = *(*float64)(unsafe.Add(a, uint32(l)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 15 < uint32(bu) {
		goto bY
	}
	dP = 1
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if base.F64_lt(W, base.F64_convert_i32_s(hh*(dP-bu&3))) != 0 {
		x = dP
		goto b
	}
K:
	x = 0
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto aC
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	if x == 0 {
		goto bZ
	}
	d4 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[13])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= d5 {
		aj = bB
		goto aD
	}
	d8 = d5
	d9 = bB
	ea = d4 + 909536
b0:
	*(*int32)(unsafe.Add(a, uint32(d9))) = d8 + 1
	hu = *(*int32)(unsafe.Add(a, uint32(ea)))
	aj = hu
aD:
	hv = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < eb {
		n = aj
		o = c
		p = e
		goto j
	}
	hw = m.G5
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = ec
	if ec != 0 {
		n = aj
		o = c
		p = e
		goto j
	}
	hx = m.G5
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	n = aj
	o = c
	p = e
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	l = c
	goto d
bV:
	gN = m.G27
	if dq != gN {
		goto b1
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = m.G27
	if br != gO {
		goto b2
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dB) {
		goto b3
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dC) {
		goto aE
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dD = gP * (1 - dC&3)
	if dD != 0 {
		goto b4
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dE {
		l = c
		goto d
	}
	bs = dE
	goto L
bW:
	gt = m.G27
	if aJ != gt {
		goto b5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dr) {
		goto b6
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = gu * (1 - dr&3)
	if ds != 0 {
		goto b7
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if dt < 1073741824 {
		bs = dt
		goto L
	}
	l = c
	goto d
b5:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if gy&1 == 0 {
		goto M
	}
	gz = m.G25
	du = *(*int32)(unsafe.Add(a, uint32(gz)+48))
	if du == 0 {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto M
	}
	gA = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	w = gA
	goto c
N:
	h5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gx = m.Env.PyFloat_FromDouble(m, base.F64_sub(h5, bL))
	a = m.M
	w = gx
	goto c
b7:
	bL = base.F64_convert_i32_s(ds)
	goto N
b6:
	e8 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(e8, float64(-1)) != 0 {
		bL = e8
		goto N
	}
	gv = m.G5
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		bL = float64(-1)
		goto N
	}
	f = gv
	g = d
	h = 229
	i = c
	j = e
	k = ae
	goto a
M:
	dw = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	if dw == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto q
	}
	gB = m.G39
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gB != dy {
		w = dy
		goto c
	}
	gC = m.G39
	dz = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dz {
		goto q
	}
	gD = m.G39
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dA
	if dA != 0 {
		goto q
	}
	gE = m.G39
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+106850, b+48)
	a = m.M
	goto aa
O:
	h6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hc = m.Env.PyFloat_FromDouble(m, base.F64_sub(bM, h6))
	a = m.M
	w = hc
	goto c
b1:
	hb = m.Env.PyNumber_Subtract(m, c, e)
	a = m.M
	w = hb
	goto c
P:
	dJ = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if dJ == 0 {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if dK == 0 {
		goto r
	}
	gZ = m.G39
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gZ != dL {
		w = dL
		goto c
	}
	g0 = m.G39
	dM = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < dM {
		goto r
	}
	g1 = m.G39
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = dN
	if dN != 0 {
		goto r
	}
	g2 = m.G39
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g4
	g7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, g7+106850, b+64)
	a = m.M
	goto aa
b2:
	gV = m.G25
	if br != gV {
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dI) {
		goto b8
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = base.F64_convert_i32_s(gW * (1 - dI&3))
	goto O
aE:
	gT = m.G27
	dG = *(*int32)(unsafe.Add(a, uint32(gT)+48))
	if dG == 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH == 0 {
		goto P
	}
	gU = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	w = gU
	goto c
b3:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gS&1 == 0 {
		goto aE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if dF < 1073741824 {
		bs = dF
		goto L
	}
	l = c
	goto d
b4:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gR = m.Env.PyLong_FromSsize_t(m, gQ*(1-dB&3)-dD)
	a = m.M
	w = gR
	goto c
b8:
	e9 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(e9, float64(-1)) != 0 {
		bM = e9
		goto O
	}
	gX = m.G5
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		bM = float64(-1)
		goto O
	}
	f = gX
	g = d
	h = 229
	i = c
	j = e
	k = ae
	goto a
s:
	x = int32(uint32(aL) >> 31)
	goto b
Q:
	if ai == 0 {
		x = bt
		goto b
	}
	if af&2 != 0 {
		goto b9
	}
	d1 = ai
ca:
	aL = d1
	goto s
cb:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ai = hs - ht
	goto Q
t:
	if 0 <= ah {
		x = ah
		goto b
	}
	am = l
	an = 229
	ao = c
	ap = e
	goto E
aB:
	hq = m.Env.PyObject_RichCompare(m, l, F, int32(0))
	a = m.M
	hr = Fn741(m, hq)
	a = m.M
	ah = hr
	goto t
bX:
	hn = m.G27
	if dO != hn {
		goto aB
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af != bv {
		goto cc
	}
	ag = int32(uint32(af) >> 3)
cd:
	if ag == 0 {
		x = bt
		goto b
	}
	if ag == 1 {
		goto cb
	}
	dZ = ag<<2 + 8
	bx = ag
	by = l + dZ
	bz = F + dZ
ce:
	ho = *(*int32)(unsafe.Add(a, uint32(by)))
	hp = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = ho - hp
	if uint32(bx) < 2 {
		ai = bA
		goto Q
	}
	d0 = -4
	if bA == 0 {
		bx = bx + -1
		by = by + d0
		bz = bz + d0
		goto ce
	}
	ai = bA
	goto Q
bY:
	if uint64(base.I64_reinterpret_f64(W)<<1) < 18437736874454810624 {
		goto cf
	}
	if base.F64_lt(W, float64(0)) == 0 {
		goto K
	}
	x = 1
	goto b
cf:
	dQ = bu & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto cg
	}
	dR = 1
	if uint32(dR) < uint32(dQ) {
		goto K
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		x = dR
		goto b
	}
ch:
	G = m.Env.PyObject_RichCompare(m, l, F, int32(0))
	a = m.M
	if G != 0 {
		goto ci
	}
	am = l
	an = 229
	ao = c
	ap = e
	goto E
cg:
	if dQ == 0 {
		x = 1
		goto b
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto K
	}
	goto ch
ci:
	hi = m.G26
	if G == hi {
		goto aF
	}
	hj = m.G14
	if G == hj {
		goto aF
	}
	hk = m.G5
	if G != hk {
		goto cj
	}
aF:
	hl = m.G26
	aK = base.B2i32(G == hl)
ck:
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		ah = aK
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		ah = aK
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ah = aK
	goto t
cj:
	hm = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	aK = hm
	goto ck
cc:
	dU = 3
	bw = af & dU
	dV = bv & dU
	if !(uint32(bw) <= uint32(dV)) {
		aL = -1
		goto s
	}
	if !(uint32(dV) <= uint32(bw)) {
		aL = 1
		goto s
	}
	dW = 3
	dX = int32(uint32(af) >> (uint(dW) % 32))
	dY = (dX - int32(uint32(bv)>>(uint(dW)%32))) * (1 - bw)
	if dY != 0 {
		aL = dY
		goto s
	}
	ag = dX
	goto cd
b9:
	d1 = 0 - ai
	goto ca
bZ:
	d6 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d7 {
		aj = bC
		goto aD
	}
	d8 = d7
	d9 = bC
	ea = d6 + 909340
	goto b0
G:
	f = n
	g = d
	h = 230
	i = o
	j = p
	k = 0
	goto a
aQ:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cl
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, ef, hB)
	a = m.M
	if hC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eg = Fn622(m, bD)
	a = m.M
	if eg == 0 {
		goto G
	}
	s = eg
	goto ab
ac:
	if ei == 0 {
		goto cm
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if hE != 0 {
		hF = Fn713(m, s, n)
		a = m.M
		y = hF
		goto ad
	}
cm:
	hG = Fn714(m, s, n)
	a = m.M
	y = hG
	goto ad
aR:
	bG = 0
	bH = 230
	if 1073741823 < aM {
		f = n
		g = d
		h = bH
		i = o
		j = p
		k = bG
		goto a
	}
	ex = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		f = n
		g = d
		h = bH
		i = o
		j = p
		k = bG
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = n
	g = d
	h = bH
	i = o
	j = p
	k = bG
	goto a
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	em = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < em {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = em + 1
cn:
	en = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < en {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = en + 1
co:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto aG
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	S = bF
	al = bE
	eq = b + 128
	er = 2
	goto aT
aU:
	ew = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ew {
		ey = ew
		goto aV
	}
	f = n
	g = d
	h = 231
	i = o
	j = p
	k = H
	goto a
aW:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[16])))
	aN = m.Env.PyNumber_Add(m, hO, d)
	a = m.M
	if aN == 0 {
		f = n
		g = d
		h = 232
		i = o
		j = p
		k = H
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		I = aN
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		I = aN
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = aN
	goto H
k:
	f = n
	g = I
	h = 233
	i = o
	j = p
	k = H
	goto a
aY:
	eF = m.G5
	if J == eF {
		U = v
		aO = n
		aP = I
		aQ = o
		aR = p
		aS = eF
		aT = H
		goto i
	}
	eG = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hT
	hU = m.G16
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, eG+29027, b+32)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eH {
		goto k
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eI
	if eI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto k
aP:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eK
	hZ = m.G5
	if eK != 0 {
		f = hZ
		g = d
		h = an
		i = ao
		j = ap
		k = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	h0 = m.G5
	f = h0
	g = d
	h = an
	i = ao
	j = ap
	k = 0
	goto a
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, eS, c, eT, aR, aS, ba, eU, eV, L, aw, eW, eX, eY, ax, bb int32
	var b, eZ, bc, e0, bd, e1, ay, e2, e3, e4, be, bf, e5, t, e6, bg int32
	var e7, bh, e8, e9, A, bi, bj, bk, bl, bm, bn, fa, fb, fc, fd, e int32
	var bo, bp, bq, br, bs, fe, bt, ff, fg, fh, fi, ai, aT, bu, bv, fj int32
	var bw, fk, fl, fm, fn, fo, bx, fp, by, fq, aj, bz, fr, bA, az, bB int32
	var bC, bD, bE, bF, fs, bG, ft, bH, fu, fv, j, bI, fw, fx, ab, aU int32
	var bJ, bK, bL, fy, fz, fA, fB, fC, fD, fE, fF, bM, bN, fG, ac, F int32
	var bO, bP, fH, bQ, fI, bR, fJ, fK, bS, bT, bU, bV, bW, bX, fL, fM int32
	var aA, bY, bZ, b0, b1, fN, aV, b2, fO, fP, d, aB, fQ, b3, fR, b4 int32
	var fS, fT, y, fU, b5, fV, b6, fW, fX, N, aC, aW, b7, b8, b9, ad int32
	var ca, cb, cc, cd, ce, cf, cg, fY, fZ, aD, ch, ci, cj, f0, ck, f1 int32
	var cl, f2, f3, u, f4, cm, f5, cn, f6, f7, B, co, cp, cq, cr, f8 int32
	var f9, ga, gb, f, cs, ct, cu, cv, cw, gc, cx, gd, ge, gf, gg, ak int32
	var aX, cy, cz, gh, cA, gi, gj, gk, gl, gm, cB, gn, cC, gp, al, cD int32
	var gq, cE, cF, cG, aE, cH, cI, gr, aF, gs, cJ, gt, gu, O, gv, gw int32
	var cK, P, cL, cM, gx, cN, gy, cO, gz, gA, cP, cQ, cR, cS, gB, cT int32
	var gC, gD, v, gE, cU, gF, cV, gG, gH, C, cW, cX, cY, cZ, gI, gJ int32
	var gK, gL, g, c0, c1, c2, c3, c4, gM, c5, gN, gO, gP, gQ, am, aY int32
	var c6, c7, gR, c8, gS, gT, gU, gV, gW, c9, gX, da, gY, an, gZ, db int32
	var aG, dc, dd, g0, aH, g1, de, g2, g3, k, df, g4, g5, ae, aZ, dg int32
	var dh, di, g6, g7, g8, g9, ha, hb, hc, hd, he, dj, hf, hg, w, hh int32
	var dk, hi, dl, hj, hk, D, dm, dn, do, dp, dq, dr, hl, hm, hn, ho int32
	var h, ds, dt, du, dv, dw, hp, dx, hq, hr, hs, ht, ao, a0, dy, dz int32
	var hu, dA, hv, hw, hx, hy, hz, dB, hA, dC, hB, ap, dD, hC, dE, dF int32
	var dG, hD, aI, dH, dI, hE, dJ, hF, dK, hG, hH, l, dL, hI, hJ, af int32
	var a1, dM, dN, dO, hK, hL, hM, hN, hO, hP, hQ, hR, dP, dQ, hS, hT int32
	var Q, dR, dS, dT, dU, hU, dV, hV, dW, hW, hX, R, dX, hY, hZ, dY int32
	var S, dZ, d0, h0, d1, h1, d2, h2, h3, d3, d4, d5, d6, d7, d8, z int32
	var d9, ea, eb, ec, h4, ag, G, ed, ee, h5, ef, h6, eg, h7, h8, eh int32
	var ei, ej, a2, ah, H, ek, el, h9, em, ia, en, ib, ic, eo, ep, eq int32
	var er, es, a3, a4, E, et, eu, id, ie, aJ, ev, ew, ex, ey, aK, aL int32
	var aM, aN, T, U, V, W, X, ez, eA, aq, ar, as, at, o, p, q int32
	var r, eB, eC, Y, Z, aa, I, J, K, eD, eE, n, i, eF, eG, a5 int32
	var ig, a6, aO, aP, a7, eH, a8, eI, x, s, aQ, eJ, eK, eL, au, av int32
	var ih, ii, ij, eM, eN, ik, il, eO, eP, im, in, eQ, eR int64
	var io, ip, iq float64
	_, _ = eY, e4
	a9 = 0
	eS = m.G0
	c = eS - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a9
	eT = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ih
	if l3 == a9 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto e
	}
	if aR == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 44508
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay + 107070
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, ay+106450, c)
	a = m.M
e:
	eL = m.G1
	Fn1193(m, eL+44477, 333, eL+2429)
	a = m.M
	au = 0
	av = c
l:
	m.G0 = av + 64
	return au
E:
	if t != 0 {
		goto az
	}
	a8 = 338
F:
	eI = m.G1
	Fn1193(m, eI+44477, a8, eI+2429)
	a = m.M
	x = 0
	s = c
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if aQ == 0 {
		au = x
		av = s
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		au = x
		av = s
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		au = x
		av = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	au = x
	av = s
	goto l
aA:
	e5 = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	t = e5
	goto E
aB:
	if L == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
t:
	eZ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[18])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bd == 0 {
		goto aA
	}
	e1 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	t = e1
	goto E
C:
	if l2 != 1 {
		goto ay
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	b = ax
	goto t
D:
	eU = m.G1
	eV = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, aR, eU+44508)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if eV < 0 {
		goto aB
	}
	if l2 != 0 {
		b = L
		goto t
	}
	if L != 0 {
		b = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw + 44508
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw + 107070
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aw+106450, c+32)
	a = m.M
	goto e
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ba + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	goto D
az:
	e6 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[19])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bh == 0 {
		goto aE
	}
	e8 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	A = e8
aF:
	bi = 338
	bj = 0
	if A != 0 {
		goto aG
	}
	aK = 0
	aL = t
	aM = bi
	aN = bj
u:
	T = 0
	U = aK
	V = aL
	W = aM
	X = aN
m:
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ez {
		aq = T
		ar = U
		as = W
		at = X
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eA
	if eA != 0 {
		aq = T
		ar = U
		as = W
		at = X
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = T
	ar = U
	as = W
	at = X
v:
	if aq == 0 {
		Y = ar
		Z = as
		aa = at
		goto g
	}
	o = aq
	p = ar
	q = as
	r = at
b:
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		Y = p
		Z = q
		aa = r
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eC
	if eC != 0 {
		Y = p
		Z = q
		aa = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = p
	Z = q
	aa = r
g:
	if Y == 0 {
		n = Z
		i = aa
		goto a
	}
	I = Y
	J = Z
	K = aa
h:
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		n = J
		i = K
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		n = J
		i = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = J
	i = K
a:
	eF = m.G1
	Fn1193(m, eF+44477, n, eF+2429)
	a = m.M
	if i != 0 {
		eG = c
		a5 = i
		goto G
	}
	x = 0
	s = c
	goto c
aE:
	e9 = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	A = e9
	goto aF
H:
	if 1073741823 < a6 {
		x = aO
		s = aP
		goto c
	}
	eH = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eH
	if eH != 0 {
		x = aO
		s = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	x = aO
	s = aP
	goto c
G:
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ig
	aO = 0
	aP = eG
	a7 = a5
	goto H
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if bm == 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto I
	}
	fa = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, t, A)
	a = m.M
	e = fa
J:
	if e != 0 {
		goto aH
	}
	T = A
	U = 0
	V = t
	W = bi
	X = bj
	goto m
I:
	if bl == 0 {
		goto aI
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if fb != 0 {
		fc = Fn1275(m, t, A)
		a = m.M
		e = fc
		goto J
	}
aI:
	fd = Fn1276(m, t, A)
	a = m.M
	e = fd
	goto J
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bs = 0
	fe = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[20])))
	if e == bt {
		az = bs
		goto w
	}
	ff = m.G5
	if e == ff {
		goto M
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fh = m.G33
	if fg != fh {
		goto aJ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi != 1 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = ai & 32
	bu = int32(uint32(ai)>>2) & 7
	if bu == 1 {
		goto aK
	}
	if bu != 2 {
		goto aL
	}
	if aT == 0 {
		goto aM
	}
	if ai&64 != 0 {
		goto aN
	}
	bv = 28
aO:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(e+bv))))
	aj = fj
n:
	if aj == 60 {
		az = bs
		goto w
	}
M:
	az = 1
w:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if az == 0 {
		goto aP
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		x = bD
		s = c
		goto c
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	x = bF
	s = c
	goto c
aJ:
	bz = 0
	fr = m.Env.PyObject_RichCompare(m, e, bt, int32(3))
	a = m.M
	bA = Fn1252(m, fr)
	a = m.M
	if bz <= bA {
		az = bA
		goto w
	}
	Y = e
	Z = 338
	aa = bz
	goto g
aL:
	if aT == 0 {
		goto aQ
	}
	if ai&64 != 0 {
		goto aR
	}
	bx = 28
aS:
	by = e + bx
aT:
	fq = *(*int32)(unsafe.Add(a, uint32(by)))
	aj = fq
	goto n
aM:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	aj = fo
	goto n
aK:
	if aT == 0 {
		goto aU
	}
	if ai&64 != 0 {
		goto aV
	}
	bw = 28
aW:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw))))
	aj = fk
	goto n
aN:
	bv = 20
	goto aO
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	aj = fm
	goto n
aV:
	bw = 20
	goto aW
aQ:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	by = fp
	goto aT
aR:
	bx = 20
	goto aS
aP:
	fs = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[19])))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if bH == 0 {
		goto aX
	}
	fu = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, b, bG)
	a = m.M
	j = fu
aY:
	if j != 0 {
		goto aZ
	}
	a8 = 342
	goto F
aX:
	fv = m.Env.PyObject_GetAttr(m, b, bG)
	a = m.M
	j = fv
	goto aY
aZ:
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G27
	fx = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[21])))
	if bI != fw {
		goto a0
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aU&1 == 0 {
		goto a1
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		F = ab
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ + 1
	F = ab
O:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	fH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[19])))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fI)+76))
	if bR == 0 {
		goto a2
	}
	fJ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, b, bQ, F)
	a = m.M
	bS = fJ
a3:
	bT = 0
	if bT <= bS {
		goto a4
	}
	o = F
	p = bT
	q = 342
	r = 0
	goto b
i:
	if ac != 0 {
		F = ac
		goto O
	}
	I = j
	J = 342
	K = 0
	goto h
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bK != 0 {
		goto a6
	}
	bN = bM
a7:
	fG = m.Env.PyLong_FromLong(m, bN+1)
	a = m.M
	ac = fG
	goto i
a0:
	fD = m.G25
	if bI != fD {
		goto a8
	}
	io = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fE = m.Env.PyFloat_FromDouble(m, base.F64_add(io, float64(1)))
	a = m.M
	ac = fE
	goto i
a1:
	bK = aU & 2
	bL = int32(uint32(aU) >> 3)
	if bL == 1 {
		goto a5
	}
	if bL != 2 {
		goto a9
	}
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eM = ii<<30 | ij
	if bK != 0 {
		goto ba
	}
	eN = eM
bb:
	fy = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	ac = fy
	goto i
a9:
	fz = m.G27
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+48))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	ac = fC
	goto i
ba:
	eN = 0 - eM
	goto bb
a8:
	fF = m.Env.PyNumber_InPlaceAdd(m, j, ab)
	a = m.M
	ac = fF
	goto i
a6:
	bN = 0 - bM
	goto a7
a2:
	fK = m.Env.PyObject_SetAttr(m, b, bQ, F)
	a = m.M
	bS = fK
	goto a3
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 1
bc:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aA = m.Env.PyObject_VectorcallMethod(m, fM, c+56, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
R:
	if aA == 0 {
		a8 = 343
		goto F
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	fN = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[23])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		d = aV
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[23])))
	d = fP
bd:
	aB = 0
x:
	fQ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[19])))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b4 == 0 {
		goto be
	}
	fS = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	y = fS
bf:
	if y != 0 {
		goto bg
	}
	n = 345
	i = d
	goto a
be:
	fT = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	y = fT
	goto bf
bg:
	fU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[18])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b6 == 0 {
		goto bh
	}
	fW = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	N = fW
bi:
	aC = 345
	aW = 0
	if N == aW {
		o = y
		p = aW
		q = aC
		r = d
		goto b
	}
	b7 = m.Env.PyObject_Size(m, N)
	a = m.M
	if b7 != -1 {
		goto bj
	}
	o = y
	p = N
	q = aC
	r = d
	goto b
bh:
	fX = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	N = fX
	goto bi
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto T
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	ad = m.Env.PyLong_FromSsize_t(m, b7)
	a = m.M
	if ad == 0 {
		o = y
		p = aW
		q = aC
		r = d
		goto b
	}
	ca = Fn1263(m, y, ad)
	a = m.M
	if !(0 <= ca) {
		o = y
		p = ad
		q = aC
		r = d
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if ca == 0 {
		z = d
		goto f
	}
	if aB == 0 {
		goto bk
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cf + 1
bl:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cg
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aD = m.Env.PyObject_VectorcallMethod(m, fZ, c+56, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if aD != 0 {
		goto bm
	}
	n = 347
	i = d
	goto a
d:
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = et + 1
bn:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eu
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aJ = m.Env.PyObject_VectorcallMethod(m, ie, c+56, int32(-2147483647), eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if aJ != 0 {
		goto bo
	}
	n = 361
	i = d
	goto a
y:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	E = a4
	goto d
z:
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	if el != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	h9 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[19])))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ia)+76))
	if en == 0 {
		goto bp
	}
	ib = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, b, em, H)
	a = m.M
	eo = ib
bq:
	ep = 0
	if ep <= eo {
		goto br
	}
	aK = ep
	aL = H
	aM = 353
	aN = d
	goto u
j:
	if ah != 0 {
		H = ah
		goto z
	}
	I = k
	J = 353
	K = d
	goto h
A:
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto Z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ee
	if ee != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	h5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[19])))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+76))
	if eg == 0 {
		goto bs
	}
	h7 = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, b, ef, G)
	a = m.M
	eh = h7
bt:
	if 0 <= eh {
		goto bu
	}
	I = G
	J = 356
	K = d
	goto h
k:
	if ag != 0 {
		G = ag
		goto A
	}
	o = l
	p = 0
	q = 356
	r = d
	goto b
bv:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dN != 0 {
		goto bw
	}
	ec = eb
bx:
	h4 = m.Env.PyLong_FromLong(m, ec+1)
	a = m.M
	ag = h4
	goto k
f:
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d9 <= 1073741823 {
		goto by
	}
	x = z
	s = c
	goto c
o:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if aE == 0 {
		goto bz
	}
	gs = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[19])))
	if aF == 0 {
		goto bA
	}
	gt = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	O = gt
bB:
	if O != 0 {
		goto bC
	}
	n = 350
	i = d
	goto a
bD:
	cF = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cF
	cG = 0
	if cF != 0 {
		E = cG
		goto d
	}
	a3 = aD
	a4 = cG
	goto y
bk:
	f0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[18])))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cl == 0 {
		goto bE
	}
	f2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = f2
bF:
	if u != 0 {
		goto bG
	}
	n = 349
	i = d
	goto a
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cj <= 1073741823 {
		goto bD
	}
	E = 0
	goto d
bE:
	f3 = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = f3
	goto bF
bG:
	f4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[19])))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cn == 0 {
		goto bH
	}
	f6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, b, cm)
	a = m.M
	B = f6
bI:
	if B != 0 {
		goto bJ
	}
	I = u
	J = 349
	K = d
	goto h
bH:
	f7 = m.Env.PyObject_GetAttr(m, b, cm)
	a = m.M
	B = f7
	goto bI
bJ:
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ab
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ab
	}
	f8 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, B)
	a = m.M
	f = f8
ac:
	if f != 0 {
		goto bK
	}
	o = B
	p = u
	q = 349
	r = d
	goto b
ab:
	if cp == 0 {
		goto bL
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if f9 != 0 {
		ga = Fn1275(m, u, B)
		a = m.M
		f = ga
		goto ac
	}
bL:
	gb = Fn1276(m, u, B)
	a = m.M
	f = gb
	goto ac
bK:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	cw = 1
	gc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[25])))
	if f == cx {
		aE = cw
		goto o
	}
	gd = m.G5
	if f == gd {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G33
	if ge != gf {
		goto bM
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gg != 1 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = ak & 32
	cy = int32(uint32(ak)>>2) & 7
	if cy == 1 {
		goto bN
	}
	if cy != 2 {
		goto bO
	}
	if aX == 0 {
		goto bP
	}
	if ak&64 != 0 {
		goto bQ
	}
	cz = 28
bR:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(f+cz))))
	al = gh
p:
	if al == 62 {
		aE = cw
		goto o
	}
af:
	aE = 0
	goto o
bM:
	cD = 0
	gq = m.Env.PyObject_RichCompare(m, f, cx, int32(2))
	a = m.M
	cE = Fn1252(m, gq)
	a = m.M
	if cD <= cE {
		aE = cE
		goto o
	}
	aK = cD
	aL = f
	aM = 349
	aN = d
	goto u
bO:
	if aX == 0 {
		goto bS
	}
	if ak&64 != 0 {
		goto bT
	}
	cB = 28
bU:
	cC = f + cB
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(cC)))
	al = gp
	goto p
bP:
	gl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl))))
	al = gm
	goto p
bN:
	if aX == 0 {
		goto bW
	}
	if ak&64 != 0 {
		goto bX
	}
	cA = 28
bY:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(f+cA))))
	al = gi
	goto p
bQ:
	cz = 20
	goto bR
bW:
	gj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	al = gk
	goto p
bX:
	cA = 20
	goto bY
bS:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cC = gn
	goto bV
bT:
	cB = 20
	goto bU
ag:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	z = d8
	goto f
bz:
	gB = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[18])))
	if aF == 0 {
		goto bZ
	}
	gC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	v = gC
b0:
	if v != 0 {
		goto b1
	}
	n = 352
	i = d
	goto a
bA:
	gu = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	O = gu
	goto bB
bC:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[21])))
	cK = 1
	P = Fn1259(m, O, gw, cK, cK)
	a = m.M
	if P == 0 {
		aK = 0
		aL = O
		aM = 350
		aN = d
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	gx = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[19])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if cO == 0 {
		goto b2
	}
	gz = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, b, cN, P)
	a = m.M
	cP = gz
b3:
	cQ = 0
	if cQ <= cP {
		goto b4
	}
	o = P
	p = cQ
	q = 350
	r = d
	goto b
b2:
	gA = m.Env.PyObject_SetAttr(m, b, cN, P)
	a = m.M
	cP = gA
	goto b3
b4:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		z = d
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS == 0 {
		d7 = P
		d8 = d
		goto ag
	}
	z = d
	goto f
bZ:
	gD = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	v = gD
	goto b0
b1:
	gE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[19])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cV == 0 {
		goto b5
	}
	gG = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	C = gG
b6:
	if C != 0 {
		goto b7
	}
	o = v
	p = 0
	q = 352
	r = d
	goto b
b5:
	gH = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	C = gH
	goto b6
b7:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ai
	}
	gI = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, C)
	a = m.M
	g = gI
aj:
	if g != 0 {
		goto b8
	}
	T = v
	U = 0
	V = C
	W = 352
	X = d
	goto m
ai:
	if cX == 0 {
		goto b9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if gJ != 0 {
		gK = Fn1275(m, v, C)
		a = m.M
		g = gK
		goto aj
	}
b9:
	gL = Fn1276(m, v, C)
	a = m.M
	g = gL
	goto aj
b8:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	c4 = 1
	gM = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[26])))
	if g == c5 {
		aG = c4
		goto B
	}
	gN = m.G5
	if g == gN {
		goto am
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gP = m.G33
	if gO != gP {
		goto ca
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gQ != 1 {
		goto am
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = am & 32
	c6 = int32(uint32(am)>>2) & 7
	if c6 == 1 {
		goto cb
	}
	if c6 != 2 {
		goto cc
	}
	if aY == 0 {
		goto cd
	}
	if am&64 != 0 {
		goto ce
	}
	c7 = 28
cf:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(g+c7))))
	an = gR
q:
	if an == 64 {
		aG = c4
		goto B
	}
am:
	aG = 0
B:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if aG == 0 {
		goto cg
	}
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[19])))
	if aH == 0 {
		goto ch
	}
	g2 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	k = g2
ci:
	if k != 0 {
		goto cj
	}
	n = 353
	i = d
	goto a
ca:
	gZ = m.Env.PyObject_RichCompare(m, g, c5, int32(2))
	a = m.M
	db = Fn1252(m, gZ)
	a = m.M
	if 0 <= db {
		aG = db
		goto B
	}
	Y = g
	Z = 352
	aa = d
	goto g
cc:
	if aY == 0 {
		goto ck
	}
	if am&64 != 0 {
		goto cl
	}
	c9 = 28
cm:
	da = g + c9
cn:
	gY = *(*int32)(unsafe.Add(a, uint32(da)))
	an = gY
	goto q
cd:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	an = gW
	goto q
cb:
	if aY == 0 {
		goto co
	}
	if am&64 != 0 {
		goto cp
	}
	c8 = 28
cq:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(g+c8))))
	an = gS
	goto q
ce:
	c7 = 20
	goto cf
co:
	gT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	an = gU
	goto q
cp:
	c8 = 20
	goto cq
ck:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	da = gX
	goto cn
cl:
	c9 = 20
	goto cm
r:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if aI == 0 {
		goto cr
	}
	hE = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[19])))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dK == 0 {
		goto cs
	}
	hG = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	l = hG
ct:
	if l != 0 {
		goto cu
	}
	n = 356
	i = d
	goto a
cv:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dh != 0 {
		goto cw
	}
	dG = dF
cx:
	hD = m.Env.PyLong_FromLong(m, dG+1)
	a = m.M
	ah = hD
	goto j
cg:
	he = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[18])))
	if aH == 0 {
		goto cy
	}
	hf = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, dj)
	a = m.M
	w = hf
cz:
	if w != 0 {
		goto cA
	}
	n = 355
	i = d
	goto a
ch:
	g3 = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	k = g3
	goto ci
cj:
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g4 = m.G27
	g5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[21])))
	if df != g4 {
		goto cB
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aZ&1 == 0 {
		goto cC
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		H = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg + 1
	H = ae
	goto z
cB:
	hb = m.G25
	if df != hb {
		goto cD
	}
	ip = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hc = m.Env.PyFloat_FromDouble(m, base.F64_add(ip, float64(1)))
	a = m.M
	ah = hc
	goto j
cC:
	dh = aZ & 2
	di = int32(uint32(aZ) >> 3)
	if di == 1 {
		goto cv
	}
	if di != 2 {
		goto cE
	}
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	il = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	eO = ik<<30 | il
	if dh != 0 {
		goto cF
	}
	eP = eO
cG:
	g6 = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	ah = g6
	goto j
cE:
	g7 = m.G27
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+48))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	ah = ha
	goto j
cF:
	eP = 0 - eO
	goto cG
cD:
	hd = m.Env.PyNumber_InPlaceAdd(m, k, ae)
	a = m.M
	ah = hd
	goto j
cy:
	hg = m.Env.PyObject_GetAttr(m, b, dj)
	a = m.M
	w = hg
	goto cz
cA:
	hh = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[19])))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dl == 0 {
		goto cH
	}
	hj = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, b, dk)
	a = m.M
	D = hj
cI:
	dm = 0
	dn = 355
	if D != 0 {
		goto cJ
	}
	T = dm
	U = 0
	V = w
	W = dn
	X = d
	goto m
cH:
	hk = m.Env.PyObject_GetAttr(m, b, dk)
	a = m.M
	D = hk
	goto cI
cJ:
	do = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+52))
	dq = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dq == 0 {
		goto ap
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto ap
	}
	hl = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, w, D)
	a = m.M
	h = hl
aq:
	if h == 0 {
		T = dm
		U = D
		V = w
		W = dn
		X = d
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	dw = 1
	hp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[27])))
	if h == dx {
		aI = dw
		goto r
	}
	hq = m.G5
	if h == hq {
		goto at
	}
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G33
	if hr != hs {
		goto cK
	}
	ht = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ht != 1 {
		goto at
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = ao & 32
	dy = int32(uint32(ao)>>2) & 7
	if dy == 1 {
		goto cL
	}
	if dy != 2 {
		goto cM
	}
	if a0 == 0 {
		goto cN
	}
	if ao&64 != 0 {
		goto cO
	}
	dz = 28
cP:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(h+dz))))
	ap = hu
s:
	if ap == 58 {
		aI = dw
		goto r
	}
at:
	aI = 0
	goto r
ap:
	if dp == 0 {
		goto cQ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if hm != 0 {
		hn = Fn1275(m, w, D)
		a = m.M
		h = hn
		goto aq
	}
cQ:
	ho = Fn1276(m, w, D)
	a = m.M
	h = ho
	goto aq
cK:
	dD = 0
	hC = m.Env.PyObject_RichCompare(m, h, dx, int32(2))
	a = m.M
	dE = Fn1252(m, hC)
	a = m.M
	if dD <= dE {
		aI = dE
		goto r
	}
	aq = h
	ar = dD
	as = 355
	at = d
	goto v
cM:
	if a0 == 0 {
		goto cR
	}
	if ao&64 != 0 {
		goto cS
	}
	dB = 28
cT:
	dC = h + dB
cU:
	hB = *(*int32)(unsafe.Add(a, uint32(dC)))
	ap = hB
	goto s
cN:
	hy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	ap = hz
	goto s
cL:
	if a0 == 0 {
		goto cV
	}
	if ao&64 != 0 {
		goto cW
	}
	dA = 28
cX:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(h+dA))))
	ap = hv
	goto s
cO:
	dz = 20
	goto cP
cV:
	hw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	ap = hx
	goto s
cW:
	dA = 20
	goto cX
cR:
	hA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dC = hA
	goto cU
cS:
	dB = 20
	goto cT
cw:
	dG = 0 - dF
	goto cx
cr:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dP {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dP + 1
cY:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dQ
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Q = m.Env.PyObject_VectorcallMethod(m, hT, c+56, int32(-2147483647), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if Q != 0 {
		goto cZ
	}
	n = 358
	i = d
	goto a
cs:
	hH = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	l = hH
	goto ct
cu:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hI = m.G27
	hJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[21])))
	if dL != hI {
		goto c0
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&1 == 0 {
		goto c1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		G = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	G = af
	goto A
c0:
	hP = m.G25
	if dL != hP {
		goto c2
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hQ = m.Env.PyFloat_FromDouble(m, base.F64_add(iq, float64(1)))
	a = m.M
	ag = hQ
	goto k
c1:
	dN = a1 & 2
	dO = int32(uint32(a1) >> 3)
	if dO == 1 {
		goto bv
	}
	if dO != 2 {
		goto c3
	}
	im = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	in = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eQ = im<<30 | in
	if dN != 0 {
		goto c4
	}
	eR = eQ
c5:
	hK = m.Env.PyLong_FromLongLong(m, eR+1)
	a = m.M
	ag = hK
	goto k
c3:
	hL = m.G27
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, l, af)
	a = m.M
	ag = hO
	goto k
c4:
	eR = 0 - eQ
	goto c5
c2:
	hR = m.Env.PyNumber_InPlaceAdd(m, l, af)
	a = m.M
	ag = hR
	goto k
cZ:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	hU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[19])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dW == 0 {
		goto c6
	}
	hW = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, b, dV)
	a = m.M
	R = hW
c7:
	if R != 0 {
		goto c8
	}
	dX = m.G1
	Fn1193(m, dX+44477, 359, dX+2429)
	a = m.M
	eG = c
	a5 = Q
	goto G
c6:
	hX = m.Env.PyObject_GetAttr(m, b, dV)
	a = m.M
	R = hX
	goto c7
c8:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[21])))
	dY = 1
	S = Fn1259(m, R, hZ, dY, dY)
	a = m.M
	if S == 0 {
		I = R
		J = 359
		K = Q
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	h0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[19])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if d2 == 0 {
		goto c9
	}
	h2 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, b, d1, S)
	a = m.M
	d3 = h2
da:
	d4 = 0
	if d4 <= d3 {
		goto db
	}
	o = S
	p = d4
	q = 359
	r = Q
	goto b
c9:
	h3 = m.Env.PyObject_SetAttr(m, b, d1, S)
	a = m.M
	d3 = h3
	goto da
db:
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if !(d5 <= 1073741823) {
		z = Q
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d6
	if d6 != 0 {
		z = Q
		goto f
	}
	d7 = S
	d8 = Q
	goto ag
by:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	a6 = ea
	aO = z
	aP = c
	a7 = z
	goto H
bw:
	ec = 0 - eb
	goto bx
bs:
	h8 = m.Env.PyObject_SetAttr(m, b, ef, G)
	a = m.M
	eh = h8
	goto bt
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(ei <= 1073741823) {
		E = 0
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	a2 = 0
	if ej == a2 {
		a3 = G
		a4 = a2
		goto y
	}
	E = a2
	goto d
bp:
	ic = m.Env.PyObject_SetAttr(m, b, em, H)
	a = m.M
	eo = ic
	goto bq
br:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(eq <= 1073741823) {
		E = 1
		goto d
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	es = 1
	if er != 0 {
		E = es
		goto d
	}
	a3 = H
	a4 = es
	goto y
bo:
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		aB = E
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey
	if ey != 0 {
		aB = E
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aB = E
	goto x
}
func Fn3208(m *base.Module, l0 int32) int32 {
	a := m.M
	var eP, b, eQ, bu, eR, eS, eT, bv, bw, at, aG, bx, by, bz, bA, bB int32
	var bC, aH, eU, eV, eW, eX, aI, bD, aJ, bE, eY, bF, aK, eZ, bG, e0 int32
	var bH, bI, bJ, bK, aL, bL, bM, aM, au, aN, aO, bN, e1, bO, bP, av int32
	var e2, aw, e3, bQ, aP, e4, e5, e6, bR, e7, e8, aQ, e9, fa, fb, fc int32
	var q, aR, fd, fe, bS, ff, fg, aS, fh, fi, fj, fk, bT, fl, fm, bU int32
	var r, bV, fn, bW, R, fo, fp, fq, bX, bY, bZ, b0, aT, fr, fs, ft int32
	var s, b1, fu, b2, S, fv, fw, fx, b3, b4, b5, b6, aU, fy, fz, fA int32
	var t, b7, fB, b8, T, fC, fD, fE, b9, ca, cb, cc, aV, fF, fG, fH int32
	var u, cd, fI, ce, U, fJ, fK, fL, cf, cg, ch, ci, aW, fM, fN, fO int32
	var v, cj, fP, ck, V, fQ, fR, fS, cl, cm, cn, co, aX, fT, fU, fV int32
	var w, cp, fW, cq, W, fX, fY, fZ, cr, cs, ct, cu, aY, f0, f1, f2 int32
	var x, cv, f3, cw, X, f4, f5, f6, cx, cy, cz, cA, aZ, f7, f8, f9 int32
	var y, cB, ga, cC, Y, gb, gc, gd, cD, cE, cF, cG, a0, ge, gf, gg int32
	var z, cH, gh, cI, Z, gi, gj, gk, cJ, cK, cL, cM, a1, gl, gm, gn int32
	var A, cN, gp, cO, aa, gq, gr, gs, cP, cQ, cR, cS, a2, gt, gu, gv int32
	var B, cT, gw, cU, ab, gx, gy, gz, cV, cW, cX, cY, a3, gA, gB, gC int32
	var C, cZ, gD, c0, ac, gE, gF, gG, c1, c2, c3, c4, a4, gH, gI, gJ int32
	var D, c5, gK, c6, ad, gL, gM, gN, c7, c8, c9, da, a5, gO, gP, gQ int32
	var E, db, gR, dc, ae, gS, gT, gU, dd, de, df, dg, a6, gV, gW, gX int32
	var F, dh, gY, di, af, gZ, g0, g1, dj, dk, dl, dm, a7, g2, g3, g4 int32
	var G, dn, g5, do, ag, g6, g7, g8, dp, dq, dr, ds, a8, g9, ha, hb int32
	var H, dt, hc, du, ah, hd, he, hf, dv, dw, dx, dy, a9, hg, hh, hi int32
	var I, dz, hj, dA, ai, hk, hl, hm, dB, dC, dD, dE, ba, hn, ho, hp int32
	var J, dF, hq, dG, aj, hr, hs, ht, dH, dI, dJ, dK, bb, hu, hv, hw int32
	var K, dL, hx, dM, ak, hy, hz, hA, dN, dO, dP, dQ, al, dR, dS, hB int32
	var hC, hD, dT, dU, h, i, e, g, f, dV, dW, dX, dY, dZ, d, c int32
	var hE, hF, hG, hH, hI, ao, ap, hJ, ax, d0, hK, ay, bc, aq, bd, be int32
	var bf, hL, hM, hN, hO, hP, d1, d2, bg, d3, hQ, az, d4, n, bh, L int32
	var d5, l, d6, d7, bi, d8, d9, ea, eb, ec, ed, hR, hS, ee, ef, eg int32
	var am, j, an, aA, eh, ei, ej, ek, el, em, hT, N, aB, en, eo, hU int32
	var o, ep, hV, aC, bj, ar, bk, bl, bm, hW, eq, er, as, bn, hX, bo int32
	var es, et, eu, O, hY, hZ, ev, bp, bq, h0, p, aD, br, aE, ew, ex int32
	var bs, P, ey, ez, eA, eB, eC, h1, h2, eD, h3, eE, eF, k, h4, h5 int32
	var eG, Q, h6, eH, eI, eJ, eK, eL, h7, aF, h8, eM, eN, h9, ia, eO int32
	var bt int32
	var ib, ic, id, ie, ig int64
	_, _, _ = eY, hS, h6
	eP = m.G0
	b = eP - 240
	m.G0 = b
	eQ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[29])))
	if bu == 0 {
		goto al
	}
	if bu != l0 {
		goto am
	}
	bt = 0
n:
	m.G0 = b + 240
	return bt
al:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bv {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv + 1
an:
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[30]))) = at
	aG = 0
	if at != 0 {
		goto ao
	}
	d = aG
	c = 1
a:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[29])))
	if hF == 0 {
		goto ap
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[30])))
	if d^1|base.B2i32(hH == 0) != 0 {
		goto e
	}
	hI = m.G1
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[31])))
	if ap == 0 {
		goto g
	}
	hJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[32])))
	if ax < 1 {
		goto o
	}
	d0 = ax + -1
	hK = *(*int32)(unsafe.Add(a, uint32(ap+d0<<3)+4))
	if hK < c {
		goto g
	}
	if ax == 1 {
		goto o
	}
	ay = 0
	bc = d0
aq:
	aq = int32(uint32(bc-ay)>>1) + ay
	bd = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+4))
	if c < bd {
		be = ay
		bf = aq
		goto ar
	}
	if c <= bd {
		bg = aq
		goto as
	}
	be = aq + 1
	bf = bc
ar:
	if be < bf {
		ay = be
		bc = bf
		goto aq
	}
	d1 = aq
	d2 = bd
at:
	bg = d1 + base.B2i32(d2 < c)
as:
	if ax <= bg {
		goto g
	}
	d3 = ap + bg<<3
	hQ = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if hQ != c {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d4 {
		k = az
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d4 + 1
	k = az
d:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[30])))
	eG = 0
	Q = m.Env.PyFrame_New(m, ao, k, h5, eG)
	a = m.M
	if Q == eG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = c
	h6 = m.Env.PyTraceBack_Here(m, Q)
	a = m.M
au:
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eH {
		goto p
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eI
	if eI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if Q == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto e
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto e
	}
	eL = Q
av:
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
e:
	h7 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[29])))
	if aF == 0 {
		goto f
	}
	h8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[29]))) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
f:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[29])))
	if ia != 0 {
		goto aw
	}
	eO = -1
ax:
	bt = eO
	goto n
am:
	eR = m.G1
	eS = m.G6
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+104380)
	a = m.M
	bt = -1
	goto n
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
ay:
	by = m.G1
	bz = m.Env.PyImport_AddModuleRef(m, by+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[33]))) = bz
	if bz == 0 {
		d = aG
		c = 1
		goto a
	}
	bA = m.G1
	bB = m.Env.PyImport_AddModuleRef(m, bA+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34]))) = bB
	if bB == 0 {
		d = aG
		c = 1
		goto a
	}
	bC = 0
	aH = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[29])))
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[33])))
	eW = m.Env.PyObject_SetAttrString(m, eU, aH+88218, eV)
	a = m.M
	if !(bC <= eW) {
		d = bC
		c = 1
		goto a
	}
	eX = m.G7
	aI = *(*int32)(unsafe.Add(a, uint32(eX)))
	if aI&-65536 == 51314688 {
		goto az
	}
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(b+bD))) = int32(uint32(aI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(aI)>>(uint(bD)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ + 55656
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 57751
	bE = b + 32
	eY = m.Env.PyOS_snprintf(m, bE, int32(200), aJ+79204, b)
	a = m.M
	bF = 1
	aK = 0
	eZ = m.Env.PyErr_WarnEx(m, aK, bE, bF)
	a = m.M
	if eZ < aK {
		d = aK
		c = bF
		goto a
	}
az:
	bG = 0
	e0 = m.G1
	bH = m.Env.PyTuple_New(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[35]))) = bH
	if bH == 0 {
		d = bG
		c = 1
		goto a
	}
	bI = 0
	bJ = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, bJ+107070, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36]))) = bK
	if bK == 0 {
		d = bI
		c = 1
		goto a
	}
	aL = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+107070, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37]))) = bM
	if bM == aL {
		d = aL
		c = 1
		goto a
	}
	aM = 0
	au = aM
	aN = aM
	aO = aM
aA:
	bN = m.G1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+272848+au))))
	bO = e1 & 31
	bP = 0
	av = m.Env.PyUnicode_DecodeUTF8(m, bN+273056+aN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	if av == bP {
		aw = av
		goto q
	}
	if uint32(aO) < 12 {
		aw = av
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = e2
q:
	if aw == 0 {
		goto r
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3+932148+au+24))) = aw
	bQ = aO + 1
	if bQ != 50 {
		au = au + 4
		aN = aN + bO
		aO = bQ
		goto aA
	}
	aP = 24
aB:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+932148+aP)))
	e6 = m.Env.PyObject_Hash(m, e5)
	a = m.M
	if e6 == -1 {
		goto r
	}
	bR = aP + 4
	if bR != 224 {
		aP = bR
		goto aB
	}
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[38])))
	if e8 == 0 {
		goto aC
	}
	aQ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29])))
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	fb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[40])))
	fc = m.Env.PyObject_SetAttr(m, e9, fa, fb)
	a = m.M
	if fc < 0 {
		goto h
	}
aC:
	q = 1
	aR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aR != 0 {
		goto aD
	}
	d = q
	c = 1
	goto a
r:
	d = 0
	c = 1
	goto a
h:
	dZ = 1
	d = dZ
	c = dZ
	goto a
aD:
	fd = m.G1
	fe = m.Env.PyDict_GetItemString(m, aR, fd+55656)
	a = m.M
	if fe != 0 {
		goto aE
	}
	bS = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[29])))
	fg = m.Env.PyDict_SetItemString(m, aR, bS+55656, ff)
	a = m.M
	if fg < 0 {
		goto h
	}
aE:
	aS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
	fi = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
	fj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[42])))
	fk = m.Env.PyDict_SetItem(m, fh, fi, fj)
	a = m.M
	if !(0 <= fk) {
		d = q
		c = 3
		goto a
	}
	bT = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[44])))
	bU = 0
	r = Fn3209(m, fm, b+32, bU, bU)
	a = m.M
	if r == 0 {
		d = q
		c = 5
		goto a
	}
	bV = 5
	fn = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[43])))
	R = Fn3210(m, r, bW)
	a = m.M
	if R == 0 {
		h = bV
		i = r
		goto c
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[30])))
	fq = m.Env.PyDict_SetItem(m, fp, bW, R)
	a = m.M
	if fq < 0 {
		e = bV
		g = r
		f = R
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aT = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46])))
	ft = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	s = Fn3209(m, fs, b+32, ft, 1)
	a = m.M
	if s != 0 {
		goto aF
	}
	d = 1
	c = 7
	goto a
b:
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto u
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		d = q
		c = e
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dX {
		d = q
		c = e
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	if dY != 0 {
		d = q
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = q
	c = e
	goto a
c:
	e = h
	g = i
	f = 0
	goto b
aF:
	b1 = 7
	fu = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[45])))
	S = Fn3210(m, s, b2)
	a = m.M
	if S == 0 {
		h = b1
		i = s
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[30])))
	fx = m.Env.PyDict_SetItem(m, fw, b2, S)
	a = m.M
	if fx < 0 {
		e = b1
		g = s
		f = S
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[49])))
	fA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[50])))
	t = Fn3209(m, fz, b+32, fA, 1)
	a = m.M
	if t == 0 {
		d = 1
		c = 8
		goto a
	}
	b7 = 8
	fB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[48])))
	T = Fn3210(m, t, b8)
	a = m.M
	if T == 0 {
		h = b7
		i = t
		goto c
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[30])))
	fE = m.Env.PyDict_SetItem(m, fD, b8, T)
	a = m.M
	if fE < 0 {
		e = b7
		g = t
		f = T
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	aV = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[52])))
	fH = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[53])))
	u = Fn3209(m, fG, b+32, fH, 1)
	a = m.M
	if u == 0 {
		d = 1
		c = 9
		goto a
	}
	cd = 9
	fI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[51])))
	U = Fn3210(m, u, ce)
	a = m.M
	if U == 0 {
		h = cd
		i = u
		goto c
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[30])))
	fL = m.Env.PyDict_SetItem(m, fK, ce, U)
	a = m.M
	if fL < 0 {
		e = cd
		g = u
		f = U
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aW = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[55])))
	fO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[56])))
	v = Fn3209(m, fN, b+32, fO, 1)
	a = m.M
	if v == 0 {
		d = 1
		c = 10
		goto a
	}
	cj = 10
	fP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[54])))
	V = Fn3210(m, v, ck)
	a = m.M
	if V == 0 {
		h = cj
		i = v
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[30])))
	fS = m.Env.PyDict_SetItem(m, fR, ck, V)
	a = m.M
	if fS < 0 {
		e = cj
		g = v
		f = V
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	aX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	fV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	w = Fn3209(m, fU, b+32, fV, 1)
	a = m.M
	if w == 0 {
		d = 1
		c = 11
		goto a
	}
	cp = 11
	fW = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[57])))
	W = Fn3210(m, w, cq)
	a = m.M
	if W == 0 {
		h = cp
		i = w
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[30])))
	fZ = m.Env.PyDict_SetItem(m, fY, cq, W)
	a = m.M
	if fZ < 0 {
		e = cp
		g = w
		f = W
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	aY = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[59])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[60])))
	x = Fn3209(m, f1, b+32, f2, 1)
	a = m.M
	if x == 0 {
		d = 1
		c = 12
		goto a
	}
	cv = 12
	f3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[58])))
	X = Fn3210(m, x, cw)
	a = m.M
	if X == 0 {
		h = cv
		i = x
		goto c
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[30])))
	f6 = m.Env.PyDict_SetItem(m, f5, cw, X)
	a = m.M
	if f6 < 0 {
		e = cv
		g = x
		f = X
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aZ = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[59])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	y = Fn3209(m, f8, b+32, f9, 1)
	a = m.M
	if y == 0 {
		d = 1
		c = 13
		goto a
	}
	cB = 13
	ga = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[61])))
	Y = Fn3210(m, y, cC)
	a = m.M
	if Y == 0 {
		h = cB
		i = y
		goto c
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[30])))
	gd = m.Env.PyDict_SetItem(m, gc, cC, Y)
	a = m.M
	if gd < 0 {
		e = cB
		g = y
		f = Y
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	a0 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[59])))
	gg = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[60])))
	z = Fn3209(m, gf, b+32, gg, 1)
	a = m.M
	if z == 0 {
		d = 1
		c = 14
		goto a
	}
	cH = 14
	gh = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[62])))
	Z = Fn3210(m, z, cI)
	a = m.M
	if Z == 0 {
		h = cH
		i = z
		goto c
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[30])))
	gk = m.Env.PyDict_SetItem(m, gj, cI, Z)
	a = m.M
	if gk < 0 {
		e = cH
		g = z
		f = Z
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto J
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	a1 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	A = Fn3209(m, gm, b+32, gn, 1)
	a = m.M
	if A == 0 {
		d = 1
		c = 15
		goto a
	}
	cN = 15
	gp = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[63])))
	aa = Fn3210(m, A, cO)
	a = m.M
	if aa == 0 {
		h = cN
		i = A
		goto c
	}
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[30])))
	gs = m.Env.PyDict_SetItem(m, gr, cO, aa)
	a = m.M
	if gs < 0 {
		e = cN
		g = A
		f = aa
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto M
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	a2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[59])))
	gv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[60])))
	B = Fn3209(m, gu, b+32, gv, 1)
	a = m.M
	if B == 0 {
		d = 1
		c = 16
		goto a
	}
	cT = 16
	gw = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[64])))
	ab = Fn3210(m, B, cU)
	a = m.M
	if ab == 0 {
		h = cT
		i = B
		goto c
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[30])))
	gz = m.Env.PyDict_SetItem(m, gy, cU, ab)
	a = m.M
	if gz < 0 {
		e = cT
		g = B
		f = ab
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cX {
		goto O
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cY
	if cY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	a3 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[59])))
	gC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[60])))
	C = Fn3209(m, gB, b+32, gC, 1)
	a = m.M
	if C == 0 {
		d = 1
		c = 17
		goto a
	}
	cZ = 17
	gD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[65])))
	ac = Fn3210(m, C, c0)
	a = m.M
	if ac == 0 {
		h = cZ
		i = C
		goto c
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[30])))
	gG = m.Env.PyDict_SetItem(m, gF, c0, ac)
	a = m.M
	if gG < 0 {
		e = cZ
		g = C
		f = ac
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	a4 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[59])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[60])))
	D = Fn3209(m, gI, b+32, gJ, 1)
	a = m.M
	if D == 0 {
		d = 1
		c = 18
		goto a
	}
	c5 = 18
	gK = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[66])))
	ad = Fn3210(m, D, c6)
	a = m.M
	if ad == 0 {
		h = c5
		i = D
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[30])))
	gN = m.Env.PyDict_SetItem(m, gM, c6, ad)
	a = m.M
	if gN < 0 {
		e = c5
		g = D
		f = ad
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	a5 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[59])))
	gQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[60])))
	E = Fn3209(m, gP, b+32, gQ, 1)
	a = m.M
	if E == 0 {
		d = 1
		c = 19
		goto a
	}
	db = 19
	gR = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[67])))
	ae = Fn3210(m, E, dc)
	a = m.M
	if ae == 0 {
		h = db
		i = E
		goto c
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[30])))
	gU = m.Env.PyDict_SetItem(m, gT, dc, ae)
	a = m.M
	if gU < 0 {
		e = db
		g = E
		f = ae
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto T
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto U
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	a6 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[59])))
	gX = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[60])))
	F = Fn3209(m, gW, b+32, gX, 1)
	a = m.M
	if F == 0 {
		d = 1
		c = 20
		goto a
	}
	dh = 20
	gY = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[68])))
	af = Fn3210(m, F, di)
	a = m.M
	if af == 0 {
		h = dh
		i = F
		goto c
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[30])))
	g1 = m.Env.PyDict_SetItem(m, g0, di, af)
	a = m.M
	if g1 < 0 {
		e = dh
		g = F
		f = af
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto V
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	a7 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[71])))
	G = Fn3209(m, g3, b+32, g4, 1)
	a = m.M
	if G == 0 {
		d = 1
		c = 21
		goto a
	}
	dn = 21
	g5 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[69])))
	ag = Fn3210(m, G, do)
	a = m.M
	if ag == 0 {
		h = dn
		i = G
		goto c
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[30])))
	g8 = m.Env.PyDict_SetItem(m, g7, do, ag)
	a = m.M
	if g8 < 0 {
		e = dn
		g = G
		f = ag
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	a8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[73])))
	hb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[74])))
	H = Fn3209(m, ha, b+32, hb, 1)
	a = m.M
	if H == 0 {
		d = 1
		c = 22
		goto a
	}
	dt = 22
	hc = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[72])))
	ah = Fn3210(m, H, du)
	a = m.M
	if ah == 0 {
		h = dt
		i = H
		goto c
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[30])))
	hf = m.Env.PyDict_SetItem(m, he, du, ah)
	a = m.M
	if hf < 0 {
		e = dt
		g = H
		f = ah
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto aa
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	a9 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[76])))
	hi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[77])))
	I = Fn3209(m, hh, b+32, hi, 1)
	a = m.M
	if I == 0 {
		d = 1
		c = 23
		goto a
	}
	dz = 23
	hj = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[75])))
	ai = Fn3210(m, I, dA)
	a = m.M
	if ai == 0 {
		h = dz
		i = I
		goto c
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[30])))
	hm = m.Env.PyDict_SetItem(m, hl, dA, ai)
	a = m.M
	if hm < 0 {
		e = dz
		g = I
		f = ai
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dB {
		goto ab
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC
	if dC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto ac
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	ba = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[79])))
	hp = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[80])))
	J = Fn3209(m, ho, b+32, hp, 1)
	a = m.M
	if J == 0 {
		d = 1
		c = 24
		goto a
	}
	dF = 24
	hq = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[78])))
	aj = Fn3210(m, J, dG)
	a = m.M
	if aj == 0 {
		h = dF
		i = J
		goto c
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[30])))
	ht = m.Env.PyDict_SetItem(m, hs, dG, aj)
	a = m.M
	if ht < 0 {
		e = dF
		g = J
		f = aj
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	bb = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[79])))
	hw = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	K = Fn3209(m, hv, b+32, hw, 1)
	a = m.M
	if K == 0 {
		d = 1
		c = 25
		goto a
	}
	dL = 25
	hx = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[81])))
	ak = Fn3210(m, K, dM)
	a = m.M
	if ak == 0 {
		h = dL
		i = K
		goto c
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[30])))
	hA = m.Env.PyDict_SetItem(m, hz, dM, ak)
	a = m.M
	if hA < 0 {
		e = dL
		g = K
		f = ak
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto ag
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto h
	}
	dR = 0
	dS = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[30])))
	hC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[82])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, al)
	a = m.M
	if !(dR <= hD) {
		e = 1
		g = al
		f = dR
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dU
	if dU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = bh
	if n == bh {
		goto aG
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d5 + 1
aH:
	l = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if l == 0 {
		goto ah
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d6 + 1
ah:
	d7 = m.G1
	bi = m.Env.PyCode_NewEmpty(m, d7+3327, d7+55651, c)
	a = m.M
	if bi != 0 {
		goto aI
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto aj
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eb
	if eb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	if l == 0 {
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed == 0 {
		eL = l
		goto av
	}
	goto e
o:
	hP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	d1 = 0
	d2 = hP
	goto at
ap:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto f
	}
	hM = m.G1
	hN = m.G3
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+55651)
	a = m.M
	goto f
i:
	aA = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = n
	if aA == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto j
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	if an == 0 {
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto k
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	if am == 0 {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = em
	if em != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	hT = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[31])))
	if N != 0 {
		goto aJ
	}
	aB = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aB == 0 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[31]))) = aB
	*(*int64)(unsafe.Add(a, uint32(en)+uint32(_consts[32]))) = 274877906945
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
	k = j
	goto d
aG:
	ee = 0
	ef = m.G1
	eg = m.Env.PyCode_NewEmpty(m, ef+3327, ef+55651, c)
	a = m.M
	if eg == ee {
		goto e
	}
	am = ee
	j = eg
	an = bh
	goto i
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if hR == l {
		am = l
		j = bi
		an = L
		goto i
	}
	hS = m.Env.PyException_SetTraceback(m, n, l)
	a = m.M
	am = l
	j = bi
	an = L
	goto i
aJ:
	hU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[32])))
	if o < 1 {
		goto ak
	}
	ep = o + -1
	hV = *(*int32)(unsafe.Add(a, uint32(N+ep<<3)+4))
	if hV < c {
		O = o
		goto m
	}
	if o == 1 {
		goto ak
	}
	aC = 0
	bj = ep
aK:
	ar = int32(uint32(bj-aC)>>1) + aC
	bk = *(*int32)(unsafe.Add(a, uint32(N+ar<<3)+4))
	if c < bk {
		bl = aC
		bm = ar
		goto aL
	}
	if c <= bk {
		as = ar
		goto aM
	}
	bl = ar + 1
	bm = bj
aL:
	if bl < bm {
		aC = bl
		bj = bm
		goto aK
	}
	eq = ar
	er = bk
aN:
	as = eq + base.B2i32(er < c)
aM:
	if o <= as {
		O = as
		goto m
	}
	bn = N + as<<3
	hX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if hX != c {
		O = as
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = j
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = es + 1
aO:
	et = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < et {
		k = j
		goto d
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eu
	if eu != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	k = j
	goto d
m:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[83])))
	if o != hZ {
		p = o
		aD = N
		goto aP
	}
	ev = o + 64
	bp = m.Env.PyMem_Realloc(m, N, ev<<3)
	a = m.M
	if bp == 0 {
		k = j
		goto d
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83]))) = ev
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31]))) = bp
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	p = h0
	aD = bp
aP:
	if p <= O {
		eD = p
		goto aQ
	}
	br = (p - O) & 3
	if br == 0 {
		bs = p
		goto aR
	}
	aE = p<<3 + aD + -8
	ew = br
aS:
	ib = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aE+8))) = ib
	ex = ew + -1
	if ex != 0 {
		aE = aE + -8
		ew = ex
		goto aS
	}
	bs = p - br
aR:
	if 4294967292 < uint32(O-p) {
		goto aT
	}
	P = bs<<3 + aD + -32
	ey = bs
aU:
	ez = P + 24
	ic = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(P+32))) = ic
	eA = P + 16
	id = *(*int64)(unsafe.Add(a, uint32(eA)))
	eB = P + 8
	ie = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(eA))) = ie
	*(*int64)(unsafe.Add(a, uint32(ez))) = id
	ig = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(eB))) = ig
	eC = ey + -4
	if O < eC {
		P = P + -32
		ey = eC
		goto aU
	}
aT:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[32])))
	eD = h2
aQ:
	h3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[32]))) = eD + 1
	eE = aD + O<<3
	*(*int32)(unsafe.Add(a, uint32(eE))) = j
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = c
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eF + 1
	k = j
	goto d
ak:
	hW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eq = 0
	er = hW
	goto aN
aw:
	eO = 0
	goto ax
}
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4733(m, l0, l1, 0)
	return a
}
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, fh, b, bD, aD, bE, aT, bF, aU, bG, aV, bH, fi, fj, aW, bI int32
	var aX, bJ, aY, bK, aE, fk, fl, fm, fn, fo, bL, bM, aZ, a0, fp, a1 int32
	var a2, R, S, fq, fr, fs, ft, bN, bO, bP, f, L, fu, a3, fv, ae int32
	var bQ, bR, fw, fx, fy, bS, t, fz, fA, a4, a5, bT, bU, bV, bW, bX int32
	var T, af, bY, bZ, o, b0, b1, b2, b3, a6, fB, fC, fD, fE, b4, b5 int32
	var b6, b7, b8, b9, fF, a7, fG, ag, ca, cb, fH, fI, fJ, cc, k, fK int32
	var cd, fL, ce, fM, fN, u, cf, cg, ch, fO, ci, fP, cj, fQ, fR, U int32
	var ck, cl, fS, fT, a8, a9, cm, cn, co, cp, cq, ah, V, cr, cs, p int32
	var ct, cu, cv, cw, cx, cy, ba, fU, fV, fW, fX, cz, cA, cB, cC, cD int32
	var cE, fY, bb, fZ, ai, cF, cG, f0, f1, f2, cH, N, cI, f3, bc, f4 int32
	var aj, cJ, cK, f5, f6, f7, cL, W, f8, f9, cM, cN, cO, cP, cQ, cR int32
	var ga, gb, cS, g, cT, cU, cV, gc, bd, gd, ak, cW, cX, ge, gf, gg int32
	var cY, O, cZ, c0, c1, l, c2, gh, gi, c3, c4, c5, c6, c7, aF, gj int32
	var c8, h, be, aG, j, v, gk, gl, c9, gm, bf, da, bg, db, dc, bh int32
	var bi, dd, de, gn, gp, gq, df, dg, dh, di, dj, dk, bj, i, aH, dl int32
	var dm, dn, gr, bk, gs, al, do, dp, gt, gu, gv, dq, w, gw, gx, bl int32
	var bm, dr, ds, dt, du, dv, am, X, dw, dx, q, dy, dz, dA, dB, bn int32
	var gy, gz, gA, gB, dC, dD, dE, dF, gC, bo, dG, gD, gE, C, D, bp int32
	var dH, dI, an, ao, ap, aI, aJ, aK, dJ, dK, gF, gG, gH, dL, dM, dN int32
	var c, gI, dO, gJ, bq, gK, aq, dP, dQ, gL, gM, gN, dR, P, dS, dT int32
	var dU, aL, gO, gP, gQ, ar, gR, gS, gT, gU, dV, x, gV, gW, gX, gY int32
	var gZ, br, dW, dX, dY, dZ, g0, bs, g1, as, d0, d1, g2, g3, g4, d2 int32
	var y, g5, g6, bt, bu, d3, d4, d5, d6, d7, at, Y, d8, d9, r, ea int32
	var eb, ec, ed, g7, g8, g9, ha, ee, ef, eg, eh, ei, ej, hb, bv, hc int32
	var au, ek, el, hd, he, hf, em, n, hg, en, hh, eo, hi, hj, z, ep int32
	var eq, hk, er, hl, es, hm, hn, Z, et, eu, ho, hp, bw, bx, ev, ew int32
	var ex, ey, ez, av, aa, eA, eB, s, eC, eD, eE, eF, eG, eH, hq, hr int32
	var hs, ht, eI, eJ, eK, eL, eM, hu, eN, hv, by, hw, aw, eO, eP, hx int32
	var hy, hz, eQ, eR, bz, bA, bB, ab, ax, ay, az, aA, eS, eT, eU, E int32
	var Q, F, G, H, eV, eW, eX, eY, I, J, K, eZ, e0, ac, ad, d int32
	var e, e1, A, B, e2, e3, aM, e4, e5, aN, e6, e7, aO, e8, e9, aB int32
	var aP, hA, hB, hC, aQ, fa, fb, aR, fc, fd, aS, fe, ff, fg, aC int32
	var hD, hE int64
	_, _ = fm, hC
	bC = 0
	fh = m.G0
	b = fh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bD = m.G1
	hD = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hE
	if l3 == bC {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto i
	}
	if aD == 0 {
		goto G
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 60370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 29262
	fk = m.G16
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, aE+106450, b)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
s:
	fg = m.G1
	Fn4659(m, fg+60343, 949, fg+1823)
	a = m.M
	aC = 0
k:
	m.G0 = b + 96
	return aC
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ == 0 {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto j
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fb
	if fb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 60370
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 29262
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aP+106450, b+32)
	a = m.M
	goto i
aV:
	aB = S + 2
	goto d
aW:
	aB = S + 3
	goto d
aX:
	aB = l2 + a0
	goto d
l:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fu = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[86])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[87])))
	fv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a3, fv)
	a = m.M
	if ae == 0 {
		goto aY
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bQ {
		t = ae
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ + 1
	t = ae
J:
	fz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fA = m.G32
	if fz == fA {
		goto aZ
	}
	bX = b + 68
	T = 0
	af = t
	bY = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bZ = 0
	o = Fn4655(m, af, bX, bY, bZ)
	a = m.M
	if T == bZ {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	a6 = 0
	if o != 0 {
		goto a1
	}
	d = a6
	e = 953
a:
	e1 = m.G1
	Fn4659(m, e1+60343, e, e1+1823)
	a = m.M
	A = 0
	B = d
e:
	if B == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aM == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN == 0 {
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e6 {
		goto w
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e7
	if e7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		aC = A
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e8 {
		aC = A
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e9
	if e9 != 0 {
		aC = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aC = A
	goto k
L:
	bL = 3
	bM = l2 & bL
	if bM == bL {
		a2 = l2
		goto a2
	}
	aZ = b + 80 + l2<<2
	a0 = 0
a3:
	fp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fp == 0 {
		goto aX
	}
	a1 = a0 + 1
	if bM^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto a3
	}
	a2 = l2 + a1
a2:
	if uint32(l2) < 3 {
		goto l
	}
	R = b + 80 + a2<<2
	S = a2
a4:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if fq == 0 {
		aB = S
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if fr != 0 {
		goto a5
	}
	aB = S + 1
	goto d
aS:
	fn = m.G1
	fo = Fn4926(m, l3, bE, b+64, b+80, l2, aD, fn+60370)
	a = m.M
	if fo < 0 {
		goto i
	}
	goto L
G:
	if l2 != 3 {
		goto aU
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bI {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bI + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bJ + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bK + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	goto l
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	fi = m.G1
	fj = Fn4926(m, l3, bE, b+64, b+80, l2, aD, fi+60370)
	a = m.M
	if fj < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto L
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	goto H
aT:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	goto I
a5:
	fs = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if fs == 0 {
		goto aV
	}
	ft = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if ft == 0 {
		goto aW
	}
	bN = S + 4
	if bN != 3 {
		R = R + 16
		S = bN
		goto a4
	}
	goto l
M:
	d = 0
	e = 953
	goto a
aY:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto bc
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, bR, fx)
	a = m.M
	if fy == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	bS = Fn4666(m, a3)
	a = m.M
	if bS == 0 {
		goto M
	}
	t = bS
	goto J
aZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bU + 1
be:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bX = b + 64
	T = a5
	af = a4
	bY = 2
	goto a0
a1:
	fB = m.G26
	if o == fB {
		goto O
	}
	fC = m.G14
	if o == fC {
		goto O
	}
	fD = m.G5
	if o != fD {
		goto bf
	}
O:
	fE = m.G26
	b6 = base.B2i32(o == fE)
bg:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if b6 != 0 {
		goto x
	}
	b9 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[86])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[88])))
	fG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a7, fG)
	a = m.M
	if ag == 0 {
		goto bh
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		k = ag
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca + 1
	k = ag
Q:
	fK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[89])))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if ce == 0 {
		goto bi
	}
	fM = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, L, cd)
	a = m.M
	u = fM
bj:
	cf = 0
	cg = 954
	if u != 0 {
		goto bk
	}
	ch = 0
	E = ch
	Q = k
	F = cg
	G = cf
	H = ch
m:
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		goto R
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eW
	if eW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	if E == 0 {
		I = F
		J = G
		K = H
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		I = F
		J = G
		K = H
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		I = F
		J = G
		K = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	I = F
	J = G
	K = H
n:
	if J == 0 {
		ac = I
		ad = K
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		ac = I
		ad = K
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		ac = I
		ad = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ac = I
	ad = K
f:
	d = ad
	e = ac
	goto a
o:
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
	eU = 0
	if ax == eU {
		I = ay
		J = az
		K = aA
		goto n
	}
	E = eU
	Q = ax
	F = ay
	G = az
	H = aA
	goto m
g:
	gI = m.G5
	if c == gI {
		goto b
	}
	dO = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[86])))
	bq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[90])))
	gK = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bq, gK)
	a = m.M
	if aq == 0 {
		goto bl
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		P = aq
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
	P = aq
T:
	dS = m.Env.PyObject_IsInstance(m, f, P)
	a = m.M
	if dS != -1 {
		goto bm
	}
	bz = P
	bA = 0
	bB = 965
U:
	ab = bz
	ax = bA
	ay = bB
	az = 0
	aA = c
	goto o
x:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bn:
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dL = m.Env.PyObject_VectorcallMethod(m, gH, b+64, int32(-2147483645), int32(0))
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto V
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if dL != 0 {
		c = dL
		goto g
	}
	d = 0
	e = 961
	goto a
p:
	dJ = 0
	ab = aI
	ax = dJ
	ay = aJ
	az = dJ
	aA = aK
	goto o
bf:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto bg
	}
	aI = o
	aJ = 953
	aK = b4
	goto p
bh:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto W
	}
	fH = m.G20
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cb, fI)
	a = m.M
	if fJ != 0 {
		goto bo
	}
	d = a6
	e = 954
	goto a
W:
	cc = Fn4666(m, a7)
	a = m.M
	if cc != 0 {
		k = cc
		goto Q
	}
	d = a6
	e = 954
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bi:
	fN = m.Env.PyObject_GetAttr(m, L, cd)
	a = m.M
	u = fN
	goto bj
bk:
	fO = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[92])))
	fP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cj == 0 {
		goto bp
	}
	fQ = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, u, ci)
	a = m.M
	U = fQ
bq:
	if U != 0 {
		goto br
	}
	E = u
	Q = k
	F = cg
	G = cf
	H = 0
	goto m
bp:
	fR = m.Env.PyObject_GetAttr(m, u, ci)
	a = m.M
	U = fR
	goto bq
br:
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	fS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fT = m.G32
	if fS == fT {
		goto bs
	}
	cq = b + 68
	ah = k
	V = 0
	cr = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cs = 0
	p = Fn4655(m, ah, cq, cr, cs)
	a = m.M
	if V == cs {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	ba = 0
	if p != 0 {
		goto bu
	}
	d = ba
	e = 954
	goto a
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cm + 1
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn + 1
bw:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cq = b + 64
	ah = a8
	V = a9
	cr = 2
	goto bt
bu:
	fU = m.G26
	if p == fU {
		goto ab
	}
	fV = m.G14
	if p == fV {
		goto ab
	}
	fW = m.G5
	if p != fW {
		goto bx
	}
ab:
	fX = m.G26
	cB = base.B2i32(p == fX)
by:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	if cB == 0 {
		goto x
	}
	cE = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[86])))
	bb = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[93])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bb, fZ)
	a = m.M
	if ai == 0 {
		goto bz
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		N = ai
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF + 1
	N = ai
ad:
	cI = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[94])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bc, f4)
	a = m.M
	if aj == 0 {
		goto bA
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		W = aj
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	W = aj
ae:
	f8 = m.Env.PyObject_IsInstance(m, f, N)
	a = m.M
	if f8 != 0 {
		cM = 0
		goto bB
	}
	f9 = m.Env.PyObject_IsInstance(m, f, W)
	a = m.M
	cM = base.B2i32(f9 == 0)
bB:
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if cM != 0 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cS = 0
	g = m.Env.PyObject_VectorcallMethod(m, gb, b+64, int32(-2147483646), cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto ah
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	if g != 0 {
		goto bD
	}
	d = cS
	e = 957
	goto a
bx:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cz <= cA {
		cB = cA
		goto by
	}
	aI = p
	aJ = 954
	aK = cz
	goto p
bz:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ai
	}
	f0 = m.G20
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cG, f1)
	a = m.M
	if f2 != 0 {
		goto bE
	}
	d = ba
	e = 955
	goto a
ai:
	cH = Fn4666(m, bb)
	a = m.M
	if cH != 0 {
		N = cH
		goto ad
	}
	d = ba
	e = 955
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aj:
	aI = N
	aJ = 955
	aK = 0
	goto p
bA:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bF
	}
	f5 = m.G20
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cK, f6)
	a = m.M
	if f7 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cL = Fn4666(m, bc)
	a = m.M
	if cL == 0 {
		goto aj
	}
	W = cL
	goto ae
bD:
	cV = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[86])))
	bd = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[90])))
	gd = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bd, gd)
	a = m.M
	if ak == 0 {
		goto bG
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cW {
		O = ak
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW + 1
	O = ak
ak:
	cZ = m.Env.PyObject_IsInstance(m, f, O)
	a = m.M
	if cZ != -1 {
		goto bH
	}
	aI = O
	aJ = 958
	aK = g
	goto p
al:
	ac = 958
	ad = g
	goto f
bG:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bI
	}
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cX, gf)
	a = m.M
	if gg == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cY = Fn4666(m, bd)
	a = m.M
	if cY == 0 {
		goto al
	}
	O = cY
	goto ak
bH:
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if cZ == 0 {
		c = g
		goto g
	}
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		ac = 959
		ad = g
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G11
	if c2 == gh {
		goto bJ
	}
	gi = m.G13
	if c2 != gi {
		goto bK
	}
bJ:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		h = g
		be = c3
		aG = c3
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + 1
	c5 = 0
	h = g
	be = c5
	aG = c5
an:
	j = 0
	v = be
z:
	if aG != 0 {
		goto bL
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gl = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gk != gl {
		goto bM
	}
	if c9 <= v {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(gm+v<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bf)))
	if da < 1073741824 {
		dc = da
		bh = bf
		goto ao
	}
	bi = bf
ap:
	i = bi
	aH = v + 1
bN:
	if j == 0 {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	dn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[86])))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[96])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bk, gs)
	a = m.M
	if al == 0 {
		goto bO
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		w = al
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = do + 1
	w = al
aq:
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G32
	if gw == gx {
		goto bP
	}
	dv = -2147483647
	am = w
	X = 0
	dw = b + 68
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	dx = 0
	q = Fn4655(m, am, dw, dv, dx)
	a = m.M
	if X == dx {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	dA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dA {
		goto ar
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ar:
	bn = 0
	if q == bn {
		C = i
		D = bn
		goto c
	}
	gy = m.G26
	if q == gy {
		goto as
	}
	gz = m.G14
	if q == gz {
		goto as
	}
	gA = m.G5
	if q != gA {
		goto bR
	}
as:
	gB = m.G26
	dD = base.B2i32(q == gB)
bS:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto at
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	if dD != 0 {
		j = i
		v = aH
		goto z
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gC <= bo {
		goto bT
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bo + 1
	gD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(gD+bo<<2))) = i
	j = i
	v = aH
	goto z
h:
	ab = l
	ax = an
	ay = ao
	az = ap
	aA = g
	goto o
bK:
	c6 = 959
	c7 = 0
	aF = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aF == 0 {
		ab = l
		ax = 0
		ay = c6
		az = c7
		aA = g
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if c8 == 0 {
		an = aF
		ao = c6
		ap = c7
		goto h
	}
	h = aF
	be = -1
	aG = c8
	goto an
c:
	bp = 959
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		an = h
		ao = bp
		ap = D
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		an = h
		ao = bp
		ap = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = h
	ao = bp
	ap = D
	goto h
bV:
	C = i
	D = bn
	goto c
bW:
	bj = 0
	if j == bj {
		goto bX
	}
	C = j
	D = bj
	goto c
q:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto au
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	if j == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		c = l
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		c = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = l
	goto g
bL:
	dd = m.T0[aG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dd != 0 {
		i = dd
		aH = v
		goto bN
	}
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto q
	}
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = Fn4694(m, de, gp)
	a = m.M
	if gq == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ao:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dc + 1
	bi = bh
	goto ap
bM:
	if c9 <= v {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < db {
		bi = bg
		goto ap
	}
	dc = db
	bh = bg
	goto ao
bX:
	an = h
	ao = 959
	ap = bj
	goto h
bO:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto av
	}
	gt = m.G20
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, dp, gu)
	a = m.M
	if gv != 0 {
		goto bY
	}
	C = i
	D = 0
	goto c
av:
	dq = Fn4666(m, bk)
	a = m.M
	if dq != 0 {
		w = dq
		goto aq
	}
	C = i
	D = 0
	goto c
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bP:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dr {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dr + 1
bZ:
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ds + 1
b0:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto aw
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	dv = 2
	am = bl
	X = bm
	dw = b + 64
	goto bQ
bR:
	dC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dC {
		dD = dC
		goto bS
	}
	C = i
	D = q
	goto c
bT:
	gE = m.Env.PyList_Append(m, l, i)
	a = m.M
	if gE == 0 {
		j = i
		v = aH
		goto z
	}
	goto bV
ax:
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if eR <= 1073741823 {
		goto b1
	}
	A = c
	B = c
	goto e
b:
	eN = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[86])))
	by = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[97])))
	hw = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hv, by, hw)
	a = m.M
	if aw == 0 {
		goto b2
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		A = aw
		B = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
	A = aw
	B = c
	goto e
bl:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ay
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dQ, gM)
	a = m.M
	if gN != 0 {
		goto b3
	}
	d = c
	e = 965
	goto a
ay:
	dR = Fn4666(m, bq)
	a = m.M
	if dR != 0 {
		P = dR
		goto T
	}
	d = c
	e = 965
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto az
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	if dS == 0 {
		goto aA
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if gO&16 == 0 {
		goto b4
	}
	gP = m.G25
	gQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[98])))
	if aL == gP {
		goto D
	}
	gR = m.G5
	if ar == gR {
		goto D
	}
	gS = m.G27
	if aL != gS {
		goto b5
	}
	if c == ar {
		goto b
	}
D:
	dV = 967
	x = m.Env.PyObject_RichCompare(m, c, ar, int32(2))
	a = m.M
	if x == 0 {
		d = c
		e = dV
		goto a
	}
	gV = m.G26
	if x == gV {
		goto aB
	}
	gW = m.G14
	if x == gW {
		goto aB
	}
	gX = m.G5
	if x != gX {
		goto b6
	}
aB:
	gY = m.G26
	br = base.B2i32(x == gY)
b7:
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	if br < 0 {
		d = c
		e = dV
		goto a
	}
	dY = br
b8:
	if dY != 0 {
		goto b
	}
b4:
	dZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[86])))
	bs = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[96])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bs, g1)
	a = m.M
	if as == 0 {
		goto b9
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		y = as
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d0 + 1
	y = as
aD:
	g5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g6 = m.G32
	if g5 == g6 {
		goto ca
	}
	d7 = b + 68
	at = y
	Y = 0
	d8 = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	d9 = 0
	r = Fn4655(m, at, d7, d8, d9)
	a = m.M
	if Y == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ec {
		goto aE
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ed
	if ed != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	if r != 0 {
		goto cc
	}
	d = c
	e = 967
	goto a
aA:
	ej = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[86])))
	bv = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[88])))
	hc = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bv, hc)
	a = m.M
	if au == 0 {
		goto cd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		n = au
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ek + 1
	n = au
aF:
	hg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[89])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if eo == 0 {
		goto ce
	}
	hi = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, L, en)
	a = m.M
	z = hi
cf:
	ep = 0
	eq = 971
	if z != 0 {
		goto cg
	}
	E = 0
	Q = n
	F = eq
	G = ep
	H = c
	goto m
b5:
	gT = m.G33
	if aL != gT {
		goto D
	}
	if c == ar {
		goto b
	}
	gU = m.Env.PyUnicode_Equal(m, c, ar)
	a = m.M
	dY = base.B2i32(gU != 0)
	goto b8
b6:
	gZ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	br = gZ
	goto b7
b9:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aG
	}
	g2 = m.G20
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, d1, g3)
	a = m.M
	if g4 != 0 {
		goto ch
	}
	d = c
	e = 967
	goto a
aG:
	d2 = Fn4666(m, bs)
	a = m.M
	if d2 != 0 {
		y = d2
		goto aD
	}
	d = c
	e = 967
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
ca:
	bt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d3 + 1
ci:
	d4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = d4 + 1
cj:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto aH
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	d7 = b + 64
	at = bt
	Y = bu
	d8 = 2
	goto cb
cc:
	g7 = m.G26
	if r == g7 {
		goto aI
	}
	g8 = m.G14
	if r == g8 {
		goto aI
	}
	g9 = m.G5
	if r != g9 {
		goto ck
	}
aI:
	ha = m.G26
	eg = base.B2i32(r == ha)
cl:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	if eg != 0 {
		goto b
	}
	goto aA
ck:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ee <= ef {
		eg = ef
		goto cl
	}
	bz = r
	bA = ee
	bB = 967
	goto U
cd:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aK
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, el, he)
	a = m.M
	if hf != 0 {
		goto cm
	}
	d = c
	e = 971
	goto a
aK:
	em = Fn4666(m, bv)
	a = m.M
	if em != 0 {
		n = em
		goto aF
	}
	d = c
	e = 971
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
ce:
	hj = m.Env.PyObject_GetAttr(m, L, en)
	a = m.M
	z = hj
	goto cf
cg:
	hk = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[92])))
	hl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	es = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if es == 0 {
		goto cn
	}
	hm = m.T0[es].(func(*base.Module, int32, int32) int32)(m, z, er)
	a = m.M
	Z = hm
co:
	if Z != 0 {
		goto cp
	}
	E = z
	Q = n
	F = eq
	G = ep
	H = c
	goto m
cn:
	hn = m.Env.PyObject_GetAttr(m, z, er)
	a = m.M
	Z = hn
	goto co
cp:
	et = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < et {
		goto aL
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eu
	if eu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	ho = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hp = m.G32
	if ho == hp {
		goto cq
	}
	ez = b + 68
	av = n
	aa = 0
	eA = -2147483647
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	eB = 0
	s = Fn4655(m, av, ez, eA, eB)
	a = m.M
	if aa == eB {
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eC {
		goto F
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eD
	if eD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	eE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	if s != 0 {
		goto cs
	}
	d = c
	e = 971
	goto a
cq:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ev {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ev + 1
ct:
	ew = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ew {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ew + 1
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	ez = b + 64
	av = bw
	aa = bx
	eA = 2
	goto cr
cs:
	hq = m.G26
	if s == hq {
		goto aP
	}
	hr = m.G14
	if s == hr {
		goto aP
	}
	hs = m.G5
	if s != hs {
		goto cv
	}
aP:
	ht = m.G26
	eK = base.B2i32(s == ht)
cw:
	eL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eL {
		goto aQ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eM
	if eM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	if eK == 0 {
		goto ax
	}
	hu = m.Env.PyObject_Size(m, c)
	a = m.M
	switch hu + 1 {
	case 0:
		d = c
		e = 972
		goto a
	case 1:
		goto b
	default:
		goto ax
	}
cv:
	eI = 0
	eJ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if eI <= eJ {
		eK = eJ
		goto cw
	}
	bz = s
	bA = eI
	bB = 971
	goto U
b2:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto aR
	}
	hx = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, eP, hy)
	a = m.M
	if hz != 0 {
		goto cx
	}
	d = c
	e = 976
	goto a
aR:
	eQ = Fn4666(m, by)
	a = m.M
	if eQ != 0 {
		A = eQ
		B = c
		goto e
	}
	d = c
	e = 976
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
	A = c
	B = c
	goto e
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, gj, b, ct, bG, cu, gk, gl, d, cv, O, bH, cw, gm, gn, gp int32
	var gq, gr, cx, cy, bI, gs, gt, gu, gv, bJ, e, gw, cz, gx, cA, gy int32
	var gz, t, h, gA, gB, gC, gD, cB, cC, aT, gE, gF, gG, cD, cE, cF int32
	var gH, cG, gI, cH, gJ, gK, U, cI, gL, gM, gN, cJ, cK, cL, gO, bK int32
	var gP, aA, cM, cN, gQ, gR, gS, cO, C, gT, gU, bL, bM, cP, cQ, cR int32
	var cS, V, cT, ao, cU, gV, W, cV, ap, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, aU, c5, gW, gX, gY, c6, c7, gZ, c8, g0, c9, g1, g2, u int32
	var aV, g3, g4, g5, g6, da, db, dc, dd, de, g7, df, g8, dg, g9, ha int32
	var X, dh, hb, hc, hd, di, dj, he, dk, hf, dl, hg, hh, i, dm, hi int32
	var hj, hk, hl, dn, do, bN, dp, Y, dq, hm, dr, hn, ds, ho, hp, D int32
	var bO, aB, bP, c, dt, du, dv, hq, dw, hr, dx, hs, ht, Z, dy, dz int32
	var aW, hu, hv, dA, dB, f, dC, dD, bQ, hw, dE, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, aX, v, bR, hI, dF, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, aY, A, bS, hU, hV, dG, hW, hX, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, bT, hY, E, aZ, dP, dQ, hZ, dR, dS, dT int32
	var bU, aq, aC, aD, bV, dU, h0, dV, dW, dX, h1, dY, dZ, d0, d1, d2 int32
	var d3, h2, d4, h3, d5, h4, h5, h6, h7, d6, d7, h8, P, Q, h9, ia int32
	var ib, d8, d9, ea, B, eb, ec, ed, ee, ef, eg, ic, id, g, eh, bW int32
	var ei, ej, ek, ie, ig, ih, ii, el, em, bX, ij, en, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, a0, aa, iv, iw, j, eo, ep, w, a1 int32
	var eq, er, a2, es, ix, iy, iz, iA, iB, iC, iD, bY, iE, iF, et, eu int32
	var ev, ew, iG, iH, ex, iI, bZ, ey, iJ, iK, b0, a3, a4, iL, a5, b1 int32
	var ez, a6, b2, eA, eB, eC, iM, b3, iN, aE, eD, eE, iO, iP, iQ, eF int32
	var F, iR, eG, iS, eH, iT, iU, G, eI, eJ, iV, iW, b4, b5, eK, eL int32
	var eM, eN, ab, ar, eO, eP, iX, eQ, iY, ac, eR, a7, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, b6, b7, b8, b9, ca, cb, cc, a8, a9, ba, bb int32
	var bc, bd, be, e1, e2, e3, e4, x, y, e5, iZ, i0, bf, e6, e7, e8 int32
	var e9, i1, i2, i3, i4, fa, i5, fb, i6, i7, z, i8, i9, ja, jb, fc int32
	var fd, fe, ff, jc, fg, jd, fh, je, jf, ad, jg, jh, ji, fi, fj, fk int32
	var fl, aF, aG, aH, aI, fm, fn, fo, fp, fq, as, at, fr, cd, ce, cf int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, cg, ch, ci, cj, ck, bg, au int32
	var av, aw, ax, ay, az, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, H int32
	var I, J, K, L, N, bh, bi, bj, bk, bl, bm, fL, fM, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, bn, bo, bp, bq, br, bs, bt, bu, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, k, l, n, o, p, q, r, ae, af int32
	var ag, ah, R, ai, aj, fX, jj, cl, cm, cn, co, cp, cq, cr, fY, bv int32
	var bw, bx, by, bz, fZ, f0, ak, al, am, an, f1, f2, f3, S, s, T int32
	var bA, f4, f5, f6, f7, bB, f8, f9, bC, ga, gb, bD, gc, gd, bE, ge int32
	var gf, bF, gg, gh, gi, aR, aS int32
	var jk, jl int64
	_, _, _ = gr, gv, gG
	cs = 0
	gj = m.G0
	b = gj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ct = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jl
	if l3 == cs {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto e
	}
	if bG == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cu = 0
	gk = m.G1
	gl = Fn5817(m, l3, l1+l2<<2, b+80, b+56, cu, bG, gk+80292)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gl < cu {
		goto aK
	}
	if d != 0 {
		goto aL
	}
	bH = b + 80
H:
	cw = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bH)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw + 80292
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, cw+96562, b+48)
	a = m.M
aK:
	if d == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bE == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		goto r
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF == 0 {
		goto s
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto s
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
s:
	gi = m.G1
	Fn5720(m, gi+80270, 279, gi+1906)
	a = m.M
	aR = b
	aS = 0
i:
	m.G0 = aR + 112
	return aS
h:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if bA == 0 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f4 {
		goto t
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f5
	if f5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto u
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bB = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if bB == 0 {
		goto v
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f8 {
		goto v
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f9
	if f9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
v:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if bC == 0 {
		goto w
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ga {
		goto w
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gb
	if gb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
w:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if bD == 0 {
		aR = s
		aS = T
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		aR = s
		aS = T
		goto i
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		aR = s
		aS = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aR = s
	aS = T
	goto i
aM:
	f3 = m.G1
	Fn5720(m, f3+80270, 282, f3+1906)
	a = m.M
	S = bJ
	s = b
	T = 0
	goto h
j:
	if an == 0 {
		S = ak
		s = al
		T = am
		goto h
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		S = ak
		s = al
		T = am
		goto h
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		S = ak
		s = al
		T = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	S = ak
	s = al
	T = am
	goto h
I:
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		ak = bv
		al = bw
		am = by
		an = bz
		goto j
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		ak = bv
		al = bw
		am = by
		an = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ak = bv
	al = bw
	am = by
	an = bz
	goto j
J:
	if 1073741823 < cl {
		goto K
	}
	fY = cl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fY
	if fY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
K:
	if co == 0 {
		ak = cm
		al = cn
		am = cq
		an = cr
		goto j
	}
	bv = cm
	bw = cn
	bx = co
	by = cq
	bz = cr
	goto I
d:
	fX = m.G1
	Fn5720(m, fX+80270, ae, fX+1906)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(R)))
	cl = jj
	cm = af
	cn = ag
	co = ah
	cp = R
	cq = ai
	cr = aj
	goto J
a:
	ae = k
	af = l
	ag = n
	ah = r
	R = o
	ai = p
	aj = q
	goto d
L:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	k = fP
	l = fR
	n = fS
	o = fT
	p = fU
	q = fV
	r = fW
	goto a
M:
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		ae = bn
		af = bp
		ag = bq
		ah = br
		R = bs
		ai = bt
		aj = bu
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		ae = bn
		af = bp
		ag = bq
		ah = br
		R = bs
		ai = bt
		aj = bu
		goto d
	}
	fP = bn
	fQ = bo
	fR = bp
	fS = bq
	fT = bs
	fU = bt
	fV = bu
	fW = br
	goto L
k:
	if aK == 0 {
		ae = aJ
		af = aL
		ag = aM
		ah = aN
		R = aO
		ai = aP
		aj = aQ
		goto d
	}
	bn = aJ
	bo = aK
	bp = aL
	bq = aM
	br = aN
	bs = aO
	bt = aP
	bu = aQ
	goto M
N:
	fL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fL {
		aJ = bh
		aK = bi
		aL = bj
		aM = b
		aN = bk
		aO = e
		aP = h
		aQ = bm
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fM
	if fM != 0 {
		aJ = bh
		aK = bi
		aL = bj
		aM = b
		aN = bk
		aO = e
		aP = h
		aQ = bm
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aJ = bh
	aK = bi
	aL = bj
	aM = b
	aN = bk
	aO = e
	aP = h
	aQ = bm
	goto k
b:
	if L == 0 {
		aJ = H
		aK = I
		aL = J
		aM = b
		aN = K
		aO = e
		aP = h
		aQ = N
		goto k
	}
	bh = H
	bi = I
	bj = J
	bk = K
	bl = L
	bm = N
	goto N
O:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	H = fE
	I = fF
	J = fG
	K = fH
	L = fJ
	N = fK
	goto b
l:
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fB <= 1073741823 {
		goto aN
	}
	H = au
	I = 0
	J = av
	K = aw
	L = ay
	N = az
	goto b
P:
	bg = 0
	if ci == bg {
		H = cg
		I = bg
		J = bg
		K = ch
		L = cj
		N = ck
		goto b
	}
	au = cg
	av = bg
	aw = ch
	ax = ci
	ay = cj
	az = ck
	goto l
Q:
	fA = 0
	cg = fx
	ch = fA
	ci = fy
	cj = fz
	ck = fA
	goto P
R:
	fw = 0
	au = fs
	av = fw
	aw = ft
	ax = fu
	ay = fw
	az = fv
	goto l
x:
	fs = cd
	ft = ce
	fu = cf
	fv = 0
	goto R
f:
	fr = 0
	ae = as
	af = at
	ag = b
	ah = fr
	R = e
	ai = h
	aj = fr
	goto d
S:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if cD == 0 {
		goto m
	}
	gH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[101])))
	gI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cH == 0 {
		goto aO
	}
	gJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, cG)
	a = m.M
	U = gJ
aP:
	if U != 0 {
		goto aQ
	}
	as = 284
	at = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 80292
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 29262
	gE = m.G16
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aT+106450, b+16)
	a = m.M
	goto e
aR:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == bJ {
		goto aM
	}
	gw = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[101])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cA == 0 {
		goto aS
	}
	gy = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, d, cz)
	a = m.M
	t = gy
aT:
	h = 0
	if t != 0 {
		goto aU
	}
	as = 283
	at = 0
	goto f
F:
	if l2 != 0 {
		goto G
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 80292
	gs = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	gt = m.G16
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, bI+96562, b)
	a = m.M
	goto e
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cv == 0 {
		bH = b + 80 | 4
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O != 0 {
		goto aR
	}
	bH = b + 80 | 8
	goto H
aS:
	gz = m.Env.PyObject_GetAttr(m, d, cz)
	a = m.M
	t = gz
	goto aT
aU:
	gA = m.G26
	if t == gA {
		goto U
	}
	gB = m.G14
	if t == gB {
		goto U
	}
	gC = m.G5
	if t != gC {
		goto aV
	}
U:
	gD = m.G26
	cD = base.B2i32(t == gD)
	goto S
aV:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cB <= cC {
		cD = cC
		goto S
	}
	fx = 283
	fy = t
	fz = cB
	goto Q
m:
	cL = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[103])))
	bK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[104])))
	gP = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bK, gP)
	a = m.M
	if aA == 0 {
		goto aW
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cM {
		C = aA
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cM + 1
	C = aA
V:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gU = m.G32
	if gT == gU {
		goto aX
	}
	V = 0
	cT = b + 84
	ao = C
	cU = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	gV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[105])))
	if W != 0 {
		goto aZ
	}
	c3 = V
	c4 = ao
a0:
	aU = 0
	b6 = 285
	b7 = aU
	b8 = aU
	b9 = aU
	ca = c3
	cb = c4
	cc = aU
a1:
	if ca == 0 {
		H = b6
		I = b7
		J = b8
		K = b9
		L = cb
		N = cc
		goto b
	}
	a8 = b6
	a9 = b7
	ba = b8
	bb = b9
	bc = ca
	bd = cb
	be = cc
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		H = a8
		I = a9
		J = ba
		K = bb
		L = bd
		N = be
		goto b
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 == 0 {
		fE = a8
		fF = a9
		fG = ba
		fH = bb
		fI = bc
		fJ = bd
		fK = be
		goto O
	}
	H = a8
	I = a9
	J = ba
	K = bb
	L = bd
	N = be
	goto b
aO:
	gK = m.Env.PyObject_GetAttr(m, d, cG)
	a = m.M
	U = gK
	goto aP
aQ:
	cI = 0
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[101])))
	gN = m.Env.PyDict_SetItem(m, e, gM, U)
	a = m.M
	if !(cI <= gN) {
		cd = 284
		ce = cI
		cf = U
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto m
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
W:
	as = 285
	at = 0
	goto f
aW:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto a3
	}
	gQ = m.G20
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cN, gR)
	a = m.M
	if gS == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cO = Fn5723(m, bK)
	a = m.M
	if cO == 0 {
		goto W
	}
	C = cO
	goto V
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cP + 1
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cQ + 1
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cR {
		goto X
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cS
	if cS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	V = bM
	cT = b + 80
	ao = bL
	cU = 1
	goto aY
Y:
	fq = 0
	bh = fo
	bi = fq
	bj = fq
	bk = c
	bl = fp
	bm = f
	goto N
y:
	fm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fm {
		k = aF
		l = aH
		n = b
		o = e
		p = h
		q = aI
		r = c
		goto a
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fn
	if fn == 0 {
		fP = aF
		fQ = aG
		fR = aH
		fS = b
		fT = e
		fU = h
		fV = aI
		fW = c
		goto L
	}
	ae = aF
	af = aH
	ag = b
	ah = c
	R = e
	ai = h
	aj = aI
	goto d
Z:
	k = 295
	l = g
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
n:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = e5 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bf = m.Env.PyObject_VectorcallMethod(m, i0, b+68, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if bf != 0 {
		goto a7
	}
	k = 296
	l = x
	n = b
	o = e
	p = h
	q = y
	r = c
	goto a
a8:
	e3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e3 {
		x = g
		y = f
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e4
	if e4 != 0 {
		x = g
		y = f
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	x = g
	y = f
	goto n
a9:
	c5 = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[107])))
	gY = m.Env.PyDict_SetItem(m, e, gX, ap)
	a = m.M
	if c5 <= gY {
		goto ba
	}
	cd = 285
	ce = c5
	cf = ap
	goto x
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cV + 1
bb:
	ap = m.Env.PyObject_Vectorcall(m, ao, cT, cU, W)
	a = m.M
	if V == 0 {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	if ap != 0 {
		goto a9
	}
	c2 = 0
	c3 = c2
	c4 = c2
	goto a0
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto ad
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	gZ = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[108])))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if c9 == 0 {
		goto bc
	}
	g1 = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, d, c8)
	a = m.M
	u = g1
bd:
	aV = 0
	if u != 0 {
		goto be
	}
	as = 286
	at = aV
	goto f
bc:
	g2 = m.Env.PyObject_GetAttr(m, d, c8)
	a = m.M
	u = g2
	goto bd
be:
	g3 = m.G26
	if u == g3 {
		goto ae
	}
	g4 = m.G14
	if u == g4 {
		goto ae
	}
	g5 = m.G5
	if u != g5 {
		goto bf
	}
ae:
	g6 = m.G26
	dc = base.B2i32(u == g6)
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if dc == 0 {
		goto o
	}
	g7 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[108])))
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dg == 0 {
		goto bh
	}
	g9 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, d, df)
	a = m.M
	X = g9
bi:
	if X != 0 {
		goto bj
	}
	as = 287
	at = aV
	goto f
bf:
	da = 0
	db = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if da <= db {
		dc = db
		goto bg
	}
	fx = 286
	fy = u
	fz = da
	goto Q
o:
	he = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[109])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dl == 0 {
		goto bk
	}
	hg = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, d, dk)
	a = m.M
	i = hg
bl:
	dm = 288
	if i == 0 {
		as = dm
		at = aV
		goto f
	}
	hi = m.G26
	if i == hi {
		goto ag
	}
	hj = m.G14
	if i == hj {
		goto ag
	}
	hk = m.G5
	if i != hk {
		goto bm
	}
ag:
	hl = m.G26
	dp = base.B2i32(i == hl)
bn:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp != 0 {
		goto bo
	}
	if 1073741823 < Y {
		goto ah
	}
	dq = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	hm = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[110])))
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if ds == 0 {
		goto bp
	}
	ho = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	D = ho
bq:
	bO = 0
	if D == bO {
		ae = dm
		af = aV
		ag = b
		ah = bO
		R = e
		ai = h
		aj = bO
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		c = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
	if aB == 1073741823 {
		c = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	if aB == 0 {
		bP = D
		goto ai
	}
	c = D
g:
	dt = 0
	du = m.Env.PySequence_Contains(m, O, c)
	a = m.M
	if dt <= du {
		goto br
	}
	k = 289
	l = dt
	n = b
	o = e
	p = h
	q = 0
	r = c
	goto a
bh:
	ha = m.Env.PyObject_GetAttr(m, d, df)
	a = m.M
	X = ha
	goto bi
bj:
	dh = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[108])))
	hd = m.Env.PyDict_SetItem(m, e, hc, X)
	a = m.M
	if !(dh <= hd) {
		cd = 287
		ce = dh
		cf = X
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto o
bk:
	hh = m.Env.PyObject_GetAttr(m, d, dk)
	a = m.M
	i = hh
	goto bl
bm:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dn <= do {
		dp = do
		goto bn
	}
	bN = 0
	H = 288
	I = dn
	J = bN
	K = bN
	L = i
	N = bN
	goto b
ai:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	c = bP
	goto g
bo:
	if 1073741823 < Y {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	if Y == 1073741823 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		c = i
		goto g
	}
	bP = i
	goto ai
bp:
	hp = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	D = hp
	goto bq
br:
	dv = 0
	if du != 1 {
		x = dv
		y = dv
		goto n
	}
	hq = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[111])))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dx == 0 {
		goto bs
	}
	hs = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, d, dw)
	a = m.M
	Z = hs
bt:
	dy = 0
	if Z != 0 {
		goto bu
	}
	k = 290
	l = dy
	n = b
	o = e
	p = h
	q = 0
	r = c
	goto a
bs:
	ht = m.Env.PyObject_GetAttr(m, d, dw)
	a = m.M
	Z = ht
	goto bt
bu:
	dz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[112])))
	hu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[113])))
	hv = m.Env.PyObject_GetOptionalAttr(m, Z, hu, b+80)
	a = m.M
	if hv != 0 {
		goto bv
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dA {
		f = aW
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dA + 1
	f = aW
aj:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = m.G33
	if bQ != hw {
		goto bw
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		v = c
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
	v = c
al:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G33
	if bR != hI {
		goto bx
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		A = f
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dF + 1
	A = f
am:
	bS = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	dG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	hW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dH = hW + hX + 37
	dI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	dN = dI<<(uint(dJ)%32)>>(uint(dK)%32) + int32(uint32(dI)>>(uint(dL)%32))&dM | (dG<<(uint(dJ)%32)>>(uint(dK)%32) + int32(uint32(dG)>>(uint(dL)%32))&dM)
	dO = 4
	if dN < dO {
		goto by
	}
	bT = dO
bz:
	hY = *(*int32)(unsafe.Add(a, uint32(bS+365072+bT<<2)))
	E = m.Env.PyUnicode_New(m, dH, hY)
	a = m.M
	if E != 0 {
		goto bA
	}
	au = 291
	av = 0
	aw = c
	ax = A
	ay = v
	az = f
	goto l
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dB != 0 {
		f = dB
		goto aj
	}
	fs = 290
	ft = c
	fu = Z
	fv = 0
	goto R
bw:
	hx = m.G27
	if bQ != hx {
		goto bB
	}
	hy = m.G27
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	hA = m.T0[hz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aX = hA
an:
	if aX != 0 {
		v = aX
		goto al
	}
	k = 291
	l = dy
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
bB:
	hB = m.G25
	if bQ == hB {
		hC = m.G25
		hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
		hE = m.T0[hD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aX = hE
		goto an
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[116])))
	hH = m.Env.PyObject_Format(m, c, hG)
	a = m.M
	aX = hH
	goto an
bx:
	hJ = m.G27
	if bR != hJ {
		goto bC
	}
	hK = m.G27
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+44))
	hM = m.T0[hL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aY = hM
ao:
	if aY != 0 {
		A = aY
		goto am
	}
	fo = 291
	fp = v
	goto Y
bC:
	hN = m.G25
	if bR == hN {
		hO = m.G25
		hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
		hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aY = hQ
		goto ao
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[116])))
	hT = m.Env.PyObject_Format(m, f, hS)
	a = m.M
	aY = hT
	goto ao
bA:
	aZ = bT >> 1
	dP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dP&32 == 0 {
		goto bD
	}
	if dP&64 != 0 {
		goto bE
	}
	dQ = 28
bF:
	dR = E + dQ
bG:
	dS = int32(base.Ui32(int32(2147483647)) >> (uint(aZ) % 32))
	if dS < dH {
		goto ap
	}
	dT = 0
	bU = dT
	aq = dT
bH:
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+bU)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD == 0 {
		dY = aq
		goto bI
	}
	if dS-aD < aq {
		goto ap
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if bV&32 == 0 {
		goto bJ
	}
	if bV&64 != 0 {
		goto bK
	}
	dU = 28
bL:
	dV = aC + dU
bM:
	if int32(uint32(bV)>>2)&7 != int32(1)<<(uint(aZ)%32) {
		goto bN
	}
	dW = aD << (uint(aZ) % 32)
	if dW == 0 {
		goto aq
	}
	base.MemoryCopy(m, int32(int64(dR)+int64(aq<<(uint(aZ)%32))), dV, dW)
aq:
	dY = aD + aq
bI:
	dZ = bU + 4
	if dZ != 16 {
		bU = dZ
		aq = dY
		goto bH
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d0 {
		goto ar
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d1
	if d1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	h2 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[111])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if d5 == 0 {
		goto bO
	}
	h4 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, d, d4)
	a = m.M
	P = h4
bP:
	if P != 0 {
		goto bQ
	}
	k = 292
	l = 0
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
by:
	bT = dN
	goto bz
bD:
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	dR = hZ
	goto bG
bE:
	dQ = 20
	goto bF
bO:
	h8 = m.Env.PyObject_GetAttr(m, d, d4)
	a = m.M
	P = h8
	goto bP
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	cg = 291
	ch = c
	ci = A
	cj = v
	ck = f
	goto P
ap:
	h5 = m.G1
	h6 = m.G40
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	m.Env.PyErr_SetString(m, h7, h5+58665)
	a = m.M
	goto at
bJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	dV = h0
	goto bM
bK:
	dU = 20
	goto bL
bN:
	dX = 0
	h1 = m.Env.PyUnicode_CopyCharacters(m, E, aq, aC, dX, aD)
	a = m.M
	if h1 < dX {
		goto at
	}
	goto aq
bQ:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		fo = 292
		fp = P
		goto Y
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[117])))
	ib = m.Env.PyObject_GetOptionalAttr(m, P, ia, b+68)
	a = m.M
	if ib != 0 {
		goto bR
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d8 + 1
bS:
	B = Q
bT:
	eb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eb {
		goto av
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ec
	if ec != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ef + 1
bU:
	eg = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	g = m.Env.PyObject_VectorcallMethod(m, id, b+68, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto A
	}
	bW = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		ej = bW
		goto bV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei
bV:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if g != 0 {
		goto bW
	}
	k = 292
	l = 0
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
bR:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d9 != 0 {
		B = d9
		goto bT
	}
	ea = 0
	a8 = 292
	a9 = ea
	ba = ea
	bb = c
	bc = Q
	bd = P
	be = f
	goto a2
bW:
	ie = m.G26
	if g == ie {
		goto ax
	}
	ig = m.G14
	if g == ig {
		goto ax
	}
	ih = m.G5
	if g != ih {
		goto bX
	}
ax:
	ii = m.G26
	em = base.B2i32(g == ii)
bY:
	if em == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ij = m.G33
	if bX != ij {
		goto bZ
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		aa = g
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = en + 1
	aa = g
ay:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[120])))
	j = m.Env.PyUnicode_Concat(m, iw, aa)
	a = m.M
	if j != 0 {
		goto b0
	}
	aF = 294
	aG = aa
	aH = g
	aI = f
	goto y
bX:
	el = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= el {
		em = el
		goto bY
	}
	k = 293
	l = g
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
p:
	eC = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[103])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[121])))
	iN = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iM, b3, iN)
	a = m.M
	if aE == 0 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eD {
		F = aE
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eD + 1
	F = aE
az:
	iR = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[122])))
	iS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if eH == 0 {
		goto b2
	}
	iT = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, F, eG)
	a = m.M
	G = iT
b3:
	if G != 0 {
		goto b4
	}
	au = 295
	av = g
	aw = c
	ax = F
	ay = 0
	az = f
	goto l
bZ:
	ik = m.G27
	if bX != ik {
		goto b5
	}
	il = m.G27
	im = *(*int32)(unsafe.Add(a, uint32(il)+44))
	in = m.T0[im].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a0 = in
aA:
	if a0 != 0 {
		aa = a0
		goto ay
	}
	k = 294
	l = g
	n = b
	o = e
	p = h
	q = f
	r = c
	goto a
b5:
	io = m.G25
	if bX == io {
		ip = m.G25
		iq = *(*int32)(unsafe.Add(a, uint32(ip)+44))
		ir = m.T0[iq].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a0 = ir
		goto aA
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[116])))
	iu = m.Env.PyObject_Format(m, g, it)
	a = m.M
	a0 = iu
	goto aA
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if a1 != 0 {
		goto b6
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if eq <= 1073741823 {
		goto b7
	}
	a6 = j
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eA {
		goto p
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eB
	if eB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto p
aC:
	if 1073741823 < b1 {
		a6 = a5
		goto B
	}
	ez = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		a6 = a5
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a6 = a5
	goto B
b6:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a2 != 0 {
		goto b8
	}
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		a4 = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = es + 1
	a4 = w
C:
	iL = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = a4
	b1 = iL
	goto aC
b7:
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	a5 = j
	b1 = er
	goto aC
b8:
	if a1 <= a2^2147483647 {
		goto b9
	}
	ix = m.G1
	iy = m.G40
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	m.Env.PyErr_SetString(m, iz, ix+14747)
	a = m.M
	a3 = 294
D:
	bn = a3
	bo = j
	bp = g
	bq = b
	br = c
	bs = e
	bt = h
	bu = f
	goto M
b9:
	if w == j {
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(w)))
	if iA != 1 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if iB != -1 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iD = m.G33
	if iC != iD {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bY&3 != 0 {
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iF = m.G33
	if iE != iF {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eu = 2
	ev = 7
	if uint32(int32(uint32(bY)>>(uint(eu)%32))&ev) < uint32(int32(uint32(et)>>(uint(eu)%32))&ev) {
		goto c
	}
	if bY&64 == 0 {
		goto ca
	}
	if et&64 == 0 {
		goto c
	}
ca:
	ew = 294
	iG = m.Env.PyUnicode_Resize(m, b+108, a2+a1)
	a = m.M
	if iG != 0 {
		a3 = ew
		goto D
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ex = 0
	iI = m.Env.PyUnicode_CopyCharacters(m, iH, a1, j, ex, a2)
	a = m.M
	if iI < ex {
		a3 = ew
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ey {
		a4 = bZ
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ey + 1
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = iJ
cb:
	if b0 != 0 {
		a4 = b0
		goto C
	}
	a3 = 294
	goto D
c:
	iK = m.Env.PyUnicode_Concat(m, w, j)
	a = m.M
	b0 = iK
	goto cb
b1:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto cc
	}
	iO = m.G20
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, eE, iP)
	a = m.M
	if iQ == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eF = Fn5723(m, b3)
	a = m.M
	if eF == 0 {
		goto Z
	}
	F = eF
	goto az
b2:
	iU = m.Env.PyObject_GetAttr(m, F, eG)
	a = m.M
	G = iU
	goto b3
b4:
	eI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	iV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iW = m.G32
	if iV == iW {
		goto cd
	}
	ab = 0
	ar = G
	eO = -2147483647
	eP = b + 72
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	iX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	eQ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iY
	ac = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[124])))
	if ac != 0 {
		goto cf
	}
	eZ = ab
	e0 = ar
cg:
	b6 = 295
	b7 = eZ
	b8 = g
	b9 = c
	ca = e0
	cb = 0
	cc = f
	goto a1
cd:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eK {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eK + 1
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	ab = b5
	ar = b4
	eO = 2
	eP = b + 68
	goto ce
cf:
	eR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eR {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eR + 1
cj:
	a7 = m.Env.PyObject_Vectorcall(m, ar, eP, eO, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto E
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	eU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eU {
		goto aF
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eV
	if eV != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	eW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eW {
		goto aG
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eX
	if eX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	if a7 != 0 {
		goto a8
	}
	eY = 0
	eZ = eY
	e0 = eY
	goto cg
a7:
	e8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aH:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[125])))
	i3 = m.Env.PyDict_SetItem(m, e, i2, c)
	a = m.M
	if !(0 <= i3) {
		k = 297
		l = x
		n = b
		o = e
		p = h
		q = y
		r = c
		goto a
	}
	i4 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[126])))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if fb == 0 {
		goto ck
	}
	i6 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	z = i6
cl:
	if z != 0 {
		goto cm
	}
	k = 298
	l = x
	n = b
	o = e
	p = h
	q = y
	r = c
	goto a
ck:
	i7 = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	z = i7
	goto cl
cm:
	i8 = m.G26
	if z == i8 {
		goto aI
	}
	i9 = m.G14
	if z == i9 {
		goto aI
	}
	ja = m.G5
	if z != ja {
		goto cn
	}
aI:
	jb = m.G26
	fd = base.B2i32(z == jb)
co:
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto aJ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	if fd == 0 {
		goto q
	}
	jc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[126])))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fh == 0 {
		goto cp
	}
	je = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	ad = je
cq:
	if ad != 0 {
		goto cr
	}
	k = 299
	l = x
	n = b
	o = e
	p = h
	q = y
	r = c
	goto a
cn:
	fc = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fc {
		fd = fc
		goto co
	}
	aF = 298
	aG = z
	aH = x
	aI = y
	goto y
q:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if fk <= 1073741823 {
		goto cs
	}
	bv = x
	bw = b
	bx = c
	by = e
	bz = y
	goto I
cp:
	jf = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	ad = jf
	goto cq
cr:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[126])))
	ji = m.Env.PyDict_SetItem(m, e, jh, ad)
	a = m.M
	if !(0 <= ji) {
		aF = 299
		aG = ad
		aH = x
		aI = y
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto q
cs:
	fl = fk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	cl = fl
	cm = x
	cn = b
	co = c
	cp = e
	cq = e
	cr = y
	goto J
aN:
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	fD = 0
	if fC != 0 {
		H = au
		I = fD
		J = av
		K = aw
		L = ay
		N = az
		goto b
	}
	fE = au
	fF = fD
	fG = av
	fH = aw
	fI = ax
	fJ = ay
	fK = az
	goto O
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fx, e, fy, bq, br, bT, fz, fA, aq, aX, fB, fC, fD, aY, bU int32
	var bs, bV, F, bW, aZ, fE, fF, fG, bX, bY, g, bZ, O, a0, Z, bt int32
	var b0, fH, bu, fI, aJ, b1, b2, fJ, fK, fL, b3, P, fM, b4, fN, b5 int32
	var fO, fP, Q, a1, b6, b7, fQ, fR, bv, bw, b8, b9, ca, cb, ay, aK int32
	var cc, cd, w, ce, cf, cg, ch, ci, fS, fT, cj, ck, cl, cm, cn, a2 int32
	var a3, fU, co, bx, fV, a4, by, a5, a6, cp, a7, c, aL, bz, bA, cq int32
	var cr, d, cs, aa, o, v, fW, fX, ct, fY, bB, cu, bC, cv, cw, bD int32
	var bE, cx, cy, fZ, f0, f1, cz, cA, az, cB, x, cC, cD, f2, f3, f4 int32
	var cE, cF, cG, f5, bF, a8, cH, ab, aM, cI, cJ, cK, a9, f, cL, cM int32
	var cN, f6, bG, f7, aN, cO, cP, f8, f9, ga, cQ, R, gb, gc, bH, bI int32
	var cR, cS, cT, cU, cV, aO, aA, cW, b, cX, cY, cZ, c0, aB, c1, c2 int32
	var gd, ge, c3, gf, c4, gg, gh, C, gi, gj, gk, gl, c5, c6, c7, c8 int32
	var c9, gm, da, gn, db, gp, gq, D, gr, gs, gt, gu, dc, dd, de, df int32
	var dg, gv, gw, gx, dh, gy, di, gz, gA, ac, dj, gB, gC, aC, dk, dl int32
	var dm, dn, do, gD, gE, dp, gF, gG, gH, dq, gI, dr, gJ, gK, G, ds int32
	var ba, dt, gL, gM, du, dv, gN, dw, gO, dx, gP, gQ, y, H, gR, gS int32
	var gT, gU, dy, dz, dA, dB, dC, gV, dD, gW, dE, gX, gY, I, dF, bb int32
	var dG, gZ, g0, dH, dI, g1, dJ, g2, dK, g3, g4, z, g5, g6, g7, g8 int32
	var dL, dM, dN, dO, dP, g9, dQ, ha, dR, hb, hc, E, dS, dT, dU, hd int32
	var he, aD, dV, bJ, dW, dX, dY, hf, dZ, d0, hg, d1, hh, d2, hi, hj int32
	var A, hk, hl, hm, hn, d3, d4, d5, d6, d7, ho, d8, hp, d9, hq, hr int32
	var J, ea, bc, eb, hs, ht, ec, ed, hu, ee, hv, ef, hw, hx, B, hy int32
	var hz, hA, hB, eg, eh, ei, ej, ek, el, hC, bK, hD, aP, em, en, hE int32
	var hF, hG, eo, K, hH, ep, hI, eq, hJ, hK, aE, hL, hM, bL, bM, er int32
	var es, et, eu, aQ, ev, aF, ew, aG, ex, ey, ez, eA, eB, eC, hN, eD int32
	var eE, eF, hO, bN, hP, aR, eG, eH, hQ, hR, hS, eI, L, hT, eJ, hU int32
	var eK, hV, hW, aH, eL, hX, hY, bO, bP, eM, eN, eO, eP, eQ, aS, aI int32
	var eR, bd, eS, eT, eU, eV, eW, eX, bQ, eY, eZ, hZ, ad, S, ae, af int32
	var ag, ah, ai, e0, e1, aT, aU, e2, p, q, r, s, t, u, e3, e4 int32
	var T, U, V, W, X, h, i, j, k, l, n, aj, ak, al, am, an int32
	var ao, e5, e6, be, bf, bg, bh, ar, e7, e8, e9, bR, fa, fb, fc, bi int32
	var bj, bk, bl, bm, bn, bo, fd, N, as, at, au, av, aw, ax, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ap, Y int32
	var bp, fu, fv, fw, aV, aW int32
	var h0 int64
	_, _ = fD, fG
	bS = 0
	fx = m.G0
	e = fx - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bS
	fy = m.G1
	h0 = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = h0
	if l3 == bS {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto e
	}
	if bq == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 24798
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ + 107070
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aZ+106450, e)
	a = m.M
e:
	fw = m.G1
	Fn5720(m, fw+24776, 543, fw+1906)
	a = m.M
	aV = 0
	aW = e
h:
	m.G0 = aW + 64
	return aV
f:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if bp == 0 {
		aV = ap
		aW = Y
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fu {
		aV = ap
		aW = Y
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fv
	if fv != 0 {
		aV = ap
		aW = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aV = ap
	aW = Y
	goto h
aL:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aM
	}
	fb = 547
	fc = bV
aN:
	bi = 0
	bj = fb
	bk = bi
	bl = fc
	bm = bi
	bn = bi
	bo = bi
p:
	fd = m.G1
	Fn5720(m, fd+24776, bj, fd+1906)
	a = m.M
	N = 0
	as = bk
	at = e
	au = bl
	av = bm
	aw = bn
	ax = bo
q:
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if av == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	if aw == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if N != 0 {
		goto aO
	}
	ap = 0
	Y = at
	goto f
aP:
	if aq == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	if bY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
x:
	bV = 0
	F = m.Env.PyList_New(m, bV)
	a = m.M
	if F != 0 {
		goto aL
	}
	bW = m.G1
	Fn5720(m, bW+24776, 546, bW+1906)
	a = m.M
	ap = 0
	Y = e
	goto f
L:
	if l2 != 1 {
		goto aK
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aY
	bs = aY
	goto x
M:
	fz = m.G1
	fA = Fn5817(m, l3, l1+l2<<2, e+56, e+52, l2, bq, fz+24798)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fA < 0 {
		goto aP
	}
	if l2 != 0 {
		bs = aq
		goto x
	}
	if aq != 0 {
		bs = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aX + 24798
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aX + 107070
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aX+106450, e+32)
	a = m.M
	goto e
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = br
	goto M
aM:
	bZ = 0
	O = m.Env.PyList_New(m, bZ)
	a = m.M
	if O == 0 {
		fb = 548
		fc = bZ
		goto aN
	}
	a0 = 0
	Z = m.Env.PyList_New(m, a0)
	a = m.M
	if Z == 0 {
		bt = 0
		bj = 549
		bk = bt
		bl = a0
		bm = O
		bn = bt
		bo = bt
		goto p
	}
	b0 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[103])))
	bu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bu, fI)
	a = m.M
	if aJ == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		P = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
	P = aJ
O:
	fM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[129])))
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if b5 == 0 {
		goto aT
	}
	fO = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, P, b4)
	a = m.M
	Q = fO
aU:
	if Q != 0 {
		goto aV
	}
	a1 = 0
	p = a1
	q = P
	r = a1
	s = a1
	t = a1
	u = 550
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = p
	U = r
	V = s
	W = t
	X = u
c:
	h = T
	i = U
	j = V
	k = W
	l = X
	n = 0
a:
	if j == 0 {
		be = i
		bf = k
		bg = h
		bh = l
		ar = n
		goto y
	}
	aj = i
	ak = j
	al = k
	am = h
	an = l
	ao = n
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e5 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e6
	if e6 != 0 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	be = aj
	bf = al
	bg = am
	bh = an
	ar = ao
y:
	if ar == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	e9 = m.G1
	Fn5720(m, e9+24776, bh, e9+1906)
	a = m.M
	N = 0
	as = be
	at = e
	au = bf
	av = O
	aw = Z
	ax = bg
	goto q
A:
	fa = 0
	bj = 550
	bk = fa
	bl = bR
	bm = O
	bn = Z
	bo = fa
	goto p
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, b2, fK)
	a = m.M
	if fL == 0 {
		bR = a0
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn5723(m, bu)
	a = m.M
	if b3 == 0 {
		bR = a0
		goto A
	}
	P = b3
	goto O
aT:
	fP = m.Env.PyObject_GetAttr(m, P, b4)
	a = m.M
	Q = fP
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fR = m.G32
	if fQ == fR {
		goto aX
	}
	ay = 0
	aK = Q
	cc = e + 60
	cd = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ay
	w = Fn5718(m, aK, cc, cd)
	a = m.M
	if ay == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if w != 0 {
		goto aZ
	}
	bR = 0
	goto A
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b8 + 1
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	ay = bw
	aK = bv
	cc = e + 56
	cd = 2
	goto aY
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fS = m.G11
	if ci == fS {
		goto a2
	}
	fT = m.G13
	if ci != fT {
		goto a3
	}
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if cj <= 1073741823 {
		goto a4
	}
	a7 = 0
	c = w
	aL = 0
C:
	bz = e + 60
	bA = 0
	cq = a7
	cr = bA
	d = bA
	cs = bA
a5:
	aa = cq
	o = cr
	v = cs
S:
	if aL != 0 {
		goto a6
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fW != fX {
		goto a7
	}
	if ct <= aa {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fY+aa<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cu < 1073741824 {
		cw = cu
		bD = bB
		goto T
	}
	bE = bB
U:
	a9 = aa + 1
	f = bE
a8:
	if v == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cN = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[103])))
	bG = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[130])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bG, f7)
	a = m.M
	if aN == 0 {
		goto a9
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cO {
		R = aN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO + 1
	R = aN
V:
	gb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gc = m.G32
	if gb == gc {
		goto ba
	}
	cV = -2147483647
	aO = R
	aA = 0
	cW = bz
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aA
	b = Fn5718(m, aO, cW, cV)
	a = m.M
	if aA == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cZ {
		goto W
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c0
	if c0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	aB = 0
	if b == aB {
		e2 = aB
		goto X
	}
	if o == 0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	gd = m.G5
	if b == gd {
		aa = a9
		o = b
		v = f
		goto S
	}
	ge = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[131])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c4 == 0 {
		goto bc
	}
	gg = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, b, c3)
	a = m.M
	C = gg
bd:
	if C != 0 {
		goto be
	}
	aT = 554
	aU = aB
j:
	aj = f
	ak = c
	al = d
	am = b
	an = aT
	ao = aU
	goto g
X:
	aj = f
	ak = c
	al = d
	am = o
	an = 551
	ao = e2
	goto g
Y:
	e2 = 0
	goto X
d:
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e0 {
		goto Z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e1
	if e1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ae != 0 {
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	T = ad
	U = af
	V = ag
	W = ah
	X = ai
	goto c
aa:
	if 1073741823 < by {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	cp = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a7 = a4
	c = a5
	aL = a6
	goto C
a3:
	cm = 550
	cn = 0
	a2 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if a2 != 0 {
		goto bf
	}
	a3 = 0
	ad = a3
	S = w
	ae = a3
	af = cn
	ag = a3
	ah = a3
	ai = cm
	goto d
a4:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 0
	a4 = cl
	by = ck
	a5 = w
	a6 = cl
	goto aa
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	if co == 0 {
		bx = 0
		ad = bx
		S = w
		ae = bx
		af = cn
		ag = a2
		ah = bx
		ai = cm
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = -1
	by = fV
	a5 = a2
	a6 = co
	goto aa
ab:
	h = b
	i = f
	j = c
	k = d
	l = 567
	n = H
	goto a
ac:
	h = b
	i = f
	j = c
	k = d
	l = 568
	n = H
	goto a
bg:
	h = b
	i = f
	j = c
	k = bd
	l = 569
	n = bQ
	goto a
bh:
	gm = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[132])))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if db == 0 {
		goto bi
	}
	gp = m.T0[db].(func(*base.Module, int32, int32) int32)(m, b, da)
	a = m.M
	D = gp
bj:
	if D != 0 {
		goto bk
	}
	aT = 555
	aU = aB
	goto j
i:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	az = m.Env.PyNumber_Add(m, F, g)
	a = m.M
	if az != 0 {
		goto bl
	}
	bj = 572
	bk = v
	bl = d
	bm = O
	bn = Z
	bo = o
	goto p
a6:
	cx = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cx != 0 {
		a9 = aa
		f = cx
		goto a8
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto i
	}
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn5742(m, cy, f0)
	a = m.M
	if f1 != 0 {
		goto bm
	}
	aj = v
	ak = c
	al = d
	am = o
	an = 550
	ao = 0
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
	bE = bD
	goto U
a7:
	if ct <= aa {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+16+aa<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cv {
		bE = bC
		goto U
	}
	cw = cv
	bD = bC
	goto T
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bl:
	cB = 0
	x = m.Env.PyNumber_Add(m, az, O)
	a = m.M
	if x == 0 {
		aj = v
		ak = az
		al = d
		am = o
		an = 572
		ao = cB
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = m.G11
	if f2 != f3 {
		goto af
	}
	f4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if f4 == 0 {
		goto af
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if cE <= 1073741823 {
		goto bn
	}
	ab = x
G:
	aM = m.Env.PyNumber_Add(m, Z, ab)
	a = m.M
	if aM != 0 {
		goto bo
	}
	aj = v
	ak = ab
	al = d
	am = o
	an = 571
	ao = cB
	goto g
ag:
	if 1073741823 < bF {
		ab = a8
		goto G
	}
	cH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		ab = a8
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ab = a8
	goto G
af:
	cG = m.Env.PySequence_List(m, x)
	a = m.M
	if cG != 0 {
		goto bp
	}
	p = o
	q = x
	r = v
	s = 0
	t = d
	u = 571
	goto b
bn:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	bF = cF
	a8 = x
	goto ag
bp:
	f5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bF = f5
	a8 = cG
	goto ag
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		N = aM
		as = v
		at = e
		au = d
		av = O
		aw = Z
		ax = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
	N = aM
	as = v
	at = e
	au = d
	av = O
	aw = Z
	ax = o
	goto q
a9:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bq
	}
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cP, f9)
	a = m.M
	if ga == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cQ = Fn5723(m, bG)
	a = m.M
	if cQ == 0 {
		goto Y
	}
	R = cQ
	goto V
ba:
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cR + 1
br:
	cS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cS + 1
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	cV = 2
	aO = bH
	aA = bI
	cW = e + 56
	goto bb
bc:
	gh = m.Env.PyObject_GetAttr(m, b, c3)
	a = m.M
	C = gh
	goto bd
be:
	gi = m.G26
	if C == gi {
		goto aj
	}
	gj = m.G14
	if C == gj {
		goto aj
	}
	gk = m.G5
	if C != gk {
		goto bt
	}
aj:
	gl = m.G26
	c7 = base.B2i32(C == gl)
bu:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	if c7 == 0 {
		aa = a9
		o = b
		v = f
		goto S
	}
	goto bh
bt:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto bu
	}
	ad = b
	S = C
	ae = c5
	af = f
	ag = c
	ah = d
	ai = 554
	goto d
bi:
	gq = m.Env.PyObject_GetAttr(m, b, da)
	a = m.M
	D = gq
	goto bj
bk:
	gr = m.G26
	if D == gr {
		goto al
	}
	gs = m.G14
	if D == gs {
		goto al
	}
	gt = m.G5
	if D != gt {
		goto bv
	}
al:
	gu = m.G26
	de = base.B2i32(D == gu)
bw:
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	if de == 0 {
		goto k
	}
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[133])))
	if gw == 0 {
		goto an
	}
	gx = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[132])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if di == 0 {
		goto bx
	}
	gz = m.T0[di].(func(*base.Module, int32, int32) int32)(m, b, dh)
	a = m.M
	ac = gz
by:
	if ac != 0 {
		goto bz
	}
	aT = 556
	aU = aB
	goto j
bv:
	dc = 0
	dd = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dc <= dd {
		de = dd
		goto bw
	}
	ad = b
	S = D
	ae = dc
	af = f
	ag = c
	ah = d
	ai = 555
	goto d
k:
	gN = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[134])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dx == 0 {
		goto bA
	}
	gP = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, b, dw)
	a = m.M
	y = gP
bB:
	H = 0
	if y != 0 {
		goto bC
	}
	h = b
	i = f
	j = c
	k = d
	l = 560
	n = H
	goto a
an:
	gH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[132])))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dr == 0 {
		goto bD
	}
	gJ = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, b, dq)
	a = m.M
	G = gJ
bE:
	if G != 0 {
		goto bF
	}
	aT = 559
	aU = aB
	goto j
bx:
	gA = m.Env.PyObject_GetAttr(m, b, dh)
	a = m.M
	ac = gA
	goto by
bz:
	dj = 556
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[135])))
	aC = Fn5715(m, gC)
	a = m.M
	if aC == 0 {
		ad = b
		S = ac
		ae = 0
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dk = m.Env.PyObject_IsInstance(m, ac, aC)
	a = m.M
	if dk == -1 {
		ad = b
		S = ac
		ae = aC
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto ap
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = do
	if do != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	if dk != 0 {
		goto an
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[136])))
	dp = 0
	gF = m.G12
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	Fn5753(m, gG, gE, dp)
	a = m.M
	aT = 556
	aU = dp
	goto j
bD:
	gK = m.Env.PyObject_GetAttr(m, b, dq)
	a = m.M
	G = gK
	goto bE
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ds <= ba {
		goto aq
	}
	if ba <= ds>>1 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ba + 1
	gL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+ba<<2))) = G
bH:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto k
aq:
	gM = m.Env.PyList_Append(m, F, G)
	a = m.M
	if gM != -1 {
		goto bH
	}
	p = b
	q = G
	r = f
	s = c
	t = d
	u = 559
	goto b
bA:
	gQ = m.Env.PyObject_GetAttr(m, b, dw)
	a = m.M
	y = gQ
	goto bB
bC:
	gR = m.G26
	if y == gR {
		goto ar
	}
	gS = m.G14
	if y == gS {
		goto ar
	}
	gT = m.G5
	if y != gT {
		goto bI
	}
ar:
	gU = m.G26
	dA = base.B2i32(y == gU)
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if dA == 0 {
		goto l
	}
	gV = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[134])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dE == 0 {
		goto bK
	}
	gX = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	I = gX
bL:
	if I != 0 {
		goto bM
	}
	h = b
	i = f
	j = c
	k = d
	l = 561
	n = H
	goto a
bI:
	dy = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= dy {
		dA = dy
		goto bJ
	}
	dz = 560
	if y != 0 {
		p = b
		q = y
		r = f
		s = c
		t = d
		u = dz
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dz
	goto c
l:
	g1 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[137])))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dK == 0 {
		goto bN
	}
	g3 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	z = g3
bO:
	if z != 0 {
		goto bP
	}
	h = b
	i = f
	j = c
	k = d
	l = 562
	n = H
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	I = gY
	goto bL
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dF <= bb {
		goto at
	}
	if bb <= dF>>1 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dG + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bb<<2))) = I
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dH {
		goto l
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dI
	if dI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto l
at:
	g0 = m.Env.PyList_Append(m, g, I)
	a = m.M
	if g0 != -1 {
		goto bR
	}
	p = b
	q = I
	r = f
	s = c
	t = d
	u = 561
	goto b
bN:
	g4 = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	z = g4
	goto bO
bP:
	g5 = m.G26
	if z == g5 {
		goto au
	}
	g6 = m.G14
	if z == g6 {
		goto au
	}
	g7 = m.G5
	if z != g7 {
		goto bS
	}
au:
	g8 = m.G26
	dN = base.B2i32(z == g8)
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto av
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if dN == 0 {
		goto m
	}
	g9 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[137])))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dR == 0 {
		goto bU
	}
	hb = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b, dQ)
	a = m.M
	E = hb
bV:
	dS = 563
	if E == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dT + 1
bW:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dU
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	aD = m.Env.PyObject_VectorcallMethod(m, he, e+56, int32(-2147483647), dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto H
	}
	bJ = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		dX = bJ
		goto bX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW
bX:
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if aD == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	hf = m.Env.PyList_Extend(m, g, aD)
	a = m.M
	if hf != -1 {
		goto bY
	}
	p = b
	q = aD
	r = f
	s = c
	t = d
	u = 563
	goto b
bS:
	dL = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= dL {
		dN = dL
		goto bT
	}
	dM = 562
	if z != 0 {
		p = b
		q = z
		r = f
		s = c
		t = d
		u = dM
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dM
	goto c
m:
	hg = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[139])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if d2 == 0 {
		goto bZ
	}
	hi = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, b, d1)
	a = m.M
	A = hi
b0:
	if A != 0 {
		goto b1
	}
	h = b
	i = f
	j = c
	k = d
	l = 564
	n = H
	goto a
bU:
	hc = m.Env.PyObject_GetAttr(m, b, dQ)
	a = m.M
	E = hc
	goto bV
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto m
bZ:
	hj = m.Env.PyObject_GetAttr(m, b, d1)
	a = m.M
	A = hj
	goto b0
b1:
	hk = m.G26
	if A == hk {
		goto aw
	}
	hl = m.G14
	if A == hl {
		goto aw
	}
	hm = m.G5
	if A != hm {
		goto b2
	}
aw:
	hn = m.G26
	d5 = base.B2i32(A == hn)
b3:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if d5 == 0 {
		goto n
	}
	ho = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[139])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if d9 == 0 {
		goto b4
	}
	hq = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, b, d8)
	a = m.M
	J = hq
b5:
	if J != 0 {
		goto b6
	}
	h = b
	i = f
	j = c
	k = d
	l = 565
	n = H
	goto a
b2:
	d3 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= d3 {
		d5 = d3
		goto b3
	}
	d4 = 564
	if A != 0 {
		p = b
		q = A
		r = f
		s = c
		t = d
		u = d4
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = d4
	goto c
n:
	hu = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[140])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ef == 0 {
		goto b7
	}
	hw = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, b, ee)
	a = m.M
	B = hw
b8:
	if B != 0 {
		goto b9
	}
	h = b
	i = f
	j = c
	k = d
	l = 566
	n = H
	goto a
b4:
	hr = m.Env.PyObject_GetAttr(m, b, d8)
	a = m.M
	J = hr
	goto b5
b6:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea <= bc {
		goto ay
	}
	if bc <= ea>>1 {
		goto ay
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eb + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hs+bc<<2))) = J
cb:
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto n
ay:
	ht = m.Env.PyList_Append(m, g, J)
	a = m.M
	if ht != -1 {
		goto cb
	}
	p = b
	q = J
	r = f
	s = c
	t = d
	u = 565
	goto b
b7:
	hx = m.Env.PyObject_GetAttr(m, b, ee)
	a = m.M
	B = hx
	goto b8
b9:
	hy = m.G26
	if B == hy {
		goto az
	}
	hz = m.G14
	if B == hz {
		goto az
	}
	hA = m.G5
	if B != hA {
		goto cc
	}
az:
	hB = m.G26
	ei = base.B2i32(B == hB)
cd:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	if ei == 0 {
		goto o
	}
	el = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[103])))
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[141])))
	hD = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bK, hD)
	a = m.M
	if aP == 0 {
		goto ce
	}
	em = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < em {
		K = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = em + 1
	K = aP
aB:
	hH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[140])))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if eq == 0 {
		goto cf
	}
	hJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	aE = hJ
cg:
	if aE != 0 {
		goto ch
	}
	ad = b
	S = K
	ae = 0
	af = f
	ag = c
	ah = d
	ai = 567
	goto d
cc:
	eg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= eg {
		ei = eg
		goto cd
	}
	eh = 566
	if B != 0 {
		p = b
		q = B
		r = f
		s = c
		t = d
		u = eh
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = eh
	goto c
o:
	eF = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[103])))
	bN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[142])))
	hP = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bN, hP)
	a = m.M
	if aR == 0 {
		goto ci
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		L = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	L = aR
aC:
	hT = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[143])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if eK == 0 {
		goto cj
	}
	hV = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, b, eJ)
	a = m.M
	aH = hV
ck:
	eL = 568
	if aH != 0 {
		goto cl
	}
	h = b
	i = f
	j = c
	k = d
	l = eL
	n = L
	goto a
ce:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cm
	}
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, en, hF)
	a = m.M
	if hG == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eo = Fn5723(m, bK)
	a = m.M
	if eo == 0 {
		goto ab
	}
	K = eo
	goto aB
cf:
	hK = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	aE = hK
	goto cg
ch:
	hL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hM = m.G32
	if hL == hM {
		goto cn
	}
	aQ = K
	ev = -2147483647
	aF = 0
	ew = bz
co:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aF
	aG = Fn5718(m, aQ, ew, ev)
	a = m.M
	if aF == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	if aG != 0 {
		goto cp
	}
	T = b
	U = f
	V = c
	W = d
	X = 567
	goto c
cn:
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = er + 1
cq:
	es = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < es {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = es + 1
cr:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aF
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	aQ = bL
	ev = 2
	aF = bM
	ew = e + 56
	goto co
cp:
	hN = m.Env.PyList_Extend(m, Z, aG)
	a = m.M
	if hN == -1 {
		p = b
		q = aG
		r = f
		s = c
		t = d
		u = 567
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto o
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
ci:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cs
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, eH, hR)
	a = m.M
	if hS == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eI = Fn5723(m, bN)
	a = m.M
	if eI == 0 {
		goto ac
	}
	L = eI
	goto aC
cj:
	hW = m.Env.PyObject_GetAttr(m, b, eJ)
	a = m.M
	aH = hW
	goto ck
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hY = m.G32
	if hX == hY {
		goto ct
	}
	eQ = -2147483647
	aS = L
	aI = 0
	eR = bz
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aI
	bd = Fn5718(m, aS, eR, eQ)
	a = m.M
	if aI == 0 {
		goto J
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eS {
		goto J
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eT
	if eT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	bQ = 0
	if bd == bQ {
		h = b
		i = f
		j = c
		k = d
		l = eL
		n = bQ
		goto a
	}
	if d == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	hZ = m.Env.PyList_Extend(m, O, bd)
	a = m.M
	if hZ != -1 {
		cq = a9
		cr = b
		d = bd
		cs = f
		goto a5
	}
	goto bg
ct:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
cv:
	eN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eN + 1
cw:
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eO {
		goto aI
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eP
	if eP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eQ = 2
	aS = bO
	aI = bP
	eR = e + 56
	goto cu
aO:
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fs {
		ap = N
		Y = at
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ft
	if ft != 0 {
		ap = N
		Y = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ap = N
	Y = at
	goto f
}
func Fn6870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, hJ, b, hK, ce, cf, dn, cg, hL, hM, R, bs, hN, hO, hP, bt int32
	var do, S, dp, o, bu, hQ, hR, hS, dq, dr, ds, hT, hU, dt, du, bv int32
	var hV, dv, dw, h, ch, dx, dy, O, g, c, hW, hX, dz, hY, ci, dA int32
	var cj, dB, dC, ck, cl, dD, dE, hZ, h0, h1, dF, dG, cm, dH, h2, T int32
	var dI, h3, h4, l, dJ, dK, aV, cn, dL, h5, U, dM, h6, h7, n, dN int32
	var dO, bw, h8, co, dP, h9, ia, cp, ib, cq, ic, V, dQ, id, ie, p int32
	var dR, dS, aW, dT, ig, ih, dU, dV, dW, dX, dY, bx, by, ii, dZ, cr int32
	var cs, ct, cu, cv, cw, cx, cy, d0, ij, bz, cz, bA, bB, d1, bC, j int32
	var aX, cA, W, cB, H, cC, e, cD, I, cE, J, cF, ik, il, d2, im int32
	var cG, d3, cH, d4, cI, d5, cJ, d6, d7, in, io, ip, cK, d8, d9, ea int32
	var i, eb, iq, ir, ec, ed, bD, ee, is, ef, cL, eg, eh, aY, it, iu int32
	var iv, iw, cM, ei, ej, ek, ix, iy, iz, bE, el, cN, em, en, cO, eo int32
	var aZ, a0, ep, eq, cP, q, er, es, iA, cQ, X, a1, et, iB, iC, eu int32
	var ev, ew, ex, ey, D, E, ez, eA, eB, eC, eD, eE, eF, eG, iD, iE int32
	var ay, cR, eH, eI, eJ, iF, iG, iH, iI, iJ, iK, iL, iM, eK, eL, iN int32
	var az, F, eM, eN, a2, eO, eP, cS, iO, eQ, eR, a3, iP, bF, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, aA, A int32
	var B, C, d, e8, e9, fa, fb, iQ, iR, G, fc, fd, fe, ff, iS, iT int32
	var aB, fg, fh, fi, fj, bG, fk, fl, fm, cT, iU, fn, fo, a4, iV, fp int32
	var fq, fr, fs, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, a5, a6, a7 int32
	var bH, ft, fu, fv, i6, fw, fx, i7, i8, i9, fy, fz, fA, fB, bI, bJ int32
	var fC, cU, cV, cW, cX, cY, k, cZ, fD, fE, fF, ja, c0, jb, a8, fG int32
	var fH, jc, jd, je, fI, Y, fJ, bK, fK, fL, jf, fM, c1, jg, fN, jh int32
	var ji, P, c2, bL, fO, jj, c3, jk, a9, fP, fQ, jl, jm, jn, fR, K int32
	var jo, fS, jp, fT, jq, jr, aC, c4, fU, fV, fW, fX, fY, fZ, js, c5 int32
	var f0, jt, ju, bM, f1, f2, f3, f4, jv, c6, jw, ba, f5, f6, jx, jy int32
	var jz, f7, Z, f8, f9, ga, jA, gb, jB, gc, jC, jD, L, gd, c7, jE int32
	var ge, jF, gf, jG, jH, aD, gg, gh, gi, gj, gk, gl, gm, gn, gp, bN int32
	var jI, jJ, gq, gr, aE, gs, gt, gu, f, jK, jL, jM, jN, jO, jP, gv int32
	var gw, gx, jQ, c8, gy, jR, jS, c9, gz, gA, gB, bO, gC, jT, jU, gD int32
	var gE, N, gF, gG, da, db, dc, gH, gI, gJ, bb, bP, bQ, bR, dd, gK int32
	var gL, gM, gN, gO, gP, de, df, dg, dh, di, dj, dk, bS, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, dl, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, bT, gZ, g0, g1, g2, g3, g4, g5, g6, g7, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, g8 int32
	var g9, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, ao, r, s, t, u int32
	var v, w, x, y, z, hm, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, hn, ho, ap, Q, aq, ar, as int32
	var at, au, av, aw, ax, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, cd, hF, hG, bq, br int32
	var jV, jW, jX, hH, hI int64
	var jY float64
	_, _, _, _, _, _, _ = hP, hS, iw, iz, i0, i5, i9
	dm = 0
	hJ = m.G0
	b = hJ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	hK = m.G1
	jV = *(*int64)(unsafe.Add(a, uint32(hK)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jV
	if l3 == dm {
		goto M
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce < 0 {
		goto c
	}
	if ce == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu + 4968
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu + 107070
	hQ = m.G16
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bu+106450, b+80)
	a = m.M
c:
	hk = m.G1
	Fn6255(m, hk+4952, 2163, hk+2714)
	a = m.M
	bq = 0
	br = b
e:
	m.G0 = br + 160
	return bq
f:
	if au == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hp {
		goto p
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hq
	if hq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if av == 0 {
		goto q
	}
	hr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hr {
		goto q
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hs
	if hs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if aw == 0 {
		goto r
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ht {
		goto r
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hu
	if hu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	if ax == 0 {
		goto s
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hv {
		goto s
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hw
	if hw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	if ar == 0 {
		goto t
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hx {
		goto t
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hy
	if hy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if at == 0 {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hz {
		goto u
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hA
	if hA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hB {
		goto v
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hC
	if hC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if aq == 0 {
		goto w
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hD {
		goto w
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hE
	if hE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+140))
	if cd == 0 {
		bq = ap
		br = Q
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hF {
		bq = ap
		br = Q
		goto e
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hG
	if hG != 0 {
		bq = ap
		br = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	bq = ap
	br = Q
	goto e
O:
	hn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hn {
		ap = b3
		Q = b4
		aq = b5
		ar = b6
		as = b7
		at = b8
		au = b9
		av = ca
		aw = cb
		ax = cc
		goto f
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ho
	if ho != 0 {
		ap = b3
		Q = b4
		aq = b5
		ar = b6
		as = b7
		at = b8
		au = b9
		av = ca
		aw = cb
		ax = cc
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ap = b3
	Q = b4
	aq = b5
	ar = b6
	as = b7
	at = b8
	au = b9
	av = ca
	aw = cb
	ax = cc
	goto f
x:
	if o == 0 {
		ap = bU
		Q = b
		aq = bV
		ar = bW
		as = bX
		at = bY
		au = bZ
		av = b0
		aw = b1
		ax = b2
		goto f
	}
	b3 = bU
	b4 = b
	b5 = bV
	b6 = bW
	b7 = bX
	b8 = bY
	b9 = bZ
	ca = b0
	cb = b1
	cc = b2
	goto O
a:
	hm = m.G1
	Fn6255(m, hm+4952, t, hm+2714)
	a = m.M
	bU = 0
	bV = r
	bW = s
	bX = u
	bY = v
	bZ = w
	b0 = x
	b1 = y
	b2 = z
	goto x
P:
	ao = 0
	r = ao
	s = dp
	t = hl
	u = ao
	v = ao
	w = ao
	x = ao
	y = ao
	z = ao
	goto a
aX:
	ds = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hT = m.G11
	if ds == hT {
		goto aY
	}
	hU = m.G13
	if ds != hU {
		goto aZ
	}
aY:
	dt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dt {
		du = 0
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dt + 1
	du = 0
a0:
	h = S
	ch = du
	dx = 0
a1:
	dy = 0
	O = dx
	g = dy
	c = dy
Q:
	if ch != 0 {
		goto a2
	}
	hW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hX = m.G11
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hW != hX {
		goto a3
	}
	if dz <= O {
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(hY+O<<2)))
	dA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if dA < 1073741824 {
		dC = dA
		ck = ci
		goto R
	}
	cl = ci
S:
	k = cl
	cZ = O + 1
a4:
	if g == 0 {
		goto y
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto y
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	fF = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[145])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[146])))
	jb = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ja, c0, jb)
	a = m.M
	if a8 == 0 {
		goto a5
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		Y = a8
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG + 1
	Y = a8
T:
	fJ = m.Env.PyObject_IsInstance(m, k, Y)
	a = m.M
	if fJ != -1 {
		goto a6
	}
	bK = 0
	gZ = Y
	g0 = h
	g1 = 2166
	g2 = bK
	g3 = bK
	g4 = k
	g5 = c
	g6 = bK
	g7 = bK
a7:
	aF = 0
	aG = aF
	aH = gZ
	aI = aF
	aJ = g0
	aK = aF
	aL = aF
	aM = g1
	aN = g2
	aO = g3
	aP = g4
	aQ = g5
	aR = g6
	aS = g7
	aT = aF
	aU = aF
z:
	g8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g8 {
		aa = aG
		ab = aH
		ac = aI
		ad = aK
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aQ
		ak = aR
		al = aS
		am = aT
		an = aU
		goto A
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g9
	if g9 != 0 {
		aa = aG
		ab = aH
		ac = aI
		ad = aK
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aQ
		ak = aR
		al = aS
		am = aT
		an = aU
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aa = aG
	ab = aH
	ac = aI
	ad = aK
	ae = aL
	af = aM
	ag = aN
	ah = aO
	ai = aP
	aj = aQ
	ak = aR
	al = aS
	am = aT
	an = aU
A:
	if ab == 0 {
		goto B
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ha {
		goto B
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hb
	if hb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if ad == 0 {
		goto C
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hc {
		goto C
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hd
	if hd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	if aa == 0 {
		goto D
	}
	he = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < he {
		goto D
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hf
	if hf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		goto E
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	if am == 0 {
		r = ac
		s = ae
		t = af
		u = ag
		v = ah
		w = ai
		x = aj
		y = ak
		z = al
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hi {
		r = ac
		s = ae
		t = af
		u = ag
		v = ah
		w = ai
		x = aj
		y = ak
		z = al
		goto a
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hj
	if hj != 0 {
		r = ac
		s = ae
		t = af
		u = ag
		v = ah
		w = ai
		x = aj
		y = ak
		z = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	r = ac
	s = ae
	t = af
	u = ag
	v = ah
	w = ai
	x = aj
	y = ak
	z = al
	goto a
a8:
	if R == 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dq {
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dr
	if dr != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
F:
	dp = 0
	o = m.Env.PyList_New(m, dp)
	a = m.M
	if o != 0 {
		goto aX
	}
	hl = 2164
	goto P
M:
	if l2 != 1 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < do {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = do + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	S = bt
	goto F
N:
	cg = 0
	hL = m.G1
	hM = Fn6687(m, l3, l1+l2<<2, b+144, cg, b+140, l2, ce, hL+4968, cg)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hM < cg {
		goto a8
	}
	if l2 != 0 {
		S = R
		goto F
	}
	if R != 0 {
		S = R
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs + 4968
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs + 107070
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, bs+106450, b+112)
	a = m.M
	goto c
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dn + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
	goto N
U:
	bT = 0
	gZ = bT
	g0 = gU
	g1 = gV
	g2 = bT
	g3 = bT
	g4 = gW
	g5 = gX
	g6 = gY
	g7 = bT
	goto a7
V:
	gU = gQ
	gV = gR
	gW = gS
	gX = gT
	gY = 0
	goto U
aZ:
	bv = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if bv == 0 {
		hl = 2165
		goto P
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hV)+112))
	if dv != 0 {
		h = bv
		ch = dv
		dx = -1
		goto a1
	}
	dw = 0
	gQ = bv
	gR = 2165
	gS = dw
	gT = dw
	goto V
W:
	gU = h
	gV = 2166
	gW = k
	gX = c
	gY = 0
	goto U
h:
	dl = 0
	if be == dl {
		aa = bc
		ab = bd
		ac = dl
		ad = bf
		ae = bg
		af = bh
		ag = bi
		ah = bj
		ai = bk
		aj = bl
		ak = bm
		al = bn
		am = bo
		an = bp
		goto A
	}
	aG = bc
	aH = bd
	aI = dl
	aJ = be
	aK = bf
	aL = bg
	aM = bh
	aN = bi
	aO = bj
	aP = bk
	aQ = bl
	aR = bm
	aS = bn
	aT = bo
	aU = bp
	goto z
G:
	bS = 0
	bc = de
	bd = df
	be = h
	bf = dg
	bg = dh
	bh = di
	bi = bS
	bj = bS
	bk = k
	bl = c
	bm = bS
	bn = bS
	bo = dj
	bp = dk
	goto h
X:
	gP = 0
	de = gK
	df = gP
	dg = gP
	dh = gL
	di = gM
	dj = gN
	dk = gO
	goto G
i:
	dd = 0
	gK = dd
	gL = bQ
	gM = bR
	gN = dd
	gO = dd
	goto X
Y:
	bP = 0
	de = bP
	df = P
	dg = bP
	dh = bL
	di = c2
	dj = bP
	dk = bP
	goto G
Z:
	bb = 0
	b3 = gH
	b4 = b
	b5 = bb
	b6 = bb
	b7 = bb
	b8 = bb
	b9 = k
	ca = gI
	cb = gJ
	cc = bb
	goto O
H:
	gH = da
	gI = db
	gJ = dc
	goto Z
aa:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	da = gF
	db = gG
	dc = 0
	goto H
ab:
	bQ = 0
	bR = 2169
	goto i
ac:
	gH = c9
	gI = f
	gJ = 0
	goto Z
ad:
	N = 0
	bc = N
	bd = N
	be = h
	bf = N
	bg = gD
	bh = gE
	bi = N
	bj = N
	bk = k
	bl = f
	bm = N
	bn = N
	bo = N
	bp = N
	goto h
ae:
	gD = 0
	gE = 2176
	goto ad
g:
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	dH = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h2
	T = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[148])))
	if T == cm {
		goto bb
	}
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dI {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dI + 1
bc:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[149])))
	l = m.Env.PyObject_Vectorcall(m, h4, b+148, int32(-2147483647), T)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto ag
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if l != 0 {
		goto bd
	}
bb:
	aV = 0
	r = aV
	s = cm
	t = 2180
	u = aV
	v = aV
	w = g
	x = c
	y = aV
	z = aV
	goto a
a2:
	dD = m.T0[ch].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dD != 0 {
		k = dD
		cZ = O
		goto a4
	}
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto g
	}
	hZ = m.G15
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = Fn6292(m, dE, h0)
	a = m.M
	if h1 != 0 {
		goto be
	}
	gQ = h
	gR = 2165
	gS = g
	gT = c
	goto V
R:
	*(*int32)(unsafe.Add(a, uint32(ck))) = dC + 1
	cl = ck
	goto S
a3:
	if dz <= O {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h+16+O<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dB {
		cl = cj
		goto S
	}
	dC = dB
	ck = cj
	goto R
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cn
	dL = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h5
	U = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[148])))
	if U == cn {
		goto bf
	}
	dM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dM {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dM + 1
bg:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[150])))
	n = m.Env.PyObject_Vectorcall(m, h7, b+148, int32(-2147483647), U)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	if n != 0 {
		goto bh
	}
bf:
	bw = 0
	r = bw
	s = cn
	t = 2181
	u = bw
	v = bw
	w = g
	x = c
	y = l
	z = bw
	goto a
bh:
	h8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[151])))
	dP = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dP {
		cp = co
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dP + 1
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[151])))
	cp = ia
bi:
	ib = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	ic = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[152])))
	if V == cq {
		goto bj
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ + 1
bk:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[153])))
	p = m.Env.PyObject_Vectorcall(m, ie, b+144|4, int32(-2147483646), V)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	if p != 0 {
		goto bl
	}
bj:
	aW = 0
	cs = aW
	ct = aW
	cu = aW
	cv = cq
	cw = 2182
	cx = aW
	cy = aW
aj:
	d0 = 0
	bc = cs
	bd = ct
	be = cp
	bf = cu
	bg = cv
	bh = cw
	bi = d0
	bj = d0
	bk = g
	bl = c
	bm = l
	bn = n
	bo = cx
	bp = cy
	goto h
j:
	cA = 0
	cB = bC
	cC = cA
	cD = cp
	cE = cA
	cF = cA
	W = cB
	H = cC
	e = cD
	I = cE
	J = cF
bm:
	if aX != 0 {
		goto bn
	}
	ik = *(*int32)(unsafe.Add(a, uint32(j)+4))
	il = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ik != il {
		goto bo
	}
	if d2 <= W {
		goto k
	}
	im = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(im+W<<2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if d3 < 1073741824 {
		cI = cG
		d5 = d3
		goto ak
	}
	cJ = cG
al:
	ea = W + 1
	i = cJ
bp:
	eb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iq = m.G13
	if eb == iq {
		goto bq
	}
	ir = m.G11
	if eb != ir {
		goto br
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ec != 2 {
		aY = ec
		goto am
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ee {
		ef = ed
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ee + 1
	is = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ef = is
bs:
	cL = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cL)))
	if eg <= 1073741823 {
		en = eg
		cO = cL
		eo = bD
		goto an
	}
	aZ = cL
	a0 = bD
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ep {
		D = aZ
		E = a0
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eq
	if eq == 0 {
		ew = i
		ex = aZ
		ey = a0
		goto ap
	}
	D = aZ
	E = a0
l:
	if J == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if H == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto J
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eD + 1
bt:
	if I == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	eG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iD = m.G27
	iE = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[154])))
	if eG != iD {
		goto bu
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cR&1 == 0 {
		goto bv
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eH {
		F = ay
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH + 1
	F = ay
aq:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto ar
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	a2 = 0
	eO = Fn6788(m, E, D)
	a = m.M
	if a2 <= eO {
		goto bw
	}
	a5 = a2
	a6 = F
	a7 = 2183
m:
	bH = 0
	aG = bH
	aH = a5
	aI = bH
	aJ = a6
	aK = j
	aL = e
	aM = a7
	aN = D
	aO = E
	aP = g
	aQ = c
	aR = l
	aS = n
	aT = bH
	aU = bH
	goto z
as:
	if 1073741823 < cz {
		bC = bz
		j = bA
		aX = bB
		goto j
	}
	d1 = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		bC = bz
		j = bA
		aX = bB
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bC = bz
	j = bA
	aX = bB
	goto j
bx:
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = -1
	cz = ij
	bA = bx
	bB = dZ
	goto as
bl:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ig = m.G11
	if dT == ig {
		goto by
	}
	ih = m.G13
	if dT != ih {
		goto bz
	}
by:
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if dU <= 1073741823 {
		goto bA
	}
	bC = 0
	j = p
	aX = 0
	goto j
bz:
	dX = 2182
	dY = 0
	bx = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bx != 0 {
		goto bB
	}
	by = 0
	cs = by
	ct = p
	cu = by
	cv = dY
	cw = dX
	cx = by
	cy = by
	goto aj
bA:
	dV = dU + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	dW = 0
	bz = dW
	cz = dV
	bA = p
	bB = dW
	goto as
bB:
	ii = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	if dZ != 0 {
		goto bx
	}
	cr = 0
	cs = cr
	ct = p
	cu = bx
	cv = dY
	cw = dX
	cx = cr
	cy = cr
	goto aj
L:
	bc = cU
	bd = cV
	be = e
	bf = j
	bg = I
	bh = cW
	bi = H
	bj = J
	bk = g
	bl = c
	bm = l
	bn = n
	bo = cX
	bp = cY
	goto h
n:
	fC = 0
	cU = fC
	cV = i
	cW = bI
	cX = bJ
	cY = fC
	goto L
at:
	cU = fy
	cV = 0
	cW = fz
	cX = fA
	cY = fB
	goto L
au:
	fu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	i6 = Fn6738(m)
	a = m.M
	if i6 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ft
	fw = m.G1
	if X != 0 {
		goto bD
	}
	fx = 29262
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fw + fx
	i7 = m.G34
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, fw+55352, b+64)
	a = m.M
bC:
	fy = X
	fz = cP
	fA = 0
	fB = 0
	goto at
aw:
	i1 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i1
	i2 = m.G1
	i3 = m.G16
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, i2+71406, b+16)
	a = m.M
	r = G
	s = A
	t = 2189
	u = B
	v = C
	w = g
	x = c
	y = d
	z = n
	goto a
ax:
	iW = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = iW
	iX = m.G1
	iY = m.G16
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, iX+71406, b)
	a = m.M
	a5 = a2
	a6 = F
	a7 = 2184
	goto m
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fa {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fa + 1
bF:
	fb = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	G = m.Env.PyObject_VectorcallMethod(m, iR, b+144, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto az
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	if fd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	if G != 0 {
		goto bG
	}
	r = 0
	s = A
	t = 2187
	u = B
	v = C
	w = g
	x = c
	y = d
	z = n
	goto a
aA:
	aA = e4
	A = e5
	B = e6
	C = e7
	d = e3
	goto o
aB:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e3 = eY
	e4 = eZ
	e5 = e0
	e6 = e1
	e7 = e2
	goto aA
bH:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eP)+56))
	if cS == 0 {
		goto ax
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if iO == 0 {
		goto ax
	}
	eQ = 2184
	eR = m.G5
	a3 = m.Env.PySlice_New(m, eR, e, eR)
	a = m.M
	if a3 == 0 {
		a5 = a2
		a6 = F
		a7 = eQ
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	bF = m.T0[iP].(func(*base.Module, int32, int32) int32)(m, l, a3)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aC:
	if bF == 0 {
		a5 = a2
		a6 = F
		a7 = eQ
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if eW <= 1073741823 {
		goto bI
	}
	e3 = bF
	e4 = F
	e5 = e
	e6 = D
	e7 = E
	goto aA
k:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d8 <= 1073741823 {
		goto bJ
	}
	aA = e
	A = I
	B = H
	C = J
	d = l
	goto o
bn:
	d6 = m.T0[aX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if d6 != 0 {
		ea = W
		i = d6
		goto bp
	}
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto k
	}
	in = m.G15
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = Fn6292(m, d7, io)
	a = m.M
	if ip != 0 {
		goto bK
	}
	cK = 0
	fy = cK
	fz = 2182
	fA = cK
	fB = cK
	goto at
ak:
	*(*int32)(unsafe.Add(a, uint32(cI))) = d5 + 1
	cJ = cI
	goto al
bo:
	if d2 <= W {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j+16+W<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < d4 {
		cJ = cH
		goto al
	}
	cI = cH
	d5 = d4
	goto ak
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bJ:
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 != 0 {
		aA = e
		A = I
		B = H
		C = J
		d = l
		goto o
	}
	eY = l
	eZ = e
	e0 = I
	e1 = H
	e2 = J
	goto aB
ap:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	D = ex
	E = ey
	goto l
br:
	cP = 2182
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto bL
	}
	bI = cP
	bJ = 0
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(cO))) = en + 1
	aZ = cO
	a0 = eo
	goto ao
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	el = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < el {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = el + 1
bN:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	em = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741824 <= em {
		aZ = cN
		a0 = bE
		goto ao
	}
	en = em
	cO = cN
	eo = bE
	goto an
am:
	if aY < 3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	it = m.G1
	iu = m.G34
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, it+106534, b+32)
	a = m.M
	bI = 2182
	bJ = 0
	goto n
bq:
	eh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eh == 2 {
		goto bM
	}
	aY = eh
	goto am
bO:
	cM = 0
	ei = 2182
	if aY < cM {
		bI = ei
		bJ = cM
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	ej = m.G1
	if aY == 1 {
		goto bP
	}
	ek = 29262
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej + ek
	ix = m.G34
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, ej+55352, b+48)
	a = m.M
	bI = ei
	bJ = cM
	goto n
bP:
	ek = 107070
	goto bQ
bL:
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		goto aE
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	iA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(iA)+112))
	X = m.T0[cQ].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if X == 0 {
		ft = 0
		goto au
	}
	a1 = m.T0[cQ].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if a1 == 0 {
		ft = 1
		goto au
	}
	et = 0
	iB = m.T0[cQ].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	iC = Fn6741(m, iB, 2)
	a = m.M
	if !(et <= iC) {
		cU = X
		cV = et
		cW = cP
		cX = q
		cY = a1
		goto L
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		D = a1
		E = X
		goto l
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		D = a1
		E = X
		goto l
	}
	ew = q
	ex = a1
	ey = X
	goto ap
d:
	if az != 0 {
		F = az
		goto aq
	}
	a5 = 0
	a6 = e
	a7 = 2182
	goto m
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eI != 0 {
		goto bS
	}
	eL = eK
bT:
	iN = m.Env.PyLong_FromLong(m, eL+1)
	a = m.M
	az = iN
	goto d
bu:
	iK = m.G25
	if eG != iK {
		goto bU
	}
	jY = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iL = m.Env.PyFloat_FromDouble(m, base.F64_add(jY, float64(1)))
	a = m.M
	az = iL
	goto d
bv:
	eI = cR & 2
	eJ = int32(uint32(cR) >> 3)
	if eJ == 1 {
		goto bR
	}
	if eJ != 2 {
		goto bV
	}
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	hH = jW<<30 | jX
	if eI != 0 {
		goto bW
	}
	hI = hH
bX:
	iF = m.Env.PyLong_FromLongLong(m, hI+1)
	a = m.M
	az = iF
	goto d
bV:
	iG = m.G27
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+48))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	az = iJ
	goto d
bW:
	hI = 0 - hH
	goto bX
bU:
	iM = m.Env.PyNumber_Add(m, e, ay)
	a = m.M
	az = iM
	goto d
bS:
	eL = 0 - eK
	goto bT
bw:
	if eO == 0 {
		cB = ea
		cC = D
		cD = F
		cE = e
		cF = E
		W = cB
		H = cC
		e = cD
		I = cE
		J = cF
		goto bm
	}
	goto bH
bI:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eX
	if eX != 0 {
		aA = F
		A = e
		B = D
		C = E
		d = bF
		goto o
	}
	eY = bF
	eZ = F
	e0 = e
	e1 = D
	e2 = E
	goto aB
bG:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
bY:
	ff = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	aB = m.Env.PyObject_VectorcallMethod(m, iT, b+144, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto aF
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fh
	if fh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	if aB == 0 {
		r = G
		s = A
		t = 2188
		u = B
		v = C
		w = g
		x = c
		y = d
		z = n
		goto a
	}
	fi = 0
	fj = Fn6871(m, G, aB)
	a = m.M
	if !(fi <= fj) {
		bG = 0
		aG = bG
		aH = fi
		aI = G
		aJ = aB
		aK = bG
		aL = A
		aM = 2188
		aN = B
		aO = C
		aP = g
		aQ = c
		aR = d
		aS = n
		aT = bG
		aU = bG
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	if fj == 0 {
		goto bZ
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fm)+56))
	if cT == 0 {
		goto aw
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if iU == 0 {
		goto aw
	}
	fn = 2189
	fo = m.G5
	a4 = m.Env.PySlice_New(m, fo, G, fo)
	a = m.M
	if a4 == 0 {
		r = G
		s = A
		t = fn
		u = B
		v = C
		w = g
		x = c
		y = d
		z = n
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	fp = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fq {
		goto aH
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fr
	if fr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aH:
	if fp != 0 {
		bU = fp
		bV = G
		bW = A
		bX = B
		bY = C
		bZ = g
		b0 = c
		b1 = d
		b2 = n
		goto x
	}
	r = G
	s = A
	t = fn
	u = B
	v = C
	w = g
	x = c
	y = d
	z = n
	goto a
bZ:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fs + 1
b0:
	bU = d
	bV = G
	bW = A
	bX = B
	bY = C
	bZ = g
	b0 = c
	b1 = d
	b2 = n
	goto x
bD:
	fx = 107070
	goto bE
a5:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto b1
	}
	jc = m.G20
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, fH, jd)
	a = m.M
	if je == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	fI = Fn6258(m, c0)
	a = m.M
	if fI == 0 {
		goto W
	}
	Y = fI
	goto T
a6:
	fK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fK {
		goto aI
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fL
	if fL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	if fJ == 0 {
		goto aJ
	}
	jf = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[158])))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if fN == 0 {
		goto b2
	}
	jh = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c1, fM)
	a = m.M
	P = jh
b3:
	c2 = 2166
	bL = 0
	if P == bL {
		bQ = bL
		bR = c2
		goto i
	}
	fO = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[145])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[146])))
	jk = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, jj, c3, jk)
	a = m.M
	if a9 == 0 {
		goto b4
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fP {
		K = a9
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fP + 1
	K = a9
aK:
	jo = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[158])))
	jp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fT == 0 {
		goto b5
	}
	jq = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, K, fS)
	a = m.M
	aC = jq
b6:
	if aC != 0 {
		goto b7
	}
	c4 = 0
	de = c4
	df = P
	dg = K
	dh = bL
	di = c2
	dj = c4
	dk = c4
	goto G
aJ:
	f4 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[145])))
	c6 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[159])))
	jw = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, jv, c6, jw)
	a = m.M
	if ba == 0 {
		goto b8
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		Z = ba
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f5 + 1
	Z = ba
aL:
	f8 = m.Env.PyObject_IsInstance(m, k, Z)
	a = m.M
	if f8 != -1 {
		goto b9
	}
	gg = Z
	gh = 0
	gi = 2169
ca:
	gj = 0
	gK = gg
	gL = gh
	gM = gi
	gN = gj
	gO = gj
	goto X
b2:
	ji = m.Env.PyObject_GetAttr(m, c1, fM)
	a = m.M
	P = ji
	goto b3
b4:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto cb
	}
	jl = m.G20
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, fQ, jm)
	a = m.M
	if jn == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fR = Fn6258(m, c3)
	a = m.M
	if fR == 0 {
		goto Y
	}
	K = fR
	goto aK
b5:
	jr = m.Env.PyObject_GetAttr(m, K, fS)
	a = m.M
	aC = jr
	goto b6
b7:
	fU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fU {
		goto aM
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fV
	if fV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	fW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fW {
		goto aN
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fX
	if fX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aN:
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto aO
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	if P == aC {
		goto aJ
	}
	js = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[147])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f0 {
		bM = c5
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f0 + 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[147])))
	bM = ju
cc:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		da = bM
		db = c
		dc = f1
		goto H
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		da = bM
		db = c
		dc = f1
		goto H
	}
	gF = bM
	gG = c
	goto aa
b8:
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 == 0 {
		goto cd
	}
	jx = m.G20
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, f6, jy)
	a = m.M
	if jz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	f7 = Fn6258(m, c6)
	a = m.M
	if f7 == 0 {
		goto ab
	}
	Z = f7
	goto aL
b:
	jK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+87)))
	if jL&16 == 0 {
		goto ce
	}
	jM = m.G26
	if f == jM {
		goto aP
	}
	jN = m.G14
	if f == jN {
		goto aP
	}
	jO = m.G5
	if f != jO {
		goto cf
	}
aP:
	jP = m.G26
	gx = base.B2i32(f == jP)
cg:
	if gx != 0 {
		goto ch
	}
ce:
	jQ = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[147])))
	gy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gy {
		c9 = c8
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gy + 1
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[147])))
	c9 = jS
ci:
	gz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gz {
		goto ac
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gA
	if gA == 0 {
		gF = c9
		gG = f
		goto aa
	}
	goto ac
aQ:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = gu
	goto b
cj:
	gp = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[147])))
	jI = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[160])))
	jJ = m.Env.PyObject_GetOptionalAttr(m, k, jI, b+144)
	a = m.M
	if jJ != 0 {
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gq {
		aE = bN
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gq + 1
	aE = bN
aR:
	if c == 0 {
		f = aE
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		f = aE
		goto b
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gt
	if gt != 0 {
		f = aE
		goto b
	}
	gu = aE
	goto aQ
cl:
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gk {
		goto aS
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gl
	if gl != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	if c == 0 {
		f = aD
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gm {
		f = aD
		goto b
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	if gn != 0 {
		f = aD
		goto b
	}
	gu = aD
	goto aQ
b9:
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f9 {
		goto aT
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ga
	if ga != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aT:
	if f8 == 0 {
		goto cj
	}
	jA = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[161])))
	jB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if gc == 0 {
		goto cm
	}
	jC = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, k, gb)
	a = m.M
	L = jC
cn:
	gd = 2171
	c7 = 0
	if L == c7 {
		bQ = c7
		bR = gd
		goto i
	}
	jE = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[162])))
	jF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if gf == 0 {
		goto co
	}
	jG = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, L, ge)
	a = m.M
	aD = jG
cp:
	if aD != 0 {
		goto cl
	}
	gg = L
	gh = c7
	gi = gd
	goto ca
cm:
	jD = m.Env.PyObject_GetAttr(m, k, gb)
	a = m.M
	L = jD
	goto cn
co:
	jH = m.Env.PyObject_GetAttr(m, L, ge)
	a = m.M
	aD = jH
	goto cp
ck:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gr != 0 {
		aE = gr
		goto aR
	}
	bQ = 0
	bR = 2173
	goto i
ch:
	gB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gB <= bO {
		goto aU
	}
	if bO <= gB>>1 {
		goto aU
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gC + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bO + 1
	jT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(jT+bO<<2))) = f
	O = cZ
	g = k
	c = f
	goto Q
cf:
	gv = 0
	gw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if gv <= gw {
		gx = gw
		goto cg
	}
	gD = gv
	gE = 2174
	goto ad
aU:
	jU = m.Env.PyList_Append(m, o, f)
	a = m.M
	if jU != -1 {
		O = cZ
		g = k
		c = f
		goto Q
	}
	goto ae
	goto ae
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eP, b, aT, aU, aV, bt, aW, bu, aX, eQ, eR, bv, eS, ad, bw int32
	var bx, by, eT, ae, bz, k, eU, aY, eV, aZ, eW, eX, eY, eZ, af, e0 int32
	var e1, e2, bA, ag, e3, e4, e5, a0, bB, e6, e7, e8, e9, fa, ah, bC int32
	var bD, ai, bE, bF, aj, bG, bH, ak, bI, bJ, al, bK, bL, bM, bN, fb int32
	var c, bO, fc, a1, fd, U, bP, bQ, fe, ff, fg, bR, l, fh, fi, a2 int32
	var a3, bS, bT, bU, bV, q, J, bW, bX, fj, r, bY, d, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, a4, b8, b9, ca, fk, a5, fl, V, cb, cc int32
	var fm, fn, fo, cd, n, fp, fq, a6, a7, ce, cf, cg, ch, ci, W, K int32
	var cj, ck, g, cl, cm, cn, co, fr, cp, fs, cq, ft, fu, L, cr, cs int32
	var fv, ct, fw, a8, fx, X, cu, cv, fy, fz, fA, cw, h, fB, cx, fC int32
	var cy, fD, fE, o, a9, fF, cz, fG, cA, fH, fI, s, cB, fJ, fK, ba int32
	var bb, cC, cD, cE, cF, N, t, cG, cH, fL, u, cI, v, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, am, cT, cU, cV, cW, bc, bd, be, bf int32
	var bg, bh, bi, fM, cX, fN, cY, fO, fP, cZ, c0, c1, c2, fQ, c3, fR int32
	var c4, fS, fT, e, fU, c5, fV, c6, fW, fX, i, c7, c8, c9, fY, fZ int32
	var da, an, db, f0, dc, f1, f2, f3, dd, ao, de, df, dg, dh, di, dj int32
	var dk, f4, dl, f5, dm, f6, f7, f, dn, do, dp, f8, bj, f9, Y, dq int32
	var dr, ga, gb, gc, ds, j, gd, dt, ge, du, gf, gg, O, dv, dw, gh int32
	var gi, bk, bl, dx, dy, dz, dA, P, Z, dB, dC, dD, Q, dE, dF, dG int32
	var dH, dI, dJ, bm, gj, w, dK, gk, gl, ap, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, gm, gn, aq, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, bn, bo, bp, bq, d7, d8, d9, ea, eb, ar, as, at, au int32
	var av, aw, ec, ed, ax, ay, az, aA, aB, aC, aD, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, x, y, z, A, B, C, D, aE, aF, aG int32
	var aH, aI, aJ, aK, ep, eq, E, F, aa, ab, G, aL, er, es, et, eu int32
	var ev, ew, ex, br, H, ey, R, S, T, ez, eA, aM, aN, eB, p, I int32
	var eC, eD, aO, eE, eF, aP, eG, eH, aQ, eI, eJ, aR, eK, eL, aS, eM int32
	var eN, ac int32
	var eO, gp, gq, gr int64
	_, _, _, _ = eZ, e2, e5, fa
	bs = 0
	eP = m.G0
	b = eP - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	aT = m.G1
	gp = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	if l3 == bs {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto b
	}
	if aU == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + 29262
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+106450, b+16)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ai == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aj == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if al == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	bM = m.G1
	Fn6255(m, bM+74887, 3089, bM+2714)
	a = m.M
	ac = 0
e:
	m.G0 = b + 160
	return ac
av:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bO = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[145])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[167])))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a1, fd)
	a = m.M
	if U == 0 {
		goto ax
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		l = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
	l = U
F:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fi = m.G32
	if fh == fi {
		goto ay
	}
	q = 0
	J = l
	bW = b + 100
	bX = -2147483648
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	fj = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[168])))
	if r == 0 {
		b6 = q
		b7 = J
		goto aA
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bY + 1
aB:
	d = m.Env.PyObject_Vectorcall(m, J, bW, bX, r)
	a = m.M
	if q == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if d != 0 {
		goto aC
	}
	b5 = 0
	b6 = b5
	b7 = b5
aA:
	a4 = 0
	bc = k
	bd = b6
	be = b7
	bf = a4
	bg = a4
	bh = a4
	bi = 3160
aD:
	if bd == 0 {
		goto aE
	}
	ax = bd
	ay = be
	az = bf
	aA = bc
	aB = bg
	aC = bh
	aD = bi
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ee <= 1073741823 {
		goto aG
	}
	x = ay
	y = 0
	z = az
	A = aA
	B = aB
	C = aC
	D = aD
c:
	if x == 0 {
		E = y
		F = z
		aa = A
		ab = B
		G = C
		aL = D
		goto o
	}
	aE = x
	aF = y
	aG = z
	aH = A
	aI = B
	aJ = C
	aK = D
aH:
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		E = aF
		F = aG
		aa = aH
		ab = aI
		G = aJ
		aL = aK
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		E = aF
		F = aG
		aa = aH
		ab = aI
		G = aJ
		aL = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	E = aF
	F = aG
	aa = aH
	ab = aI
	G = aJ
	aL = aK
o:
	if F == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if E == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	ex = m.G1
	Fn6255(m, ex+74887, aL, ex+2714)
	a = m.M
	br = 0
	if ab == br {
		p = br
		I = aa
		goto f
	}
	R = br
	S = aa
	T = ab
s:
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ez {
		p = R
		I = S
		goto f
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eA
	if eA != 0 {
		p = R
		I = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	p = R
	I = S
f:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto I
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto w
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS == 0 {
		ac = p
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eM {
		ac = p
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eN
	if eN != 0 {
		ac = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ac = p
	goto e
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 != 0 {
		goto av
	}
	bB = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, bB+96562, b+48)
	a = m.M
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 29262
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ag+106450, b+64)
	a = m.M
	goto b
C:
	if l2 != 2 {
		goto au
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 74951
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aZ+96562, b)
	a = m.M
	goto b
D:
	aX = 0
	eQ = m.G1
	eR = Fn6687(m, l3, l1+l2<<2, b+96, aX, b+128, l2, aU, eQ+74951, aX)
	a = m.M
	if eR < aX {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bv != 0 {
		bx = bv
		goto aI
	}
	eS = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[169])))
	bw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	bx = ad
aI:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if by != 0 {
		k = by
		goto aK
	}
	eT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[169])))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bz + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	k = ae
aK:
	if 2 <= uint32(l2) {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if eU == 0 {
		bA = l2
		goto J
	}
	aY = l2 + 1
	if aY == 2 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+128+aY<<2)))
	if eV != 0 {
		goto x
	}
	bA = aY
	goto J
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	goto D
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	goto E
g:
	eB = m.G1
	Fn6255(m, eB+74887, aM, eB+2714)
	a = m.M
	p = 0
	I = aN
	goto f
K:
	aM = 3160
	aN = k
	goto g
ax:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aO
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bQ, ff)
	a = m.M
	if fg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bR = Fn6258(m, a1)
	a = m.M
	if bR == 0 {
		goto K
	}
	l = bR
	goto F
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	q = a3
	J = a2
	bW = b + 96
	bX = 1
	goto az
a:
	ey = m.G1
	Fn6255(m, ey+74887, H, ey+2714)
	a = m.M
	R = 0
	S = d
	T = g
	goto s
M:
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	x = ei
	y = ej
	z = ek
	A = el
	B = em
	C = en
	D = eo
	goto c
N:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		x = as
		y = at
		z = au
		A = d
		B = g
		C = av
		D = aw
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed == 0 {
		eh = ar
		ei = as
		ej = at
		ek = au
		el = d
		em = g
		en = av
		eo = aw
		goto M
	}
	x = as
	y = at
	z = au
	A = d
	B = g
	C = av
	D = aw
	goto c
O:
	eb = 0
	ar = d7
	as = d8
	at = eb
	au = d9
	av = eb
	aw = ea
	goto N
y:
	ar = f
	as = bn
	at = f
	au = bo
	av = bp
	aw = bq
	goto N
P:
	d6 = 0
	bn = d4
	bo = d6
	bp = d6
	bq = d5
	goto y
Q:
	d4 = 0
	d5 = 3171
	goto P
aE:
	x = be
	y = 0
	z = bf
	A = bc
	B = bg
	C = bh
	D = bi
	goto c
h:
	f4 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[170])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if dm == 0 {
		goto aR
	}
	f6 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	f = f6
aS:
	dn = 3170
	if f == 0 {
		H = dn
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
aT:
	dp = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[145])))
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[171])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bj, f9)
	a = m.M
	if Y == 0 {
		goto aU
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		j = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dq + 1
	j = Y
R:
	gd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[162])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if du == 0 {
		goto aV
	}
	gf = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	O = gf
aW:
	dv = 3171
	if O != 0 {
		goto aX
	}
	dw = 0
	bn = dw
	bo = j
	bp = dw
	bq = dv
	goto y
aY:
	fM = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[170])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cY == 0 {
		goto aZ
	}
	fO = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, v)
	a = m.M
	cZ = fO
a0:
	c0 = 0
	if c0 <= cZ {
		goto a1
	}
	c8 = v
	c9 = 3165
a2:
	d7 = c8
	d8 = c0
	d9 = 0
	ea = c9
	goto O
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	ca = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[145])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[172])))
	fl = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a5, fl)
	a = m.M
	if V == 0 {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		n = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	n = V
T:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fq = m.G32
	if fp == fq {
		goto a4
	}
	ci = b + 100
	W = n
	K = 0
	cj = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ck = 0
	g = Fn6235(m, W, ci, cj, ck)
	a = m.M
	if K == ck {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if g != 0 {
		goto a6
	}
	aM = 3163
	aN = d
	goto g
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto V
	}
	fm = m.G20
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cc, fn)
	a = m.M
	if fo != 0 {
		goto a7
	}
	aM = 3163
	aN = d
	goto g
V:
	cd = Fn6258(m, a5)
	a = m.M
	if cd != 0 {
		n = cd
		goto T
	}
	aM = 3163
	aN = d
	goto g
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a4:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ce + 1
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ci = b + 96
	W = a6
	K = a7
	cj = 2
	goto a5
a6:
	fr = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[170])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cq == 0 {
		goto ba
	}
	ft = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	L = ft
bb:
	if L != 0 {
		goto bc
	}
	H = 3164
	goto a
ba:
	fu = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	L = fu
	goto bb
bc:
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	fv = m.G5
	if L != fv {
		goto h
	}
	ct = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[145])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[173])))
	fx = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fw, a8, fx)
	a = m.M
	if X == 0 {
		goto bd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		h = X
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
	h = X
Y:
	fB = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[174])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cy == 0 {
		goto be
	}
	fD = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	o = fD
bf:
	if o != 0 {
		goto bg
	}
	a9 = 0
	aE = h
	aF = a9
	aG = a9
	aH = d
	aI = g
	aJ = a9
	aK = 3166
	goto aH
bd:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto Z
	}
	fy = m.G20
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cv, fz)
	a = m.M
	if fA != 0 {
		goto bh
	}
	H = 3165
	goto a
Z:
	cw = Fn6258(m, a8)
	a = m.M
	if cw != 0 {
		h = cw
		goto Y
	}
	H = 3165
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
be:
	fE = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	o = fE
	goto bf
bg:
	fF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[175])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cA == 0 {
		goto bi
	}
	fH = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	s = fH
bj:
	if s != 0 {
		goto bk
	}
	cB = 0
	ax = o
	ay = h
	az = cB
	aA = d
	aB = g
	aC = cB
	aD = 3167
	goto aF
bi:
	fI = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	s = fI
	goto bj
bk:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fK = m.G32
	if fJ == fK {
		goto bl
	}
	N = h
	t = 0
	cG = b + 100
	cH = -2147483648
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	fL = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[176])))
	if u == 0 {
		cT = o
		cU = N
		cV = t
		cW = s
		goto bn
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cI + 1
bo:
	v = m.Env.PyObject_Vectorcall(m, N, cG, cH, u)
	a = m.M
	if t == 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cM
	if cM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	if v != 0 {
		goto aY
	}
	am = 0
	cT = am
	cU = am
	cV = am
	cW = am
bn:
	bc = d
	bd = cT
	be = cU
	bf = cV
	bg = g
	bh = cW
	bi = 3165
	goto aD
bl:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cC {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cC + 1
bp:
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cD + 1
bq:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	N = ba
	t = bb
	cG = b + 96
	cH = 1
	goto bm
aZ:
	fP = m.Env.PyObject_SetAttr(m, c, cX, v)
	a = m.M
	cZ = fP
	goto a0
br:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G11
	if fY != fZ {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if da <= an {
		goto af
	}
	if an <= da>>1 {
		goto af
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = db + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f0+an<<2))) = i
i:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	fQ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[177])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if c4 == 0 {
		goto bu
	}
	fS = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	e = fS
bv:
	if e != 0 {
		goto bw
	}
	H = 3169
	goto a
bu:
	fT = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	e = fT
	goto bv
bw:
	fU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[170])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c6 == 0 {
		goto bx
	}
	fW = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	i = fW
by:
	c7 = 3169
	if i != 0 {
		goto br
	}
	c8 = e
	c9 = c7
	goto a2
bx:
	fX = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	i = fX
	goto by
bz:
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto i
ai:
	d7 = e
	d8 = i
	d9 = de
	ea = c7
	goto O
bs:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	dd = 0
	ao = m.Env.PyObject_VectorcallMethod(m, f3, b+96, int32(-2147483646), dd)
	a = m.M
	if ao != 0 {
		goto bz
	}
	de = dd
	goto ai
af:
	dc = 0
	f1 = m.Env.PyList_Append(m, e, i)
	a = m.M
	if f1 < dc {
		de = dc
		goto ai
	}
	goto i
aR:
	f7 = m.Env.PyObject_GetAttr(m, c, dl)
	a = m.M
	f = f7
	goto aS
aU:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bA
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dr, gb)
	a = m.M
	if gc == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	ds = Fn6258(m, bj)
	a = m.M
	if ds == 0 {
		goto Q
	}
	j = ds
	goto R
aV:
	gg = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	O = gg
	goto aW
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = m.G32
	if gh == gi {
		goto bB
	}
	P = 0
	Z = j
	dB = b + 100
	dC = -2147483646
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	dD = 0
	Q = Fn6235(m, Z, dB, dC, dD)
	a = m.M
	if P == dD {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bm = 0
	if Q == bm {
		d4 = bm
		d5 = dv
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	gj = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[179])))
	if w == 0 {
		goto bD
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bE:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[180])))
	ap = m.Env.PyObject_VectorcallMethod(m, gl, b+96, int32(-2147483646), w)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto al
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto ao
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if ap == 0 {
		H = dn
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bF:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, gn, b+96, int32(-2147483647), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if aq != 0 {
		goto bG
	}
	H = 3176
	goto a
bB:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dx + 1
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dy + 1
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	P = bl
	Z = bk
	dB = b + 96
	dC = 3
	goto bC
bD:
	bn = bm
	bo = 0
	bp = Q
	bq = 3170
	goto y
bG:
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		R = d1
		S = d
		T = g
		goto s
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = d2 + 1
	R = d3
	S = d
	T = g
	goto s
aG:
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	eg = 0
	if ef != 0 {
		x = ay
		y = eg
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		goto c
	}
	eh = ax
	ei = ay
	ej = eg
	ek = az
	el = aA
	em = aB
	en = aC
	eo = aD
	goto M
}
func Fn11041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e0, b, e1, aT, aU, bs, aV, e2, e3, w, an, e4, e5, e6, ao int32
	var bt, j, ap, bu, e7, aW, e8, ab, bv, aq, e9, fa, fb, bw, bx, by int32
	var fc, fd, fe, aX, bz, r, ff, fg, ar, as, bA, bB, bC, bD, O, bE int32
	var ac, bF, fh, fi, bG, o, bH, bI, bJ, bK, bL, k, fj, bM, bN, x int32
	var fk, bO, bP, fl, fm, bQ, e, bR, fn, bS, bT, y, bU, bV, bW, at int32
	var fo, z, bX, fp, au, av, bY, bZ, b0, b1, ad, P, b2, b3, aY, ae int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aZ, af, fq, a0, A, fr, cd int32
	var a1, ce, a2, cf, fs, aw, f, g, cg, ch, ft, a3, fu, ag, ci, cj int32
	var fv, fw, fx, a4, B, fy, ck, fz, cl, fA, fB, h, cm, cn, co, fC int32
	var cp, fD, cq, fE, fF, d, fG, fH, fI, fJ, cr, cs, C, ct, fK, a5 int32
	var cu, fL, fM, a6, s, fN, fO, Q, R, cv, cw, a7, a8, cx, cy, t int32
	var D, ax, ay, cz, ah, cA, cB, cC, cD, cE, cF, cG, cH, az, cI, cJ int32
	var cK, cL, cM, cN, cO, fP, cP, fQ, cQ, fR, aA, cR, cS, cT, cU, fS int32
	var fT, cV, fU, fV, fW, fX, S, cW, cX, cY, cZ, fY, fZ, c0, c1, c2 int32
	var c3, T, c4, c5, aB, c6, c7, aC, c8, c9, da, U, V, W, E, f0 int32
	var db, f1, f2, f3, dc, f4, f5, f6, f7, l, dd, de, df, dg, dh, f8 int32
	var f9, ga, gb, gc, a9, di, dj, gd, ba, dk, aD, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aE, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, ge, bb, gf, ai, dJ, dK, gg, gh, gi, bc, u, gj int32
	var gk, X, Y, dL, dM, bd, be, dN, dO, v, aF, F, aG, gl, gm, dP int32
	var p, dQ, dR, dS, dT, gn, dU, dV, G, gp, dW, dX, gq, gr, dY, i int32
	var dZ, gs, d0, d1, H, d2, d3, d4, aH, gt, I, d5, gu, aI, aJ, d6 int32
	var d7, d8, d9, aj, Z, ea, eb, bf, ak, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, al, gv, bg, J, gw, el, bh, em, bi, en, gx, aK, K, L int32
	var eo, ep, gy, gz, aL, eq, er, es, et, aM, eu, ev, ew, ex, ey, ez int32
	var eA, gA, gB, aN, eB, eC, eD, bj, bk, bl, aa, q, eE, eF, eG, eH int32
	var eI, gC, gD, gE, gF, gG, bm, eJ, eK, gH, bn, eL, eM, gI, gJ, bo int32
	var eN, eO, bp, bq, c, aO, eP, eQ, N, aP, eR, eS, aQ, eT, eU, aR int32
	var eV, eW, eX, n, aS, eY, eZ, am int32
	var gK int64
	_, _ = e6, fb
	br = 0
	e0 = m.G0
	b = e0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	e1 = m.G1
	gK = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	if l3 == br {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 50473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 107070
	e9 = m.G16
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, aq+106450, b)
	a = m.M
d:
	bz = m.G1
	Fn10735(m, bz+50445, 845, bz+3421)
	a = m.M
	am = 0
f:
	m.G0 = b + 96
	return am
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS == 0 {
		am = n
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		am = n
		goto f
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		am = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	am = n
	goto f
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eS
	if eS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ == 0 {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eT {
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eU
	if eU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eV {
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eW
	if eW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	eX = m.G1
	Fn10735(m, eX+50445, N, eX+3421)
	a = m.M
	n = 0
	goto b
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO == 0 {
		N = c
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eP {
		N = c
		goto c
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eQ
	if eQ != 0 {
		N = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	N = c
	goto c
R:
	ff = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fg = m.G32
	if ff == fg {
		goto aE
	}
	O = 0
	bE = b + 68
	ac = r
	bF = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	fh = m.G20
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	bG = 0
	o = Fn10727(m, ac, bE, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if O == bG {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	k = 846
	if o == bL {
		c = k
		goto a
	}
	fj = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[183])))
	x = m.Env.X_PyType_Lookup(m, bM, bN)
	a = m.M
	if x == 0 {
		goto aG
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fk)+136))
	if bO != 0 {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		e = x
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bP + 1
	e = x
T:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	fn = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[184])))
	y = m.Env.X_PyType_Lookup(m, bS, bT)
	a = m.M
	if y == bR {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+136))
	if bV != 0 {
		goto aJ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = y
	bX = bU
aL:
	fp = m.G32
	if bX == fp {
		goto aM
	}
	ad = z
	P = 0
	b2 = b + 68
	b3 = -2147483648
aN:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ae = Fn10727(m, ad, b2, b3, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if P == aY {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	if ae == b8 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	aZ = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(af)+92))
	a0 = fq
aO:
	A = *(*int32)(unsafe.Add(a, uint32(a0)))
	if A == 0 {
		goto aP
	}
	fr = m.G5
	if A != fr {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cd != 0 {
		a0 = cd
		goto aO
	}
	a1 = 0
	aw = a1
	f = a1
	g = a1
aR:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	ch = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[185])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[186])))
	fu = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a3, fu)
	a = m.M
	if ag == cg {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	B = ag
aU:
	fy = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[187])))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cl == 0 {
		goto aV
	}
	fA = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, B, ck)
	a = m.M
	h = fA
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	if h != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aC == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	da = m.G1
	Fn10735(m, da+50445, 847, da+3421)
	a = m.M
	Fn10937(m, af, b+92, b+88, b+80)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	E = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	if E == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if db != 0 {
		goto aY
	}
	f1 = m.Env.PyObject_Call(m, e, E, int32(0))
	a = m.M
	l = f1
X:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto Z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	if l == dh {
		goto q
	}
	f8 = m.G26
	if l == f8 {
		goto aa
	}
	f9 = m.G14
	if l == f9 {
		goto aa
	}
	ga = m.G5
	if l != ga {
		goto aZ
	}
aa:
	gb = m.G26
	a9 = base.B2i32(l == gb)
a0:
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	if a9 < 0 {
		goto q
	}
	if a9 != 0 {
		goto a1
	}
	gd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10759(m, gd, U, V, W)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
q:
	dk = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aw
	if aD == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if g == 0 {
		c = k
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		c = k
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = k
	goto a
a2:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ac
	}
	fc = m.G20
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, by, fd)
	a = m.M
	if fe != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = 846
	goto a
a4:
	if w == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
t:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	bu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[185])))
	aW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[188])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aW, e8)
	a = m.M
	if ab == ap {
		goto a2
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	r = ab
	goto R
P:
	if l2 != 1 {
		goto aD
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bt {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	j = ao
	goto t
Q:
	aV = 0
	e2 = m.G1
	e3 = Fn10924(m, l3, l1+l2<<2, b+64, aV, b+60, l2, aT, e2+50473, aV)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e3 < aV {
		goto a4
	}
	if l2 != 0 {
		j = w
		goto t
	}
	if w != 0 {
		j = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 50473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 107070
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, an+106450, b+32)
	a = m.M
	goto d
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto Q
ac:
	aX = Fn10742(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	if aX != 0 {
		r = aX
		goto R
	}
	c = 846
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bA + 1
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto ad
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	O = ar
	bE = b + 64
	ac = as
	bF = 2
	goto aF
aH:
	bQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, x, o, bM)
	a = m.M
	if bQ == 0 {
		c = k
		goto a
	}
	e = bQ
	goto T
aG:
	fl = m.G4
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetObject(m, fm, bN)
	a = m.M
	c = k
	goto a
g:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
u:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c3 == c2 {
		goto e
	}
	T = c3
	goto g
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		c = k
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = k
	goto a
aI:
	fY = m.G4
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetObject(m, fZ, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto n
aJ:
	at = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, y, o, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if at == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	z = at
	bX = fo
	goto aL
aM:
	au = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bY + 1
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto ae
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	ad = av
	P = au
	b2 = b + 64
	b3 = 1
	goto aN
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ce + 1
bc:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cf + 1
bd:
	fs = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aw = A
	f = a2
	g = fs
	goto aR
aS:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto af
	}
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cj, fw)
	a = m.M
	if fx != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto u
af:
	a4 = Fn10742(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	if a4 == 0 {
		goto u
	}
	B = a4
	goto aU
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aV:
	fB = m.Env.PyObject_GetAttr(m, B, ck)
	a = m.M
	h = fB
	goto aW
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	fC = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[189])))
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cq == co {
		goto bf
	}
	fE = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, j, cp)
	a = m.M
	d = fE
bg:
	if d == 0 {
		goto u
	}
	fG = m.G26
	if d == fG {
		goto ah
	}
	fH = m.G14
	if d == fH {
		goto ah
	}
	fI = m.G5
	if d != fI {
		goto bh
	}
ah:
	fJ = m.G26
	cs = base.B2i32(d == fJ)
bi:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if cs != 0 {
		goto bj
	}
	if 1073741823 < C {
		goto ai
	}
	ct = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	fK = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[190])))
	cu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cu {
		a6 = a5
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cu + 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[190])))
	a6 = fM
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	s = a6
h:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fO = m.G32
	if fN == fO {
		goto bl
	}
	t = 0
	D = h
	ax = aZ
	ay = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	cz = 0
	ah = Fn10727(m, D, ax, ay, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if t == cz {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cG
	if ah == cG {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aw
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	if az == cI {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto x
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cK
	if cK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	fP = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[191])))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cQ != 0 {
		goto bn
	}
	fR = m.Env.PyObject_Call(m, e, cP, int32(0))
	a = m.M
	S = fR
al:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	if S == 0 {
		c = k
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		n = ah
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		n = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = ah
	goto b
bf:
	fF = m.Env.PyObject_GetAttr(m, j, cp)
	a = m.M
	d = fF
	goto bg
bn:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+14230)
	a = m.M
	if fT != 0 {
		goto an
	}
	cV = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV != 0 {
		S = cV
		goto al
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto an
	}
	fV = m.G1
	fW = m.G24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+53042)
	a = m.M
an:
	S = 0
	goto al
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		T = h
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		T = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = h
	goto g
bh:
	cr = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cr < 0 {
		goto bo
	}
	cs = cr
	goto bi
bj:
	if !(C < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if C == 1073741823 {
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		s = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = d
	goto h
bl:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv + 1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	a7 = 2
	a8 = b + 64
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		t = Q
		D = R
		ax = a8
		ay = a7
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		t = Q
		D = R
		ax = a8
		ay = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = Q
	D = R
	ax = a8
	ay = a7
	goto v
bm:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto e
a1:
	if U == 0 {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dt
	if V == dt {
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	if W == dw {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dx {
		goto D
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dy
	if dy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	dz = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aw
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	if aE == dA {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[185])))
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[188])))
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bb, gf)
	a = m.M
	if ai == dH {
		goto br
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	u = ai
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gk = m.G32
	if gj == gk {
		goto bu
	}
	v = 0
	aF = -2147483647
	F = u
	aG = aZ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	dP = 0
	p = Fn10727(m, F, aG, aF, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	if v == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if p != 0 {
		goto bv
	}
	N = 848
	goto c
aY:
	f2 = m.G1
	f3 = m.Env.Py_EnterRecursiveCall(m, f2+14230)
	a = m.M
	if f3 != 0 {
		goto ap
	}
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, e, E, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dc != 0 {
		l = dc
		goto X
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto ap
	}
	f5 = m.G1
	f6 = m.G24
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+53042)
	a = m.M
ap:
	l = 0
	goto X
aZ:
	gc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	a9 = gc
	goto a0
br:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto aq
	}
	gg = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, dK, gh)
	a = m.M
	if gi != 0 {
		goto bw
	}
	N = 848
	goto c
aq:
	bc = Fn10742(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc != 0 {
		u = bc
		goto bt
	}
	N = 848
	goto c
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bu:
	X = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dL + 1
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	bd = 2
	be = b + 64
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		v = X
		aF = bd
		F = Y
		aG = be
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		v = X
		aF = bd
		F = Y
		aG = be
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = X
	aF = bd
	F = Y
	aG = be
	goto H
bv:
	gn = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[183])))
	G = m.Env.X_PyType_Lookup(m, dU, dV)
	a = m.M
	if G == 0 {
		goto bz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gp)+136))
	if dW != 0 {
		goto bA
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		i = G
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
	i = G
ar:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dZ
	gs = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[184])))
	H = m.Env.X_PyType_Lookup(m, d0, d1)
	a = m.M
	if H == dZ {
		goto bB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+136))
	if d3 != 0 {
		goto bC
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d4 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = d4 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = H
	d5 = d2
bE:
	gu = m.G32
	if d5 == gu {
		goto bF
	}
	aj = I
	Z = 0
	ea = -2147483648
	eb = aZ
bG:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ak = Fn10727(m, aj, eb, ea, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if Z == bf {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eg
	if ak == eg {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bg = gv
bH:
	J = *(*int32)(unsafe.Add(a, uint32(bg)))
	if J == 0 {
		goto bI
	}
	gw = m.G5
	if J != gw {
		goto bJ
	}
bI:
	el = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if el != 0 {
		bg = el
		goto bH
	}
	bh = 0
	aK = bh
	K = bh
	L = bh
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
bL:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = m.Env.PyObject_VectorcallMethod(m, gz, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	if aL == es {
		goto bM
	}
	et = *(*int32)(unsafe.Add(a, uint32(al)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aK
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eu
	if aM == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
L:
	if K == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[191])))
	aN = Fn10770(m, i, gB, 0)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	if aN != 0 {
		goto bN
	}
	c = 848
	goto a
bA:
	dY = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, G, p, dU)
	a = m.M
	if dY != 0 {
		i = dY
		goto ar
	}
	c = 848
	goto a
bz:
	gq = m.G4
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetObject(m, gr, dV)
	a = m.M
	c = 848
	goto a
bO:
	Fn10692(m, bj)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn10692(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	Fn10692(m, bl)
	a = m.M
	Fn10973(m, al, K, aK, L)
	a = m.M
	bq = m.Env.PyList_New(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	if bq != 0 {
		n = bq
		goto b
	}
	c = 850
	goto a
K:
	bo = 848
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		c = bo
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		c = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = bo
	goto a
bB:
	gI = m.G4
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetObject(m, gJ, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto K
bC:
	aH = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, H, p, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	if aH == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	I = aH
	d5 = gt
	goto bE
bF:
	aI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6 + 1
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	aj = aJ
	Z = aI
	ea = 1
	eb = b + 64
	goto bG
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = em + 1
bR:
	bi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	en = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = en + 1
bS:
	gx = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aK = J
	K = bi
	L = gx
	goto bK
bN:
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eL {
		n = aL
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM
	if eM != 0 {
		n = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n = aL
	goto b
bM:
	eD = m.G1
	Fn10735(m, eD+50445, 849, eD+3421)
	a = m.M
	Fn10937(m, al, b+80, b+92, b+84)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if aa == 0 {
		goto O
	}
	q = Fn10770(m, i, aa, 0)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	if q == eI {
		goto O
	}
	gC = m.G26
	if q == gC {
		goto aA
	}
	gD = m.G14
	if q == gD {
		goto aA
	}
	gE = m.G5
	if q != gE {
		goto bT
	}
aA:
	gF = m.G26
	bm = base.B2i32(q == gF)
bU:
	eJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	if bm < 0 {
		goto O
	}
	if bm != 0 {
		goto bO
	}
	gH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10759(m, gH, bj, bk, bl)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
O:
	Fn10973(m, al, K, aK, L)
	a = m.M
	c = 848
	goto a
bT:
	gG = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bm = gG
	goto bU
}
