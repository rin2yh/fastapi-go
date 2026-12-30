//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p35"
	"unsafe"
)

func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 64791
	ft = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aJ
	}
	cd = N + 7019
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
	cf = N + 26280
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	fu = m.G26
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, N+98397, b)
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
	Fn849(m, cm+64743, 204, cm+2265)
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
	Fn849(m, eU+64743, aU, eU+2265)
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
	Fn849(m, eL+64743, h, eL+2265)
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
	H = Fn841(m, al, eq, er)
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
	hJ = m.G33
	if d == hJ {
		goto ag
	}
	hK = m.G34
	if d == hK {
		goto ag
	}
	hL = m.G5
	if d != hL {
		goto aU
	}
ag:
	hM = m.G33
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
	hS = m.G15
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
	e = Fn841(m, ad, dk, dl)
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
	Fn849(m, dd+64743, aI, dd+2265)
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
	fB = m.G33
	if A == fB {
		goto an
	}
	fC = m.G34
	if A == fC {
		goto an
	}
	fD = m.G5
	if A != fD {
		goto a9
	}
an:
	fE = m.G33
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
	fx = m.G12
	if bi == fx {
		goto o
	}
	fy = m.G11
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
	fd = Fn934(m, l3, l1+l2<<2, b+128, b+112, l2, a4, fc+64791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 64791
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 99017
	fj = m.G26
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, ax+98397, b+80)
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
	cd = N + 7679
	goto aK
aL:
	ce = 1
	goto aM
aN:
	cf = N + 99017
	goto aO
bc:
	fz = m.G15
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
	fN = m.Env.Py_EnterRecursiveCall(m, fM+12836)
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
	fQ = m.G28
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m.Env.PyErr_SetString(m, fR, fP+47128)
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
	f2 = m.G23
	f3 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
	if cP == f2 {
		goto bD
	}
	f4 = m.G18
	if cP != f4 {
		goto bE
	}
bD:
	f5 = Fn972(m, B, cQ)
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
	fX = m.G8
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
	cK = Fn852(m, bk)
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
	c = Fn841(m, Z, cY, cZ)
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
	gh = m.G23
	gi = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[14])))
	if c9 == gh {
		goto bP
	}
	gj = m.G18
	if c9 != gj {
		goto bQ
	}
bP:
	gk = Fn972(m, D, da)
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
	gc = m.G8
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
	c8 = Fn852(m, bo)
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
	gq = m.G12
	if dq != gq {
		goto bV
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = m.G12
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
	hg = m.G12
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
	ea = d4 + 883376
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
	gN = m.G11
	if dq != gN {
		goto b1
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = m.G11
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
	gt = m.G11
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
	gz = m.G12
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
	gB = m.G43
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gB != dy {
		w = dy
		goto c
	}
	gC = m.G43
	dz = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dz {
		goto q
	}
	gD = m.G43
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dA
	if dA != 0 {
		goto q
	}
	gE = m.G43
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
	gK = m.G26
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+98797, b+48)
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
	gZ = m.G43
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gZ != dL {
		w = dL
		goto c
	}
	g0 = m.G43
	dM = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < dM {
		goto r
	}
	g1 = m.G43
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = dN
	if dN != 0 {
		goto r
	}
	g2 = m.G43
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
	g8 = m.G26
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, g7+98797, b+64)
	a = m.M
	goto aa
b2:
	gV = m.G12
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
	gT = m.G11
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
	hr = Fn970(m, hq)
	a = m.M
	ah = hr
	goto t
bX:
	hn = m.G11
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
	hi = m.G33
	if G == hi {
		goto aF
	}
	hj = m.G34
	if G == hj {
		goto aF
	}
	hk = m.G5
	if G != hk {
		goto cj
	}
aF:
	hl = m.G33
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
	ea = d6 + 883180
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
	hA = m.G8
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, ef, hB)
	a = m.M
	if hC == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eg = Fn852(m, bD)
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
		hF = Fn942(m, s, n)
		a = m.M
		y = hF
		goto ad
	}
cm:
	hG = Fn943(m, s, n)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hT
	hU = m.G26
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, eG+26051, b+32)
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
func Fn2276(m *base.Module, l0 int32) int32 {
	a := m.M
	var jn, g, jo, cO, jp, jq, jr, cP, cQ, bN, bY, cR, cS, cT, cU, cV int32
	var cW, bZ, js, jt, ju, jv, b0, cX, b1, cY, jw, cZ, b2, jx, c0, jy int32
	var c1, c2, c3, c4, c5, c6, c7, b3, E, a8, c8, c9, b4, jz, jA, aN int32
	var bO, aw, jB, jC, da, db, jD, dc, dd, b5, a9, jE, jF, b6, bP, b7 int32
	var b8, bQ, bR, b9, ca, bS, cb, jG, jH, de, df, bT, jI, bU, dg, dh int32
	var jJ, di, dj, cc, bV, dk, jK, dl, dm, cd, ce, dn, do, dp, dq, dr int32
	var cf, cg, jL, jM, jN, ds, L, jO, dt, jP, du, aO, jQ, dv, jR, dw int32
	var jS, dx, jT, dy, jU, dz, jV, jW, dA, ba, dB, dC, dD, dE, jX, jY int32
	var dF, jZ, j0, ch, j1, dG, j2, j3, j4, ci, j5, j6, j7, j8, cj, j9 int32
	var ka, dH, kb, kc, kd, ke, kf, kg, kh, ki, J, kj, ck, kk, kl, km int32
	var aP, dI, dJ, kn, ko, kp, dK, dL, dM, cl, kq, kr, aQ, dN, ks, kt int32
	var ku, dO, dP, dQ, cm, kv, kw, aR, dR, kx, ky, kz, dS, dT, dU, cn int32
	var kA, kB, aS, dV, kC, kD, kE, dW, dX, dY, bW, kF, kG, aT, dZ, kH int32
	var kI, kJ, d0, d1, d2, d3, kK, kL, ax, d4, kM, d5, aU, d6, d7, kN int32
	var kO, kP, d8, d9, ea, eb, ec, kQ, kR, ay, ed, kS, kT, aV, ee, ef int32
	var kU, kV, kW, eg, eh, ei, ej, kX, kY, W, kZ, ek, k0, el, k1, k2 int32
	var az, em, en, eo, ep, k3, k4, k5, eq, er, co, k6, k7, k8, k9, cp int32
	var la, lb, lc, ld, cq, le, lf, lg, lh, cr, li, lj, lk, ll, cs, lm int32
	var ln, lo, lp, ct, lq, lr, ls, lt, cu, lu, lv, lw, lx, es, ly, lz int32
	var bb, lA, lB, aW, et, eu, ev, ew, lC, lD, lE, ex, ey, ez, lF, lG int32
	var bc, lH, lI, aX, eA, eB, eC, eD, lJ, lK, lL, eE, eF, lM, lN, X int32
	var lO, eG, lP, eH, lQ, lR, I, eI, eJ, lS, lT, Y, lU, eK, lV, eL int32
	var lW, lX, N, eM, eN, eO, lY, lZ, Z, l1, eP, l2, eQ, l3, l4, aA int32
	var eR, eS, bd, eT, eU, eV, eW, l5, l6, aY, eX, eY, eZ, e0, e1, e2 int32
	var l7, l8, l9, e3, e4, ma, mb, aa, mc, e5, md, e6, me, mf, aZ, e7 int32
	var e8, mg, mh, a0, e9, fa, fb, fc, mi, mj, mk, fd, fe, ml, mm, ab int32
	var mn, ff, mo, fg, mp, mq, a1, fh, fi, mr, ms, a2, fj, fk, cv, fl int32
	var mt, mu, mv, fm, fn, mw, mx, ac, my, fo, mz, fp, mA, mB, O, fq int32
	var fr, mC, fs, mD, ft, mE, mF, aB, cw, fu, fv, fw, fx, mG, mH, mI int32
	var fy, fz, be, mJ, mK, mL, mM, aC, mN, fA, fB, mO, mP, mQ, fC, fD int32
	var bf, mR, mS, mT, mU, ad, mV, mW, cx, fE, fF, fG, mX, mY, mZ, fH int32
	var fI, fJ, cy, m0, fK, m1, f, fL, bg, m2, m3, m4, m5, P, m6, m7 int32
	var cz, fM, m8, m9, na, fN, nb, nc, fO, fP, fQ, fR, fS, bh, nd, ne int32
	var nf, ng, ae, nh, ni, nj, nk, fT, nl, nm, fU, fV, fW, fX, fY, bi int32
	var nn, no, np, nq, af, nr, ns, nt, nu, fZ, nv, nw, f0, f1, f2, f3 int32
	var f4, bj, nx, ny, nz, nA, Q, nB, nC, cA, f5, nD, nE, nF, f6, nG int32
	var nH, f7, f8, f9, ga, gb, bk, nI, nJ, nK, nL, ag, nM, nN, nO, nP int32
	var gc, nQ, nR, gd, ge, gf, gg, gh, bl, nS, nT, nU, nV, R, nW, nX int32
	var cB, gi, nY, nZ, n0, gj, n1, n2, gk, gl, gm, gn, gp, bm, n3, n4 int32
	var n5, n6, ah, n7, n8, n9, oa, gq, ob, oc, gr, gs, gt, gu, gv, od int32
	var oe, gw, of, aD, og, gx, gy, oh, oi, oj, gz, gA, gB, gC, gD, cC int32
	var ok, gE, ol, e, gF, bn, om, on, oo, op, ai, oq, or, os, ot, gG int32
	var ou, ov, gH, gI, gJ, gK, gL, bo, ow, ox, oy, oz, aj, oA, oB, oC int32
	var oD, gM, oE, oF, gN, gO, gP, gQ, gR, bp, oG, oH, oI, oJ, ak, oK int32
	var oL, oM, oN, gS, oO, oP, gT, gU, gV, gW, gX, bq, oQ, oR, oS, oT int32
	var al, oU, oV, oW, oX, gY, oY, oZ, gZ, g0, g1, g2, g3, br, o0, o1 int32
	var o2, o3, am, o4, o5, o6, o7, g4, o8, o9, g5, g6, g7, g8, g9, bs int32
	var pa, pb, pc, pd, an, pe, pf, pg, ph, ha, pi, pj, hb, hc, hd, he int32
	var hf, bt, pk, pl, pm, pn, ao, po, pp, pq, pr, hg, ps, pt, hh, hi int32
	var hj, hk, hl, bu, pu, pv, pw, px, ap, py, pz, pA, pB, hm, pC, pD int32
	var hn, ho, hp, hq, hr, bv, pE, pF, pG, pH, aq, pI, pJ, pK, pL, hs int32
	var pM, pN, ht, hu, hv, hw, hx, pO, pP, hy, pQ, aE, pR, cD, hz, pS int32
	var pT, pU, hA, hB, hC, hD, pV, B, hE, h, hF, hG, i, hH, hI, pW int32
	var d, hJ, hK, pX, pY, hL, hM, cE, j, hN, bw, pZ, p0, p1, p2, K int32
	var p3, p4, p5, cF, hO, p6, p7, p8, hP, p9, qa, hQ, hR, hS, hT, bx int32
	var qb, qc, qd, qe, ar, qf, qg, qh, qi, hU, qj, qk, hV, hW, hX, hY int32
	var by, ql, qm, qn, qo, S, qp, qq, cG, hZ, qr, qs, qt, h0, qu, qv int32
	var h1, h2, h3, h4, bz, qw, qx, qy, qz, T, qA, qB, qC, qD, qE, h5 int32
	var qF, qG, h6, h7, h8, h9, bA, qH, qI, qJ, qK, as, qL, qM, qN, qO int32
	var ia, qP, qQ, ib, ic, id, ie, bB, qR, qS, qT, qU, at, qV, qW, qX int32
	var qY, ig, qZ, q0, ih, ii, ij, ik, bC, q1, q2, q3, q4, U, q5, q6 int32
	var cH, il, q7, q8, q9, im, ra, rb, in, io, ip, iq, bD, rc, rd, re int32
	var rf, au, rg, rh, ri, rj, ir, rk, rl, is, it, iu, iv, bE, rm, rn int32
	var ro, rp, V, rq, rr, rs, rt, ru, iw, rv, rw, ix, iy, iz, rx, ry int32
	var av, rz, iA, iB, iC, iD, rA, rB, rC, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, a3, iM, iN, rD, rE, rF, iO, iP, iQ, C, D, iR, iS, F, G int32
	var H, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cI, q, r, s, t int32
	var u, w, v, x, y, z, A, i3, i4, k, l, n, o, p, i5, i6 int32
	var bF, bG, bH, bI, cJ, aF, aG, aH, aI, aJ, i7, i8, bJ, bK, bL, bM int32
	var a4, a5, a6, a7, i9, ja, aK, aL, aM, jb, jc, jd, je, jf, rG, rH int32
	var rI, cK, cL, jg, jh, b, c, rJ, ji, rK, rL, cM, jj, bX, rM, jk int32
	var jl, rN, rO, rP, rQ, rR, rS, jm, cN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jw, mN, mV, m6, nh, nr, nB, nM, nW, n7, og, oq, oA, oK, oU, o4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pe, po, py, pI, pR, p3, p4, qf, qp, qA, qB, qL, qV, q5, rg, rq
	_, _ = rr, rz
	jn = m.G0
	g = jn - 256
	m.G0 = g
	jo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[17])))
	if cO == 0 {
		goto aV
	}
	if cO != l0 {
		goto aW
	}
	cN = 0
o:
	m.G0 = g + 256
	return cN
aV:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cP {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cP + 1
aX:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[17]))) = l0
	bN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[18]))) = bN
	bY = 0
	if bN != 0 {
		goto aY
	}
	b = bY
	c = 1
a:
	rJ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[17])))
	if ji == 0 {
		goto aZ
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[18])))
	if b^1|base.B2i32(rL == 0) != 0 {
		bX = ji
		goto a0
	}
	cM = m.G1
	Fn2297(m, cM+40189, c, cM+2516)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[17])))
	if jj == 0 {
		goto h
	}
	bX = jj
a0:
	rM = m.G1
	*(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[17]))) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jk {
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jl
	if jl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
h:
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[17])))
	if rS != 0 {
		goto a1
	}
	jm = -1
a2:
	cN = jm
	goto o
aW:
	jp = m.G1
	jq = m.G6
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+95203)
	a = m.M
	cN = -1
	goto o
aY:
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
a3:
	cS = m.G1
	cT = m.Env.PyImport_AddModuleRef(m, cS+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[19]))) = cT
	if cT == 0 {
		b = bY
		c = 1
		goto a
	}
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[20]))) = cV
	if cV == 0 {
		b = bY
		c = 1
		goto a
	}
	cW = 0
	bZ = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[17])))
	jt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[19])))
	ju = m.Env.PyObject_SetAttrString(m, js, bZ+79331, jt)
	a = m.M
	if !(cW <= ju) {
		b = cW
		c = 1
		goto a
	}
	jv = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if b0&-65536 == 51314688 {
		goto a4
	}
	cX = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(b0)>>(uint(cX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b1 + 40194
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1 + 50919
	cY = g + 48
	jw = m.Env.PyOS_snprintf(m, cY, int32(200), b1+70480, g+cX)
	a = m.M
	cZ = 1
	b2 = 0
	jx = m.Env.PyErr_WarnEx(m, b2, cY, cZ)
	a = m.M
	if jx < b2 {
		b = b2
		c = cZ
		goto a
	}
a4:
	c0 = 0
	jy = m.G1
	c1 = m.Env.PyTuple_New(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[21]))) = c1
	if c1 == 0 {
		b = c0
		c = 1
		goto a
	}
	c2 = 0
	c3 = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, c3+99017, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[22]))) = c4
	if c4 == 0 {
		b = c2
		c = 1
		goto a
	}
	c5 = 0
	c6 = m.G1
	c7 = m.Env.PyUnicode_FromStringAndSize(m, c6+99017, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[23]))) = c7
	if c7 == 0 {
		b = c5
		c = 1
		goto a
	}
	b3 = 0
	E = m.Env.PyBytes_FromStringAndSize(m, b3, int32(5425))
	a = m.M
	if E == b3 {
		b = b3
		c = 1
		goto a
	}
	a8 = E + 16
	c8 = 0
	c9 = c8
	b4 = c8
a5:
	jz = m.G1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+207680+b4))))
	aN = c9
	bO = jA | 65280
	aw = b4 + 1
a6:
	if bO&1 == 0 {
		goto a7
	}
	jB = m.G1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+207680+aw))))
	*(*uint8)(unsafe.Add(a, uint32(a8+aN))) = uint8(jC)
	da = 1
	bQ = aN + da
	bR = aw + da
a8:
	if 5425 <= uint32(bQ) {
		goto a9
	}
	if bO&512 == 0 {
		c9 = bQ
		b4 = bR
		goto a5
	}
	aN = bQ
	bO = int32(uint32(bO) >> 1)
	aw = bR
	goto a6
a9:
	if bR != 3897 {
		goto ba
	}
	b9 = 0
	ca = b9
	bS = b9
	cb = b9
bb:
	jG = m.G1
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG+206608+bS))))
	de = jH & 511
	df = 0
	bT = m.Env.PyUnicode_DecodeUTF8(m, a8+ca, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bT
	if bT == df {
		bU = bT
		goto p
	}
	if uint32(cb) < 28 {
		bU = bT
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bU = jI
p:
	if bU != 0 {
		goto bc
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	b = 0
	c = 1
	goto a
a7:
	db = aw + 2
	jD = m.G1
	dc = jD + 207680 + aw
	dd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	b5 = dd & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	if dd <= -1 {
		goto bd
	}
	b6 = db
	bP = a9
	b7 = b5
r:
	b8 = bP + 3
	if b8 == 0 {
		goto be
	}
	base.MemoryCopy(m, a8+aN, a8+(aN-(b7+bP))+-3, b8)
be:
	bQ = b8 + aN
	bR = b6
	goto a8
bd:
	if !(base.I32_extend8_s(a9) < 0) {
		b6 = db
		bP = a9 & 31
		b7 = a9<<2&384 + b5
		goto r
	}
	jE = m.G1
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE+207680+aw+2))))
	b6 = aw + 3
	bP = jF
	b7 = a9<<7&16256 + b5
	goto r
ba:
	rG = m.G1
	rH = m.G6
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	m.Env.PyErr_SetString(m, rI, rG+69012)
	a = m.M
	cK = 0
	cL = 1
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		b = cK
		c = cL
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		b = cK
		c = cL
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cK
	c = cL
	goto a
bf:
	cc = di
	bV = -120
bg:
	dk = m.G1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(dk+207552+bV+120))))
	dl = jK & 1023
	dm = m.Env.PyBytes_FromStringAndSize(m, a8+cc, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk+896388+bV+1356))) = dm
	if dm != 0 {
		goto bh
	}
	cd = 0
	ce = 1
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		b = cd
		c = ce
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		b = cd
		c = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cd
	c = ce
	goto a
bc:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ+896388+bS+304))) = bU
	di = ca + de
	dj = cb + 1
	if dj != 233 {
		ca = di
		bS = bS + 4
		cb = dj
		goto bb
	}
	goto bf
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	cf = 304
bj:
	cg = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+896388+cf)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		goto bk
	}
	ds = cf + 4
	if ds == 1356 {
		goto bl
	}
	cf = ds
	goto bj
bh:
	dp = bV + 4
	if dp != 0 {
		cc = cc + dl
		bV = dp
		goto bg
	}
	goto bi
bl:
	L = 0
	jO = m.G1
	dt = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[24]))) = dt
	if dt == L {
		b = L
		c = cg
		goto a
	}
	jP = m.G1
	du = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[25]))) = du
	if du == 0 {
		b = L
		c = cg
		goto a
	}
	aO = 1
	jQ = m.G1
	dv = m.Env.PyLong_FromLong(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[26]))) = dv
	if dv == 0 {
		b = L
		c = aO
		goto a
	}
	jR = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[27]))) = dw
	if dw == 0 {
		b = L
		c = aO
		goto a
	}
	jS = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[28]))) = dx
	if dx == 0 {
		b = L
		c = aO
		goto a
	}
	jT = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[29]))) = dy
	if dy == 0 {
		b = L
		c = aO
		goto a
	}
	jU = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(1000000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[30]))) = dz
	if dz == 0 {
		b = L
		c = aO
		goto a
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto f
	}
	jW = m.G10
	*(*int32)(unsafe.Add(a, uint32(g))) = jW
	dA = 1
	ba = m.Env.PyTuple_Pack(m, dA, g)
	a = m.M
	if ba == 0 {
		goto bm
	}
	dB = m.G1
	dC = Fn2277(m, 0, dB+720480, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[31]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dD {
		dF = dC
		goto bn
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE
	if dE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bo:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[31])))
	dF = jY
bn:
	if dF != 0 {
		goto t
	}
bm:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto t
	}
	b = 1
	c = dA
	goto a
bk:
	b = 0
	c = cg
	goto a
f:
	jf = 1
	b = jf
	c = jf
	goto a
t:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 != 0 {
		goto f
	}
	ch = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[31])))
	dG = Fn2277(m, j1, ch+720568, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32]))) = dG
	if dG != 0 {
		goto bp
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 != 0 {
		goto f
	}
bp:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[33])))
	if j4 == 0 {
		goto bq
	}
	ci = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[17])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[34])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	j8 = m.Env.PyObject_SetAttr(m, j5, j6, j7)
	a = m.M
	if j8 < 0 {
		goto f
	}
bq:
	cj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cj == 0 {
		goto f
	}
	j9 = m.G1
	ka = m.Env.PyDict_GetItemString(m, cj, j9+40194)
	a = m.M
	if ka != 0 {
		goto br
	}
	dH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[17])))
	kc = m.Env.PyDict_SetItemString(m, cj, dH+40194, kb)
	a = m.M
	if kc < 0 {
		goto f
	}
br:
	kd = Fn2278(m)
	a = m.M
	if kd < 0 {
		goto f
	}
	ke = Fn2279(m)
	a = m.M
	if ke < 0 {
		goto f
	}
	kf = Fn2280(m)
	a = m.M
	if kf < 0 {
		goto f
	}
	kg = Fn2281(m)
	a = m.M
	if kg < 0 {
		goto f
	}
	kh = Fn2282(m)
	a = m.M
	if kh < 0 {
		goto f
	}
	ki = Fn2283(m)
	a = m.M
	if ki < 0 {
		goto f
	}
	J = 1
	kj = Fn2284(m)
	a = m.M
	if !(0 <= kj) {
		b = J
		c = 1
		goto a
	}
	ck = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = km
	aP = Fn2285(m, g+48, 3)
	a = m.M
	if aP == 0 {
		b = J
		c = 7
		goto a
	}
	dI = 0
	dJ = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	ko = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[39])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, aP)
	a = m.M
	if dI <= kp {
		goto bs
	}
	dK = 0
	q = 7
	r = aP
	s = dI
	t = dK
	u = dK
c:
	w = q
	v = r
	x = s
	y = t
	z = u
	A = 0
e:
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		goto u
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		bF = w
		bG = y
		bH = z
		bI = A
		goto j
	}
	k = w
	l = x
	n = y
	o = z
	p = A
b:
	i5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i5 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i6
	if i6 != 0 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = k
	bG = n
	bH = o
	bI = p
j:
	cJ = 0
	if bG == cJ {
		bJ = bF
		bK = cJ
		bL = bH
		bM = bI
		goto k
	}
	aF = bF
	aG = cJ
	aH = bG
	aI = bH
	aJ = bI
i:
	i7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i7 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i8
	if i8 != 0 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	bJ = aF
	bK = aG
	bL = aI
	bM = aJ
k:
	if bL == 0 {
		aK = bJ
		aL = bK
		aM = bM
		goto l
	}
	a4 = bJ
	a5 = bK
	a6 = bL
	a7 = bM
m:
	i9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i9 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ja
	if ja != 0 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aK = a4
	aL = a5
	aM = a7
l:
	if aL == 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jb {
		goto n
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jc
	if jc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	if aM == 0 {
		b = J
		c = aK
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		b = J
		c = aK
		goto a
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		b = J
		c = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	b = J
	c = aK
	goto a
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	cl = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[40])))
	aQ = Fn2286(m, kr, cl, cl)
	a = m.M
	if aQ == 0 {
		b = J
		c = 13
		goto a
	}
	dN = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[18])))
	kt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	ku = m.Env.PyDict_SetItem(m, ks, kt, aQ)
	a = m.M
	if !(0 <= ku) {
		dO = 0
		q = 13
		r = aQ
		s = cl
		t = dO
		u = dO
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	cm = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[41])))
	aR = Fn2286(m, kw, cm, cm)
	a = m.M
	if aR == 0 {
		b = J
		c = 14
		goto a
	}
	dR = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[18])))
	ky = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[41])))
	kz = m.Env.PyDict_SetItem(m, kx, ky, aR)
	a = m.M
	if !(0 <= kz) {
		dS = 0
		q = 14
		r = aR
		s = cm
		t = dS
		u = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	cn = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[42])))
	aS = Fn2286(m, kB, cn, cn)
	a = m.M
	if aS == 0 {
		b = J
		c = 16
		goto a
	}
	dV = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[18])))
	kD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[43])))
	kE = m.Env.PyDict_SetItem(m, kC, kD, aS)
	a = m.M
	if !(0 <= kE) {
		dW = 0
		q = 16
		r = aS
		s = cn
		t = dW
		u = dW
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		goto y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	bW = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[44])))
	aT = Fn2286(m, kG, bW, bW)
	a = m.M
	if aT == 0 {
		b = J
		c = 17
		goto a
	}
	dZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[18])))
	kI = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[43])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aT)
	a = m.M
	if !(0 <= kJ) {
		d0 = 0
		q = 17
		r = aT
		s = bW
		t = d0
		u = d0
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	d3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[46])))
	ax = Fn2286(m, kL, g+48, 1)
	a = m.M
	if ax == 0 {
		b = 1
		c = 19
		goto a
	}
	d4 = 19
	kM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[45])))
	aU = Fn2287(m, ax, d5)
	a = m.M
	if aU == 0 {
		d6 = 0
		q = d4
		r = ax
		s = bW
		t = d6
		u = d6
		goto c
	}
	d7 = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[18])))
	kP = m.Env.PyDict_SetItem(m, kO, d5, aU)
	a = m.M
	if !(d7 <= kP) {
		q = d4
		r = ax
		s = aU
		t = d7
		u = 0
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	ec = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[43])))
	ay = Fn2286(m, kR, g+48, 1)
	a = m.M
	if ay == 0 {
		b = 1
		c = 20
		goto a
	}
	ed = 20
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[47])))
	aV = Fn2287(m, ay, kT)
	a = m.M
	if aV == 0 {
		i1 = ed
		i2 = ay
		goto C
	}
	ee = 0
	ef = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[18])))
	kV = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[48])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if ee <= kW {
		goto bt
	}
	q = ed
	r = ay
	s = aV
	t = ee
	u = 0
	goto c
C:
	cI = 0
	q = i1
	r = i2
	s = cI
	t = cI
	u = cI
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[48])))
	W = Fn2288(m, kY)
	a = m.M
	if W == 0 {
		b = 1
		c = 21
		goto a
	}
	kZ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[49])))
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if el == 0 {
		goto bu
	}
	k1 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, W, ek)
	a = m.M
	az = k1
bv:
	if az != 0 {
		goto bw
	}
	i1 = 21
	i2 = W
	goto C
bu:
	k2 = m.Env.PyObject_GetAttr(m, W, ek)
	a = m.M
	az = k2
	goto bv
bw:
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	eo = 0
	ep = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[18])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[49])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, az)
	a = m.M
	if eo <= k5 {
		goto bx
	}
	F = 21
	G = az
	H = eo
g:
	iT = 0
	k = F
	l = G
	n = H
	o = iT
	p = iT
	goto b
G:
	b = 1
	c = 35
	goto a
H:
	i0 = 0
	aF = iX
	aG = i0
	aH = iY
	aI = i0
	aJ = iZ
	goto i
I:
	iW = 0
	a4 = iU
	a5 = iW
	a6 = iV
	a7 = iW
	goto m
J:
	b = 1
	c = 48
	goto a
K:
	b = 1
	c = 52
	goto a
bx:
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto L
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	co = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[18])))
	k7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[50])))
	k8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[51])))
	k9 = m.Env.PyDict_SetItem(m, k6, k7, k8)
	a = m.M
	if !(0 <= k9) {
		b = 1
		c = 23
		goto a
	}
	cp = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
	lb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[52])))
	lc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[53])))
	ld = m.Env.PyDict_SetItem(m, la, lb, lc)
	a = m.M
	if !(0 <= ld) {
		b = 1
		c = 24
		goto a
	}
	cq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[18])))
	lf = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[54])))
	lg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[55])))
	lh = m.Env.PyDict_SetItem(m, le, lf, lg)
	a = m.M
	if !(0 <= lh) {
		b = 1
		c = 25
		goto a
	}
	cr = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	lj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[56])))
	lk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[57])))
	ll = m.Env.PyDict_SetItem(m, li, lj, lk)
	a = m.M
	if !(0 <= ll) {
		b = 1
		c = 26
		goto a
	}
	cs = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[18])))
	ln = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	lo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[59])))
	lp = m.Env.PyDict_SetItem(m, lm, ln, lo)
	a = m.M
	if !(0 <= lp) {
		b = 1
		c = 27
		goto a
	}
	ct = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[18])))
	lr = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[60])))
	ls = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[29])))
	lt = m.Env.PyDict_SetItem(m, lq, lr, ls)
	a = m.M
	if !(0 <= lt) {
		b = 1
		c = 28
		goto a
	}
	cu = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	lv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[61])))
	lw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[62])))
	lx = m.Env.PyDict_SetItem(m, lu, lv, lw)
	a = m.M
	if !(0 <= lx) {
		b = 1
		c = 29
		goto a
	}
	es = 31
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[49])))
	bb = Fn2288(m, lz)
	a = m.M
	if bb == 0 {
		b = 1
		c = es
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lB
	aW = Fn2289(m, bb, g+52, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
M:
	if aW == 0 {
		b = 1
		c = es
		goto a
	}
	ev = 0
	ew = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[18])))
	lD = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[64])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aW)
	a = m.M
	if !(ev <= lE) {
		F = 31
		G = aW
		H = ev
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto N
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ey
	if ey != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	ez = 32
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[49])))
	bc = Fn2288(m, lG)
	a = m.M
	if bc == 0 {
		b = 1
		c = ez
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lI
	aX = Fn2289(m, bc, g+52, -2147483647)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eA {
		goto O
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eB
	if eB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
O:
	if aX == 0 {
		b = 1
		c = ez
		goto a
	}
	eC = 0
	eD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[18])))
	lK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[66])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, aX)
	a = m.M
	if !(eC <= lL) {
		F = 32
		G = aX
		H = eC
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[40])))
	X = Fn2288(m, lN)
	a = m.M
	if X == 0 {
		goto G
	}
	lO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[67])))
	lP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if eH == 0 {
		goto by
	}
	lQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, X, eG)
	a = m.M
	I = lQ
bz:
	if I != 0 {
		goto bA
	}
	iX = 35
	iY = X
	iZ = 0
	goto H
by:
	lR = m.Env.PyObject_GetAttr(m, X, eG)
	a = m.M
	I = lR
	goto bz
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[40])))
	Y = Fn2288(m, lT)
	a = m.M
	if Y == 0 {
		iU = 43
		iV = I
		goto I
	}
	lU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[68])))
	lV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eL == 0 {
		goto bB
	}
	lW = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, Y, eK)
	a = m.M
	N = lW
bC:
	if N != 0 {
		goto bD
	}
	eM = 0
	aF = 43
	aG = eM
	aH = Y
	aI = I
	aJ = eM
	goto i
bB:
	lX = m.Env.PyObject_GetAttr(m, Y, eK)
	a = m.M
	N = lX
	goto bC
bD:
	eN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eN {
		goto R
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eO
	if eO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[40])))
	Z = Fn2288(m, lZ)
	a = m.M
	if Z == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = 0
		goto m
	}
	l1 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[69])))
	l2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if eQ == 0 {
		goto bE
	}
	l3 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	aA = l3
bF:
	if aA != 0 {
		goto bG
	}
	aF = 43
	aG = N
	aH = Z
	aI = I
	aJ = 0
	goto i
bE:
	l4 = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	aA = l4
	goto bF
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	bd = Fn2290(m, N, aA)
	a = m.M
	if bd == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = aA
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto T
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bd
	aY = Fn2289(m, I, g+52, -2147483646)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eY
	if eY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
V:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if aY == 0 {
		goto G
	}
	e1 = 0
	e2 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[18])))
	l8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[71])))
	l9 = m.Env.PyDict_SetItem(m, l7, l8, aY)
	a = m.M
	if !(e1 <= l9) {
		F = 35
		G = aY
		H = e1
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[40])))
	aa = Fn2288(m, mb)
	a = m.M
	if aa == 0 {
		goto J
	}
	mc = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[67])))
	md = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if e6 == 0 {
		goto bH
	}
	me = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, aa, e5)
	a = m.M
	aZ = me
bI:
	if aZ != 0 {
		goto bJ
	}
	iX = 48
	iY = aa
	iZ = 0
	goto H
bH:
	mf = m.Env.PyObject_GetAttr(m, aa, e5)
	a = m.M
	aZ = mf
	goto bI
bJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = mh
	a0 = Fn2289(m, aZ, g+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto Z
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Z:
	if a0 == 0 {
		goto J
	}
	fb = 0
	fc = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[18])))
	mj = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[73])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, a0)
	a = m.M
	if !(fb <= mk) {
		F = 48
		G = a0
		H = fb
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aa:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[40])))
	ab = Fn2288(m, mm)
	a = m.M
	if ab == 0 {
		goto K
	}
	mn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[67])))
	mo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if fg == 0 {
		goto bK
	}
	mp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, ab, ff)
	a = m.M
	a1 = mp
bL:
	if a1 != 0 {
		goto bM
	}
	iU = 52
	iV = ab
	goto I
bK:
	mq = m.Env.PyObject_GetAttr(m, ab, ff)
	a = m.M
	a1 = mq
	goto bL
bM:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ms
	a2 = Fn2289(m, a1, g+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto ac
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	if a2 == 0 {
		goto K
	}
	cv = 0
	fl = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[18])))
	mu = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[75])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, a2)
	a = m.M
	if !(cv <= mv) {
		F = 52
		G = a2
		H = cv
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ad:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[43])))
	ac = Fn2288(m, mx)
	a = m.M
	if ac == 0 {
		b = 1
		c = 56
		goto a
	}
	my = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[76])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if fp == 0 {
		goto bN
	}
	mA = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ac, fo)
	a = m.M
	O = mA
bO:
	if O == 0 {
		iR = ac
		iS = cv
		goto ae
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	mC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[77])))
	mD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if ft == 0 {
		goto bP
	}
	mE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, O, fs)
	a = m.M
	aB = mE
bQ:
	if aB != 0 {
		goto bR
	}
	cw = 0
	aF = 56
	aG = cw
	aH = O
	aI = cw
	aJ = cw
	goto i
bN:
	mB = m.Env.PyObject_GetAttr(m, ac, fo)
	a = m.M
	O = mB
	goto bO
ae:
	F = 56
	G = iR
	H = iS
	goto g
bP:
	mF = m.Env.PyObject_GetAttr(m, O, fs)
	a = m.M
	aB = mF
	goto bQ
bR:
	fu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	fw = 0
	fx = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[18])))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[77])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, aB)
	a = m.M
	if mI < fw {
		iR = aB
		iS = fw
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	be = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	mK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	mL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[18])))
	mM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	aC = Fn2291(m, be+720048, mJ, mK, mL, mM)
	a = m.M
	if aC == 0 {
		b = 1
		c = 59
		goto a
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	fA = 0
	fB = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[18])))
	mP = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[37])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, aC)
	a = m.M
	if !(fA <= mQ) {
		F = 59
		G = aC
		H = fA
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto ai
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	bf = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[38])))
	mS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[78])))
	mT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[18])))
	mU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[80])))
	ad = Fn2291(m, bf+720064, mR, mS, mT, mU)
	a = m.M
	if ad == 0 {
		b = 1
		c = 159
		goto a
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	mW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cx
	fE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fE + 1
bS:
	fF = 0
	fG = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[18])))
	mY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[38])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ad)
	a = m.M
	if !(fF <= mZ) {
		F = 159
		G = ad
		H = fF
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fH {
		goto aj
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	fJ = 0
	cy = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[21])))
	fK = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[36])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	f = Fn2292(m, fJ, m0, fK, fK, m1)
	a = m.M
	if f == 0 {
		b = 1
		c = 184
		goto a
	}
	fL = 185
	bg = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[78])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[18])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	P = Fn2291(m, bg+720080, m2, m3, m4, m5)
	a = m.M
	if P == 0 {
		F = fL
		G = f
		H = fJ
		goto g
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	m7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = cz
	fM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fM + 1
bT:
	m8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m9 = m.G23
	na = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[85])))
	if m8 != m9 {
		goto bU
	}
	nb = m.Env.PyDict_SetItem(m, f, fN, P)
	a = m.M
	fO = nb
bV:
	fP = 0
	if fP <= fO {
		goto bW
	}
	k = fL
	l = f
	n = P
	o = fP
	p = 0
	goto b
bU:
	nc = m.Env.PyObject_SetItem(m, f, fN, P)
	a = m.M
	fO = nc
	goto bV
bW:
	fQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fQ {
		goto ak
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fR
	if fR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	fS = 232
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[86])))
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[78])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[18])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[87])))
	ae = Fn2291(m, bh+720096, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		C = fS
		D = f
		goto d
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G23
	nk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[88])))
	if ni != nj {
		goto bX
	}
	nl = m.Env.PyDict_SetItem(m, f, fT, ae)
	a = m.M
	fU = nl
bY:
	fV = 0
	if fV <= fU {
		goto bZ
	}
	k = fS
	l = f
	n = ae
	o = fV
	p = 0
	goto b
d:
	F = C
	G = D
	H = 0
	goto g
bX:
	nm = m.Env.PyObject_SetItem(m, f, fT, ae)
	a = m.M
	fU = nm
	goto bY
bZ:
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	fY = 264
	bi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89])))
	no = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[78])))
	np = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[18])))
	nq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[90])))
	af = Fn2291(m, bi+720112, nn, no, np, nq)
	a = m.M
	if af == 0 {
		C = fY
		D = f
		goto d
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nt = m.G23
	nu = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[91])))
	if ns != nt {
		goto b0
	}
	nv = m.Env.PyDict_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nv
b1:
	f1 = 0
	if f1 <= f0 {
		goto b2
	}
	k = fY
	l = f
	n = af
	o = f1
	p = 0
	goto b
b0:
	nw = m.Env.PyObject_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nw
	goto b1
b2:
	f2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f2 {
		goto am
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f3
	if f3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	f4 = 270
	bj = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[92])))
	ny = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[78])))
	nz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[18])))
	nA = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[93])))
	Q = Fn2291(m, bj+720128, nx, ny, nz, nA)
	a = m.M
	if Q == 0 {
		C = f4
		D = f
		goto d
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cA
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = f5 + 1
b3:
	nD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nE = m.G23
	nF = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[95])))
	if nD != nE {
		goto b4
	}
	nG = m.Env.PyDict_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nG
b5:
	f8 = 0
	if f8 <= f7 {
		goto b6
	}
	k = f4
	l = f
	n = Q
	o = f8
	p = 0
	goto b
b4:
	nH = m.Env.PyObject_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nH
	goto b5
b6:
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f9 {
		goto an
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ga
	if ga != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	gb = 313
	bk = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[96])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[78])))
	nK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[18])))
	nL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[97])))
	ag = Fn2291(m, bk+720144, nI, nJ, nK, nL)
	a = m.M
	if ag == 0 {
		C = gb
		D = f
		goto d
	}
	nM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nO = m.G23
	nP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[98])))
	if nN != nO {
		goto b7
	}
	nQ = m.Env.PyDict_SetItem(m, f, gc, ag)
	a = m.M
	gd = nQ
b8:
	ge = 0
	if ge <= gd {
		goto b9
	}
	k = gb
	l = f
	n = ag
	o = ge
	p = 0
	goto b
b7:
	nR = m.Env.PyObject_SetItem(m, f, gc, ag)
	a = m.M
	gd = nR
	goto b8
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	gh = 318
	bl = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
	nT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[78])))
	nU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18])))
	nV = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[100])))
	R = Fn2291(m, bl+720160, nS, nT, nU, nV)
	a = m.M
	if R == 0 {
		C = gh
		D = f
		goto d
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nX = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cB
	gi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gi {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gi + 1
ca:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nZ = m.G23
	n0 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[102])))
	if nY != nZ {
		goto cb
	}
	n1 = m.Env.PyDict_SetItem(m, f, gj, R)
	a = m.M
	gk = n1
cc:
	gl = 0
	if gl <= gk {
		goto cd
	}
	k = gh
	l = f
	n = R
	o = gl
	p = 0
	goto b
cb:
	n2 = m.Env.PyObject_SetItem(m, f, gj, R)
	a = m.M
	gk = n2
	goto cc
cd:
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gm {
		goto ap
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gn
	if gn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	gp = 398
	bm = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[103])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[78])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[104])))
	ah = Fn2291(m, bm+720176, n3, n4, n5, n6)
	a = m.M
	if ah == 0 {
		C = gp
		D = f
		goto d
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n9 = m.G23
	oa = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[105])))
	if n8 != n9 {
		goto ce
	}
	ob = m.Env.PyDict_SetItem(m, f, gq, ah)
	a = m.M
	gr = ob
cf:
	gs = 0
	if gs <= gr {
		goto cg
	}
	k = gp
	l = f
	n = ah
	o = gs
	p = 0
	goto b
ce:
	oc = m.Env.PyObject_SetItem(m, f, gq, ah)
	a = m.M
	gr = oc
	goto cf
cg:
	gt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	gv = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[21])))
	oe = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[36])))
	gw = 184
	of = m.G10
	aD = Fn2293(m, of, oe, od, f)
	a = m.M
	if aD == 0 {
		C = gw
		D = f
		goto d
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	gx = 0
	gy = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[18])))
	oi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[36])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, aD)
	a = m.M
	if !(gx <= oj) {
		k = gw
		l = f
		n = aD
		o = gx
		p = 0
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		goto as
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gD = 0
	cC = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[21])))
	gE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[106])))
	ol = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[78])))
	e = Fn2292(m, gD, ok, gE, gE, ol)
	a = m.M
	if e == 0 {
		b = 1
		c = 417
		goto a
	}
	gF = 418
	bn = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
	on = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[78])))
	oo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	op = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[108])))
	ai = Fn2291(m, bn+720192, om, on, oo, op)
	a = m.M
	if ai == 0 {
		F = gF
		G = e
		H = gD
		goto g
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(e)+4))
	os = m.G23
	ot = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[85])))
	if or != os {
		goto ch
	}
	ou = m.Env.PyDict_SetItem(m, e, gG, ai)
	a = m.M
	gH = ou
ci:
	gI = 0
	if gI <= gH {
		goto cj
	}
	k = gF
	l = e
	n = ai
	o = gI
	p = 0
	goto b
ch:
	ov = m.Env.PyObject_SetItem(m, e, gG, ai)
	a = m.M
	gH = ov
	goto ci
cj:
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto at
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	gL = 426
	bo = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[109])))
	ox = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	oy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[18])))
	oz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[110])))
	aj = Fn2291(m, bo+720208, ow, ox, oy, oz)
	a = m.M
	if aj == 0 {
		C = gL
		D = e
		goto d
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oC = m.G23
	oD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[111])))
	if oB != oC {
		goto ck
	}
	oE = m.Env.PyDict_SetItem(m, e, gM, aj)
	a = m.M
	gN = oE
cl:
	gO = 0
	if gO <= gN {
		goto cm
	}
	k = gL
	l = e
	n = aj
	o = gO
	p = 0
	goto b
ck:
	oF = m.Env.PyObject_SetItem(m, e, gM, aj)
	a = m.M
	gN = oF
	goto cl
cm:
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto au
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	gR = 430
	bp = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[112])))
	oH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[78])))
	oI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	ak = Fn2291(m, bp+720224, oG, oH, oI, oJ)
	a = m.M
	if ak == 0 {
		C = gR
		D = e
		goto d
	}
	oK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oM = m.G23
	oN = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[88])))
	if oL != oM {
		goto cn
	}
	oO = m.Env.PyDict_SetItem(m, e, gS, ak)
	a = m.M
	gT = oO
co:
	gU = 0
	if gU <= gT {
		goto cp
	}
	k = gR
	l = e
	n = ak
	o = gU
	p = 0
	goto b
cn:
	oP = m.Env.PyObject_SetItem(m, e, gS, ak)
	a = m.M
	gT = oP
	goto co
cp:
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto av
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	gX = 433
	bq = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	oR = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[78])))
	oS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[18])))
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[115])))
	al = Fn2291(m, bq+720240, oQ, oR, oS, oT)
	a = m.M
	if al == 0 {
		C = gX
		D = e
		goto d
	}
	oU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oW = m.G23
	oX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[116])))
	if oV != oW {
		goto cq
	}
	oY = m.Env.PyDict_SetItem(m, e, gY, al)
	a = m.M
	gZ = oY
cr:
	g0 = 0
	if g0 <= gZ {
		goto cs
	}
	k = gX
	l = e
	n = al
	o = g0
	p = 0
	goto b
cq:
	oZ = m.Env.PyObject_SetItem(m, e, gY, al)
	a = m.M
	gZ = oZ
	goto cr
cs:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g1 {
		goto aw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g2
	if g2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	g3 = 444
	br = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	o1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78])))
	o2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	o3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[118])))
	am = Fn2291(m, br+720256, o0, o1, o2, o3)
	a = m.M
	if am == 0 {
		C = g3
		D = e
		goto d
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o6 = m.G23
	o7 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[119])))
	if o5 != o6 {
		goto ct
	}
	o8 = m.Env.PyDict_SetItem(m, e, g4, am)
	a = m.M
	g5 = o8
cu:
	g6 = 0
	if g6 <= g5 {
		goto cv
	}
	k = g3
	l = e
	n = am
	o = g6
	p = 0
	goto b
ct:
	o9 = m.Env.PyObject_SetItem(m, e, g4, am)
	a = m.M
	g5 = o9
	goto cu
cv:
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto ax
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	g9 = 447
	bs = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[18])))
	pd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[121])))
	an = Fn2291(m, bs+720272, pa, pb, pc, pd)
	a = m.M
	if an == 0 {
		C = g9
		D = e
		goto d
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pg = m.G23
	ph = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[122])))
	if pf != pg {
		goto cw
	}
	pi = m.Env.PyDict_SetItem(m, e, ha, an)
	a = m.M
	hb = pi
cx:
	hc = 0
	if hc <= hb {
		goto cy
	}
	k = g9
	l = e
	n = an
	o = hc
	p = 0
	goto b
cw:
	pj = m.Env.PyObject_SetItem(m, e, ha, an)
	a = m.M
	hb = pj
	goto cx
cy:
	hd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	hf = 484
	bt = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[123])))
	pl = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[78])))
	pm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[18])))
	pn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[124])))
	ao = Fn2291(m, bt+720288, pk, pl, pm, pn)
	a = m.M
	if ao == 0 {
		C = hf
		D = e
		goto d
	}
	po = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pq = m.G23
	pr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[125])))
	if pp != pq {
		goto cz
	}
	ps = m.Env.PyDict_SetItem(m, e, hg, ao)
	a = m.M
	hh = ps
cA:
	hi = 0
	if hi <= hh {
		goto cB
	}
	k = hf
	l = e
	n = ao
	o = hi
	p = 0
	goto b
cz:
	pt = m.Env.PyObject_SetItem(m, e, hg, ao)
	a = m.M
	hh = pt
	goto cA
cB:
	hj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	hl = 490
	bu = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[126])))
	pv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[78])))
	pw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[18])))
	px = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[127])))
	ap = Fn2291(m, bu+720304, pu, pv, pw, px)
	a = m.M
	if ap == 0 {
		C = hl
		D = e
		goto d
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pA = m.G23
	pB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[128])))
	if pz != pA {
		goto cC
	}
	pC = m.Env.PyDict_SetItem(m, e, hm, ap)
	a = m.M
	hn = pC
cD:
	ho = 0
	if ho <= hn {
		goto cE
	}
	k = hl
	l = e
	n = ap
	o = ho
	p = 0
	goto b
cC:
	pD = m.Env.PyObject_SetItem(m, e, hm, ap)
	a = m.M
	hn = pD
	goto cD
cE:
	hp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hp {
		goto aA
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hq
	if hq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	hr = 512
	bv = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[129])))
	pF = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[78])))
	pG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
	pH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130])))
	aq = Fn2291(m, bv+720320, pE, pF, pG, pH)
	a = m.M
	if aq == 0 {
		C = hr
		D = e
		goto d
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pK = m.G23
	pL = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[131])))
	if pJ != pK {
		goto cF
	}
	pM = m.Env.PyDict_SetItem(m, e, hs, aq)
	a = m.M
	ht = pM
cG:
	hu = 0
	if hu <= ht {
		goto cH
	}
	k = hr
	l = e
	n = aq
	o = hu
	p = 0
	goto b
cF:
	pN = m.Env.PyObject_SetItem(m, e, hs, aq)
	a = m.M
	ht = pN
	goto cG
cH:
	hv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	hx = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[21])))
	pP = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[106])))
	hy = 417
	pQ = m.G10
	aE = Fn2293(m, pQ, pP, pO, e)
	a = m.M
	if aE == 0 {
		C = hy
		D = e
		goto d
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	cD = 0
	hz = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[18])))
	pT = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[106])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, aE)
	a = m.M
	if !(cD <= pU) {
		k = hy
		l = e
		n = aE
		o = cD
		p = 0
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aC:
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hC {
		goto aD
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hD
	if hD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	pV = m.G22
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = pV
	B = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if B == 0 {
		b = 1
		c = 545
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hE + 1
cI:
	h = Fn2294(m, B)
	a = m.M
	if h == 0 {
		k = 545
		l = B
		n = B
		o = cD
		p = 0
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hF {
		goto aE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hG
	if hG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	i = Fn2295(m, h)
	a = m.M
	if i != 0 {
		goto cJ
	}
	hJ = 0
cK:
	w = 545
	v = h
	x = B
	y = hJ
	z = 0
	A = 0
	goto e
cL:
	if h == B {
		goto aF
	}
	hK = 0
	pX = m.G1
	pY = m.Env.PyDict_SetItemString(m, d, pX+79663, B)
	a = m.M
	if hK <= pY {
		goto aF
	}
	w = 545
	v = h
	x = B
	y = i
	z = d
	A = hK
	goto e
cJ:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[132])))
	pW = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[78])))
	d = Fn2292(m, i, h, hI, hI, pW)
	a = m.M
	if d != 0 {
		goto cL
	}
	hJ = i
	goto cK
aF:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	cE = 0
	j = m.Env.PyList_New(m, cE)
	a = m.M
	if j == 0 {
		w = 545
		v = h
		x = 0
		y = i
		z = d
		A = cE
		goto e
	}
	hN = 547
	bw = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[133])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[78])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[18])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[134])))
	K = Fn2291(m, bw+720336, pZ, p0, p1, p2)
	a = m.M
	if K == 0 {
		w = hN
		v = h
		x = j
		y = i
		z = d
		A = cE
		goto e
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	p4 = m.Env.PyList_Append(m, j, K)
	a = m.M
	p5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cF
	hO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hO + 1
cM:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p7 = m.G23
	p8 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[85])))
	if p6 != p7 {
		goto cN
	}
	p9 = m.Env.PyDict_SetItem(m, d, hP, K)
	a = m.M
	hQ = p9
cO:
	if 0 <= hQ {
		goto cP
	}
	w = hN
	v = h
	x = j
	y = i
	z = d
	A = K
	goto e
cN:
	qa = m.Env.PyObject_SetItem(m, d, hP, K)
	a = m.M
	hQ = qa
	goto cO
cP:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	hT = 551
	bx = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[136])))
	qc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[78])))
	qd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	qe = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[137])))
	ar = Fn2291(m, bx+720352, qb, qc, qd, qe)
	a = m.M
	if ar == 0 {
		q = hT
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qh = m.G23
	qi = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[138])))
	if qg != qh {
		goto cQ
	}
	qj = m.Env.PyDict_SetItem(m, d, hU, ar)
	a = m.M
	hV = qj
cR:
	if hV < 0 {
		w = hT
		v = h
		x = j
		y = i
		z = d
		A = ar
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	hY = 554
	by = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[139])))
	qm = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[78])))
	qn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[18])))
	qo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[140])))
	S = Fn2291(m, by+720368, ql, qm, qn, qo)
	a = m.M
	if S == 0 {
		q = hY
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	qq = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cG
	hZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hZ + 1
cS:
	qr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qs = m.G23
	qt = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[141])))
	if qr != qs {
		goto cT
	}
	qu = m.Env.PyDict_SetItem(m, d, h0, S)
	a = m.M
	h1 = qu
cU:
	if h1 < 0 {
		w = hY
		v = h
		x = j
		y = i
		z = d
		A = S
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	h4 = 559
	bz = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[142])))
	qx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[78])))
	qy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[18])))
	qz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[143])))
	T = Fn2291(m, bz+720384, qw, qx, qy, qz)
	a = m.M
	if T == 0 {
		q = h4
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	qB = m.Env.PyList_Append(m, j, T)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qD = m.G23
	qE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[144])))
	if qC != qD {
		goto cV
	}
	qF = m.Env.PyDict_SetItem(m, d, h5, T)
	a = m.M
	h6 = qF
cW:
	if h6 < 0 {
		w = h4
		v = h
		x = j
		y = i
		z = d
		A = T
		goto e
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	h9 = 564
	bA = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[145])))
	qI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[78])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	qK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[146])))
	as = Fn2291(m, bA+720400, qH, qI, qJ, qK)
	a = m.M
	if as == 0 {
		q = h9
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G23
	qO = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[147])))
	if qM != qN {
		goto cX
	}
	qP = m.Env.PyDict_SetItem(m, d, ia, as)
	a = m.M
	ib = qP
cY:
	if ib < 0 {
		w = h9
		v = h
		x = j
		y = i
		z = d
		A = as
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ic {
		goto aL
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = id
	if id != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	ie = 568
	bB = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[148])))
	qS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	qT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[18])))
	qU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[149])))
	at = Fn2291(m, bB+720416, qR, qS, qT, qU)
	a = m.M
	if at == 0 {
		q = ie
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qX = m.G23
	qY = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[88])))
	if qW != qX {
		goto cZ
	}
	qZ = m.Env.PyDict_SetItem(m, d, ig, at)
	a = m.M
	ih = qZ
c0:
	if ih < 0 {
		w = ie
		v = h
		x = j
		y = i
		z = d
		A = at
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ii {
		goto aM
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ij
	if ij != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	ik = 572
	bC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[150])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[78])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[18])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[151])))
	U = Fn2291(m, bC+720432, q1, q2, q3, q4)
	a = m.M
	if U == 0 {
		q = ik
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	q6 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = cH
	il = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = il + 1
c1:
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G23
	q9 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[153])))
	if q7 != q8 {
		goto c2
	}
	ra = m.Env.PyDict_SetItem(m, d, im, U)
	a = m.M
	in = ra
c3:
	if in < 0 {
		w = ik
		v = h
		x = j
		y = i
		z = d
		A = U
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < io {
		goto aN
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ip
	if ip != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	iq = 578
	bD = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[154])))
	rd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[78])))
	re = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	rf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[155])))
	au = Fn2291(m, bD+720448, rc, rd, re, rf)
	a = m.M
	if au == 0 {
		q = iq
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G23
	rj = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[156])))
	if rh != ri {
		goto c4
	}
	rk = m.Env.PyDict_SetItem(m, d, ir, au)
	a = m.M
	is = rk
c5:
	if is < 0 {
		w = iq
		v = h
		x = j
		y = i
		z = d
		A = au
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < it {
		goto aO
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iu
	if iu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	iv = 581
	bE = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[157])))
	rn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[78])))
	ro = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	rp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[158])))
	V = Fn2291(m, bE+720464, rm, rn, ro, rp)
	a = m.M
	if V == 0 {
		q = iv
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	rr = m.Env.PyList_Append(m, j, V)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rt = m.G23
	ru = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[159])))
	if rs != rt {
		goto c6
	}
	rv = m.Env.PyDict_SetItem(m, d, iw, V)
	a = m.M
	ix = rv
c7:
	if ix < 0 {
		w = iv
		v = h
		x = j
		y = i
		z = d
		A = V
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iy {
		goto aP
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iz
	if iz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[132])))
	av = Fn2293(m, i, ry, h, d)
	a = m.M
	if av != 0 {
		goto c8
	}
	w = 545
	v = h
	x = j
	y = i
	z = d
	A = 0
	goto e
cQ:
	qk = m.Env.PyObject_SetItem(m, d, hU, ar)
	a = m.M
	hV = qk
	goto cR
cT:
	qv = m.Env.PyObject_SetItem(m, d, h0, S)
	a = m.M
	h1 = qv
	goto cU
cV:
	qG = m.Env.PyObject_SetItem(m, d, h5, T)
	a = m.M
	h6 = qG
	goto cW
cX:
	qQ = m.Env.PyObject_SetItem(m, d, ia, as)
	a = m.M
	ib = qQ
	goto cY
cZ:
	q0 = m.Env.PyObject_SetItem(m, d, ig, at)
	a = m.M
	ih = q0
	goto c0
c2:
	rb = m.Env.PyObject_SetItem(m, d, im, U)
	a = m.M
	in = rb
	goto c3
c4:
	rl = m.Env.PyObject_SetItem(m, d, ir, au)
	a = m.M
	is = rl
	goto c5
c6:
	rw = m.Env.PyObject_SetItem(m, d, iw, V)
	a = m.M
	ix = rw
	goto c7
c8:
	rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Fn2296(m, j, av)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iA {
		goto aQ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iB
	if iB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	iC = 0
	iD = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[18])))
	rB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[132])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, av)
	a = m.M
	if !(iC <= rC) {
		w = 545
		v = h
		x = iC
		y = i
		z = d
		A = av
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iE {
		goto aR
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iF
	if iF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto aS
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if iH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	iI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iI {
		goto aT
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iJ
	if iJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iK {
		goto aU
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iL
	if iL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	iM = 0
	iN = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[18])))
	rE = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[160])))
	rF = m.Env.PyDict_SetItem(m, rD, rE, a3)
	a = m.M
	if !(iM <= rF) {
		iO = 0
		q = 1
		r = a3
		s = iM
		t = iO
		u = iO
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iP {
		goto h
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	if iQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aZ:
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN != 0 {
		goto h
	}
	rO = m.G1
	rP = m.G3
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	m.Env.PyErr_SetString(m, rQ, rO+40189)
	a = m.M
	goto h
a1:
	jm = 0
	goto a2
}
func Fn6031(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, jO, b, jP, c5, jQ, jR, jS, c6, c7, bT, af, c8, c9, da, db int32
	var dc, dd, ck, jT, jU, jV, jW, cl, de, cm, df, jX, cn, jY, co, cp int32
	var jZ, dg, cq, dh, di, cr, dj, dk, cs, t, bl, dl, dm, ct, j0, j1 int32
	var aS, bU, ay, j2, j3, dn, do, j4, dp, dq, cu, bm, j5, j6, cv, bV int32
	var cw, cx, bW, bX, cy, bY, cz, cA, j7, j8, dr, ds, bZ, j9, b0, dt int32
	var du, ka, dv, dw, kb, b1, dx, kc, dy, dz, kd, dA, ke, dB, dC, dD int32
	var cB, dE, kf, kg, kh, dF, ki, dG, dH, kj, bn, bo, dI, dJ, dK, dL int32
	var dM, kk, dN, kl, km, kn, dO, bp, dP, dQ, dR, dS, ko, kp, dT, kq int32
	var dU, kr, ks, kt, dV, cC, ku, kv, kw, kx, cD, ky, kz, dW, dX, kA int32
	var kB, N, cE, dY, kC, dZ, kD, d0, kE, b2, kF, kG, az, d1, d2, kH int32
	var kI, kJ, d3, d4, b3, kK, kL, kM, kN, o, cF, d5, d6, aT, d7, aU int32
	var kO, kP, kQ, d8, d9, aV, kR, kS, kT, ea, eb, aW, kU, kV, kW, ec int32
	var ed, ee, ef, eg, kX, eh, kY, ag, ei, kZ, ej, aX, k0, k1, k2, ek int32
	var el, em, en, eo, k3, ep, k4, ah, eq, k5, er, aY, k6, k7, k8, es int32
	var et, eu, ev, ew, k9, ex, la, ai, ey, lb, ez, aZ, lc, ld, le, eA int32
	var eB, eC, eD, eE, lf, eF, lg, aj, eG, lh, eH, a0, li, lj, lk, eI int32
	var eJ, eK, eL, eM, ll, eN, lm, ak, eO, ln, eP, a1, lo, lp, lq, eQ int32
	var eR, eS, eT, eU, lr, eV, ls, al, eW, lt, eX, a2, lu, lv, lw, eY int32
	var eZ, e0, e1, e2, lx, e3, ly, am, e4, lz, e5, a3, lA, lB, lC, e6 int32
	var e7, e8, e9, fa, lD, fb, lE, an, fc, lF, fd, a4, lG, lH, lI, fe int32
	var ff, fg, fh, fi, lJ, fj, lK, ao, fk, lL, fl, a5, lM, lN, lO, fm int32
	var fn, fo, fp, fq, lP, cG, lQ, ap, fr, lR, fs, a6, lS, lT, lU, ft int32
	var fu, fv, fw, lV, lW, a7, fx, l, fy, fz, fA, O, fB, fC, k, fD int32
	var fE, fF, lX, I, lY, lZ, fG, fH, aq, p, l1, l2, l3, l4, y, fI int32
	var l5, l6, l7, fJ, l8, l9, ma, fK, mb, mc, md, bq, me, mf, mg, mh int32
	var J, mi, fL, fM, fN, fO, fP, fQ, mj, mk, ml, fR, mm, mn, fS, cH int32
	var fT, fU, mo, mp, aA, mq, fV, fW, mr, ms, mt, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, mu, mv, a8, br, n, f5, f6, f7, P, b4, cI, f8, f9 int32
	var aB, cJ, ga, gb, mw, u, gc, mx, my, gd, ge, z, gf, cK, gg, mz int32
	var mA, mB, gh, gi, mC, mD, mE, mF, mG, mH, gj, mI, mJ, gk, gl, gm int32
	var gn, q, cL, a9, mK, mL, mM, mN, A, gp, gq, mO, mP, mQ, gr, gs int32
	var mR, mS, mT, gt, mU, mV, mW, bs, mX, mY, mZ, m0, K, m1, gu, gv int32
	var gw, gx, gy, gz, m2, m3, m4, gA, m5, m6, gB, gC, gD, gE, m7, m8 int32
	var aC, m9, gF, gG, na, nb, nc, gH, gI, gJ, gK, gL, gM, gN, gO, bt int32
	var bu, nd, ne, ar, nf, ng, aD, nh, ni, as, nj, gP, nk, gQ, nl, nm int32
	var ba, gR, gS, gT, nn, no, bb, gU, gV, cM, aE, gW, gX, gY, gZ, g0 int32
	var g1, g2, bv, g3, g4, np, nq, nr, g5, g6, g7, g8, g9, b5, ns, nt int32
	var nu, ha, bw, bx, by, bz, aF, nv, nw, nx, b6, ny, nz, nA, nB, hb int32
	var nC, nD, nE, nF, cN, nG, nH, nI, nJ, nK, bA, bB, nL, nM, at, nN int32
	var nO, aG, nP, nQ, au, nR, hc, nS, hd, nT, nU, bc, he, hf, hg, nV int32
	var nW, bd, hh, hi, hj, cO, aH, hk, hl, hm, hn, ho, hp, hq, bC, hr int32
	var hs, nX, nY, nZ, ht, hu, hv, hw, hx, b7, n0, n1, n2, bD, bE, bF int32
	var bG, aI, n3, n4, n5, b8, n6, n7, n8, n9, hy, oa, ob, oc, od, hz int32
	var oe, of, og, oh, oi, oj, ok, be, cP, r, hA, cQ, hB, hC, hD, Q int32
	var cR, hE, hF, aJ, hG, cS, hH, ol, om, i, hI, on, oo, hJ, hK, R int32
	var bH, hL, hM, hN, op, oq, or, cT, hO, os, ot, ou, bI, ov, ow, ox int32
	var oy, S, oz, bJ, oA, oB, oC, hP, oD, oE, hQ, b9, hR, hS, oF, oG int32
	var aK, oH, ca, oI, oJ, aL, oK, oL, bf, cU, cV, oM, oN, aM, hT, bK int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, bg, h2, h3, h4, h5, oO, oP, oQ int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, oR, oS, bh, ii, s int32
	var ij, ik, il, j, im, in, aN, cb, cW, io, oT, oU, L, ip, oV, oW int32
	var iq, ir, T, bL, is, it, oX, oY, oZ, cX, iu, o0, o1, o2, bM, o3 int32
	var o4, o5, o6, U, o7, bN, o8, o9, pa, iv, pb, pc, iw, bO, ix, iy int32
	var pd, pe, aO, pf, cc, pg, ph, aP, pi, pj, bi, cd, cY, pk, pl, aQ int32
	var iz, bP, iA, iB, iC, iD, iE, iF, iG, bj, iH, iI, iJ, iK, pm, pn int32
	var po, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, bk, iV, iW, pp, pq int32
	var pr, iX, iY, ce, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, d int32
	var c, e, ja, jb, jc, f, g, h, jd, v, w, x, V, W, X, Y int32
	var Z, aa, ab, ac, ad, cZ, je, jf, c0, aR, jg, jh, ji, jj, jk, c1 int32
	var jl, jm, jn, ps, pt, pu, c2, jo, jp, jq, bQ, B, C, jr, js, jt int32
	var ju, D, E, F, G, H, cf, jv, jw, av, bR, aw, ax, bS, cg, jx int32
	var jy, ch, jz, jA, ci, jB, jC, jD, jE, jF, jG, jH, jI, pv, jJ, pw int32
	var px, c3, jK, cj, py, jL, jM, pz, pA, pB, pC, pD, pE, jN, c4 int32
	_, _, _, _, _, _, _, _, _ = jX, mi, mq, m1, m9, oz, oH, o7, pf
	ae = 0
	jO = m.G0
	b = jO - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	jP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[161])))
	if c5 == ae {
		goto bp
	}
	if c5 == l0 {
		c4 = ae
		goto A
	}
	jQ = m.G1
	jR = m.G6
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	m.Env.PyErr_SetString(m, jS, jQ+93968)
	a = m.M
	c4 = -1
A:
	m.G0 = b + 288
	return c4
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6 + 1
bq:
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[161]))) = l0
	bT = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[162]))) = bT
	af = 1
	if bT == 0 {
		bQ = af
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c8 + 1
br:
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[163]))) = da
	if da == 0 {
		bQ = af
		goto j
	}
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[164]))) = dc
	if dc == 0 {
		bQ = af
		goto j
	}
	dd = 0
	ck = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[161])))
	jU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[163])))
	jV = m.Env.PyObject_SetAttrString(m, jT, ck+79331, jU)
	a = m.M
	if jV < dd {
		B = dd
		C = af
		goto d
	}
	jW = m.G7
	cl = *(*int32)(unsafe.Add(a, uint32(jW)))
	if cl&-65536 == 51314688 {
		goto B
	}
	de = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cl) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cl)>>(uint(de)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm + 22897
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm + 50919
	df = b + 80
	jX = m.Env.PyOS_snprintf(m, df, int32(200), cm+70480, b+de)
	a = m.M
	cn = 0
	jY = m.Env.PyErr_WarnEx(m, cn, df, int32(1))
	a = m.M
	if cn <= jY {
		goto B
	}
	co = 0
	D = cn
	E = 1
	F = co
	G = co
	H = co
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf == 0 {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jv {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jw
	if jw != 0 {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	av = D
	bR = E
	aw = F
	ax = G
	bS = H
k:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cg == 0 {
		goto q
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jx {
		goto q
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jy
	if jy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ch == 0 {
		goto r
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jz {
		goto r
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jA
	if jA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ci == 0 {
		goto s
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		goto s
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
s:
	if av == 0 {
		goto t
	}
	jD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jD {
		goto t
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jE
	if jE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jF {
		goto u
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jG
	if jG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jH {
		goto v
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jI
	if jI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	pv = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[161])))
	if jJ == 0 {
		goto bs
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[162])))
	if bS^1|base.B2i32(px == 0) != 0 {
		cj = jJ
		goto bt
	}
	c3 = m.G1
	Fn6047(m, c3+22892, bR, c3+2113)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[161])))
	if jK == 0 {
		goto f
	}
	cj = jK
bt:
	py = m.G1
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[161]))) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jL {
		goto f
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jM
	if jM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
f:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[161])))
	if pE != 0 {
		goto bu
	}
	jN = -1
bv:
	c4 = jN
	goto A
C:
	ju = 0
	D = jr
	E = js
	F = jt
	G = ju
	H = ju
	goto g
d:
	jr = B
	js = C
	jt = 0
	goto C
j:
	B = 0
	C = bQ
	goto d
B:
	cp = 0
	jZ = m.G1
	dg = m.Env.PyTuple_New(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[165]))) = dg
	if dg == cp {
		B = cp
		C = af
		goto d
	}
	cq = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+99017, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[166]))) = di
	if di == cq {
		B = cq
		C = af
		goto d
	}
	cr = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+99017, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[167]))) = dk
	if dk == cr {
		B = cr
		C = af
		goto d
	}
	cs = 0
	t = m.Env.PyBytes_FromStringAndSize(m, cs, int32(3075))
	a = m.M
	if t == cs {
		B = cs
		C = af
		goto d
	}
	bl = t + 16
	dl = 0
	dm = dl
	ct = dl
bw:
	j0 = m.G1
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+352080+ct))))
	aS = dm
	bU = j1 | 65280
	ay = ct + 1
bx:
	if bU&1 == 0 {
		goto by
	}
	j2 = m.G1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2+352080+ay))))
	*(*uint8)(unsafe.Add(a, uint32(bl+aS))) = uint8(j3)
	dn = 1
	bW = aS + dn
	bX = ay + dn
bz:
	if 3075 <= uint32(bW) {
		goto bA
	}
	if bU&512 == 0 {
		dm = bW
		ct = bX
		goto bw
	}
	aS = bW
	bU = int32(uint32(bU) >> 1)
	ay = bX
	goto bx
bA:
	if bX != 1239 {
		goto bB
	}
	cy = 0
	bY = cy
	cz = cy
	cA = cy
bC:
	j7 = m.G1
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(j7+351760+bY))))
	dr = j8 & 1023
	ds = 0
	bZ = m.Env.PyUnicode_DecodeUTF8(m, bl+cz, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	if bZ == ds {
		b0 = bZ
		goto D
	}
	if uint32(cA) < 10 {
		b0 = bZ
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = j9
D:
	if b0 != 0 {
		goto bD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	B = 0
	C = 1
	goto d
by:
	do = ay + 2
	j4 = m.G1
	dp = j4 + 352080 + ay
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	cu = dq & 255
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bE
	}
	cv = do
	bV = bm
	cw = cu
F:
	cx = bV + 3
	if cx == 0 {
		goto bF
	}
	base.MemoryCopy(m, bl+aS, bl+(aS-(cw+bV))+-3, cx)
bF:
	bW = cx + aS
	bX = cv
	goto bz
bE:
	if !(base.I32_extend8_s(bm) < 0) {
		cv = do
		bV = bm & 31
		cw = bm<<2&384 + cu
		goto F
	}
	j5 = m.G1
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+352080+ay+2))))
	cv = ay + 3
	bV = j6
	cw = bm<<7&16256 + cu
	goto F
G:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = 0
	C = jq
	goto d
bB:
	ps = m.G1
	pt = m.G6
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+69012)
	a = m.M
	c2 = 1
	jo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jo {
		B = 0
		C = c2
		goto d
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jp
	if jp != 0 {
		B = 0
		C = c2
		goto d
	}
	jq = c2
	goto G
bG:
	kb = m.G1
	b1 = bl + dv
	dx = m.Env.PyBytes_FromStringAndSize(m, b1, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[168]))) = dx
	if dx == 0 {
		goto l
	}
	kc = m.G1
	dy = 11
	dz = m.Env.PyBytes_FromStringAndSize(m, b1+dy, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[169]))) = dz
	if dz == 0 {
		goto l
	}
	kd = m.G1
	dA = m.Env.PyBytes_FromStringAndSize(m, b1+22, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[170]))) = dA
	if dA == 0 {
		goto l
	}
	ke = m.G1
	dB = m.Env.PyBytes_FromStringAndSize(m, b1+61, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[171]))) = dB
	if dB == 0 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto H
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	cB = 112
bH:
	dE = 1
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf+929396+cB)))
	kh = m.Env.PyObject_Hash(m, kg)
	a = m.M
	if kh == -1 {
		bQ = dE
		goto j
	}
	dF = cB + 4
	if dF != 448 {
		cB = dF
		goto bH
	}
	ki = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[172]))) = dG
	if dG == 0 {
		bQ = dE
		goto j
	}
	dH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dH == 0 {
		goto m
	}
	kj = m.G1
	bn = m.Env.PyUnicode_FromStringAndSize(m, kj+86372, int32(9))
	a = m.M
	if bn == 0 {
		goto m
	}
	bo = m.Env.PyObject_GetItem(m, dH, bn)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bo == 0 {
		goto m
	}
	dK = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
J:
	if dK == -1 {
		goto m
	}
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[173]))) = dK
bI:
	kn = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = kn
	dO = 1
	bp = m.Env.PyTuple_Pack(m, dO, b)
	a = m.M
	if bp == 0 {
		goto bJ
	}
	dP = m.G1
	dQ = Fn6032(m, 0, dP+781008, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[174]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dR {
		dT = dQ
		goto bK
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dS
	if dS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bL:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[174])))
	dT = kp
bK:
	if dT != 0 {
		goto bM
	}
bJ:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq != 0 {
		c0 = dO
		goto w
	}
bM:
	dU = 0
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr != 0 {
		aR = dU
		goto h
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[175])))
	if kt == 0 {
		goto K
	}
	dV = 0
	cC = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[161])))
	kv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[176])))
	kw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[177])))
	kx = m.Env.PyObject_SetAttr(m, ku, kv, kw)
	a = m.M
	if dV <= kx {
		goto K
	}
	ji = 0
	jj = 1
	jk = dV
bN:
	D = ji
	E = jj
	F = jk
	G = 0
	H = 1
	goto g
bD:
	ka = m.G1
	*(*int32)(unsafe.Add(a, uint32(ka+929396+bY+112))) = b0
	dv = cz + dr
	dw = cA + 1
	if dw != 80 {
		bY = bY + 4
		cz = dv
		cA = dw
		goto bC
	}
	goto bG
l:
	c1 = 1
	jl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jl {
		B = 0
		C = c1
		goto d
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jm
	jn = 0
	if jm == jn {
		jq = c1
		goto G
	}
	jr = 0
	js = c1
	jt = jn
	goto C
L:
	ji = jg
	jj = jh
	jk = 0
	goto bN
h:
	jg = aR
	jh = 1
	goto L
w:
	jg = 0
	jh = c0
	goto L
m:
	dN = 1
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[173]))) = dN
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km != 0 {
		c0 = dN
		goto w
	}
	goto bI
K:
	cD = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cD == 0 {
		aR = dU
		goto h
	}
	ky = m.G1
	kz = m.Env.PyDict_GetItemString(m, cD, ky+22897)
	a = m.M
	if kz != 0 {
		goto bO
	}
	dW = 0
	dX = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[161])))
	kB = m.Env.PyDict_SetItemString(m, cD, dX+22897, kA)
	a = m.M
	if kB < dW {
		aR = dW
		goto h
	}
bO:
	N = m.G1
	cE = m.G23
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[180]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[181]))) = N + 929824
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[182]))) = N + 929780
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[183]))) = N + 929768
	dY = 0
	kC = Fn6033(m)
	a = m.M
	if kC < dY {
		aR = dY
		goto h
	}
	dZ = 0
	kD = Fn6034(m)
	a = m.M
	if kD < dZ {
		aR = dZ
		goto h
	}
	d0 = 0
	kE = Fn6035(m)
	a = m.M
	if kE < d0 {
		aR = d0
		goto h
	}
	b2 = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[184])))
	az = Fn6036(m, kG, b2, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az == b2 {
		aR = b2
		goto h
	}
	d1 = 0
	d2 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[162])))
	kI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[184])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, az)
	a = m.M
	if d1 <= kJ {
		goto bP
	}
	d = 1
	c = az
	e = d1
a:
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ja {
		goto M
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jb
	if jb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	jc = 0
	if e != 0 {
		v = jc
		w = d
		x = e
		goto c
	}
	f = jc
	g = d
	h = 1
b:
	jd = 0
	D = f
	E = g
	F = jd
	G = jd
	H = h
	goto g
i:
	cZ = 1
	je = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < je {
		D = Z
		E = aa
		F = ab
		G = ac
		H = cZ
		goto g
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jf
	if jf != 0 {
		D = Z
		E = aa
		F = ab
		G = ac
		H = cZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	D = Z
	E = aa
	F = ab
	G = ac
	H = cZ
	goto g
e:
	Z = V
	aa = W
	ab = X
	ac = 0
	ad = Y
	goto i
c:
	V = v
	W = w
	X = 0
	Y = x
	goto e
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	b3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[188])))
	o = Fn6036(m, kN, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o == 0 {
		f = 0
		g = 2
		h = 1
		goto b
	}
	cF = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[187])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[186])))
	aT = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[185])))
	aU = Fn6037(m, o, d7)
	a = m.M
	if aU == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[162])))
	kQ = m.Env.PyDict_SetItem(m, kP, d7, aU)
	a = m.M
	if kQ < 0 {
		d = aT
		c = o
		e = aU
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	aV = Fn6037(m, o, d6)
	a = m.M
	if aV == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[162])))
	kT = m.Env.PyDict_SetItem(m, kS, d6, aV)
	a = m.M
	if kT < 0 {
		d = aT
		c = o
		e = aV
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ea {
		goto P
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eb
	if eb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	aW = Fn6037(m, o, d5)
	a = m.M
	if aW == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[162])))
	kW = m.Env.PyDict_SetItem(m, kV, d5, aW)
	a = m.M
	if kW < 0 {
		d = aT
		c = o
		e = aW
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Q:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	eh = 1
	kY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[190])))
	ag = Fn6036(m, kY, b+80, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag == 0 {
		f = 0
		g = 4
		h = eh
		goto b
	}
	ei = 4
	kZ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[189])))
	aX = Fn6037(m, ag, ej)
	a = m.M
	if aX == 0 {
		d = ei
		c = ag
		e = 0
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[162])))
	k2 = m.Env.PyDict_SetItem(m, k1, ej, aX)
	a = m.M
	if k2 < 0 {
		d = ei
		c = ag
		e = aX
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
S:
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		goto T
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = en
	if en != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	eo = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k3
	ep = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[192])))
	ah = Fn6036(m, k4, b+80, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah == 0 {
		f = 0
		g = 5
		h = ep
		goto b
	}
	eq = 5
	k5 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[191])))
	aY = Fn6037(m, ah, er)
	a = m.M
	if aY == 0 {
		d = eq
		c = ah
		e = 0
		goto a
	}
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[162])))
	k8 = m.Env.PyDict_SetItem(m, k7, er, aY)
	a = m.M
	if k8 < 0 {
		d = eq
		c = ah
		e = aY
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	ew = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k9
	ex = 1
	la = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[194])))
	ai = Fn6036(m, la, b+80, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if ai == 0 {
		f = 0
		g = 6
		h = ex
		goto b
	}
	ey = 6
	lb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[193])))
	aZ = Fn6037(m, ai, ez)
	a = m.M
	if aZ == 0 {
		d = ey
		c = ai
		e = 0
		goto a
	}
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[162])))
	le = m.Env.PyDict_SetItem(m, ld, ez, aZ)
	a = m.M
	if le < 0 {
		d = ey
		c = ai
		e = aZ
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	eE = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lf
	eF = 1
	lg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[194])))
	aj = Fn6036(m, lg, b+80, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj == 0 {
		f = 0
		g = 7
		h = eF
		goto b
	}
	eG = 7
	lh = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[195])))
	a0 = Fn6037(m, aj, eH)
	a = m.M
	if a0 == 0 {
		d = eG
		c = aj
		e = 0
		goto a
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[162])))
	lk = m.Env.PyDict_SetItem(m, lj, eH, a0)
	a = m.M
	if lk < 0 {
		d = eG
		c = aj
		e = a0
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	eM = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ll
	eN = 1
	lm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[194])))
	ak = Fn6036(m, lm, b+80, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if ak == 0 {
		f = 0
		g = 8
		h = eN
		goto b
	}
	eO = 8
	ln = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[196])))
	a1 = Fn6037(m, ak, eP)
	a = m.M
	if a1 == 0 {
		d = eO
		c = ak
		e = 0
		goto a
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[162])))
	lq = m.Env.PyDict_SetItem(m, lp, eP, a1)
	a = m.M
	if lq < 0 {
		d = eO
		c = ak
		e = a1
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aa:
	eS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	eU = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	eV = 1
	ls = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[194])))
	al = Fn6036(m, ls, b+80, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if al == 0 {
		f = 0
		g = 9
		h = eV
		goto b
	}
	eW = 9
	lt = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[197])))
	a2 = Fn6037(m, al, eX)
	a = m.M
	if a2 == 0 {
		d = eW
		c = al
		e = 0
		goto a
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[162])))
	lw = m.Env.PyDict_SetItem(m, lv, eX, a2)
	a = m.M
	if lw < 0 {
		d = eW
		c = al
		e = a2
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	e2 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lx
	e3 = 1
	ly = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[194])))
	am = Fn6036(m, ly, b+80, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		f = 0
		g = 10
		h = e3
		goto b
	}
	e4 = 10
	lz = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[198])))
	a3 = Fn6037(m, am, e5)
	a = m.M
	if a3 == 0 {
		d = e4
		c = am
		e = 0
		goto a
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[162])))
	lC = m.Env.PyDict_SetItem(m, lB, e5, a3)
	a = m.M
	if lC < 0 {
		d = e4
		c = am
		e = a3
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ae:
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e8 {
		goto af
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e9
	if e9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	fa = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lD
	fb = 1
	lE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[194])))
	an = Fn6036(m, lE, b+80, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if an == 0 {
		f = 0
		g = 11
		h = fb
		goto b
	}
	fc = 11
	lF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[199])))
	a4 = Fn6037(m, an, fd)
	a = m.M
	if a4 == 0 {
		d = fc
		c = an
		e = 0
		goto a
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[162])))
	lI = m.Env.PyDict_SetItem(m, lH, fd, a4)
	a = m.M
	if lI < 0 {
		d = fc
		c = an
		e = a4
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ag:
	fg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fg {
		goto ah
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	fi = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lJ
	fj = 1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[194])))
	ao = Fn6036(m, lK, b+80, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if ao == 0 {
		f = 0
		g = 12
		h = fj
		goto b
	}
	fk = 12
	lL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[200])))
	a5 = Fn6037(m, ao, fl)
	a = m.M
	if a5 == 0 {
		d = fk
		c = ao
		e = 0
		goto a
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[162])))
	lO = m.Env.PyDict_SetItem(m, lN, fl, a5)
	a = m.M
	if lO < 0 {
		d = fk
		c = ao
		e = a5
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto ai
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	fo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	fq = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lP
	cG = 1
	lQ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[202])))
	ap = Fn6036(m, lQ, b+80, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap == 0 {
		f = 0
		g = 13
		h = cG
		goto b
	}
	fr = 13
	lR = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[201])))
	a6 = Fn6037(m, ap, fs)
	a = m.M
	if a6 == 0 {
		d = fr
		c = ap
		e = 0
		goto a
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[162])))
	lU = m.Env.PyDict_SetItem(m, lT, fs, a6)
	a = m.M
	if lU < 0 {
		d = fr
		c = ap
		e = a6
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[186])))
	a7 = Fn6038(m, lW)
	a = m.M
	if a7 == 0 {
		f = 0
		g = 16
		h = cG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	fx = 16
	l = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if l == 0 {
		d = fx
		c = a7
		e = 0
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
am:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fA + 1
bQ:
	O = Fn6039(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if O == 0 {
		d = fx
		c = l
		e = l
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	k = Fn6040(m, O)
	a = m.M
	if k == 0 {
		fD = 0
		V = fD
		W = 16
		X = fD
		Y = l
		goto e
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[203])))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[204])))
	I = Fn6041(m, k, O, fF, fF, lX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		d = 16
		c = k
		e = l
		goto a
	}
	if O == l {
		goto bR
	}
	lY = m.G1
	lZ = m.Env.PyDict_SetItemString(m, I, lY+79663, l)
	a = m.M
	if !(0 <= lZ) {
		d = 16
		c = k
		e = l
		goto a
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	aq = 17
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		d = aq
		c = k
		e = 0
		goto a
	}
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[205])))
	l3 = m.G64
	l4 = m.Env.PyDict_SetItem(m, p, l2, l3)
	a = m.M
	if l4 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	if y == 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fI = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[206])))
	l6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[185])))
	l7 = m.Env.PyDict_SetItem(m, y, l5, l6)
	a = m.M
	if l7 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fJ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[205])))
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[207])))
	ma = m.Env.PyDict_SetItem(m, y, l8, l9)
	a = m.M
	if ma < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[208])))
	mc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[209])))
	md = m.Env.PyDict_SetItem(m, y, mb, mc)
	a = m.M
	if md < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	bq = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[210])))
	mf = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[204])))
	mg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[162])))
	mh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[211])))
	J = Fn6042(m, bq+780944, me, mf, mg, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	if J == 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = p
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fL + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = y
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fM + 1
bT:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto ap
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	mj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mk = m.G23
	ml = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[212])))
	if mj != mk {
		goto bU
	}
	mm = m.Env.PyDict_SetItem(m, I, fR, J)
	a = m.M
	fS = mm
bV:
	cH = 0
	if fS < cH {
		d = aq
		c = k
		e = cH
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fT {
		goto ar
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fU
	if fU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[203])))
	aA = Fn6043(m, k, mp, O, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	if aA != 0 {
		goto bW
	}
	d = 16
	c = k
	e = cH
	goto a
bU:
	mn = m.Env.PyObject_SetItem(m, I, fR, J)
	a = m.M
	fS = mn
	goto bV
bW:
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	fV = 0
	fW = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[162])))
	ms = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[203])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, aA)
	a = m.M
	if !(fV <= mt) {
		d = 16
		c = k
		e = fV
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fZ {
		goto at
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f0
	if f0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[186])))
	a8 = Fn6038(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 != 0 {
		goto bX
	}
	i4 = 20
	i5 = 0
bY:
	i6 = i4
	i7 = i5
	i8 = 1
bZ:
	i9 = 0
	av = i9
	bR = i6
	aw = i9
	ax = i7
	bS = i8
	goto k
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	br = 1
	n = m.Env.PyTuple_FromArray(m, b+80, br)
	a = m.M
	if n == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	f7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f7 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = f7 + 1
b0:
	P = Fn6039(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	b4 = 20
	cI = 0
	if P == cI {
		d = b4
		c = n
		e = cI
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ax
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	aB = Fn6040(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	if aB == 0 {
		d = b4
		c = n
		e = cI
		goto a
	}
	cJ = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[213])))
	mw = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[204])))
	u = Fn6041(m, aB, P, gb, gb, mw, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	if u == cJ {
		d = b4
		c = n
		e = cJ
		goto a
	}
	if P == n {
		goto b1
	}
	gc = 0
	mx = m.G1
	my = m.Env.PyDict_SetItemString(m, u, mx+79663, n)
	a = m.M
	if my < gc {
		d = b4
		c = n
		e = gc
		goto a
	}
b1:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto ay
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto x
	}
	gf = 0
	cK = 20
	gg = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[214])))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[215])))
	mB = m.Env.PyDict_SetItem(m, z, mz, mA)
	a = m.M
	if mB < gf {
		d = cK
		c = z
		e = gf
		goto a
	}
	gh = 0
	gi = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[216])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[215])))
	mE = m.Env.PyDict_SetItem(m, z, mC, mD)
	a = m.M
	if mE < gh {
		d = cK
		c = z
		e = gh
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mG = m.G23
	mH = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[217])))
	if mF != mG {
		goto b2
	}
	mI = m.Env.PyDict_SetItem(m, u, gj, z)
	a = m.M
	gk = mI
b3:
	gl = 0
	if gk < gl {
		d = cK
		c = z
		e = gl
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto b4
	}
	f = 0
	g = 24
	h = br
	goto b
x:
	f = 0
	g = 20
	h = br
	goto b
b2:
	mJ = m.Env.PyObject_SetItem(m, u, gj, z)
	a = m.M
	gk = mJ
	goto b3
b4:
	cL = 0
	a9 = 24
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[218])))
	mM = m.G64
	mN = m.Env.PyDict_SetItem(m, q, mL, mM)
	a = m.M
	if mN < cL {
		d = a9
		c = q
		e = cL
		goto a
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	if A == 0 {
		d = a9
		c = q
		e = cL
		goto a
	}
	gp = 0
	gq = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[206])))
	mP = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[185])))
	mQ = m.Env.PyDict_SetItem(m, A, mO, mP)
	a = m.M
	if mQ < gp {
		d = a9
		c = q
		e = gp
		goto a
	}
	gr = 0
	gs = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[218])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[215])))
	mT = m.Env.PyDict_SetItem(m, A, mR, mS)
	a = m.M
	if mT < gr {
		d = a9
		c = q
		e = gr
		goto a
	}
	gt = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[208])))
	mV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[219])))
	mW = m.Env.PyDict_SetItem(m, A, mU, mV)
	a = m.M
	if !(0 <= mW) {
		d = a9
		c = q
		e = 0
		goto a
	}
	bs = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[220])))
	mY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[204])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[162])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[221])))
	K = Fn6042(m, bs+780960, mX, mY, mZ, m0)
	a = m.M
	if K == 0 {
		d = a9
		c = q
		e = 0
		goto a
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = q
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gu + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = A
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gv + 1
b6:
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gw {
		goto aA
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gx
	if gx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	gy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gy {
		goto aB
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gz
	if gz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m3 = m.G23
	m4 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[212])))
	if m2 != m3 {
		goto b7
	}
	m5 = m.Env.PyDict_SetItem(m, u, gA, K)
	a = m.M
	gB = m5
b8:
	gC = 0
	if gC <= gB {
		goto b9
	}
	V = gC
	W = 24
	X = 0
	Y = K
	goto e
b7:
	m6 = m.Env.PyObject_SetItem(m, u, gA, K)
	a = m.M
	gB = m6
	goto b8
b9:
	gD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gD {
		goto aC
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gE
	if gE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[213])))
	aC = Fn6043(m, aB, m8, P, u)
	a = m.M
	if aC == 0 {
		goto x
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gF = 0
	gG = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[162])))
	nb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[213])))
	nc = m.Env.PyDict_SetItem(m, na, nb, aC)
	a = m.M
	if !(gF <= nc) {
		V = gF
		W = 20
		X = 0
		Y = aC
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gH {
		goto aD
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gI
	if gI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	gJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gJ {
		goto aE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gK
	if gK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gL {
		goto aF
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gM
	if gM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gN {
		goto aG
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gO
	if gO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6044(m, bt, b+76, b+56, b+52)
	a = m.M
	bu = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[187])))
	ar = Fn6038(m, ne)
	a = m.M
	if ar == bu {
		bw = bu
		bx = bu
		by = bu
		bz = bu
		goto n
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[203])))
	aD = Fn6038(m, ng)
	a = m.M
	if aD != 0 {
		goto ca
	}
	g5 = ar
	g6 = 0
cb:
	g7 = 0
	bw = g7
	bx = g7
	by = g5
	bz = g6
n:
	Fn6030(m, bw)
	a = m.M
	aF = 0
	Fn6030(m, aF)
	a = m.M
	Fn6030(m, bx)
	a = m.M
	Fn6030(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn6030(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	Fn6030(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn6030(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	nv = m.G70
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = Fn6046(m, bt, nw)
	a = m.M
	if nx != 0 {
		goto cc
	}
	hb = 28
cd:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6049(m, bt, nC, nD, nE)
	a = m.M
	f = 0
	g = hb
	h = br
	goto b
aH:
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6044(m, bA, b+52, b+56, b+76)
	a = m.M
	bB = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[187])))
	at = Fn6038(m, nM)
	a = m.M
	if at == bB {
		bD = bB
		bE = bB
		bF = bB
		bG = bB
		goto o
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[213])))
	aG = Fn6038(m, nO)
	a = m.M
	if aG != 0 {
		goto ce
	}
	ht = at
	hu = 0
cf:
	hv = 0
	bD = hv
	bE = hv
	bF = ht
	bG = hu
o:
	aI = 0
	Fn6030(m, aI)
	a = m.M
	Fn6030(m, bD)
	a = m.M
	Fn6030(m, bE)
	a = m.M
	Fn6030(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn6030(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	Fn6030(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn6030(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	n3 = m.G70
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn6046(m, bA, n4)
	a = m.M
	if n5 != 0 {
		goto cg
	}
	hy = 34
ch:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6049(m, bA, oa, ob, oc)
	a = m.M
	f = 0
	g = hy
	h = br
	goto b
aI:
	bw = 0
	bx = aD
	by = ar
	bz = ha
	goto n
ci:
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto aJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	ns = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6030(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	nt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6030(m, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6030(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	goto aH
ca:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[184])))
	as = Fn6038(m, ni)
	a = m.M
	if as == 0 {
		ha = 0
		goto aI
	}
	nj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[222])))
	nk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if gQ == 0 {
		goto cj
	}
	nl = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, gP)
	a = m.M
	ba = nl
ck:
	if ba != 0 {
		goto cl
	}
	bw = as
	bx = aD
	by = ar
	bz = 0
	goto n
cj:
	nm = m.Env.PyObject_GetAttr(m, as, gP)
	a = m.M
	ba = nm
	goto ck
cl:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto aK
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gT
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	bb = Fn6045(m, ba, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	gU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gU {
		goto aL
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gV
	if gV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aL:
	if bb == 0 {
		ha = gT
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = Fn6045(m, ar, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	Fn6030(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	gW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gW {
		goto aM
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gX
	if gX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g1 {
		goto aO
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g2
	if g2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aO:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	if aE == bv {
		bw = bv
		bx = bv
		by = g0
		bz = bv
		goto n
	}
	g3 = 0
	g4 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[162])))
	nq = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[223])))
	nr = m.Env.PyDict_SetItem(m, np, nq, aE)
	a = m.M
	if g3 <= nr {
		goto ci
	}
	g5 = g3
	g6 = aE
	goto cb
cm:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6030(m, nF)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	nG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6030(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	nH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6030(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	nI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6049(m, bt, nI, nJ, nK)
	a = m.M
	goto aH
cc:
	b6 = m.G1
	Fn6047(m, b6+22897, 28, b6+2113)
	a = m.M
	Fn6048(m, bt, b+68, b+60, b+64)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[162])))
	nz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[223])))
	nA = m.G5
	nB = m.Env.PyDict_SetItem(m, ny, nz, nA)
	a = m.M
	if 0 <= nB {
		goto cm
	}
	hb = 30
	goto cd
aP:
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[196])))
	be = Fn6038(m, ok)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if be == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	cP = 1
	r = m.Env.PyTuple_FromArray(m, b+80, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	hA = 48
	cQ = 0
	if r == cQ {
		f = cQ
		g = hA
		h = cP
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hB {
		goto aR
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hC
	if hC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hD + 1
cn:
	Q = Fn6039(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	cR = 0
	if Q == cR {
		D = cQ
		E = hA
		F = cR
		G = cR
		H = cP
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		goto aS
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	aJ = Fn6040(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aQ
	}
	hG = 1
	cS = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[224])))
	ol = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[204])))
	om = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[225])))
	i = Fn6041(m, aJ, Q, hH, hH, ol, om)
	a = m.M
	if i != 0 {
		goto co
	}
	f = 0
	g = 48
	h = hG
	goto b
cp:
	hw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hw {
		goto aT
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hx
	if hx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6030(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6030(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6030(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto aP
ce:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[184])))
	au = Fn6038(m, nQ)
	a = m.M
	if au != 0 {
		goto cq
	}
	hj = 0
cr:
	bD = 0
	bE = aG
	bF = at
	bG = hj
	goto o
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = Fn6045(m, at, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn6030(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	hk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hk {
		goto aU
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hl
	if hl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	hm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hm {
		goto aV
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn
	if hn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aV:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aW:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	if aH == bC {
		bD = bC
		bE = bC
		bF = bC
		bG = ho
		goto o
	}
	hr = 0
	hs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[162])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[226])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, aH)
	a = m.M
	if hr <= nZ {
		goto cp
	}
	ht = hr
	hu = aH
	goto cf
cq:
	nR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[222])))
	nS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hd == 0 {
		goto ct
	}
	nT = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, au, hc)
	a = m.M
	bc = nT
cu:
	if bc != 0 {
		goto cv
	}
	bD = au
	bE = aG
	bF = at
	bG = 0
	goto o
ct:
	nU = m.Env.PyObject_GetAttr(m, au, hc)
	a = m.M
	bc = nU
	goto cu
cv:
	he = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < he {
		goto aX
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hf
	if hf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hg
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	bd = Fn6045(m, bc, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	hh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hh {
		goto aY
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hi
	if hi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aY:
	if bd != 0 {
		goto cs
	}
	hj = hg
	goto cr
cw:
	od = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6030(m, od)
	a = m.M
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hz
	oe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6030(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hz
	of = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6030(m, of)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6049(m, bA, og, oh, oi)
	a = m.M
	goto aP
cg:
	b8 = m.G1
	Fn6047(m, b8+22897, 34, b8+2113)
	a = m.M
	Fn6048(m, bA, b+64, b+68, b+72)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[162])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[226])))
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, n6, n7, n8)
	a = m.M
	if 0 <= n9 {
		goto cw
	}
	hy = 36
	goto ch
aQ:
	i4 = 48
	i5 = 0
	goto bY
co:
	if Q == r {
		goto cx
	}
	hI = 0
	on = m.G1
	oo = m.Env.PyDict_SetItemString(m, i, on+79663, r)
	a = m.M
	if !(hI <= oo) {
		V = hI
		W = 48
		X = 0
		Y = i
		goto e
	}
cx:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hJ {
		goto aZ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bH = 64
	if R == 0 {
		hL = 0
		V = hL
		W = bH
		X = hL
		Y = i
		goto e
	}
	hM = 0
	hN = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[227])))
	oq = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[185])))
	or = m.Env.PyDict_SetItem(m, R, op, oq)
	a = m.M
	if or < hM {
		v = hM
		w = bH
		x = i
		goto c
	}
	cT = 0
	hO = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[208])))
	ot = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[219])))
	ou = m.Env.PyDict_SetItem(m, R, os, ot)
	a = m.M
	if ou < cT {
		v = cT
		w = bH
		x = i
		goto c
	}
	bI = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[228])))
	ow = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[204])))
	ox = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[162])))
	oy = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[229])))
	S = Fn6042(m, bI+780976, ov, ow, ox, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	if S == 0 {
		v = cT
		w = bH
		x = i
		goto c
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = R
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
	if bJ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oB = m.G23
	oC = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[230])))
	if oA != oB {
		goto cy
	}
	oD = m.Env.PyDict_SetItem(m, i, hP, S)
	a = m.M
	hQ = oD
cz:
	b9 = 0
	if hQ < b9 {
		i3 = bH
		goto a0
	}
	hR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[224])))
	aK = Fn6043(m, aJ, oG, Q, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	if aK != 0 {
		goto cA
	}
	i1 = 0
	i2 = b9
cB:
	Z = i1
	aa = 48
	ab = i2
	ac = 0
	ad = i
	goto i
cy:
	oE = m.Env.PyObject_SetItem(m, i, hP, S)
	a = m.M
	hQ = oE
	goto cz
a0:
	V = 0
	W = i3
	X = b9
	Y = i
	goto e
cA:
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ca = 39
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[201])))
	aL = Fn6038(m, oJ)
	a = m.M
	if aL == 0 {
		i3 = ca
		goto a0
	}
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[189])))
	bf = Fn6038(m, oL)
	a = m.M
	if bf == 0 {
		V = aL
		W = 45
		X = b9
		Y = i
		goto e
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	cV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oN
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[232])))
	if aM == 0 {
		Z = aL
		aa = ca
		ab = bf
		ac = cU
		ad = i
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hT + 1
cC:
	bK = m.Env.PyObject_Vectorcall(m, aL, b+80|4, int32(-2147483647), aM)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	hW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hW {
		goto a3
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hX
	if hX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a3:
	hY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a4:
	if bK == 0 {
		h0 = 0
		Z = h0
		aa = ca
		ab = h0
		ac = cU
		ad = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	bg = Fn6045(m, bK, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		goto a5
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
a5:
	if bg == 0 {
		v = h1
		w = ca
		x = i
		goto c
	}
	h4 = 0
	h5 = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[162])))
	oP = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[224])))
	oQ = m.Env.PyDict_SetItem(m, oO, oP, bg)
	a = m.M
	if !(h4 <= oQ) {
		i1 = h4
		i2 = 0
		goto cB
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h6 {
		goto a6
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7
	if h7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h8 {
		goto a7
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h9
	if h9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ia {
		goto a8
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ib
	if ib != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	ic = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ic {
		goto a9
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = id
	if id != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a9:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ig {
		goto ba
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ih
	if ih != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[196])))
	bh = Fn6038(m, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	if bh == 0 {
		f = ie
		g = 78
		h = hG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	ii = 1
	s = m.Env.PyTuple_FromArray(m, b+80, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if s == 0 {
		i6 = 78
		i7 = 0
		i8 = ii
		goto bZ
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < il {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = il + 1
cD:
	j = Fn6039(m, s)
	a = m.M
	if j == 0 {
		f = 0
		g = 78
		h = 1
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bc:
	aN = Fn6040(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	cb = 0
	if aN == cb {
		ce = cb
		goto p
	}
	cW = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[233])))
	oT = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[204])))
	oU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[234])))
	L = Fn6041(m, aN, j, io, io, oT, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		ce = cb
		goto p
	}
	if j == s {
		goto bd
	}
	ip = 0
	oV = m.G1
	oW = m.Env.PyDict_SetItemString(m, L, oV+79663, s)
	a = m.M
	if ip <= oW {
		goto bd
	}
	iZ = 0
	i0 = ip
cE:
	Z = iZ
	aa = 78
	ab = i0
	ac = 0
	ad = j
	goto i
p:
	iZ = ce
	i0 = 0
	goto cE
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	T = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	bL = 94
	if T == 0 {
		v = cb
		w = bL
		x = j
		goto c
	}
	is = 0
	it = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[227])))
	oY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[185])))
	oZ = m.Env.PyDict_SetItem(m, T, oX, oY)
	a = m.M
	if oZ < is {
		v = is
		w = bL
		x = j
		goto c
	}
	cX = 0
	iu = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[208])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[219])))
	o2 = m.Env.PyDict_SetItem(m, T, o0, o1)
	a = m.M
	if o2 < cX {
		v = cX
		w = bL
		x = j
		goto c
	}
	bM = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[235])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[204])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[162])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[236])))
	U = Fn6042(m, bM+780992, o3, o4, o5, o6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if U == 0 {
		v = cX
		w = bL
		x = j
		goto c
	}
	o7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	if bN == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o9 = m.G23
	pa = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[230])))
	if o8 != o9 {
		goto cF
	}
	pb = m.Env.PyDict_SetItem(m, L, iv, U)
	a = m.M
	iw = pb
cG:
	bO = 0
	if iw < bO {
		v = bO
		w = bL
		x = j
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ix {
		goto bf
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iy
	if iy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[233])))
	aO = Fn6043(m, aN, pe, j, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	if aO == 0 {
		ce = bO
		goto p
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	cc = 69
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[201])))
	aP = Fn6038(m, ph)
	a = m.M
	if aP == 0 {
		v = bO
		w = cc
		x = j
		goto c
	}
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[189])))
	bi = Fn6038(m, pj)
	a = m.M
	if bi != 0 {
		goto cH
	}
	Z = bO
	aa = 75
	ab = 0
	ac = aP
	ad = j
	goto i
cF:
	pc = m.Env.PyObject_SetItem(m, L, iv, U)
	a = m.M
	iw = pc
	goto cG
cH:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	cY = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pl
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[232])))
	if aQ == cd {
		Z = cd
		aa = cc
		ab = bi
		ac = aP
		ad = j
		goto i
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iz {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iz + 1
cI:
	bP = m.Env.PyObject_Vectorcall(m, aP, b+80|4, int32(-2147483647), aQ)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iA {
		goto bg
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iB
	if iB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	iC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iC {
		goto bh
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iD
	if iD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bh:
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto bi
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bi:
	if bP == 0 {
		v = cd
		w = cc
		x = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	bj = Fn6045(m, bP, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	iH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	if bj == 0 {
		v = iG
		w = cc
		x = j
		goto c
	}
	iJ = 0
	iK = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[162])))
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[233])))
	po = m.Env.PyDict_SetItem(m, pm, pn, bj)
	a = m.M
	if po < iJ {
		ce = iJ
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iL {
		goto bk
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iM
	if iM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto bl
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iP {
		goto bm
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iQ
	if iQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iR {
		goto bn
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iS
	if iS != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iT {
		goto bo
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iU
	if iU != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bo:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		c0 = 1
		goto w
	}
	iV = 0
	iW = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[162])))
	pq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[238])))
	pr = m.Env.PyDict_SetItem(m, pp, pq, bk)
	a = m.M
	if !(iV <= pr) {
		V = iV
		W = 1
		X = 0
		Y = bk
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iX {
		goto f
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iY
	if iY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto f
bs:
	pz = m.Env.PyErr_Occurred(m)
	a = m.M
	if pz != 0 {
		goto f
	}
	pA = m.G1
	pB = m.G3
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	m.Env.PyErr_SetString(m, pC, pA+22892)
	a = m.M
	goto f
bu:
	jN = 0
	goto bv
}
func Fn6409(m *base.Module, l0 int32) int32 {
	a := m.M
	var kA, i, kB, dj, kC, kD, kE, dk, dl, b4, cl, dm, dn, do, dp, dq int32
	var dr, cm, kF, kG, kH, kI, cn, ds, co, dt, kJ, du, cp, kK, dv, kL int32
	var dw, dx, dy, dz, dA, dB, dC, cq, aa, bp, dD, dE, cr, kM, kN, a0 int32
	var b5, aM, kO, kP, dF, dG, kQ, dH, dI, cs, bq, kR, kS, ct, b6, cu int32
	var cv, b7, b8, cw, b9, cx, cy, kT, kU, dJ, dK, ca, kV, cb, dL, dM int32
	var kW, dN, dO, kX, az, dP, kY, dQ, kZ, dR, k0, dS, k1, dT, k2, dU int32
	var k3, dV, k4, dW, dX, dY, cz, k5, k6, k7, dZ, k8, d0, br, d1, d2 int32
	var d3, d4, k9, la, d5, lb, lc, cA, ld, d6, d7, d8, d9, ea, le, lf int32
	var lg, cB, lh, li, lj, lk, cC, ll, lm, eb, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, cD, lx, ly, ab, cE, ec, ed, a1, ee, a2, ef, lz int32
	var lA, lB, eg, eh, a3, ei, lC, lD, lE, ej, ek, a4, el, lF, lG, lH int32
	var em, en, eo, ep, eq, lI, er, lJ, aN, es, lK, et, a5, eu, lL, lM int32
	var lN, ev, ew, ex, ey, ez, lO, eA, lP, aO, eB, lQ, eC, a6, eD, lR int32
	var lS, lT, eE, eF, eG, eH, eI, lU, eJ, lV, aP, eK, lW, lX, a7, eL int32
	var eM, lY, lZ, l1, eN, eO, eP, eQ, eR, l2, eS, l3, aQ, eT, l4, l5 int32
	var a8, eU, eV, l6, l7, l8, eW, eX, eY, eZ, e0, l9, e1, ma, aR, e2 int32
	var mb, e3, a9, e4, mc, md, me, e5, e6, e7, e8, e9, mf, fa, mg, aS int32
	var fb, mh, fc, ba, fd, mi, mj, mk, fe, ff, fg, fh, fi, ml, fj, mm int32
	var aT, fk, mn, fl, bb, fm, mo, mp, mq, fn, fo, fp, fq, fr, mr, fs int32
	var ms, aU, ft, mt, fu, bc, fv, mu, mv, mw, fw, fx, fy, fz, fA, mx int32
	var cc, my, aV, fB, mz, fC, bd, fD, mA, mB, mC, fE, fF, fG, fH, fI int32
	var cd, mD, fJ, mE, mF, v, Y, w, fK, mG, mH, mI, mJ, fL, fM, mK int32
	var mL, mM, fN, mN, mO, mP, mQ, cF, mR, mS, mT, mU, I, fO, fP, mV int32
	var mW, mX, fQ, fR, mY, mZ, m0, fS, fT, m1, m2, m3, fU, fV, m4, m5 int32
	var m6, fW, fX, m7, m8, m9, fY, fZ, na, nb, nc, cG, bs, nd, ne, nf int32
	var ng, ak, nh, f0, f1, f2, f3, f4, f5, ni, nj, nk, f6, nl, nm, f7 int32
	var f8, f9, ga, gb, nn, no, gc, np, aW, nq, gd, ge, nr, ns, nt, gf int32
	var gg, gh, gi, nu, nv, be, cH, gj, O, gk, gl, gm, x, gn, gp, gq int32
	var J, gr, bt, cI, gs, nw, nx, y, gt, gu, ny, nz, gv, gw, ce, W int32
	var K, gx, gy, nA, nB, nC, gz, gA, nD, nE, nF, gB, gC, nG, nH, nI int32
	var gD, gE, nJ, nK, nL, gF, gG, nM, nN, nO, gH, gI, nP, nQ, nR, gJ int32
	var bu, nS, nT, nU, nV, ae, nW, nX, nY, cJ, gK, bv, nZ, n0, n1, gL int32
	var n2, n3, gM, gN, gO, gP, n4, n5, aA, gQ, n6, gR, gS, gT, gU, n7 int32
	var n8, n9, gV, gW, gX, gY, gZ, g0, g1, g2, oa, ob, bf, P, cK, g3 int32
	var g4, g5, cf, n, cL, g6, g7, g8, q, cM, g9, oc, od, j, ha, hb int32
	var oe, of, hc, hd, N, he, bg, hf, og, oh, oi, hg, hh, oj, ok, ol int32
	var hi, hj, om, on, oo, hk, hl, op, oq, or, hm, bw, os, ot, ou, ov int32
	var X, ow, bx, ox, oy, hn, ho, oz, oA, by, hp, hq, hr, oB, oC, bz int32
	var oD, oE, oF, hs, oG, oH, ht, hu, hv, hw, cN, an, hx, hy, oI, oJ int32
	var oK, cO, bA, oL, oM, oN, oO, ao, oP, bB, oQ, oR, oS, hz, oT, oU int32
	var hA, hB, hC, hD, af, hE, cP, hF, oV, oW, oX, cQ, hG, oY, oZ, o0 int32
	var bC, o1, o2, o3, o4, ap, o5, bD, o6, o7, o8, hH, o9, pa, hI, hJ int32
	var hK, hL, hM, pb, pc, aX, pd, hN, hO, pe, pf, pg, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, ph, pi, bh, hX, hY, Q, hZ, h0, h1, r, h2, h3 int32
	var t, h4, cg, cR, h5, pj, pk, o, h6, pl, pm, h7, h8, cS, A, L int32
	var h9, ia, pn, po, pp, ib, ic, pq, pr, ps, id, ie, pt, pu, pv, ig int32
	var ih, pw, px, py, ii, ij, pz, pA, pB, ik, il, pC, pD, pE, bE, pF int32
	var pG, pH, pI, ag, pJ, pK, pL, cT, im, bF, pM, pN, pO, in, pP, pQ int32
	var io, ip, iq, ah, ir, pR, pS, pT, is, pU, pV, pW, bG, pX, pY, pZ int32
	var p0, aq, p1, bH, p2, p3, p4, it, p5, p6, iu, iv, iw, ix, p7, p8 int32
	var aB, p9, iy, iz, iA, iB, qa, qb, qc, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, qd, qe, bi, R, iK, iL, iM, cU, s, cV, iN, iO, iP, u, cW int32
	var cX, cY, cZ, iQ, c0, iR, qf, qg, p, iS, qh, qi, iT, iU, c1, z int32
	var al, B, iV, iW, qj, qk, ql, iX, iY, qm, qn, qo, iZ, i0, qp, qq int32
	var qr, i1, i2, qs, qt, qu, i3, i4, qv, qw, qx, i5, i6, qy, qz, qA int32
	var i7, i8, qB, qC, qD, c2, bI, qE, qF, qG, qH, ai, qI, qJ, qK, c3 int32
	var i9, bJ, qL, qM, qN, ja, qO, qP, jb, jc, jd, je, bK, aj, jf, jg int32
	var jh, qQ, qR, qS, c4, ji, qT, qU, qV, bL, qW, qX, qY, qZ, ar, q0 int32
	var bM, q1, q2, q3, jj, q4, q5, jk, jl, jm, jn, q6, q7, aC, q8, jo int32
	var jp, jq, jr, q9, ra, rb, js, jt, ju, jv, jw, jx, jy, jz, jA, ch int32
	var rc, jB, rd, re, Z, c5, as, jC, jD, rf, rg, rh, c6, bN, ri, rj int32
	var rk, rl, am, rm, rn, c7, jE, bO, ro, rp, rq, jF, rr, rs, jG, jH int32
	var jI, jJ, jK, jL, rt, ru, rv, aY, jM, rw, jN, jO, rx, ry, rz, jP int32
	var jQ, jR, jS, jT, bj, jU, jV, rA, rB, rC, jW, jX, jY, jZ, bP, bQ int32
	var bR, bS, j0, j1, j2, j3, j4, aD, aE, aF, aG, aH, j5, S, T, U int32
	var V, j6, j7, j8, j9, ka, kb, ac, ad, c8, c9, da, db, at, au, av int32
	var aw, ax, ay, c, d, e, f, b, g, h, kc, kd, C, D, E, F int32
	var G, H, ke, kf, bT, bU, bV, bW, bX, bk, bl, bm, bn, bo, kg, kh int32
	var bY, bZ, b0, b1, aI, aJ, aK, aL, ki, kj, aZ, b2, b3, kk, kl, ci int32
	var cj, dc, km, kn, ko, dd, de, kp, kq, rD, rE, rF, df, dg, kr, ks int32
	var kt, ku, k, l, rG, kv, rH, rI, dh, kw, ck, rJ, kx, ky, rK, rL int32
	var rM, rN, rO, rP, kz, di int32
	var rQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kJ, nh, nq, nW, nX, n6, ow, oP, o5, pd, pJ, pK, p1, p9, qI, qJ
	_, _, _, _ = q0, q8, rm, rw
	kA = m.G0
	i = kA - 256
	m.G0 = i
	kB = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[239])))
	if dj == 0 {
		goto a6
	}
	if dj != l0 {
		goto a7
	}
	di = 0
C:
	m.G0 = i + 256
	return di
a6:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dk + 1
a8:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[239]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[240]))) = b4
	cl = 0
	if b4 != 0 {
		goto a9
	}
	k = cl
	l = 1
b:
	rG = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[239])))
	if kv == 0 {
		goto ba
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[240])))
	if k^1|base.B2i32(rI == 0) != 0 {
		ck = kv
		goto bb
	}
	dh = m.G1
	Fn6430(m, dh+88949, l, dh+3728)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[239])))
	if kw == 0 {
		goto h
	}
	ck = kw
bb:
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[239]))) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kx {
		goto h
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ky
	if ky != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
h:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[239])))
	if rP != 0 {
		goto bc
	}
	kz = -1
bd:
	di = kz
	goto C
a7:
	kC = m.G1
	kD = m.G6
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	m.Env.PyErr_SetString(m, kE, kC+98230)
	a = m.M
	di = -1
	goto C
a9:
	dm = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dm + 1
be:
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[241]))) = do
	if do == 0 {
		k = cl
		l = 1
		goto b
	}
	dp = m.G1
	dq = m.Env.PyImport_AddModuleRef(m, dp+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[242]))) = dq
	if dq == 0 {
		k = cl
		l = 1
		goto b
	}
	dr = 0
	cm = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[239])))
	kG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[241])))
	kH = m.Env.PyObject_SetAttrString(m, kF, cm+79331, kG)
	a = m.M
	if !(dr <= kH) {
		k = dr
		l = 1
		goto b
	}
	kI = m.G7
	cn = *(*int32)(unsafe.Add(a, uint32(kI)))
	if cn&-65536 == 51314688 {
		goto bf
	}
	ds = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(cn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(cn)>>(uint(ds)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = co + 88954
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = co + 50919
	dt = i + 48
	kJ = m.Env.PyOS_snprintf(m, dt, int32(200), co+70480, i+ds)
	a = m.M
	du = 1
	cp = 0
	kK = m.Env.PyErr_WarnEx(m, cp, dt, du)
	a = m.M
	if kK < cp {
		k = cp
		l = du
		goto b
	}
bf:
	dv = 0
	kL = m.G1
	dw = m.Env.PyTuple_New(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[243]))) = dw
	if dw == 0 {
		k = dv
		l = 1
		goto b
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyBytes_FromStringAndSize(m, dy+99017, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[244]))) = dz
	if dz == 0 {
		k = dx
		l = 1
		goto b
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyUnicode_FromStringAndSize(m, dB+99017, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[245]))) = dC
	if dC == 0 {
		k = dA
		l = 1
		goto b
	}
	cq = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cq, int32(14303))
	a = m.M
	if aa == cq {
		k = cq
		l = 1
		goto b
	}
	bp = aa + 16
	dD = 0
	dE = dD
	cr = dD
bg:
	kM = m.G1
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM+361360+cr))))
	a0 = dE
	b5 = kN | 65280
	aM = cr + 1
bh:
	if b5&1 == 0 {
		goto bi
	}
	kO = m.G1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO+361360+aM))))
	*(*uint8)(unsafe.Add(a, uint32(bp+a0))) = uint8(kP)
	dF = 1
	b7 = a0 + dF
	b8 = aM + dF
bj:
	if 14303 <= uint32(b7) {
		goto bk
	}
	if b5&512 == 0 {
		dE = b7
		cr = b8
		goto bg
	}
	a0 = b7
	b5 = int32(uint32(b5) >> 1)
	aM = b8
	goto bh
bk:
	if b8 != 4594 {
		goto bl
	}
	cw = 0
	b9 = cw
	cx = cw
	cy = cw
bm:
	kT = m.G1
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT+360800+b9))))
	dJ = kU & 4095
	dK = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bp+cx, dJ, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ca
	if ca == dK {
		cb = ca
		goto D
	}
	if uint32(cy) < 37 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cb = kV
D:
	if cb != 0 {
		goto bn
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	k = 0
	l = 1
	goto b
bi:
	dG = aM + 2
	kQ = m.G1
	dH = kQ + 361360 + aM
	dI = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	cs = dI & 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dH+1))))
	if dI <= -1 {
		goto bo
	}
	ct = dG
	b6 = bq
	cu = cs
E:
	cv = b6 + 3
	if cv == 0 {
		goto bp
	}
	base.MemoryCopy(m, bp+a0, bp+(a0-(cu+b6))+-3, cv)
bp:
	b7 = cv + a0
	b8 = ct
	goto bj
bo:
	if !(base.I32_extend8_s(bq) < 0) {
		ct = dG
		b6 = bq & 31
		cu = bq<<2&384 + cs
		goto E
	}
	kR = m.G1
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+361360+aM+2))))
	ct = aM + 3
	b6 = kS
	cu = bq<<7&16256 + cs
	goto E
F:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = kt
	l = ku
	goto b
bl:
	rD = m.G1
	rE = m.G6
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+69012)
	a = m.M
	df = 0
	dg = 1
	kr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kr {
		k = df
		l = dg
		goto b
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ks
	if ks != 0 {
		k = df
		l = dg
		goto b
	}
	kt = df
	ku = dg
	goto F
bq:
	kX = m.G1
	az = bp + dN
	dP = m.Env.PyBytes_FromStringAndSize(m, az, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[246]))) = dP
	if dP == 0 {
		goto i
	}
	kY = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, az+41, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[247]))) = dQ
	if dQ == 0 {
		goto i
	}
	kZ = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, az+158, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[248]))) = dR
	if dR == 0 {
		goto i
	}
	k0 = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, az+235, int32(125))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[249]))) = dS
	if dS == 0 {
		goto i
	}
	k1 = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, az+360, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[250]))) = dT
	if dT == 0 {
		goto i
	}
	k2 = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, az+449, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[251]))) = dU
	if dU == 0 {
		goto i
	}
	k3 = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, az+531, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[252]))) = dV
	if dV == 0 {
		goto i
	}
	k4 = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, az+563, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[253]))) = dW
	if dW == 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cz = 196
br:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+931972+cz)))
	k7 = m.Env.PyObject_Hash(m, k6)
	a = m.M
	if k7 == -1 {
		goto q
	}
	dZ = cz + 4
	if dZ != 780 {
		cz = dZ
		goto br
	}
	k8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	d0 = 1
	br = m.Env.PyTuple_Pack(m, d0, i)
	a = m.M
	if br == 0 {
		goto bs
	}
	d1 = m.G1
	d2 = Fn6410(m, 0, d1+786992, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[254]))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d3 {
		d5 = d2
		goto bt
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = d4
	if d4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bu:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[254])))
	d5 = la
bt:
	if d5 != 0 {
		goto H
	}
bs:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto H
	}
	k = 1
	l = d0
	goto b
bn:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW+931972+b9+196))) = cb
	dN = cx + dJ
	dO = cy + 1
	if dO != 138 {
		b9 = b9 + 4
		cx = dN
		cy = dO
		goto bm
	}
	goto bq
i:
	dd = 0
	de = 1
	kp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kp {
		k = dd
		l = de
		goto b
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kq
	if kq == 0 {
		kt = dd
		ku = de
		goto F
	}
	k = dd
	l = de
	goto b
H:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc != 0 {
		goto e
	}
	cA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[254])))
	d6 = 0
	d7 = Fn6410(m, ld, cA+787080, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[255]))) = d7
	if d7 == d6 {
		goto bv
	}
	d8 = m.G1
	d9 = 0
	ea = Fn6410(m, d9, d8+787100, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[256]))) = ea
	if ea != 0 {
		goto bw
	}
bv:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le != 0 {
		goto e
	}
bw:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[257])))
	if lg == 0 {
		goto bx
	}
	cB = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[239])))
	li = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[258])))
	lj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[259])))
	lk = m.Env.PyObject_SetAttr(m, lh, li, lj)
	a = m.M
	if lk < 0 {
		goto e
	}
bx:
	cC = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cC == 0 {
		goto e
	}
	ll = m.G1
	lm = m.Env.PyDict_GetItemString(m, cC, ll+88954)
	a = m.M
	if lm != 0 {
		goto by
	}
	eb = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[239])))
	lo = m.Env.PyDict_SetItemString(m, cC, eb+88954, ln)
	a = m.M
	if lo < 0 {
		goto e
	}
by:
	lp = Fn6411(m)
	a = m.M
	if lp < 0 {
		goto e
	}
	lq = Fn6412(m)
	a = m.M
	if lq < 0 {
		goto e
	}
	lr = Fn6413(m)
	a = m.M
	if lr < 0 {
		goto e
	}
	ls = Fn6414(m)
	a = m.M
	if ls < 0 {
		goto e
	}
	lt = Fn6415(m)
	a = m.M
	if lt < 0 {
		goto e
	}
	lu = Fn6416(m)
	a = m.M
	if lu < 0 {
		goto e
	}
	lv = Fn6417(m)
	a = m.M
	if lv < 0 {
		goto e
	}
	lw = Fn6418(m)
	a = m.M
	if lw < 0 {
		goto e
	}
	cD = m.G1
	rQ = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = rQ
	lx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[262])))
	ab = Fn6419(m, ly, i+48, 3)
	a = m.M
	if ab == 0 {
		goto e
	}
	cE = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[261])))
	ed = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[263])))
	a1 = 1
	ee = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[260])))
	a2 = Fn6420(m, ab, ee)
	a = m.M
	if a2 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ef = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[240])))
	lB = m.Env.PyDict_SetItem(m, lA, ee, a2)
	a = m.M
	if lB < ef {
		S = a1
		T = a2
		U = ef
		V = ab
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	a3 = Fn6420(m, ab, ed)
	a = m.M
	if a3 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ei = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[240])))
	lE = m.Env.PyDict_SetItem(m, lD, ed, a3)
	a = m.M
	if lE < ei {
		S = a1
		T = a3
		U = ei
		V = ab
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ej {
		goto J
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ek
	if ek != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	a4 = Fn6420(m, ab, ec)
	a = m.M
	if a4 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	el = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[240])))
	lH = m.Env.PyDict_SetItem(m, lG, ec, a4)
	a = m.M
	if lH < el {
		S = a1
		T = a4
		U = el
		V = ab
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto L
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	eq = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lI
	er = 1
	lJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[265])))
	aN = Fn6419(m, lJ, i+48, er)
	a = m.M
	if aN != 0 {
		goto bz
	}
	k = er
	l = 3
	goto b
e:
	ko = 1
	k = ko
	l = ko
	goto b
M:
	dc = 1
	km = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < km {
		k = dc
		l = ci
		goto b
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kn
	if kn != 0 {
		k = dc
		l = ci
		goto b
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	k = dc
	l = ci
	goto b
l:
	if aZ == 0 {
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kk {
		goto r
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kl
	if kl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	if b3 != 0 {
		ci = b2
		cj = b3
		goto M
	}
	k = 1
	l = b2
	goto b
k:
	ki = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ki {
		aZ = aI
		b2 = aJ
		b3 = aK
		goto l
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kj
	if kj != 0 {
		aZ = aI
		b2 = aJ
		b3 = aK
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aZ = aI
	b2 = aJ
	b3 = aK
	goto l
m:
	if b1 == 0 {
		aZ = bY
		b2 = bZ
		b3 = b0
		goto l
	}
	aI = bY
	aJ = bZ
	aK = b0
	aL = b1
	goto k
n:
	kg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kg {
		bY = bk
		bZ = bl
		b0 = bm
		b1 = bo
		goto m
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kh
	if kh != 0 {
		bY = bk
		bZ = bl
		b0 = bm
		b1 = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	bY = bk
	bZ = bl
	b0 = bm
	b1 = bo
	goto m
o:
	if bW == 0 {
		bY = bT
		bZ = bU
		b0 = bV
		b1 = bX
		goto m
	}
	bk = bT
	bl = bU
	bm = bV
	bn = bW
	bo = bX
	goto n
c:
	ke = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ke {
		bT = C
		bU = D
		bV = F
		bW = G
		bX = H
		goto o
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kf
	if kf != 0 {
		bT = C
		bU = D
		bV = F
		bW = G
		bX = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bT = C
	bU = D
	bV = F
	bW = G
	bX = H
	goto o
a:
	kc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kc {
		goto N
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kd
	if kd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	if e == 0 {
		bT = c
		bU = d
		bV = f
		bW = g
		bX = h
		goto o
	}
	C = c
	D = d
	E = e
	F = f
	G = g
	H = h
	goto c
g:
	c = at
	d = au
	e = 0
	f = av
	b = aw
	g = ax
	h = ay
	goto a
s:
	db = 0
	at = db
	au = c8
	av = c9
	aw = da
	ax = db
	ay = db
	goto g
f:
	c8 = ac
	c9 = 0
	da = ad
	goto s
O:
	kb = 0
	c = j6
	d = j7
	e = j8
	f = j9
	b = ka
	g = kb
	h = kb
	goto a
d:
	j6 = 0
	j7 = S
	j8 = T
	j9 = U
	ka = V
	goto O
bz:
	es = 3
	lK = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[264])))
	a5 = Fn6420(m, aN, et)
	a = m.M
	if a5 == 0 {
		ac = es
		ad = aN
		goto f
	}
	eu = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[240])))
	lN = m.Env.PyDict_SetItem(m, lM, et, a5)
	a = m.M
	if lN < eu {
		S = es
		T = a5
		U = eu
		V = aN
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		goto P
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ew
	if ew != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
P:
	ex = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	ez = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lO
	eA = 1
	lP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[267])))
	aO = Fn6419(m, lP, i+48, eA)
	a = m.M
	if aO == 0 {
		k = eA
		l = 4
		goto b
	}
	eB = 4
	lQ = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[266])))
	a6 = Fn6420(m, aO, eC)
	a = m.M
	if a6 == 0 {
		ac = eB
		ad = aO
		goto f
	}
	eD = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[240])))
	lT = m.Env.PyDict_SetItem(m, lS, eC, a6)
	a = m.M
	if lT < eD {
		S = eB
		T = a6
		U = eD
		V = aO
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eE {
		goto R
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF
	if eF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	eI = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lU
	eJ = 1
	lV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[269])))
	aP = Fn6419(m, lV, i+48, eJ)
	a = m.M
	if aP == 0 {
		k = eJ
		l = 5
		goto b
	}
	eK = 5
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[268])))
	a7 = Fn6420(m, aP, lX)
	a = m.M
	if a7 == 0 {
		ac = eK
		ad = aP
		goto f
	}
	eL = 0
	eM = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[240])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[270])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, a7)
	a = m.M
	if l1 < eL {
		S = eK
		T = a7
		U = eL
		V = aP
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	eR = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l2
	eS = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[269])))
	aQ = Fn6419(m, l3, i+48, eS)
	a = m.M
	if aQ == 0 {
		k = eS
		l = 6
		goto b
	}
	eT = 6
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[271])))
	a8 = Fn6420(m, aQ, l5)
	a = m.M
	if a8 == 0 {
		ac = eT
		ad = aQ
		goto f
	}
	eU = 0
	eV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[240])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[272])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, a8)
	a = m.M
	if l8 < eU {
		S = eT
		T = a8
		U = eU
		V = aQ
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	eY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eY {
		goto W
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eZ
	if eZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	e0 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l9
	e1 = 1
	ma = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[274])))
	aR = Fn6419(m, ma, i+48, e1)
	a = m.M
	if aR == 0 {
		k = e1
		l = 7
		goto b
	}
	e2 = 7
	mb = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[273])))
	a9 = Fn6420(m, aR, e3)
	a = m.M
	if a9 == 0 {
		ac = e2
		ad = aR
		goto f
	}
	e4 = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[240])))
	me = m.Env.PyDict_SetItem(m, md, e3, a9)
	a = m.M
	if me < e4 {
		S = e2
		T = a9
		U = e4
		V = aR
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	e9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mf
	fa = 1
	mg = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[276])))
	aS = Fn6419(m, mg, i+48, fa)
	a = m.M
	if aS == 0 {
		k = fa
		l = 8
		goto b
	}
	fb = 8
	mh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[275])))
	ba = Fn6420(m, aS, fc)
	a = m.M
	if ba == 0 {
		ac = fb
		ad = aS
		goto f
	}
	fd = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[240])))
	mk = m.Env.PyDict_SetItem(m, mj, fc, ba)
	a = m.M
	if mk < fd {
		S = fb
		T = ba
		U = fd
		V = aS
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aa:
	fi = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	fj = 1
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[278])))
	aT = Fn6419(m, mm, i+48, fj)
	a = m.M
	if aT == 0 {
		k = fj
		l = 9
		goto b
	}
	fk = 9
	mn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[277])))
	bb = Fn6420(m, aT, fl)
	a = m.M
	if bb == 0 {
		ac = fk
		ad = aT
		goto f
	}
	fm = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[240])))
	mq = m.Env.PyDict_SetItem(m, mp, fl, bb)
	a = m.M
	if mq < fm {
		S = fk
		T = bb
		U = fm
		V = aT
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fn {
		goto ab
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fo
	if fo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	fr = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mr
	fs = 1
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[280])))
	aU = Fn6419(m, ms, i+48, fs)
	a = m.M
	if aU == 0 {
		k = fs
		l = 10
		goto b
	}
	ft = 10
	mt = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[279])))
	bc = Fn6420(m, aU, fu)
	a = m.M
	if bc == 0 {
		ac = ft
		ad = aU
		goto f
	}
	fv = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[240])))
	mw = m.Env.PyDict_SetItem(m, mv, fu, bc)
	a = m.M
	if mw < fv {
		S = ft
		T = bc
		U = fv
		V = aU
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	fA = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mx
	cc = 1
	my = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[282])))
	aV = Fn6419(m, my, i+48, cc)
	a = m.M
	if aV == 0 {
		k = cc
		l = 11
		goto b
	}
	fB = 11
	mz = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[281])))
	bd = Fn6420(m, aV, fC)
	a = m.M
	if bd == 0 {
		ac = fB
		ad = aV
		goto f
	}
	fD = 0
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[240])))
	mC = m.Env.PyDict_SetItem(m, mB, fC, bd)
	a = m.M
	if mC < fD {
		S = fB
		T = bd
		U = fD
		V = aV
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		goto af
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	fG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fG {
		goto ag
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fH
	if fH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ag:
	fI = 0
	cd = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[243])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[283])))
	mE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[284])))
	mF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[285])))
	v = Fn6421(m, fI, mD, fJ, fJ, mE, mF)
	a = m.M
	if v == 0 {
		k = cc
		l = 14
		goto b
	}
	Y = 59
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c8 = Y
		c9 = fI
		da = v
		goto s
	}
	fK = 0
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[286])))
	mI = m.G5
	mJ = m.Env.PyDict_SetItem(m, w, mH, mI)
	a = m.M
	if mJ < fK {
		S = Y
		T = w
		U = fK
		V = v
		goto d
	}
	fL = 0
	fM = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[287])))
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[288])))
	mM = m.Env.PyDict_SetItem(m, w, mK, mL)
	a = m.M
	if mM < fL {
		S = Y
		T = w
		U = fL
		V = v
		goto d
	}
	fN = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[289])))
	mP = m.G5
	mQ = m.Env.PyDict_SetItem(m, w, mO, mP)
	a = m.M
	if mQ < fN {
		S = Y
		T = w
		U = fN
		V = v
		goto d
	}
	cF = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[290])))
	mT = m.G5
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < cF {
		S = Y
		T = w
		U = cF
		V = v
		goto d
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		S = Y
		T = w
		U = cF
		V = v
		goto d
	}
	fO = 0
	fP = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[286])))
	mW = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[291])))
	mX = m.Env.PyDict_SetItem(m, I, mV, mW)
	a = m.M
	if mX < fO {
		aD = Y
		aE = w
		aF = fO
		aG = v
		aH = I
		goto j
	}
	fQ = 0
	fR = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[292])))
	mZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[293])))
	m0 = m.Env.PyDict_SetItem(m, I, mY, mZ)
	a = m.M
	if m0 < fQ {
		aD = Y
		aE = w
		aF = fQ
		aG = v
		aH = I
		goto j
	}
	fS = 0
	fT = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[294])))
	m2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[295])))
	m3 = m.Env.PyDict_SetItem(m, I, m1, m2)
	a = m.M
	if m3 < fS {
		aD = Y
		aE = w
		aF = fS
		aG = v
		aH = I
		goto j
	}
	fU = 0
	fV = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[287])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[296])))
	m6 = m.Env.PyDict_SetItem(m, I, m4, m5)
	a = m.M
	if m6 < fU {
		aD = Y
		aE = w
		aF = fU
		aG = v
		aH = I
		goto j
	}
	fW = 0
	fX = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[289])))
	m8 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[297])))
	m9 = m.Env.PyDict_SetItem(m, I, m7, m8)
	a = m.M
	if m9 < fW {
		aD = Y
		aE = w
		aF = fW
		aG = v
		aH = I
		goto j
	}
	fY = 0
	fZ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[290])))
	nb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[298])))
	nc = m.Env.PyDict_SetItem(m, I, na, nb)
	a = m.M
	if nc < fY {
		aD = Y
		aE = w
		aF = fY
		aG = v
		aH = I
		goto j
	}
	cG = 0
	bs = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[299])))
	ne = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[284])))
	nf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[240])))
	ng = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[300])))
	ak = Fn6422(m, bs+786832, cG, nd, ne, nf, ng)
	a = m.M
	if ak == cG {
		aD = Y
		aE = w
		aF = cG
		aG = v
		aH = I
		goto j
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = w
	f0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = f0 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = I
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = f1 + 1
bB:
	f2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f2 {
		goto ah
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f3
	if f3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	f4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ni = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nj = m.G23
	nk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[301])))
	if ni != nj {
		goto bC
	}
	nl = m.Env.PyDict_SetItem(m, v, f6, ak)
	a = m.M
	f7 = nl
bD:
	f8 = 0
	if f7 < f8 {
		j1 = Y
		j2 = f8
		j3 = ak
		goto aj
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f9 {
		goto ak
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga
	if ga != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	gb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[243])))
	no = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[283])))
	gc = 14
	np = m.G10
	aW = Fn6423(m, np, no, nn, v)
	a = m.M
	if aW == 0 {
		ac = gc
		ad = v
		goto f
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	gd = 0
	ge = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[240])))
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[283])))
	nt = m.Env.PyDict_SetItem(m, nr, ns, aW)
	a = m.M
	if nt < gd {
		j1 = gc
		j2 = gd
		j3 = aW
		goto aj
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gf {
		goto al
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg
	if gg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto am
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[283])))
	be = Fn6424(m, nv)
	a = m.M
	if be != 0 {
		goto bE
	}
	k = cc
	l = 162
	goto b
j:
	j5 = 0
	c = j5
	d = aD
	e = aE
	f = aF
	b = aG
	g = aH
	h = j5
	goto a
bC:
	nm = m.Env.PyObject_SetItem(m, v, f6, ak)
	a = m.M
	f7 = nm
	goto bD
aj:
	j4 = 0
	at = j4
	au = j1
	av = j2
	aw = v
	ax = j4
	ay = j3
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = be
	cH = 0
	gj = 162
	O = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if O == cH {
		c8 = gj
		c9 = cH
		da = be
		goto s
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
an:
	gm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gm + 1
bF:
	x = Fn6425(m, O)
	a = m.M
	if x == 0 {
		gn = 0
		at = gn
		au = gj
		av = cH
		aw = O
		ax = gn
		ay = O
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gp {
		goto ao
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gq
	if gq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	J = Fn6426(m, x)
	a = m.M
	if J == 0 {
		gr = 0
		bk = gr
		bl = 162
		bm = gr
		bn = x
		bo = O
		goto n
	}
	bt = 162
	cI = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[302])))
	nw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[284])))
	nx = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[303])))
	y = Fn6421(m, J, x, gs, gs, nw, nx)
	a = m.M
	if y == 0 {
		gt = 0
		at = gt
		au = bt
		av = gt
		aw = J
		ax = x
		ay = O
		goto g
	}
	if x == O {
		goto bG
	}
	gu = 0
	ny = m.G1
	nz = m.Env.PyDict_SetItemString(m, y, ny+79663, O)
	a = m.M
	if !(gu <= nz) {
		c = 0
		d = bt
		e = y
		f = gu
		b = J
		g = x
		h = O
		goto a
	}
bG:
	gv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gv {
		goto ap
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gw
	if gw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	ce = 0
	W = m.Env.PyList_New(m, ce)
	a = m.M
	if W == ce {
		aD = bt
		aE = y
		aF = ce
		aG = J
		aH = x
		goto j
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		c = 0
		d = 226
		e = y
		f = ce
		b = J
		g = x
		h = W
		goto a
	}
	gx = 0
	gy = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[286])))
	nB = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[304])))
	nC = m.Env.PyDict_SetItem(m, K, nA, nB)
	a = m.M
	if !(gx <= nC) {
		c = K
		d = 226
		e = y
		f = gx
		b = J
		g = x
		h = W
		goto a
	}
	gz = 0
	gA = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[292])))
	nE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[293])))
	nF = m.Env.PyDict_SetItem(m, K, nD, nE)
	a = m.M
	if !(gz <= nF) {
		c = K
		d = 226
		e = y
		f = gz
		b = J
		g = x
		h = W
		goto a
	}
	gB = 0
	gC = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[294])))
	nH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[305])))
	nI = m.Env.PyDict_SetItem(m, K, nG, nH)
	a = m.M
	if !(gB <= nI) {
		c = K
		d = 226
		e = y
		f = gB
		b = J
		g = x
		h = W
		goto a
	}
	gD = 0
	gE = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[287])))
	nK = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[296])))
	nL = m.Env.PyDict_SetItem(m, K, nJ, nK)
	a = m.M
	if !(gD <= nL) {
		c = K
		d = 226
		e = y
		f = gD
		b = J
		g = x
		h = W
		goto a
	}
	gF = 0
	gG = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[289])))
	nN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[297])))
	nO = m.Env.PyDict_SetItem(m, K, nM, nN)
	a = m.M
	if !(gF <= nO) {
		c = K
		d = 226
		e = y
		f = gF
		b = J
		g = x
		h = W
		goto a
	}
	gH = 0
	gI = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[290])))
	nQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[306])))
	nR = m.Env.PyDict_SetItem(m, K, nP, nQ)
	a = m.M
	if !(gH <= nR) {
		c = K
		d = 226
		e = y
		f = gH
		b = J
		g = x
		h = W
		goto a
	}
	gJ = 0
	bu = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[307])))
	nT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[284])))
	nU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[240])))
	nV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[308])))
	ae = Fn6422(m, bu+786848, gJ, nS, nT, nU, nV)
	a = m.M
	if ae == 0 {
		c = K
		d = 226
		e = y
		f = gJ
		b = J
		g = x
		h = W
		goto a
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	nX = m.Env.PyList_Append(m, W, ae)
	a = m.M
	nY = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cJ
	gK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = K
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
	if bv == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	nZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n0 = m.G23
	n1 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[301])))
	if nZ != n0 {
		goto bI
	}
	n2 = m.Env.PyDict_SetItem(m, y, gL, ae)
	a = m.M
	gM = n2
bJ:
	gN = 0
	if gN <= gM {
		goto bK
	}
	c = gN
	d = 226
	e = y
	f = ae
	b = J
	g = x
	h = W
	goto a
bI:
	n3 = m.Env.PyObject_SetItem(m, y, gL, ae)
	a = m.M
	gM = n3
	goto bJ
bK:
	gO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[302])))
	aA = Fn6423(m, J, n5, x, y)
	a = m.M
	if aA == 0 {
		gQ = 0
		c = gQ
		d = bt
		e = y
		f = gQ
		b = J
		g = x
		h = W
		goto a
	}
	n6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	Fn6427(m, W, aA)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gR {
		goto ar
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gS
	if gS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	gT = 0
	gU = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[240])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[302])))
	n9 = m.Env.PyDict_SetItem(m, n7, n8, aA)
	a = m.M
	if !(gT <= n9) {
		c = gT
		d = bt
		e = y
		f = aA
		b = J
		g = x
		h = 0
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		goto at
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gZ {
		goto au
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g0
	if g0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g1 {
		goto av
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g2
	if g2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[275])))
	bf = Fn6424(m, ob)
	a = m.M
	if bf == 0 {
		k = 1
		l = 330
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bf
	P = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if P == 0 {
		cK = 0
		bk = cK
		bl = 330
		bm = cK
		bn = bf
		bo = cK
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aw:
	g5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g5 + 1
bL:
	cf = 330
	n = Fn6425(m, P)
	a = m.M
	if n == 0 {
		cL = 0
		at = cL
		au = cf
		av = cL
		aw = P
		ax = P
		ay = cL
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto ax
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	g8 = 0
	q = Fn6426(m, n)
	a = m.M
	if q == 0 {
		j6 = g8
		j7 = cf
		j8 = n
		j9 = 0
		ka = P
		goto O
	}
	cM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[268])))
	oc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[284])))
	od = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[310])))
	j = Fn6421(m, q, n, g9, g9, oc, od)
	a = m.M
	if j == 0 {
		ha = 0
		c = g8
		d = cf
		e = n
		f = ha
		b = P
		g = q
		h = ha
		goto a
	}
	if n == P {
		goto bM
	}
	hb = 0
	oe = m.G1
	of = m.Env.PyDict_SetItemString(m, j, oe+79663, P)
	a = m.M
	if !(hb <= of) {
		c = hb
		d = cf
		e = n
		f = j
		b = P
		g = q
		h = 0
		goto a
	}
bM:
	hc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hc {
		goto ay
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hd
	if hd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N != 0 {
		goto bN
	}
	bP = 343
	bQ = n
	bR = j
	bS = q
p:
	j0 = 0
	C = j0
	D = bP
	E = bQ
	F = bR
	G = bS
	H = j0
	goto c
bN:
	he = 0
	bg = 343
	hf = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[311])))
	oh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[312])))
	oi = m.Env.PyDict_SetItem(m, N, og, oh)
	a = m.M
	if !(he <= oi) {
		c = he
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hg = 0
	hh = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[313])))
	ok = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[314])))
	ol = m.Env.PyDict_SetItem(m, N, oj, ok)
	a = m.M
	if !(hg <= ol) {
		c = hg
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hi = 0
	hj = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[315])))
	on = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[316])))
	oo = m.Env.PyDict_SetItem(m, N, om, on)
	a = m.M
	if !(hi <= oo) {
		c = hi
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hk = 0
	hl = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[317])))
	oq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[318])))
	or = m.Env.PyDict_SetItem(m, N, op, oq)
	a = m.M
	if !(hk <= or) {
		c = hk
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hm = 0
	bw = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[319])))
	ot = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[284])))
	ou = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[240])))
	ov = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[320])))
	X = Fn6422(m, bw+786864, hm, os, ot, ou, ov)
	a = m.M
	if X == 0 {
		c = hm
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	bx = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[321])))
	hn = m.Env.PyObject_CallObject(m, oy, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = hn
	if hn == bx {
		c = bx
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	ho = 353
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[272])))
	by = Fn6424(m, oA)
	a = m.M
	if by == 0 {
		c = bx
		d = ho
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	hp = Fn6428(m, by, i+52, -2147483648)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hq {
		goto az
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hr
	if hr != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
az:
	if hp == 0 {
		c = bx
		d = ho
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = N
	oB = *(*int32)(unsafe.Add(a, uint32(X)+56))
	*(*int32)(unsafe.Add(a, uint32(oB)+8)) = hp
	oC = m.G2
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = oC + 3445
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
	if bz == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	oD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oE = m.G23
	oF = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[301])))
	if oD != oE {
		goto bO
	}
	oG = m.Env.PyDict_SetItem(m, j, hs, X)
	a = m.M
	ht = oG
bP:
	hu = 0
	if hu <= ht {
		goto bQ
	}
	C = hu
	D = 343
	E = n
	F = j
	G = q
	H = X
	goto c
bO:
	oH = m.Env.PyObject_SetItem(m, j, hs, X)
	a = m.M
	ht = oH
	goto bP
bQ:
	hv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hv {
		goto aA
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hw
	if hw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	cN = 401
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		bP = cN
		bQ = n
		bR = j
		bS = q
		goto p
	}
	hx = 0
	hy = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[322])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[266])))
	oK = m.Env.PyDict_SetItem(m, an, oI, oJ)
	a = m.M
	if oK < hx {
		C = hx
		D = cN
		E = n
		F = j
		G = q
		H = an
		goto c
	}
	cO = 0
	bA = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[323])))
	oM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[284])))
	oN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[240])))
	oO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[324])))
	ao = Fn6422(m, bA+786880, cO, oL, oM, oN, oO)
	a = m.M
	if ao == cO {
		C = cO
		D = cN
		E = n
		F = j
		G = q
		H = an
		goto c
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bB {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bB + 1
	if bB == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oR = m.G23
	oS = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[325])))
	if oQ != oR {
		goto bR
	}
	oT = m.Env.PyDict_SetItem(m, j, hz, ao)
	a = m.M
	hA = oT
bS:
	hB = 0
	if hB <= hA {
		goto bT
	}
	c = hB
	d = 401
	e = n
	f = j
	b = ao
	g = q
	h = 0
	goto a
bR:
	oU = m.Env.PyObject_SetItem(m, j, hz, ao)
	a = m.M
	hA = oU
	goto bS
bT:
	hC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hC {
		goto aB
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hD
	if hD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		bP = 423
		bQ = n
		bR = j
		bS = q
		goto p
	}
	hE = 0
	cP = 423
	hF = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[326])))
	oW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[279])))
	oX = m.Env.PyDict_SetItem(m, af, oV, oW)
	a = m.M
	if !(hE <= oX) {
		c = hE
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	cQ = 0
	hG = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[322])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[327])))
	o0 = m.Env.PyDict_SetItem(m, af, oY, oZ)
	a = m.M
	if !(cQ <= o0) {
		c = cQ
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	bC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[328])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[284])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[240])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[329])))
	ap = Fn6422(m, bC+786896, 8, o1, o2, o3, o4)
	a = m.M
	if ap == 0 {
		c = cQ
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
	if bD == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	o6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o7 = m.G23
	o8 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[330])))
	if o6 != o7 {
		goto bU
	}
	o9 = m.Env.PyDict_SetItem(m, j, hH, ap)
	a = m.M
	hI = o9
bV:
	hJ = 0
	if hJ <= hI {
		goto bW
	}
	C = hJ
	D = 423
	E = n
	F = j
	G = q
	H = ap
	goto c
bU:
	pa = m.Env.PyObject_SetItem(m, j, hH, ap)
	a = m.M
	hI = pa
	goto bV
bW:
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	hM = 330
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[268])))
	aX = Fn6423(m, q, pc, n, j)
	a = m.M
	if aX == 0 {
		bP = hM
		bQ = n
		bR = j
		bS = q
		goto p
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	hN = 0
	hO = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[240])))
	pf = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[268])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aX)
	a = m.M
	if pg < hN {
		C = hN
		D = hM
		E = n
		F = j
		G = q
		H = aX
		goto c
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hP {
		goto aD
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hQ
	if hQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hR {
		goto aE
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hS
	if hS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hT {
		goto aF
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hU
	if hU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	hV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hV {
		goto aG
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hW
	if hW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[268])))
	bh = Fn6424(m, pi)
	a = m.M
	if bh == 0 {
		k = 1
		l = 433
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bh
	hX = 433
	hY = 0
	Q = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if Q != 0 {
		goto bX
	}
	cW = hX
	cX = bh
	cY = 0
	cZ = hY
aH:
	iQ = 0
	C = iQ
	D = cW
	E = cX
	F = iQ
	G = cY
	H = cZ
	goto c
bY:
	c0 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[331])))
	qf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[284])))
	qg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[332])))
	p = Fn6421(m, u, s, iR, iR, qf, qg)
	a = m.M
	if p != 0 {
		goto bZ
	}
	C = 0
	D = cU
	E = R
	F = u
	G = iP
	H = s
	goto c
bX:
	hZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hZ {
		goto aI
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h0
	if h0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aI:
	h1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = h1 + 1
b0:
	r = Fn6425(m, Q)
	a = m.M
	if r == 0 {
		cW = hX
		cX = Q
		cY = Q
		cZ = hY
		goto aH
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	t = Fn6426(m, r)
	a = m.M
	if t == 0 {
		h4 = 0
		bk = h4
		bl = 433
		bm = r
		bn = Q
		bo = h4
		goto n
	}
	cg = 433
	cR = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[333])))
	pj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[284])))
	pk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[334])))
	o = Fn6421(m, t, r, h5, h5, pj, pk)
	a = m.M
	if o == 0 {
		bP = cg
		bQ = t
		bR = r
		bS = Q
		goto p
	}
	if r == Q {
		goto b1
	}
	h6 = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, o, pl+79663, Q)
	a = m.M
	if pm < h6 {
		C = h6
		D = cg
		E = t
		F = r
		G = Q
		H = o
		goto c
	}
b1:
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	cS = 0
	A = m.Env.PyList_New(m, cS)
	a = m.M
	if A == 0 {
		C = cS
		D = cg
		E = t
		F = r
		G = 0
		H = o
		goto c
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		C = cS
		D = 442
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	h9 = 0
	ia = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[335])))
	po = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[336])))
	pp = m.Env.PyDict_SetItem(m, L, pn, po)
	a = m.M
	if !(h9 <= pp) {
		c = h9
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ib = 0
	ic = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[313])))
	pr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[314])))
	ps = m.Env.PyDict_SetItem(m, L, pq, pr)
	a = m.M
	if !(ib <= ps) {
		c = ib
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	id = 0
	ie = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[337])))
	pu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[338])))
	pv = m.Env.PyDict_SetItem(m, L, pt, pu)
	a = m.M
	if !(id <= pv) {
		c = id
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ig = 0
	ih = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[315])))
	px = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[316])))
	py = m.Env.PyDict_SetItem(m, L, pw, px)
	a = m.M
	if !(ig <= py) {
		c = ig
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ii = 0
	ij = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[317])))
	pA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[318])))
	pB = m.Env.PyDict_SetItem(m, L, pz, pA)
	a = m.M
	if !(ii <= pB) {
		c = ii
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ik = 0
	il = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[339])))
	pD = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[340])))
	pE = m.Env.PyDict_SetItem(m, L, pC, pD)
	a = m.M
	if !(ik <= pE) {
		c = ik
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	bE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[341])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[284])))
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[240])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[342])))
	ag = Fn6422(m, bE+786912, 0, pF, pG, pH, pI)
	a = m.M
	if ag == 0 {
		c = 0
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	pK = m.Env.PyList_Append(m, A, ag)
	a = m.M
	pL = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = cT
	im = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < im {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = im + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = L
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	if bF == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	pM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pN = m.G23
	pO = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[301])))
	if pM != pN {
		goto b3
	}
	pP = m.Env.PyDict_SetItem(m, o, in, ag)
	a = m.M
	io = pP
b4:
	if 0 <= io {
		goto b5
	}
	C = ag
	D = 442
	E = t
	F = r
	G = A
	H = o
	goto c
b3:
	pQ = m.Env.PyObject_SetItem(m, o, in, ag)
	a = m.M
	io = pQ
	goto b4
b5:
	ip = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ip {
		goto aL
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iq
	if iq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aL:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		C = 0
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	ir = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[326])))
	pS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[279])))
	pT = m.Env.PyDict_SetItem(m, ah, pR, pS)
	a = m.M
	if !(0 <= pT) {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	is = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[322])))
	pV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[327])))
	pW = m.Env.PyDict_SetItem(m, ah, pU, pV)
	a = m.M
	if !(0 <= pW) {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	bG = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[344])))
	pY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[284])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[240])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[345])))
	aq = Fn6422(m, bG+786928, 8, pX, pY, pZ, p0)
	a = m.M
	if aq == 0 {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = ah
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
	if bH == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	p2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p3 = m.G23
	p4 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[330])))
	if p2 != p3 {
		goto b6
	}
	p5 = m.Env.PyDict_SetItem(m, o, it, aq)
	a = m.M
	iu = p5
b7:
	iv = 0
	if iv <= iu {
		goto b8
	}
	c = iv
	d = 536
	e = t
	f = r
	b = aq
	g = A
	h = o
	goto a
b6:
	p6 = m.Env.PyObject_SetItem(m, o, it, aq)
	a = m.M
	iu = p6
	goto b7
b8:
	iw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[333])))
	aB = Fn6423(m, t, p8, r, o)
	a = m.M
	if aB == 0 {
		C = 0
		D = cg
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Fn6427(m, A, aB)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		goto aN
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	iA = 0
	iB = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[240])))
	qb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[333])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, aB)
	a = m.M
	if !(iA <= qc) {
		c = iA
		d = 433
		e = t
		f = r
		b = aB
		g = 0
		h = o
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		goto aP
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	iI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iI {
		goto aR
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iJ
	if iJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[268])))
	bi = Fn6424(m, qe)
	a = m.M
	if bi == 0 {
		k = 1
		l = 547
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bi
	R = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if R == 0 {
		ci = 547
		cj = bi
		goto M
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	iM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = iM + 1
b9:
	cU = 547
	s = Fn6425(m, R)
	a = m.M
	if s == 0 {
		cV = 0
		C = cV
		D = cU
		E = R
		F = R
		G = cV
		H = cV
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iN {
		goto aT
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iO
	if iO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	iP = 0
	u = Fn6426(m, s)
	a = m.M
	if u != 0 {
		goto bY
	}
	cW = cU
	cX = R
	cY = iP
	cZ = s
	goto aH
bZ:
	if s == R {
		goto ca
	}
	iS = 0
	qh = m.G1
	qi = m.Env.PyDict_SetItemString(m, p, qh+79663, R)
	a = m.M
	if qi < iS {
		jY = iS
		jZ = R
		goto aU
	}
ca:
	iT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	c1 = 0
	z = m.Env.PyList_New(m, c1)
	a = m.M
	if z != 0 {
		goto cb
	}
	at = c1
	au = 547
	av = u
	aw = p
	ax = 0
	ay = s
	goto g
aU:
	c = jY
	d = 547
	e = jZ
	f = u
	b = p
	g = 0
	h = s
	goto a
cb:
	al = 553
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = c1
		d = al
		e = z
		f = u
		b = p
		g = 0
		h = s
		goto a
	}
	iV = 0
	iW = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[346])))
	qk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[347])))
	ql = m.Env.PyDict_SetItem(m, B, qj, qk)
	a = m.M
	if ql < iV {
		c = iV
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	iX = 0
	iY = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[335])))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[348])))
	qo = m.Env.PyDict_SetItem(m, B, qm, qn)
	a = m.M
	if qo < iX {
		c = iX
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	iZ = 0
	i0 = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[339])))
	qq = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[340])))
	qr = m.Env.PyDict_SetItem(m, B, qp, qq)
	a = m.M
	if qr < iZ {
		c = iZ
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i1 = 0
	i2 = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[313])))
	qt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[314])))
	qu = m.Env.PyDict_SetItem(m, B, qs, qt)
	a = m.M
	if qu < i1 {
		c = i1
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i3 = 0
	i4 = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[337])))
	qw = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[349])))
	qx = m.Env.PyDict_SetItem(m, B, qv, qw)
	a = m.M
	if qx < i3 {
		c = i3
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i5 = 0
	i6 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[315])))
	qz = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[316])))
	qA = m.Env.PyDict_SetItem(m, B, qy, qz)
	a = m.M
	if qA < i5 {
		c = i5
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i7 = 0
	i8 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[317])))
	qC = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[318])))
	qD = m.Env.PyDict_SetItem(m, B, qB, qC)
	a = m.M
	if qD < i7 {
		c = i7
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	c2 = 0
	bI = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[350])))
	qF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[284])))
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[240])))
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[351])))
	ai = Fn6422(m, bI+786944, c2, qE, qF, qG, qH)
	a = m.M
	if ai == c2 {
		c = c2
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	qI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	qJ = m.Env.PyList_Append(m, z, ai)
	a = m.M
	qK = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = c3
	i9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i9 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i9 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = B
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
	if bJ == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	qL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qM = m.G23
	qN = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[301])))
	if qL != qM {
		goto cd
	}
	qO = m.Env.PyDict_SetItem(m, p, ja, ai)
	a = m.M
	jb = qO
ce:
	jc = 0
	if jc <= jb {
		goto cf
	}
	c = ai
	d = al
	e = z
	f = u
	b = p
	g = jc
	h = s
	goto a
cd:
	qP = m.Env.PyObject_SetItem(m, p, ja, ai)
	a = m.M
	jb = qP
	goto ce
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jd {
		goto aW
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = je
	if je != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aW:
	bK = 642
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		jf = 0
		c = jf
		d = bK
		e = z
		f = u
		b = p
		g = jf
		h = s
		goto a
	}
	jg = 0
	jh = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[326])))
	qR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[279])))
	qS = m.Env.PyDict_SetItem(m, aj, qQ, qR)
	a = m.M
	if qS < jg {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = jg
		h = s
		goto a
	}
	c4 = 0
	ji = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[322])))
	qU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[327])))
	qV = m.Env.PyDict_SetItem(m, aj, qT, qU)
	a = m.M
	if qV < c4 {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = c4
		h = s
		goto a
	}
	bL = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[353])))
	qX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[284])))
	qY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[240])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[354])))
	ar = Fn6422(m, bL+786960, 8, qW, qX, qY, qZ)
	a = m.M
	if ar == 0 {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = c4
		h = s
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aj
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
	if bM == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	q1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q2 = m.G23
	q3 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[330])))
	if q1 != q2 {
		goto cg
	}
	q4 = m.Env.PyDict_SetItem(m, p, jj, ar)
	a = m.M
	jk = q4
ch:
	jl = 0
	if jl <= jk {
		goto ci
	}
	c = jl
	d = bK
	e = z
	f = u
	b = p
	g = ar
	h = s
	goto a
cg:
	q5 = m.Env.PyObject_SetItem(m, p, jj, ar)
	a = m.M
	jk = q5
	goto ch
ci:
	jm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jm {
		goto aX
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jn
	if jn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[331])))
	aC = Fn6423(m, u, q7, s, p)
	a = m.M
	if aC == 0 {
		jY = 0
		jZ = z
		goto aU
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Fn6427(m, z, aC)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aY:
	jq = 0
	jr = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[240])))
	ra = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[331])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aC)
	a = m.M
	if !(jq <= rb) {
		at = jq
		au = 547
		av = u
		aw = p
		ax = aC
		ay = s
		goto g
	}
	js = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < js {
		goto aZ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jt
	if jt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	ju = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ju {
		goto a0
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jv
	if jv != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	jw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jw {
		goto a1
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jx
	if jx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a1:
	jy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jy {
		goto a2
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jz
	if jz != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	jA = 0
	ch = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[243])))
	jB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[355])))
	rd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[284])))
	re = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[356])))
	Z = Fn6421(m, jA, rc, jB, jB, rd, re)
	a = m.M
	if Z == 0 {
		k = 1
		l = 653
		goto b
	}
	c5 = 666
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		aI = jA
		aJ = c5
		aK = 0
		aL = Z
		goto k
	}
	jC = 0
	jD = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[337])))
	rg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[357])))
	rh = m.Env.PyDict_SetItem(m, as, rf, rg)
	a = m.M
	if rh < jC {
		aI = jC
		aJ = c5
		aK = as
		aL = Z
		goto k
	}
	c6 = 0
	bN = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[358])))
	rj = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[284])))
	rk = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[240])))
	rl = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[359])))
	am = Fn6422(m, bN+786976, c6, ri, rj, rk, rl)
	a = m.M
	if am == c6 {
		aI = c6
		aJ = c5
		aK = as
		aL = Z
		goto k
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	rn = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = c7
	jE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jE + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = as
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	if bO == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	ro = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rp = m.G23
	rq = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[301])))
	if ro != rp {
		goto ck
	}
	rr = m.Env.PyDict_SetItem(m, Z, jF, am)
	a = m.M
	jG = rr
cl:
	jH = 0
	if jH <= jG {
		goto cm
	}
	jI = 0
	at = jI
	au = 666
	av = jH
	aw = am
	ax = jI
	ay = Z
	goto g
ck:
	rs = m.Env.PyObject_SetItem(m, Z, jF, am)
	a = m.M
	jG = rs
	goto cl
cm:
	jJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jJ {
		goto a3
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jK
	if jK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	jL = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[243])))
	ru = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[355])))
	rv = m.G10
	aY = Fn6423(m, rv, ru, rt, Z)
	a = m.M
	if aY == 0 {
		jM = 0
		aI = jM
		aJ = 653
		aK = jM
		aL = Z
		goto k
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jN = 0
	jO = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[240])))
	ry = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[355])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, aY)
	a = m.M
	if !(jN <= rz) {
		jP = 0
		at = jP
		au = 653
		av = jN
		aw = aY
		ax = jP
		ay = Z
		goto g
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jQ {
		goto a4
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jR
	if jR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a4:
	jS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jS {
		goto a5
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jT
	if jT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a5:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto e
	}
	jU = 0
	jV = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[240])))
	rB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[361])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, bj)
	a = m.M
	if !(jU <= rC) {
		aI = jU
		aJ = 1
		aK = 0
		aL = bj
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jW {
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jX
	if jX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto h
ba:
	rK = m.Env.PyErr_Occurred(m)
	a = m.M
	if rK != 0 {
		goto h
	}
	rL = m.G1
	rM = m.G3
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	m.Env.PyErr_SetString(m, rN, rL+88949)
	a = m.M
	goto h
bc:
	kz = 0
	goto bd
}
func Fn7501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var pd, b, gf, dk, gg, pe, gh, gi, cb, pf, pg, gj, gk, gl, gm, gn int32
	var n, gp, ph, gq, pi, gr, pj, pk, aZ, d8, pl, gs, gt, gu, pm, dl int32
	var pn, gv, po, pp, as, d9, gw, gx, gy, gz, pq, pr, ps, pt, bN, gA int32
	var gB, pu, gC, pv, pw, az, gD, px, py, gE, pz, pA, pB, at, q, gF int32
	var gG, ea, gH, gI, gJ, gK, pC, pD, pE, pF, h, gL, gM, cc, pG, pH int32
	var pI, pJ, f, gN, j, gO, gP, a0, pK, eb, gQ, pL, pM, cd, gR, pN int32
	var pO, gS, pP, pQ, pR, C, aA, gT, pS, pT, gU, gV, gW, gX, gY, dm int32
	var a1, pU, gZ, bO, pV, ec, dn, do, dp, g0, k, dq, ce, g1, dr, a2 int32
	var c, a3, e, a4, D, a5, aB, a6, t, a7, r, a8, i, a9, A, ba int32
	var E, bb, pW, pX, g2, pY, ed, g3, ee, g4, g5, ef, eg, g6, g7, pZ int32
	var p0, p1, g8, g9, ha, hb, hc, p2, eh, p3, cf, hd, he, p4, p5, p6 int32
	var hf, aC, p7, hg, p8, hh, p9, qa, aD, hi, hj, qb, qc, cg, ch, hk int32
	var hl, ei, hm, hn, aT, bc, ds, dt, ho, bd, hp, hq, hr, hs, qd, ht int32
	var qe, hu, qf, qg, hv, hw, hx, hy, hz, qh, qi, hA, qj, qk, ql, aU int32
	var qm, hB, qn, hC, qo, qp, hD, hE, hF, hG, hH, hI, qq, qr, be, qs int32
	var hJ, qt, hK, qu, qv, hL, hM, hN, hO, qw, hP, qx, hQ, qy, qz, bf int32
	var hR, qA, qB, hS, hT, hU, ej, du, dv, dw, bg, d, dx, hV, hW, hX int32
	var hY, hZ, h0, qC, qD, bP, ek, h1, h2, h3, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, h4, h5, qM, bQ, bh, o, h6, h7, h8, qN, qO, h9, qP, qQ int32
	var qR, bR, el, ia, qS, l, ib, ic, id, ie, ig, qT, em, qU, ci, ih int32
	var ii, qV, qW, qX, ij, aE, qY, ik, qZ, il, q0, q1, aF, im, in, q2 int32
	var io, q3, ip, q4, q5, aG, cj, iq, ir, q6, q7, q8, is, it, u, iu int32
	var iv, iw, ix, iy, q9, ra, iz, rb, rc, rd, g, p, bS, iA, iB, re int32
	var ck, rf, rg, en, rh, ri, rj, rk, iC, aH, rl, rm, rn, ro, rp, eo int32
	var iD, iE, iF, iG, rq, cl, rr, rs, ep, rt, ru, rv, rw, iH, aI, rx int32
	var ry, rz, rA, rB, eq, iI, iJ, iK, iL, rC, iM, rD, iN, rE, rF, ag int32
	var er, iO, rG, rH, iP, rI, rJ, rK, aJ, iQ, iR, iS, iT, rL, rM, rN int32
	var rO, F, iU, iV, iW, iX, iY, iZ, i0, rP, es, rQ, cm, i1, i2, rR int32
	var rS, rT, i3, v, i4, rU, et, rV, cn, i5, i6, rW, rX, rY, i7, J int32
	var i8, rZ, eu, r0, co, i9, ja, r1, r2, r3, jb, aK, r4, jc, r5, jd int32
	var r6, r7, G, bi, je, jf, jg, jh, r8, r9, w, ji, jj, sa, sb, sc int32
	var sd, jk, jl, jm, se, cp, sf, sg, ev, sh, si, sj, sk, jn, aL, sl int32
	var sm, sn, so, sp, ew, jo, jp, jq, jr, js, sq, sr, ss, st, jt, su int32
	var ex, sv, cq, ju, jv, sw, sx, sy, jw, s, jx, jy, sz, sA, jz, sB int32
	var sC, sD, bT, aV, dy, sE, sF, bj, jA, jB, jC, jD, jE, jF, jG, sG int32
	var ey, sH, cr, jH, jI, sI, sJ, sK, jJ, au, jK, jL, jM, jN, sL, sM int32
	var sN, sO, H, jO, jP, K, ez, jQ, sP, sQ, jR, sR, sS, sT, bk, jS int32
	var jT, sU, sV, sW, jU, jV, eA, sX, sY, sZ, s0, s1, s2, jW, jX, s3 int32
	var jY, s4, jZ, s5, s6, j0, s7, s8, s9, ta, j1, eB, j2, j3, j4, j5 int32
	var av, j6, j7, j8, j9, ka, tb, tc, td, te, bl, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, bm, ko, kp, aW, kq, cs, eC, I int32
	var tf, tg, dz, ct, kr, ks, kt, ku, th, kv, eD, ti, kw, kx, cu, bn int32
	var ky, cv, kz, eE, kA, kB, kC, kD, kE, kF, kG, kH, aw, eF, kI, kJ int32
	var kK, kL, tj, tk, tl, tm, bo, kM, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, eG, eH, kW, kX, kY, kZ, k0, cw, cx, cy, cz, cA, cB, cC, cD int32
	var eI, eJ, eK, eL, dA, eM, eN, k1, tn, eO, to, cE, k2, k3, tp, tq int32
	var tr, k4, x, k5, ts, eP, tt, cF, k6, k7, tu, tv, tw, k8, aM, k9 int32
	var tx, eQ, ty, cG, la, lb, tz, tA, tB, lc, aN, tC, ld, tD, le, tE int32
	var tF, ah, cH, lf, lg, lh, li, lj, tG, tH, lk, tI, tJ, tK, bU, eR int32
	var tL, tM, cI, ll, lm, ln, lo, eS, tN, tO, eT, eU, lp, lq, lr, ls int32
	var lt, cJ, bV, lu, lv, eV, lw, lx, ly, lz, lA, lB, lC, ax, lD, lE int32
	var lF, lG, tP, tQ, tR, tS, bp, lH, lI, lJ, lK, lL, lM, eW, eX, z int32
	var y, lN, tT, eY, tU, cK, lO, lP, tV, tW, tX, lQ, aO, tY, lR, tZ int32
	var lS, t0, t1, B, cL, dB, lT, lU, eZ, t2, lV, t3, t4, t5, t6, t7 int32
	var t8, t9, ua, ub, uc, ud, dC, e0, lW, lX, lY, lZ, l2, l3, l4, l5 int32
	var bq, ue, uf, aP, e1, l6, l7, l8, l9, ma, mb, mc, md, ug, e2, uh int32
	var cM, me, mf, ui, uj, uk, mg, aQ, ul, mh, um, mi, un, uo, aR, mj int32
	var mk, up, ml, uq, mm, ur, us, br, mn, mo, mp, ut, uu, e3, e4, mq int32
	var mr, ms, mt, bs, mu, bW, mv, uv, bt, mw, aS, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, dD, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, dE, mS, uw, ux, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, e5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, e6 int32
	var e7, e8, e9, fa, fb, fc, ni, nj, nk, fd, bX, fe, ff, fg, dF, nl int32
	var nm, nn, no, np, nq, nr, ai, aj, ak, al, am, an, ao, ap, aq, ns int32
	var cN, nt, nu, nv, nw, nx, ny, nz, bY, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cO, fh, fi, fj int32
	var ar, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, fB, fC, fD, cP, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, ot, ou, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ov, ow, bu, cQ, bv, cR, bw, cS, cT, cU, bx, by, bz, bA int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, oL, oM, bZ, b0, b1, c4, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, oN, ge, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, oO, oP, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int32
	var o5, o6, o7, di, dj, o8, aX, ay, aY, o9, pa int32
	var uy, uz, pb, pc int64
	var uA float64
	_ = pf
	pd = m.G0
	b = pd - 32
	m.G0 = b
	gf = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[362])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[363])))
	if gg < 1 {
		goto ag
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if pe != 12 {
		goto ag
	}
	gh = m.G1
	gi = gg + -1
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[363]))) = gi
	cb = *(*int32)(unsafe.Add(a, uint32(gh+938804+gi<<2)+2300))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cb))) = 0
	pf = m.Env.PyObject_Init(m, cb, dk)
	a = m.M
	m.Env.PyObject_GC_Track(m, cb)
	a = m.M
	n = cb
cp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gp {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gp + 1
cq:
	ph = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[364])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if gr == 0 {
		goto cr
	}
	pj = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	aZ = pj
cs:
	if aZ != 0 {
		goto ct
	}
	di = 314
	dj = n
h:
	o8 = m.G1
	Fn7271(m, o8+43405, di, o8+1091)
	a = m.M
	aX = b
	ay = dj
	aY = 0
d:
	o9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < o9 {
		goto ah
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pa
	if pa != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	m.G0 = aX + 32
	return aY
ag:
	pg = *(*int32)(unsafe.Add(a, uint32(dk)+152))
	gj = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, dk, 0)
	a = m.M
	if gj != 0 {
		n = gj
		goto cp
	}
	gk = 312
	gl = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < gm {
		di = gk
		dj = gl
		goto h
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	di = gk
	dj = gn
	goto h
cr:
	pk = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	aZ = pk
	goto cs
ct:
	d8 = 0
	pl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gs = m.Env.PySequence_Contains(m, aZ, pl)
	a = m.M
	if d8 <= gs {
		goto cu
	}
	fh = aZ
	fi = d8
	fj = 314
ai:
	ar = 0
	dG = fh
	dH = fi
	dI = fj
	dJ = ar
	dK = ar
	dL = ar
	dM = ar
	dN = ar
	dO = ar
	dP = ar
	dQ = ar
	dR = ar
	dS = ar
	dT = ar
p:
	nT = 0
	nU = nT
	nV = dG
	nW = nT
	nX = dH
	nY = dI
	nZ = dJ
	n0 = dK
	n1 = dL
	n2 = dM
	n3 = dN
	n4 = dO
	n5 = dP
	n6 = dQ
	n7 = dR
	n8 = dS
	n9 = dT
cv:
	fk = nU
	fl = nV
	fm = nW
	fn = nX
	fo = nY
	fp = nZ
	fq = n0
	fr = n1
	fs = n2
	ft = n3
	fu = n4
	fv = n5
	fw = n6
	fx = n7
	fy = n8
	fz = n9
	fA = 0
aj:
	oa = fk
	ob = fl
	oc = fm
	od = fn
	oe = fo
	of = fp
	og = 0
	oh = fq
	oi = fr
	oj = fs
	ok = ft
	ol = fu
	om = fv
	on = fw
	oo = fx
	op = fy
	oq = fz
	or = fA
cw:
	os = 0
	fB = os
	fC = oa
	fD = os
	cP = ob
	fE = oc
	fF = od
	fG = oe
	fH = of
	fI = og
	fJ = oh
	fK = oi
	fL = oj
	fM = ok
	fN = ol
	fO = om
	fP = on
	fQ = oo
	fR = op
	fS = oq
	fT = or
ak:
	ot = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ot {
		goto al
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ou
	if ou != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
al:
	fU = fC
	fV = fD
	fW = fE
	fX = fF
	fY = fG
	fZ = fH
	f0 = fB
	f1 = fI
	f2 = fT
	f3 = fJ
	f4 = fK
	f5 = fS
	f6 = fR
	f7 = fQ
	f8 = fL
	f9 = fM
	ga = fP
	gb = fN
	gc = fO
cx:
	gd = 0
	if fZ == gd {
		bu = fU
		cQ = b
		bv = fV
		cR = gd
		bw = fW
		cS = n
		cT = fX
		cU = fY
		bx = f0
		by = f1
		bz = f2
		bA = f3
		cV = f4
		cW = f5
		cX = f6
		cY = f7
		cZ = f8
		c0 = f9
		c1 = ga
		c2 = gb
		c3 = gc
		goto q
	}
	L = fU
	N = fV
	O = gd
	P = fW
	Q = fX
	R = fY
	S = fZ
	T = f0
	U = f1
	V = f2
	W = f3
	X = f4
	Y = f5
	Z = f6
	aa = f7
	ab = f8
	ac = f9
	ad = ga
	ae = gb
	af = gc
c:
	ov = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ov {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ow
	if ow != 0 {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bu = L
	cQ = b
	bv = N
	cR = O
	bw = P
	cS = n
	cT = Q
	cU = R
	bx = T
	by = U
	bz = V
	bA = W
	cV = X
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	c2 = ae
	c3 = af
q:
	if bA == 0 {
		goto r
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ox {
		goto r
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oy
	if oy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	if bu == 0 {
		goto s
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oz {
		goto s
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oA
	if oA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bw == 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oB {
		goto t
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oC
	if oC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	if bz == 0 {
		goto u
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oD {
		goto u
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oE
	if oE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	oF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oF {
		goto v
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oG
	if oG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	if bv == 0 {
		goto w
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oH {
		goto w
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oI
	if oI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	if bx == 0 {
		goto x
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oJ {
		goto x
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oK
	if oK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	if cR == 0 {
		bZ = cQ
		b0 = cS
		b1 = cT
		c4 = cU
		b2 = cV
		b3 = cW
		b4 = cX
		b5 = cY
		b6 = cZ
		b7 = c0
		b8 = c1
		b9 = c2
		ca = c3
		goto i
	}
	dU = cQ
	dV = cR
	dW = cS
	dX = cT
	dY = cU
	dZ = cV
	d0 = cW
	d1 = cX
	d2 = cY
	d3 = cZ
	d4 = c0
	d5 = c1
	d6 = c2
	d7 = c3
cy:
	oL = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oL {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oM
	if oM != 0 {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bZ = dU
	b0 = dW
	b1 = dX
	c4 = dY
	b2 = dZ
	b3 = d0
	b4 = d1
	b5 = d2
	b6 = d3
	b7 = d4
	b8 = d5
	b9 = d6
	ca = d7
i:
	oN = m.G1
	Fn7271(m, oN+43405, c4, oN+1091)
	a = m.M
	ge = 0
	if b1 == ge {
		bB = bZ
		bC = b0
		bD = ge
		bE = b2
		bF = b3
		bG = b4
		bH = b5
		bI = b6
		bJ = b7
		bK = b8
		bL = b9
		bM = ca
		goto y
	}
	c5 = bZ
	c6 = b0
	c7 = b1
	c8 = ge
	c9 = b2
	da = b3
	db = b4
	dc = b5
	dd = b6
	de = b7
	df = b8
	dg = b9
	dh = ca
am:
	oO = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oO {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oP
	if oP != 0 {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	bB = c5
	bC = c6
	bD = c8
	bE = c9
	bF = da
	bG = db
	bH = dc
	bI = dd
	bJ = de
	bK = df
	bL = dg
	bM = dh
y:
	if bM == 0 {
		goto z
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oQ {
		goto z
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oR
	if oR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oS {
		goto A
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oT
	if oT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bK == 0 {
		goto B
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oU {
		goto B
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oV
	if oV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
B:
	if bJ == 0 {
		goto C
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oW {
		goto C
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oX
	if oX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	if bI == 0 {
		goto D
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oY {
		goto D
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oZ
	if oZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
D:
	if bH == 0 {
		goto E
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < o0 {
		goto E
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = o1
	if o1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	if bG == 0 {
		goto F
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < o2 {
		goto F
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = o3
	if o3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < o4 {
		goto G
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = o5
	if o5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bE == 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < o6 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = o7
	if o7 != 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	aX = bB
	ay = bC
	aY = bD
	goto d
cu:
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
an:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gs != 1 {
		goto cz
	}
	pn = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[364])))
	if dl == 0 {
		goto cA
	}
	po = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	as = po
cB:
	if as != 0 {
		goto cC
	}
	di = 315
	dj = n
	goto h
cz:
	pu = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[365])))
	if dl == 0 {
		goto cD
	}
	pv = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	az = pv
cE:
	if az != 0 {
		goto cF
	}
	di = 316
	dj = n
	goto h
cA:
	pp = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	as = pp
	goto cB
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+52))
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+56))
	if gy == 0 {
		goto ao
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if gz == 0 {
		goto ao
	}
	pq = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, as, d9)
	a = m.M
	bN = pq
ap:
	if bN != 0 {
		goto cG
	}
	fh = as
	fi = d8
	fj = 315
	goto ai
ao:
	if gx == 0 {
		goto cH
	}
	pr = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	if pr != 0 {
		ps = Fn7484(m, as, d9)
		a = m.M
		bN = ps
		goto ap
	}
cH:
	pt = Fn7485(m, as, d9)
	a = m.M
	bN = pt
	goto ap
cG:
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gA {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gB
	if gB != 0 {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aX = b
	ay = n
	aY = bN
	goto d
cD:
	pw = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	az = pw
	goto cE
cF:
	gD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	px = m.G23
	py = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[364])))
	if gD == px {
		goto cI
	}
	pz = m.G18
	if gD != pz {
		goto cJ
	}
cI:
	pA = Fn7456(m, az, gE)
	a = m.M
	at = pA
cK:
	if at != 0 {
		goto cL
	}
	q = 0
	L = q
	N = q
	O = q
	P = q
	Q = q
	R = 316
	S = az
	T = q
	U = q
	V = q
	W = q
	X = q
	Y = q
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
	ae = q
	af = q
	goto c
cJ:
	pB = m.Env.PyObject_GetItem(m, az, gE)
	a = m.M
	at = pB
	goto cK
cL:
	gF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gF {
		goto aq
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gH)+56))
	if gJ == 0 {
		goto ar
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto ar
	}
	pC = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, at, ea)
	a = m.M
	h = pC
as:
	if h != 0 {
		goto cM
	}
	fh = at
	fi = 0
	fj = 316
	goto ai
ar:
	if gI == 0 {
		goto cN
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if pD != 0 {
		pE = Fn7484(m, at, ea)
		a = m.M
		h = pE
		goto as
	}
cN:
	pF = Fn7485(m, at, ea)
	a = m.M
	h = pF
	goto as
cM:
	gL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	cc = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[366])))
	pH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[367])))
	pI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[368])))
	pJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[369])))
	f = Fn7265(m, cc+804912, 8, pG, n, pH, pI, pJ)
	a = m.M
	if f != 0 {
		goto cO
	}
	gO = 318
	gP = 0
cP:
	a0 = 0
	mW = gO
	mX = gP
	mY = a0
	mZ = a0
	m0 = a0
	m1 = a0
	m2 = a0
	m3 = a0
	m4 = a0
cQ:
	m5 = m.G1
	Fn7271(m, m5+43405, mW, m5+1091)
	a = m.M
	c5 = b
	c6 = n
	c7 = h
	c8 = 0
	c9 = mX
	da = mY
	db = mZ
	dc = m0
	dd = m1
	de = m2
	df = m3
	dg = m4
	dh = f
	goto am
au:
	cO = 0
	fU = nJ
	fV = cO
	fW = cO
	fX = h
	fY = 322
	fZ = nK
	f0 = cO
	f1 = cO
	f2 = cO
	f3 = nL
	f4 = nM
	f5 = nN
	f6 = nO
	f7 = nP
	f8 = nQ
	f9 = nR
	ga = nS
	gb = j
	gc = f
	goto cx
av:
	L = nA
	N = nB
	O = nC
	P = nD
	Q = h
	R = nE
	S = nF
	T = nG
	U = nH
	V = nI
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aw:
	bY = 0
	nA = bY
	nB = el
	nC = bY
	nD = bY
	nE = 323
	nF = o
	nG = bY
	nH = bY
	nI = bY
	goto av
ax:
	L = 0
	N = nt
	O = nu
	P = nv
	Q = h
	R = nw
	S = o
	T = nx
	U = ny
	V = nz
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
ay:
	cN = 0
	nt = el
	nu = cN
	nv = cN
	nw = 324
	nx = cN
	ny = cN
	nz = cN
	goto ax
az:
	dG = ns
	dH = h
	dI = 324
	dJ = o
	dK = k
	dL = e
	dM = l
	dN = d
	dO = j
	dP = f
	dQ = c
	dR = t
	dS = r
	dT = i
	goto p
a:
	L = ai
	N = aj
	O = ak
	P = al
	Q = h
	R = am
	S = o
	T = an
	U = ao
	V = ap
	W = k
	X = aq
	Y = i
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aA:
	ai = 0
	aj = nl
	ak = nm
	al = nn
	am = no
	an = np
	ao = nq
	ap = nr
	aq = e
	goto a
H:
	dF = 0
	nl = fe
	nm = dF
	nn = dF
	no = ff
	np = fg
	nq = dF
	nr = dF
	goto aA
f:
	fe = 0
	ff = bX
	fg = p
	goto H
aB:
	bX = 327
	goto f
aC:
	fd = 0
	nl = ni
	nm = fd
	nn = x
	no = nj
	np = nk
	nq = fd
	nr = fd
	goto aA
aD:
	ni = 0
	nj = 327
	nk = p
	goto aC
aE:
	nU = 0
	nV = aM
	nW = x
	nX = h
	nY = 327
	nZ = o
	n0 = k
	n1 = e
	n2 = l
	n3 = d
	n4 = j
	n5 = f
	n6 = c
	n7 = u
	n8 = g
	n9 = i
	goto cv
I:
	L = 0
	N = e6
	O = e7
	P = e8
	Q = h
	R = e9
	S = o
	T = fa
	U = fb
	V = fc
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aF:
	e6 = nc
	e7 = nd
	e8 = 0
	e9 = ne
	fa = nf
	fb = ng
	fc = nh
	goto I
aG:
	nb = 0
	nc = m7
	nd = m8
	ne = m9
	nf = na
	ng = nb
	nh = nb
	goto aF
aH:
	m6 = 0
	m7 = m6
	m8 = m6
	m9 = 336
	na = p
	goto aG
aI:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = aP
	e9 = cL
	fa = p
	fb = e5
	fc = B
	goto I
cR:
	pK = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[370])))
	gQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gQ {
		cd = eb
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gQ + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[370])))
	cd = pM
cS:
	gR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pN = m.G23
	pO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[371])))
	if gR == pN {
		goto cT
	}
	pP = m.G18
	if gR != pP {
		goto cU
	}
cT:
	pQ = Fn7456(m, h, gS)
	a = m.M
	C = pQ
cV:
	if C != 0 {
		goto cW
	}
	aA = 0
	nJ = aA
	nK = cd
	nL = aA
	nM = aA
	nN = aA
	nO = aA
	nP = aA
	nQ = aA
	nR = aA
	nS = aA
	goto au
cO:
	gN = 0
	j = m.Env.PyList_New(m, gN)
	a = m.M
	if j != 0 {
		goto cR
	}
	gO = 321
	gP = gN
	goto cP
cU:
	pR = m.Env.PyObject_GetItem(m, h, gS)
	a = m.M
	C = pR
	goto cV
cW:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pS = m.G22
	if gT == pS {
		goto cX
	}
	pT = m.G16
	if gT != pT {
		goto cY
	}
cX:
	gU = *(*int32)(unsafe.Add(a, uint32(C)))
	if gU <= 1073741823 {
		goto cZ
	}
	k = C
	dq = 0
	ce = 0
J:
	g1 = 4
	dr = b + g1
	a2 = 0
	a3 = cd
	a4 = a2
	a5 = a2
	a6 = dq
	a7 = a2
	a8 = a2
	a9 = a2
	ba = a2
	bb = a2
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
K:
	if ce != 0 {
		goto c0
	}
	pW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pX = m.G22
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if pW != pX {
		goto c1
	}
	if g2 <= aB {
		goto j
	}
	pY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(pY+aB<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if g3 < 1073741824 {
		g5 = g3
		ef = ed
		goto aJ
	}
	eg = ed
aK:
	d = eg
	dx = aB + 1
c2:
	if E == 0 {
		goto L
	}
	hV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hV {
		goto L
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hW
	if hW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hX + 1
c3:
	if D == 0 {
		goto M
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto M
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hZ
	if hZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qC = m.G11
	qD = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[372])))
	if h0 != qC {
		goto c4
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ek&1 == 0 {
		goto c5
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h1 {
		o = bP
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1 + 1
	o = bP
aL:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G23
	qO = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[373])))
	if h8 == qN {
		goto c6
	}
	qP = m.G18
	if h8 != qP {
		goto c7
	}
c6:
	qQ = Fn7456(m, d, h9)
	a = m.M
	bR = qQ
c8:
	el = 0
	if bR == el {
		goto aw
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	qS = m.G23
	l = Fn7264(m, qS, dr, -2147483647, ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aN:
	if l == 0 {
		goto aw
	}
	if A == 0 {
		goto N
	}
	id = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < id {
		goto N
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ie
	if ie != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	ig = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[368])))
	em = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[374])))
	qU = *(*int32)(unsafe.Add(a, uint32(em)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, qT, em, qU)
	a = m.M
	if ci == 0 {
		goto c9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ih {
		aE = ci
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ih + 1
	aE = ci
aO:
	qY = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[375])))
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if il == 0 {
		goto da
	}
	q0 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, aE, ik)
	a = m.M
	aF = q0
db:
	if aF == 0 {
		ns = aE
		goto az
	}
	im = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < im {
		goto aP
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = in
	if in != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aP:
	q2 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[376])))
	q3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if ip == 0 {
		goto dc
	}
	q4 = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, aF, io)
	a = m.M
	aG = q4
dd:
	if aG != 0 {
		goto de
	}
	cj = 0
	nt = cj
	nu = cj
	nv = aF
	nw = 324
	nx = cj
	ny = cj
	nz = cj
	goto ax
aQ:
	if 1073741823 < ec {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	g0 = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g0
	if g0 != 0 {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = dn
	dq = do
	ce = dp
	goto J
cY:
	gX = 322
	gY = 0
	dm = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dm != 0 {
		goto df
	}
	a1 = 0
	dG = C
	dH = h
	dI = gX
	dJ = cd
	dK = a1
	dL = a1
	dM = a1
	dN = a1
	dO = j
	dP = f
	dQ = gY
	dR = a1
	dS = a1
	dT = a1
	goto p
cZ:
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = gV
	gW = 0
	ec = gV
	dn = C
	do = gW
	dp = gW
	goto aQ
df:
	pU = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(pU)+112))
	if gZ == 0 {
		bO = 0
		dG = C
		dH = h
		dI = gX
		dJ = cd
		dK = dm
		dL = bO
		dM = bO
		dN = bO
		dO = j
		dP = f
		dQ = gY
		dR = bO
		dS = bO
		dT = bO
		goto p
	}
	pV = *(*int32)(unsafe.Add(a, uint32(C)))
	ec = pV
	dn = dm
	do = -1
	dp = gZ
	goto aQ
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	hc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[368])))
	eh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[374])))
	p3 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, p2, eh, p3)
	a = m.M
	if cf == 0 {
		goto dg
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hd {
		aC = cf
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hd + 1
	aC = cf
aT:
	p7 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[377])))
	p8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if hh == 0 {
		goto dh
	}
	p9 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aC, hg)
	a = m.M
	aD = p9
di:
	if aD != 0 {
		goto dj
	}
	dU = b
	dV = aC
	dW = n
	dX = h
	dY = 338
	dZ = e
	d0 = i
	d1 = r
	d2 = t
	d3 = A
	d4 = E
	d5 = D
	d6 = j
	d7 = f
	goto cy
c0:
	g6 = m.T0[ce].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if g6 != 0 {
		d = g6
		dx = aB
		goto c2
	}
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto j
	}
	pZ = m.G37
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = Fn7305(m, g7, p0)
	a = m.M
	if p1 != 0 {
		goto dk
	}
	nJ = 0
	nK = c
	nL = k
	nM = e
	nN = i
	nO = r
	nP = t
	nQ = A
	nR = E
	nS = D
	goto au
aJ:
	*(*int32)(unsafe.Add(a, uint32(ef))) = g5 + 1
	eg = ef
	goto aK
c1:
	if g2 <= aB {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k+16+aB<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < g4 {
		eg = ee
		goto aK
	}
	g5 = g4
	ef = ee
	goto aJ
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	bZ = b
	b0 = n
	b1 = h
	c4 = 338
	b2 = e
	b3 = i
	b4 = r
	b5 = t
	b6 = A
	b7 = E
	b8 = D
	b9 = j
	ca = f
	goto i
dg:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dl
	}
	p4 = m.G8
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_GivenExceptionMatches(m, he, p5)
	a = m.M
	if p6 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	hf = Fn7274(m, eh)
	a = m.M
	if hf == 0 {
		goto O
	}
	aC = hf
	goto aT
dh:
	qa = m.Env.PyObject_GetAttr(m, aC, hg)
	a = m.M
	aD = qa
	goto di
dj:
	hi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aU:
	qb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	qc = m.G32
	if qb == qc {
		goto dm
	}
	aT = 0
	bc = aD
	ds = -2147483647
	dt = dr
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ho = 0
	bd = Fn7264(m, bc, dt, ds, ho)
	a = m.M
	if aT == ho {
		goto Q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hp {
		goto Q
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hq
	if hq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	hr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hr {
		goto aV
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hs
	if hs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	if bd == 0 {
		goto O
	}
	qd = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[378])))
	qe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(qe)+76))
	if hu == 0 {
		goto dn
	}
	qf = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, f, ht, bd)
	a = m.M
	hv = qf
do:
	hw = 0
	if hw <= hv {
		goto dp
	}
	du = hw
	dv = 338
	dw = bd
R:
	bg = 0
	L = bg
	N = du
	O = bg
	P = bg
	Q = h
	R = dv
	S = dw
	T = bg
	U = bg
	V = bg
	W = bg
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = E
	ad = D
	ae = j
	af = f
	goto c
dm:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk + 1
dq:
	hl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hl {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hl + 1
dr:
	ei = 2
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aT = ch
	bc = cg
	ds = ei
	dt = b
	goto P
dn:
	qg = m.Env.PyObject_SetAttr(m, f, ht, bd)
	a = m.M
	hv = qg
	goto do
dp:
	hx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qh = m.G23
	qi = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[379])))
	if hz == qh {
		goto ds
	}
	qj = m.G18
	if hz != qj {
		goto dt
	}
ds:
	qk = Fn7456(m, h, hA)
	a = m.M
	aU = qk
du:
	if aU != 0 {
		goto dv
	}
	ej = 339
aX:
	mW = ej
	mX = e
	mY = i
	mZ = r
	m0 = t
	m1 = A
	m2 = E
	m3 = D
	m4 = j
	goto cQ
dt:
	ql = m.Env.PyObject_GetItem(m, h, hA)
	a = m.M
	aU = ql
	goto du
dv:
	qm = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[380])))
	qn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(qn)+76))
	if hC == 0 {
		goto dw
	}
	qo = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, f, hB, aU)
	a = m.M
	hD = qo
dx:
	hE = 0
	if hE <= hD {
		goto dy
	}
	du = hE
	dv = 339
	dw = aU
	goto R
dw:
	qp = m.Env.PyObject_SetAttr(m, f, hB, aU)
	a = m.M
	hD = qp
	goto dx
dy:
	hF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hF {
		goto aY
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hG
	if hG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aY:
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	hI = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[382])))
	be = m.Env.PyObject_VectorcallMethod(m, qr, b, int32(-2147483646), int32(0))
	a = m.M
	Fn7241(m, h)
	a = m.M
	if be == 0 {
		ej = 340
		goto aX
	}
	qs = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[383])))
	qt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(qt)+76))
	if hK == 0 {
		goto dA
	}
	qu = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, f, hJ, be)
	a = m.M
	hL = qu
dB:
	hM = 0
	if hM <= hL {
		goto dC
	}
	du = hM
	dv = 340
	dw = be
	goto R
dA:
	qv = m.Env.PyObject_SetAttr(m, f, hJ, be)
	a = m.M
	hL = qv
	goto dB
dC:
	hN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hN {
		goto aZ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aZ:
	qw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[364])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if hQ == 0 {
		goto dD
	}
	qy = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	bf = qy
dE:
	if bf != 0 {
		goto dF
	}
	ej = 341
	goto aX
dD:
	qz = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	bf = qz
	goto dE
dF:
	hR = 0
	qA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	qB = m.Env.PyObject_SetItem(m, bf, qA, f)
	a = m.M
	if !(hR <= qB) {
		du = hR
		dv = 341
		dw = bf
		goto R
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		goto a0
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hT
	if hT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a0:
	hU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hU {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hU + 1
dG:
	c5 = b
	c6 = n
	c7 = h
	c8 = f
	c9 = e
	da = i
	db = r
	dc = t
	dd = A
	de = E
	df = D
	dg = j
	dh = f
	goto am
g:
	if bQ != 0 {
		o = bQ
		goto aL
	}
	bh = 0
	nA = bh
	nB = bh
	nC = bh
	nD = bh
	nE = 322
	nF = c
	nG = bh
	nH = bh
	nI = bh
	goto av
dH:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h2 != 0 {
		goto dI
	}
	h5 = h4
dJ:
	qM = m.Env.PyLong_FromLong(m, h5+1)
	a = m.M
	bQ = qM
	goto g
c4:
	qJ = m.G12
	if h0 != qJ {
		goto dK
	}
	uA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qK = m.Env.PyFloat_FromDouble(m, base.F64_add(uA, float64(1)))
	a = m.M
	bQ = qK
	goto g
c5:
	h2 = ek & 2
	h3 = int32(uint32(ek) >> 3)
	if h3 == 1 {
		goto dH
	}
	if h3 != 2 {
		goto dL
	}
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	pb = uy<<30 | uz
	if h2 != 0 {
		goto dM
	}
	pc = pb
dN:
	qE = m.Env.PyLong_FromLongLong(m, pc+1)
	a = m.M
	bQ = qE
	goto g
dL:
	qF = m.G11
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	bQ = qI
	goto g
dM:
	pc = 0 - pb
	goto dN
dK:
	qL = m.Env.PyNumber_Add(m, c, bP)
	a = m.M
	bQ = qL
	goto g
dI:
	h5 = 0 - h4
	goto dJ
c7:
	qR = m.Env.PyObject_GetItem(m, d, h9)
	a = m.M
	bR = qR
	goto c8
c9:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto dO
	}
	qV = m.G8
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_GivenExceptionMatches(m, ii, qW)
	a = m.M
	if qX == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	ij = Fn7274(m, em)
	a = m.M
	if ij == 0 {
		goto ay
	}
	aE = ij
	goto aO
da:
	q1 = m.Env.PyObject_GetAttr(m, aE, ik)
	a = m.M
	aF = q1
	goto db
dc:
	q5 = m.Env.PyObject_GetAttr(m, aF, io)
	a = m.M
	aG = q5
	goto dd
de:
	iq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iq {
		goto a1
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir
	if ir != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[384])))
	q8 = m.Env.PyDict_Pop(m, l, q7, b)
	a = m.M
	if q8 != 0 {
		goto dP
	}
	is = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < is {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = is + 1
dQ:
	u = aG
dR:
	iu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iu {
		goto a2
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iv
	if iv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	if t == 0 {
		goto S
	}
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto S
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q9 = m.G23
	ra = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[385])))
	if iy == q9 {
		goto dS
	}
	rb = m.G18
	if iy != rb {
		goto dT
	}
dS:
	rc = Fn7456(m, d, iz)
	a = m.M
	g = rc
dU:
	p = 0
	if g != 0 {
		goto dV
	}
	bS = 0
	L = bS
	N = bS
	O = bS
	P = bS
	Q = h
	R = 325
	S = o
	T = p
	U = bS
	V = bS
	W = k
	X = e
	Y = i
	Z = r
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
dP:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	if it == 0 {
		ns = aG
		goto az
	}
	u = it
	goto dR
dT:
	rd = m.Env.PyObject_GetItem(m, d, iz)
	a = m.M
	g = rd
	goto dU
dV:
	if r == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	re = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[386])))
	rf = m.G5
	if ck != rf {
		goto dW
	}
	rg = m.G5
	if g != rg {
		goto k
	}
U:
	k1 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[368])))
	eO = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[387])))
	to = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, tn, eO, to)
	a = m.M
	if cE == 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k2 {
		x = cE
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = k2 + 1
	x = cE
a3:
	k5 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[368])))
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[388])))
	tt = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eP, tt)
	a = m.M
	if cF == 0 {
		goto dY
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < k6 {
		aM = cF
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = k6 + 1
	aM = cF
a4:
	k9 = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[368])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[389])))
	ty = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, tx, eQ, ty)
	a = m.M
	if cG == 0 {
		goto dZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < la {
		aN = cG
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = la + 1
	aN = cG
a5:
	tC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[390])))
	tD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	le = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if le == 0 {
		goto d0
	}
	tE = m.T0[le].(func(*base.Module, int32, int32) int32)(m, aN, ld)
	a = m.M
	ah = tE
d1:
	cH = 327
	if ah != 0 {
		goto d2
	}
	lf = 0
	oa = lf
	ob = aM
	oc = x
	od = h
	oe = cH
	of = o
	og = aN
	oh = k
	oi = e
	oj = l
	ok = d
	ol = j
	om = f
	on = c
	oo = u
	op = g
	oq = i
	or = lf
	goto cw
d3:
	mb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mb {
		goto a6
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mc
	if mc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	md = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[368])))
	e2 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[374])))
	uh = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, ug, e2, uh)
	a = m.M
	if cM == 0 {
		goto d4
	}
	me = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < me {
		aQ = cM
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = me + 1
	aQ = cM
a7:
	ul = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[375])))
	um = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if mi == 0 {
		goto d5
	}
	un = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, aQ, mh)
	a = m.M
	aR = un
d6:
	if aR != 0 {
		goto d7
	}
	mL = aQ
	mM = 0
	mN = aP
	mO = p
	mP = B
d8:
	mQ = 0
	L = mL
	N = mM
	O = mQ
	P = mN
	Q = h
	R = cL
	S = o
	T = mO
	U = mQ
	V = mP
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
a8:
	L = l6
	N = l7
	O = l8
	P = 0
	Q = h
	R = cL
	S = o
	T = p
	U = l9
	V = ma
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
V:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[391])))
	aP = m.Env.PyUnicode_Concat(m, uf, bq)
	a = m.M
	if aP != 0 {
		goto d3
	}
	e1 = 0
	l6 = bq
	l7 = e1
	l8 = e1
	l9 = e1
	ma = B
	goto a8
a9:
	fB = 0
	fC = lW
	fD = lX
	cP = lY
	fE = lZ
	fF = h
	fG = l2
	fH = o
	fI = l3
	fJ = k
	fK = l4
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = l5
	goto ak
b:
	lN = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[368])))
	eY = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[374])))
	tU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, tT, eY, tU)
	a = m.M
	if cK == 0 {
		goto d9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lO {
		aO = cK
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lO + 1
	aO = cK
ba:
	tY = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[375])))
	tZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if lS == 0 {
		goto ea
	}
	t0 = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, aO, lR)
	a = m.M
	B = t0
eb:
	cL = 336
	if B != 0 {
		goto ec
	}
	dB = 0
	l6 = aO
	l7 = dB
	l8 = dB
	l9 = dB
	ma = dB
	goto a8
W:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = eW
	y = eX
	goto b
X:
	fe = eM
	ff = eN
	fg = 0
	goto H
bb:
	if iG != 0 {
		goto U
	}
	rq = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[392])))
	rr = m.G5
	if cl != rr {
		goto ed
	}
	rs = m.G5
	if g != rs {
		goto l
	}
Y:
	rC = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[393])))
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if iN == 0 {
		goto ee
	}
	rE = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	ag = rE
ef:
	er = 329
	if ag == 0 {
		bX = er
		goto f
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rG = m.G23
	rH = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[394])))
	if iO == rG {
		goto eg
	}
	rI = m.G18
	if iO != rI {
		goto eh
	}
eg:
	rJ = Fn7456(m, d, iP)
	a = m.M
	aJ = rJ
ei:
	if aJ == 0 {
		jE = ag
		jF = er
		goto bc
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(iQ)+56))
	if iS == 0 {
		goto bd
	}
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if iT == 0 {
		goto bd
	}
	rL = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, ag, aJ)
	a = m.M
	F = rL
be:
	if F == 0 {
		eI = ag
		eJ = aJ
		eK = er
		eL = p
		goto Z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	iW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iW {
		goto bg
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iX
	if iX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	if e == 0 {
		goto aa
	}
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iY {
		goto aa
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iZ
	if iZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	i0 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[368])))
	es = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[387])))
	rQ = *(*int32)(unsafe.Add(a, uint32(es)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, rP, es, rQ)
	a = m.M
	if cm == 0 {
		goto ej
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i1 {
		v = cm
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = i1 + 1
	v = cm
bh:
	i4 = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[368])))
	et = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[388])))
	rV = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, rU, et, rV)
	a = m.M
	if cn == 0 {
		goto ek
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i5 {
		J = cn
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = i5 + 1
	J = cn
bi:
	i8 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[368])))
	eu = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[389])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, rZ, eu, r0)
	a = m.M
	if co == 0 {
		goto el
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i9 {
		aK = co
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i9 + 1
	aK = co
bj:
	r4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[395])))
	r5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if jd == 0 {
		goto em
	}
	r6 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, aK, jc)
	a = m.M
	G = r6
en:
	bi = 330
	if G != 0 {
		goto eo
	}
	kX = J
	kY = 0
	kZ = bi
	k0 = aK
ep:
	cx = kX
	cy = kY
	cz = v
	cA = kZ
	cB = p
	cC = k0
	cD = 0
m:
	ai = 0
	aj = cx
	ak = cy
	al = cz
	am = cA
	an = cB
	ao = cC
	ap = cD
	aq = F
	goto a
k:
	iC = 326
	aH = m.Env.PyObject_RichCompare(m, g, ck, int32(2))
	a = m.M
	if aH == 0 {
		bX = iC
		goto f
	}
	rl = m.G33
	if aH == rl {
		goto bk
	}
	rm = m.G34
	if aH == rm {
		goto bk
	}
	rn = m.G5
	if aH != rn {
		goto eq
	}
bk:
	ro = m.G33
	eo = base.B2i32(aH == ro)
er:
	iD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	iF = 0
	if eo < iF {
		eM = iF
		eN = iC
		goto X
	}
	iG = eo
	goto bb
dW:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rh = m.G12
	if en == rh {
		goto k
	}
	ri = m.G11
	if en != ri {
		goto es
	}
	if g == ck {
		goto U
	}
	goto k
es:
	rj = m.G15
	if en != rj {
		goto k
	}
	if g == ck {
		goto U
	}
	rk = m.Env.PyUnicode_Equal(m, g, ck)
	a = m.M
	iG = base.B2i32(rk != 0)
	goto bb
eq:
	rp = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	eo = rp
	goto er
Z:
	dA = 0
	ai = eI
	aj = eJ
	ak = dA
	al = dA
	am = eK
	an = eL
	ao = dA
	ap = dA
	aq = e
	goto a
bm:
	cw = 0
	cx = cw
	cy = cw
	cz = cw
	cA = 330
	cB = p
	cC = cw
	cD = cw
	goto m
ab:
	kW = 0
	kX = eG
	kY = kW
	kZ = eH
	k0 = kW
	goto ep
bn:
	eG = 0
	eH = 330
	goto ab
bo:
	eG = J
	eH = 330
	goto ab
bp:
	kV = 0
	cx = kT
	cy = kV
	cz = v
	cA = bi
	cB = p
	cC = kV
	cD = kU
	goto m
bq:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if kn != 0 {
		goto et
	}
	if 1073741823 < bm {
		goto br
	}
	ko = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ko
	if ko != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	kp = 0
	aW = m.Env.PyList_New(m, kp)
	a = m.M
	if aW != 0 {
		goto eu
	}
	kq = 0
	cx = J
	cy = kp
	cz = v
	cA = bi
	cB = kq
	cC = kq
	cD = G
	goto m
bs:
	bX = 334
	goto f
ev:
	jG = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[368])))
	ey = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[396])))
	sH = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, sG, ey, sH)
	a = m.M
	if cr == 0 {
		goto ew
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jH {
		au = cr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jH + 1
	au = cr
bt:
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+52))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if jM == 0 {
		goto bu
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	if jN == 0 {
		goto bu
	}
	sL = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, au, g)
	a = m.M
	H = sL
bv:
	if H == 0 {
		ki = au
		goto bw
	}
	jO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bx:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto ex
	}
	ez = 0
	ai = s
	aj = ez
	ak = ez
	al = H
	am = aV
	an = p
	ao = ez
	ap = bj
	aq = e
	goto a
bc:
	eI = jE
	eJ = 0
	eK = jF
	eL = p
	goto Z
ey:
	se = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[397])))
	sf = m.G5
	if cp != sf {
		goto ez
	}
	sg = m.G5
	if g != sg {
		goto n
	}
ac:
	js = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[398])))
	ss = m.G34
	st = m.Env.PyDict_SetItem(m, l, sr, ss)
	a = m.M
	if js <= st {
		goto by
	}
	fe = js
	ff = 333
	fg = 0
	goto H
bz:
	if iL == 0 {
		goto ey
	}
	goto Y
l:
	iH = 328
	aI = m.Env.PyObject_RichCompare(m, g, cl, int32(2))
	a = m.M
	if aI == 0 {
		bX = iH
		goto f
	}
	rx = m.G33
	if aI == rx {
		goto bA
	}
	ry = m.G34
	if aI == ry {
		goto bA
	}
	rz = m.G5
	if aI != rz {
		goto eA
	}
bA:
	rA = m.G33
	eq = base.B2i32(aI == rA)
eB:
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bB
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bB:
	iK = 0
	if eq < iK {
		eM = iK
		eN = iH
		goto X
	}
	iL = eq
	goto bz
ed:
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rt = m.G12
	if ep == rt {
		goto l
	}
	ru = m.G11
	if ep != ru {
		goto eC
	}
	if g == cl {
		goto Y
	}
	goto l
eC:
	rv = m.G15
	if ep != rv {
		goto l
	}
	if g == cl {
		goto Y
	}
	rw = m.Env.PyUnicode_Equal(m, g, cl)
	a = m.M
	iL = base.B2i32(rw != 0)
	goto bz
eA:
	rB = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	eq = rB
	goto eB
ee:
	rF = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	ag = rF
	goto ef
eh:
	rK = m.Env.PyObject_GetItem(m, d, iP)
	a = m.M
	aJ = rK
	goto ei
bd:
	if iR == 0 {
		goto eD
	}
	rM = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	if rM != 0 {
		rN = Fn7484(m, ag, aJ)
		a = m.M
		F = rN
		goto be
	}
eD:
	rO = Fn7485(m, ag, aJ)
	a = m.M
	F = rO
	goto be
ej:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto eE
	}
	rR = m.G8
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = m.Env.PyErr_GivenExceptionMatches(m, i2, rS)
	a = m.M
	if rT == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eE:
	i3 = Fn7274(m, es)
	a = m.M
	if i3 == 0 {
		goto bm
	}
	v = i3
	goto bh
ek:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eF
	}
	rW = m.G8
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_GivenExceptionMatches(m, i6, rX)
	a = m.M
	if rY == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	i7 = Fn7274(m, et)
	a = m.M
	if i7 == 0 {
		goto bn
	}
	J = i7
	goto bi
el:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto eG
	}
	r1 = m.G8
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_GivenExceptionMatches(m, ja, r2)
	a = m.M
	if r3 == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	jb = Fn7274(m, eu)
	a = m.M
	if jb == 0 {
		goto bo
	}
	aK = jb
	goto bj
em:
	r7 = m.Env.PyObject_GetAttr(m, aK, jc)
	a = m.M
	G = r7
	goto en
eo:
	je = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < je {
		goto bC
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jf
	if jf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jg + 1
eH:
	jh = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = m.Env.PyObject_VectorcallMethod(m, r9, b, int32(-2147483646), int32(0))
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ji {
		goto bD
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jj
	if jj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if w == 0 {
		kT = J
		kU = G
		goto bp
	}
	sa = m.G33
	if w == sa {
		goto bE
	}
	sb = m.G34
	if w == sb {
		goto bE
	}
	sc = m.G5
	if w != sc {
		goto eI
	}
bE:
	sd = m.G33
	kn = base.B2i32(w == sd)
	goto bq
eI:
	jk = 0
	jl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if jk <= jl {
		kn = jl
		goto bq
	}
	jm = 0
	ai = jk
	aj = J
	ak = w
	al = v
	am = bi
	an = jm
	ao = jm
	ap = G
	aq = F
	goto a
by:
	jt = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[368])))
	ex = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[387])))
	sv = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, su, ex, sv)
	a = m.M
	if cq == 0 {
		goto eJ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ju {
		s = cq
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ju + 1
	s = cq
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jx {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jx + 1
eK:
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sz = m.G23
	sA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[400])))
	if jy == sz {
		goto eL
	}
	sB = m.G18
	if jy != sB {
		goto eM
	}
eL:
	sC = Fn7456(m, d, jz)
	a = m.M
	bT = sC
eN:
	aV = 334
	if bT != 0 {
		goto eO
	}
	dy = 0
	ai = s
	aj = dy
	ak = dy
	al = l0
	am = aV
	an = p
	ao = dy
	ap = dy
	aq = e
	goto a
bG:
	if jr == 0 {
		goto by
	}
	goto ac
n:
	jn = 332
	aL = m.Env.PyObject_RichCompare(m, g, cp, int32(2))
	a = m.M
	if aL == 0 {
		bX = jn
		goto f
	}
	sl = m.G33
	if aL == sl {
		goto bH
	}
	sm = m.G34
	if aL == sm {
		goto bH
	}
	sn = m.G5
	if aL != sn {
		goto eP
	}
bH:
	so = m.G33
	ew = base.B2i32(aL == so)
eQ:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bI
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bI:
	jq = 0
	if ew < jq {
		eM = jq
		eN = jn
		goto X
	}
	jr = ew
	goto bG
ez:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sh = m.G12
	if ev == sh {
		goto n
	}
	si = m.G11
	if ev != si {
		goto eR
	}
	if g == cp {
		goto ac
	}
	goto n
eR:
	sj = m.G15
	if ev != sj {
		goto n
	}
	if g == cp {
		goto ac
	}
	sk = m.Env.PyUnicode_Equal(m, g, cp)
	a = m.M
	jr = base.B2i32(sk != 0)
	goto bG
eP:
	sp = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	ew = sp
	goto eQ
eJ:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto eS
	}
	sw = m.G8
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, jv, sx)
	a = m.M
	if sy == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	jw = Fn7274(m, ex)
	a = m.M
	if jw == 0 {
		goto bs
	}
	s = jw
	goto bF
eM:
	sD = m.Env.PyObject_GetItem(m, d, jz)
	a = m.M
	bT = sD
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bj = m.Env.PyObject_VectorcallMethod(m, sF, b, int32(-2147483646), int32(0))
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jA {
		goto bJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jB
	if jB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bJ:
	jC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jC {
		goto bK
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jD
	if jD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bK:
	if bj != 0 {
		goto ev
	}
	jE = s
	jF = aV
	goto bc
bL:
	km = 0
	ai = s
	aj = kj
	ak = kk
	al = km
	am = aV
	an = kl
	ao = km
	ap = bj
	aq = e
	goto a
bw:
	kj = ki
	kk = 0
	kl = p
	goto bL
bM:
	ki = 0
	goto bw
ew:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto eT
	}
	sI = m.G8
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, jI, sJ)
	a = m.M
	if sK == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jJ = Fn7274(m, ey)
	a = m.M
	if jJ == 0 {
		goto bM
	}
	au = jJ
	goto bt
bu:
	if jL == 0 {
		goto eU
	}
	sM = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	if sM != 0 {
		sN = Fn7484(m, au, g)
		a = m.M
		H = sN
		goto bv
	}
eU:
	sO = Fn7485(m, au, g)
	a = m.M
	H = sO
	goto bv
ex:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sP = m.G23
	sQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[379])))
	if jQ == sP {
		goto eV
	}
	sR = m.G18
	if jQ != sR {
		goto eW
	}
eV:
	sS = Fn7456(m, d, jR)
	a = m.M
	bk = sS
eX:
	if bk != 0 {
		goto eY
	}
	jS = 0
	ai = s
	aj = jS
	ak = K
	al = H
	am = aV
	an = p
	ao = jS
	ap = bj
	aq = e
	goto a
eW:
	sT = m.Env.PyObject_GetItem(m, d, jR)
	a = m.M
	bk = sT
	goto eX
eY:
	jT = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[401])))
	sW = m.Env.PyDict_SetItem(m, K, sV, bk)
	a = m.M
	if !(jT <= sW) {
		ai = s
		aj = jT
		ak = K
		al = H
		am = aV
		an = 0
		ao = bk
		ap = bj
		aq = e
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jU {
		goto bN
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jV
	if jV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bN:
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	sY = m.G18
	if eA == sY {
		goto bO
	}
	if sX&536870912 != 0 {
		goto bO
	}
	sZ = m.G18
	s0 = m.Env.PyType_IsSubtype(m, eA, sZ)
	a = m.M
	if s0 == 0 {
		goto eZ
	}
bO:
	s1 = Fn7494(m, K, l)
	a = m.M
	jW = s1
e0:
	jX = 0
	if jW < jX {
		goto o
	}
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[402])))
	s4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+64))
	if jZ == 0 {
		goto e1
	}
	s5 = m.G1
	s6 = m.Env.Py_EnterRecursiveCall(m, s5+12836)
	a = m.M
	if s6 != 0 {
		goto o
	}
	j0 = m.T0[jZ].(func(*base.Module, int32, int32, int32) int32)(m, H, jY, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j0 != 0 {
		eB = j0
		goto bP
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto o
	}
	s8 = m.G1
	s9 = m.G28
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	m.Env.PyErr_SetString(m, ta, s8+47128)
	a = m.M
o:
	kh = 0
	ai = s
	aj = K
	ak = jX
	al = H
	am = aV
	an = kh
	ao = kh
	ap = bj
	aq = e
	goto a
eZ:
	s2 = Fn7495(m, K, l)
	a = m.M
	jW = s2
	goto e0
bP:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j2 {
		goto bQ
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j3
	if j3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	j4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < j4 {
		goto bR
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j5
	if j5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bR:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av != 0 {
		goto e2
	}
	j6 = 0
	kj = j6
	kk = eB
	kl = j6
	goto bL
e1:
	j1 = m.Env.PyObject_Call(m, H, jY, K)
	a = m.M
	if j1 == 0 {
		goto o
	}
	eB = j1
	goto bP
e2:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eB
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bj
	j7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+52))
	j9 = *(*int32)(unsafe.Add(a, uint32(j7)+56))
	if j9 == 0 {
		goto bS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka == 0 {
		goto bS
	}
	tb = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, s, av)
	a = m.M
	bl = tb
bT:
	if bl != 0 {
		goto e3
	}
	eI = s
	eJ = av
	eK = aV
	eL = 0
	goto Z
bS:
	if j8 == 0 {
		goto e4
	}
	tc = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	if tc != 0 {
		td = Fn7484(m, s, av)
		a = m.M
		bl = td
		goto bT
	}
e4:
	te = Fn7485(m, s, av)
	a = m.M
	bl = te
	goto bT
e3:
	kb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	kd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kd {
		goto bV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ke
	if ke != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bV:
	if i == 0 {
		z = e
		y = bl
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kf {
		z = e
		y = bl
		goto b
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kg
	if kg != 0 {
		z = e
		y = bl
		goto b
	}
	eW = e
	eX = bl
	goto W
e:
	tf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tg = m.G32
	if tf != tg {
		goto e5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kr {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kr + 1
e6:
	ks = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ks {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ks + 1
e7:
	kt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kt {
		goto bW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ku
	if ku != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	th = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[403])))
	if kv == 0 {
		goto e8
	}
	kx = b
	cu = ct
	bn = kv
	ky = 2
	cv = dz
e9:
	kz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kz {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kz + 1
fa:
	eE = m.Env.PyObject_Vectorcall(m, cv, kx, ky, bn)
	a = m.M
	if cu == 0 {
		goto ad
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kA {
		goto ad
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kB
	if kB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ad:
	kC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kC {
		goto bX
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kD
	if kD != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bX:
	kE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kE {
		goto bY
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kF
	if kF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kG {
		goto bZ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kH
	if kH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bZ:
	if eE == 0 {
		eG = J
		eH = bi
		goto ab
	}
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw != 0 {
		goto fb
	}
	eF = 0
	ai = eE
	aj = J
	ak = eF
	al = v
	am = bi
	an = p
	ao = eF
	ap = eF
	aq = F
	goto a
b0:
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	I = eC
	goto e
eu:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
	if cs == 1073741823 {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs
	if cs != 0 {
		I = aW
		goto e
	}
	eC = aW
	goto b0
et:
	if 1073741823 < bm {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm + 1
	if bm == 1073741823 {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm == 0 {
		eC = w
		goto b0
	}
	I = w
	goto e
fc:
	kS = 0
	cx = J
	cy = kS
	cz = v
	cA = bi
	cB = kS
	cC = I
	cD = G
	goto m
e8:
	lW = 0
	lX = J
	lY = ct
	lZ = v
	l2 = 330
	l3 = I
	l4 = F
	l5 = dz
	goto a9
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	ti = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[403])))
	if kw == eD {
		goto fc
	}
	kx = dr
	cu = eD
	bn = kw
	ky = -2147483647
	cv = G
	goto e9
fb:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = eE
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = J
	kI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+56))
	if kK == 0 {
		goto b1
	}
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	if kL == 0 {
		goto b1
	}
	tj = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, v, aw)
	a = m.M
	bo = tj
b2:
	if bo != 0 {
		goto fd
	}
	kT = 0
	kU = aw
	goto bp
b1:
	if kJ == 0 {
		goto fe
	}
	tk = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if tk != 0 {
		tl = Fn7484(m, v, aw)
		a = m.M
		bo = tl
		goto b2
	}
fe:
	tm = Fn7485(m, v, aw)
	a = m.M
	bo = tm
	goto b2
fd:
	kM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kO {
		goto b4
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kP
	if kP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b4:
	if i == 0 {
		z = F
		y = bo
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(kQ <= 1073741823) {
		z = F
		y = bo
		goto b
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kR
	if kR == 0 {
		eW = F
		eX = bo
		goto W
	}
	z = F
	y = bo
	goto b
dX:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto ff
	}
	tp = m.G8
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = m.Env.PyErr_GivenExceptionMatches(m, k3, tq)
	a = m.M
	if tr == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	k4 = Fn7274(m, eO)
	a = m.M
	if k4 == 0 {
		goto aB
	}
	x = k4
	goto a3
dY:
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 == 0 {
		goto fg
	}
	tu = m.G8
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_GivenExceptionMatches(m, k7, tv)
	a = m.M
	if tw == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fg:
	k8 = Fn7274(m, eP)
	a = m.M
	if k8 == 0 {
		goto aD
	}
	aM = k8
	goto a4
dZ:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto fh
	}
	tz = m.G8
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, lb, tA)
	a = m.M
	if tB == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	lc = Fn7274(m, eQ)
	a = m.M
	if lc == 0 {
		goto aE
	}
	aN = lc
	goto a5
d0:
	tF = m.Env.PyObject_GetAttr(m, aN, ld)
	a = m.M
	ah = tF
	goto d1
d2:
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto b5
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < li {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = li + 1
fi:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tG = m.G23
	tH = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[404])))
	if lj == tG {
		goto fj
	}
	tI = m.G18
	if lj != tI {
		goto fk
	}
fj:
	tJ = Fn7456(m, d, lk)
	a = m.M
	bU = tJ
fl:
	if bU != 0 {
		goto fm
	}
	eR = 0
	fB = l0
	fC = eR
	fD = ah
	cP = aM
	fE = x
	fF = h
	fG = cH
	fH = o
	fI = eR
	fJ = k
	fK = e
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = eR
	goto ak
fk:
	tK = m.Env.PyObject_GetItem(m, d, lk)
	a = m.M
	bU = tK
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, tM, b, int32(-2147483646), int32(0))
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto b6
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b6:
	ln = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ln {
		goto b7
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lo
	if lo != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b7:
	if cI == 0 {
		eS = 0
		lW = eS
		lX = ah
		lY = aM
		lZ = x
		l2 = cH
		l3 = eS
		l4 = e
		l5 = eS
		goto a9
	}
	tN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tO = m.G32
	if tN == tO {
		goto fn
	}
	lt = -2147483647
	cJ = ah
	bV = 0
	lu = dr
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	lv = 0
	eV = Fn7264(m, cJ, lu, lt, lv)
	a = m.M
	if bV == lv {
		goto ae
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lw {
		goto ae
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lx
	if lx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto b8
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b8:
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		goto b9
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b9:
	lC = 0
	if eV != 0 {
		goto fp
	}
	fk = 0
	fl = aM
	fm = x
	fn = h
	fo = cH
	fp = o
	fq = k
	fr = e
	fs = l
	ft = d
	fu = j
	fv = f
	fw = c
	fx = u
	fy = g
	fz = i
	fA = lC
	goto aj
fn:
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lp {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = lp + 1
fq:
	lq = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lq {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = lq + 1
fr:
	lr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ca:
	lt = 2
	cJ = eT
	bV = eU
	lu = b
	goto fo
fp:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		fk = eV
		fl = aM
		fm = x
		fn = h
		fo = cH
		fp = o
		fq = k
		fr = e
		fs = l
		ft = d
		fu = j
		fv = f
		fw = c
		fx = u
		fy = g
		fz = i
		fA = lC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = eV
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = aM
	lD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(lD)+56))
	if lF == 0 {
		goto cb
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	if lG == 0 {
		goto cb
	}
	tP = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	bp = tP
cc:
	if bp != 0 {
		goto fs
	}
	ni = ax
	nj = 327
	nk = 0
	goto aC
cb:
	if lE == 0 {
		goto ft
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	if tQ != 0 {
		tR = Fn7484(m, x, ax)
		a = m.M
		bp = tR
		goto cc
	}
ft:
	tS = Fn7485(m, x, ax)
	a = m.M
	bp = tS
	goto cc
fs:
	lH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lH {
		goto cd
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lI
	if lI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cd:
	lJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lJ {
		goto ce
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lK
	if lK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ce:
	if i == 0 {
		z = e
		y = bp
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lL {
		z = e
		y = bp
		goto b
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lM
	if lM != 0 {
		z = e
		y = bp
		goto b
	}
	eW = e
	eX = bp
	goto W
d9:
	lP = m.Env.PyErr_Occurred(m)
	a = m.M
	if lP == 0 {
		goto fu
	}
	tV = m.G8
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_GivenExceptionMatches(m, lP, tW)
	a = m.M
	if tX == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fu:
	lQ = Fn7274(m, eY)
	a = m.M
	if lQ == 0 {
		goto aH
	}
	aO = lQ
	goto ba
ea:
	t1 = m.Env.PyObject_GetAttr(m, aO, lR)
	a = m.M
	B = t1
	goto eb
ec:
	lT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lT {
		goto cf
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lU
	if lU != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t2 = m.G15
	if eZ != t2 {
		goto fv
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lV {
		bq = c
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lV + 1
	bq = c
	goto V
fv:
	t3 = m.G11
	if eZ != t3 {
		goto fw
	}
	t4 = m.G11
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+44))
	t6 = m.T0[t5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dC = t6
cg:
	if dC != 0 {
		bq = dC
		goto V
	}
	e0 = 0
	nc = e0
	nd = e0
	ne = cL
	nf = p
	ng = e0
	nh = B
	goto aF
fw:
	t7 = m.G12
	if eZ == t7 {
		t8 = m.G12
		t9 = *(*int32)(unsafe.Add(a, uint32(t8)+44))
		ua = m.T0[t9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dC = ua
		goto cg
	}
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[406])))
	ud = m.Env.PyObject_Format(m, c, uc)
	a = m.M
	dC = ud
	goto cg
d4:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto fx
	}
	ui = m.G8
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = m.Env.PyErr_GivenExceptionMatches(m, mf, uj)
	a = m.M
	if uk == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	mg = Fn7274(m, e2)
	a = m.M
	if mg == 0 {
		goto aI
	}
	aQ = mg
	goto a7
d5:
	uo = m.Env.PyObject_GetAttr(m, aQ, mh)
	a = m.M
	aR = uo
	goto d6
fy:
	mR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mR <= dE {
		goto ch
	}
	if dE <= mR>>1 {
		goto ch
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mS {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = mS + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dE + 1
	uw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dE<<2))) = aS
fA:
	mU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mU {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mV
	if mV != 0 {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	a3 = o
	a4 = z
	a5 = c
	a6 = dx
	a7 = u
	a8 = g
	a9 = y
	ba = l
	bb = d
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
	goto K
d7:
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	up = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[407])))
	uq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if mm == 0 {
		goto fB
	}
	ur = m.T0[mm].(func(*base.Module, int32, int32) int32)(m, aR, ml)
	a = m.M
	br = ur
fC:
	if br != 0 {
		goto fD
	}
	mn = 0
	e6 = mn
	e7 = mn
	e8 = aP
	e9 = cL
	fa = p
	fb = aR
	fc = B
	goto I
fB:
	us = m.Env.PyObject_GetAttr(m, aR, ml)
	a = m.M
	br = us
	goto fC
fD:
	mo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cj:
	ut = *(*int32)(unsafe.Add(a, uint32(B)+4))
	uu = m.G32
	if ut == uu {
		goto fE
	}
	bs = 0
	mu = -2147483646
	bW = B
	mv = b | g1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	uv = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[408])))
	if bt == 0 {
		mH = br
		mI = bs
		mJ = aP
		mK = bW
		goto fG
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = mw + 1
fH:
	aS = m.Env.PyObject_Vectorcall(m, bW, mv, mu, bt)
	a = m.M
	if bs == 0 {
		goto af
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mx {
		goto af
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = my
	if my != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	mz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mz {
		goto ck
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mA
	if mA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ck:
	mB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mB {
		goto cl
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mC
	if mC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cl:
	mD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mD {
		goto cm
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mE
	if mE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cm:
	mF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mF {
		goto cn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mG
	if mG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cn:
	if aS != 0 {
		goto fy
	}
	dD = 0
	mH = dD
	mI = dD
	mJ = dD
	mK = dD
fG:
	mL = mH
	mM = mI
	mN = mJ
	mO = 0
	mP = mK
	goto d8
fE:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mq {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mq + 1
fI:
	mr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mr {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mr + 1
fJ:
	ms = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ms {
		goto co
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mt
	if mt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
co:
	bs = e4
	mu = 3
	bW = e3
	mv = b
	goto fF
ch:
	ux = m.Env.PyList_Append(m, j, aS)
	a = m.M
	if ux != -1 {
		goto fA
	}
	mT = 0
	m7 = mT
	m8 = aS
	m9 = 335
	na = mT
	goto aG
}
