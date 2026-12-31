//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p77"
	"unsafe"
)

func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fi, b, a8, fj, a9, ba, bT, bb, fk, fl, bU, fm, bV, fn, bW, bc int32
	var fo, fp, bX, fq, fr, bY, fs, bZ, ft, b0, bd, fu, aI, fv, fw, fx int32
	var aJ, b1, b2, be, b3, fy, aK, fz, b4, fA, fB, fC, b5, fD, b6, fE int32
	var aL, bf, b7, fF, fG, bg, fH, ag, b8, aM, fI, fJ, fK, aN, b9, ca int32
	var aO, cb, cc, aP, cd, ce, cf, cg, fL, fM, fN, ch, k, fO, fP, bh int32
	var bi, ci, cj, ck, cl, I, ah, cm, cn, co, c, cp, cq, cr, cs, ct int32
	var fQ, bj, fR, ai, cu, cv, fS, fT, fU, cw, l, fV, fW, bk, bl, cx int32
	var cy, cz, cA, cB, J, aj, cC, cD, ak, cE, cF, cG, cH, cI, K, fX int32
	var h, cJ, cK, fY, fZ, cL, f0, cM, f1, f2, t, cN, cO, cP, cQ, aQ int32
	var L, cR, cS, f3, bm, cT, f4, f5, d, f6, cU, f7, cV, f8, f9, e int32
	var cW, ga, bn, gb, al, cX, cY, gc, gd, ge, cZ, c0, f, gf, c1, gg int32
	var c2, gh, gi, i, bo, bp, gj, c3, gk, c4, gl, gm, n, c5, c6, c7 int32
	var c8, c9, da, gn, db, gp, dc, gq, gr, q, bq, dd, gs, br, gt, am int32
	var de, df, gu, gv, gw, dg, o, gx, gy, bs, bt, dh, di, dj, dk, an int32
	var N, dl, dm, dn, u, do, dp, dq, dr, gz, gA, bu, bv, ds, dt, du int32
	var dv, r, dw, v, dx, gB, w, dy, j, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, gC, bw, gD, ao, dP, dQ, gE int32
	var gF, gG, dR, dS, dT, aR, dU, dV, dW, dX, dY, dZ, d0, d1, d2, g int32
	var d3, gH, bx, gI, ap, d4, d5, gJ, gK, gL, d6, p, gM, gN, by, bz int32
	var d7, d8, d9, ea, aq, eb, O, ec, ed, x, ee, ef, eg, eh, ei, ej int32
	var gO, gP, P, ek, el, gQ, gR, bA, bB, em, en, eo, ep, eq, y, Q int32
	var er, gS, z, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aS int32
	var eE, eF, eG, eH, eI, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, eJ, R, S, T, U, V, W, X, Y, Z, aa, eK, eL, ar int32
	var as, at, au, av, aw, A, B, C, eM, eN, eO, eP, eQ, eR, aT, aU int32
	var aV, aW, aX, aY, eS, eT, ax, ay, az, aA, aB, ab, ac, ad, ae, af int32
	var eU, eV, aZ, a0, a1, a2, eW, eX, a3, D, E, F, G, H, eY, bP int32
	var bQ, bR, bS, aC, aD, aE, aF, aG, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, s, a4, e9, fa, a5, fb, fc, a6, fd, fe, a7, ff, fg, aH int32
	var fh, gT, gU int64
	_, _ = fx, fK
	fi = m.G0
	b = fi - 112
	m.G0 = b
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	a8 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	gT = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gU
	if l3 == 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto k
	}
	if a9 == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 20990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 107542
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aM+106922, b)
	a = m.M
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	cf = m.G1
	Fn277(m, cf+20986, 659, cf+2009)
	a = m.M
	aH = 0
e:
	m.G0 = b + 112
	return aH
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a5 == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 == 0 {
		aH = s
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ff {
		aH = s
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fg
	if fg != 0 {
		aH = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aH = s
	goto e
M:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		goto N
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if aD == 0 {
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		goto r
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	if e2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e3 {
		goto s
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e4
	if e4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e5 {
		goto t
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e6
	if e6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	if aF == 0 {
		s = aE
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		s = aE
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		s = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	s = aE
	goto b
u:
	aC = bP
	aD = bQ
	aE = 0
	aF = bR
	aG = bS
	goto M
a:
	eY = m.G1
	Fn277(m, eY+20986, F, eY+2009)
	a = m.M
	bP = D
	bQ = E
	bR = G
	bS = H
	goto u
O:
	a3 = 0
	D = a3
	E = a3
	F = eX
	G = a3
	H = a3
	goto a
P:
	eX = 671
	goto O
f:
	eW = m.G1
	Fn277(m, eW+20986, a2, eW+2009)
	a = m.M
	bP = aZ
	bQ = h
	bR = a0
	bS = a1
	goto u
g:
	eU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eU {
		aZ = ab
		a0 = ac
		a1 = ad
		a2 = ae
		goto f
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eV
	if eV != 0 {
		aZ = ab
		a0 = ac
		a1 = ad
		a2 = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aZ = ab
	a0 = ac
	a1 = ad
	a2 = ae
	goto f
h:
	if aB == 0 {
		aZ = ax
		a0 = ay
		a1 = az
		a2 = aA
		goto f
	}
	ab = ax
	ac = ay
	ad = az
	ae = aA
	af = aB
	goto g
Q:
	eS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eS {
		ax = aT
		ay = aU
		az = aV
		aA = aW
		aB = aY
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eT
	if eT != 0 {
		ax = aT
		ay = aU
		az = aV
		aA = aW
		aB = aY
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ax = aT
	ay = aU
	az = aV
	aA = aW
	aB = aY
	goto h
i:
	if A == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto x
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if av == 0 {
		ax = ar
		ay = as
		az = at
		aA = au
		aB = aw
		goto h
	}
	aT = ar
	aU = as
	aV = at
	aW = au
	aX = av
	aY = aw
	goto Q
j:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		ar = R
		as = S
		at = T
		au = U
		av = V
		aw = X
		A = Y
		B = Z
		C = aa
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		ar = R
		as = S
		at = T
		au = U
		av = V
		aw = X
		A = Y
		B = Z
		C = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ar = R
	as = S
	at = T
	au = U
	av = V
	aw = X
	A = Y
	B = Z
	C = aa
	goto i
y:
	eJ = 0
	R = e
	S = eJ
	T = d
	U = bM
	V = bN
	W = bO
	X = eJ
	Y = n
	Z = i
	aa = q
	goto j
R:
	bM = 681
	bN = bo
	bO = f
	goto y
S:
	if bH == 0 {
		ar = bC
		as = bD
		at = bE
		au = bF
		av = bG
		aw = bI
		A = bJ
		B = bK
		C = bL
		goto i
	}
	R = bC
	S = bD
	T = bE
	U = bF
	V = bG
	W = bH
	X = bI
	Y = bJ
	Z = bK
	aa = bL
	goto j
z:
	d3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[5])))
	gI = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bx, gI)
	a = m.M
	if ap == 0 {
		goto aA
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		p = ap
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d4 + 1
	p = ap
T:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G32
	if gM == gN {
		goto aB
	}
	aq = p
	eb = b + 84
	O = 0
	ec = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	ed = 0
	x = Fn261(m, aq, eb, ec, ed)
	a = m.M
	if O == ed {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	eg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	if x != 0 {
		goto aD
	}
	ab = e
	ac = j
	ad = d
	ae = 682
	af = g
	goto g
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		goto W
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	bC = dT
	bD = 0
	bE = dX
	bF = dU
	bG = dV
	bH = dW
	bI = 0
	bJ = dY
	bK = dZ
	bL = d0
	goto S
B:
	gf = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[6])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if c2 == 0 {
		goto aE
	}
	gh = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	i = gh
aF:
	bo = 0
	if i != 0 {
		goto aG
	}
	bp = 0
	c6 = 678
	c7 = bp
	c8 = bp
	c9 = bp
aH:
	da = 0
	R = e
	S = da
	T = d
	U = c6
	V = bo
	W = f
	X = c7
	Y = da
	Z = c8
	aa = c9
	goto j
C:
	c0 = m.G1
	Fn277(m, c0+20986, 670, c0+2009)
	a = m.M
	s = 0
	goto b
D:
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fP = m.G32
	if fO == fP {
		goto aI
	}
	I = 0
	ah = k
	cm = b + 84
	cn = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	co = 0
	c = Fn261(m, ah, cm, cn, co)
	a = m.M
	if I == co {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto E
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if c == 0 {
		goto C
	}
	ct = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[7])))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bj, fR)
	a = m.M
	if ai == 0 {
		goto aK
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		l = ai
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu + 1
	l = ai
Y:
	fV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fW = m.G32
	if fV == fW {
		goto aL
	}
	cB = b + 84
	J = 0
	aj = l
	cC = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	cD = 0
	ak = Fn261(m, aj, cB, cC, cD)
	a = m.M
	if J == cD {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	cI = 671
	if ak == 0 {
		eX = cI
		goto O
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	fX = m.G9
	h = Fn261(m, fX, b+84, -2147483647, K)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aa:
	if h != 0 {
		goto aN
	}
	cN = 0
	cO = cI
aO:
	cP = 0
	D = cP
	E = cN
	F = cO
	G = K
	H = cP
	goto a
aP:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aQ
	}
	fL = m.G20
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cg, fM)
	a = m.M
	if fN == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	ch = Fn278(m, bg)
	a = m.M
	if ch == 0 {
		goto C
	}
	k = ch
	goto D
G:
	b7 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	fH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bg, fH)
	a = m.M
	if ag == 0 {
		goto aP
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b8 {
		k = ag
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b8 + 1
	k = ag
	goto D
K:
	if l2 != 1 {
		goto az
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	fy = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(fy)))
	if aK < 1073741824 {
		goto aS
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
ab:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	fC = m.G14
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto aT
	}
	fD = m.G14
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
aT:
	b6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	fE = m.G5
	aL = fE
	bf = b6
	goto G
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto d
L:
	bb = 0
	fk = m.G1
	fl = Fn411(m, l3, l1+l2<<2, b+80, bb, b+64, l2, a9, fk+20990, bb)
	a = m.M
	if fl < bb {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU != 0 {
		bc = bU
		goto aU
	}
	fm = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bV {
		goto aV
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bV + 1
aV:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	bc = bW
aU:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fo != 0 {
		goto aW
	}
	fp = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < bX {
		goto aX
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = bX + 1
aX:
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
aW:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bY != 0 {
		bd = bY
		goto aY
	}
	fs = m.G14
	bZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bZ {
		goto aZ
	}
	ft = m.G14
	*(*int32)(unsafe.Add(a, uint32(ft))) = bZ + 1
aZ:
	b0 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	bd = b0
aY:
	if l2 != 0 {
		aL = bc
		bf = bd
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fu != 0 {
		aL = bc
		bf = bd
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 20990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 107542
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, aI+106922, b+32)
	a = m.M
	goto k
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bT + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	goto L
aS:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	if aK == 1073741823 {
		goto ab
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = aK + 2
	goto ab
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ci {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ci + 1
a1:
	cj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cj + 1
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	I = bi
	ah = bh
	cm = b + 80
	cn = 2
	goto aJ
aK:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a3
	}
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cv, fT)
	a = m.M
	if fU == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cw = Fn278(m, bj)
	a = m.M
	if cw == 0 {
		goto P
	}
	l = cw
	goto Y
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cy + 1
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	cB = b + 80
	J = bl
	aj = bk
	cC = 2
	goto aM
c:
	f6 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[8])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cV == 0 {
		goto a6
	}
	f8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, cU)
	a = m.M
	e = f8
a7:
	if e != 0 {
		goto a8
	}
	D = 0
	E = h
	F = 677
	G = K
	H = d
	goto a
a9:
	f3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[9])))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		d = bm
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cT + 1
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[9])))
	d = f5
	goto c
ba:
	cQ = 0
	aQ = Fn472(m, aL, t, cQ)
	a = m.M
	if aQ != 0 {
		goto bb
	}
	L = 0
	dT = L
	aR = t
	dU = 673
	dV = L
	dW = L
	dX = cQ
	dY = L
	dZ = L
	d0 = L
	goto V
aN:
	fY = m.G5
	if aL == fY {
		goto a9
	}
	fZ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[10])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cM == 0 {
		goto bc
	}
	f1 = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	t = f1
bd:
	if t != 0 {
		goto ba
	}
	cN = h
	cO = 673
	goto aO
bc:
	f2 = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	t = f2
	goto bd
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		d = aQ
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		d = aQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = aQ
	goto c
a6:
	f9 = m.Env.PyObject_GetAttr(m, c, cU)
	a = m.M
	e = f9
	goto a7
a8:
	cW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[3])))
	bn = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[11])))
	gb = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bn, gb)
	a = m.M
	if al == 0 {
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		f = al
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cX + 1
	f = al
	goto B
be:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ae
	}
	gc = m.G20
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cY, gd)
	a = m.M
	if ge != 0 {
		goto bf
	}
	D = e
	E = h
	F = 678
	G = K
	H = d
	goto a
ae:
	cZ = Fn278(m, bn)
	a = m.M
	if cZ != 0 {
		f = cZ
		goto B
	}
	D = e
	E = h
	F = 678
	G = K
	H = d
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aE:
	gi = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	i = gi
	goto aF
bg:
	gn = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[12])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dc == 0 {
		goto bh
	}
	gq = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	q = gq
bi:
	if q != 0 {
		goto bj
	}
	bq = 0
	R = e
	S = bq
	T = d
	U = 680
	V = bo
	W = f
	X = bq
	Y = n
	Z = i
	aa = bq
	goto j
aG:
	gj = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[13])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if c4 == 0 {
		goto bk
	}
	gl = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	n = gl
bl:
	if n != 0 {
		goto bg
	}
	c5 = 0
	c6 = 679
	c7 = c5
	c8 = i
	c9 = c5
	goto aH
bk:
	gm = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	n = gm
	goto bl
bh:
	gr = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	q = gr
	goto bi
bj:
	dd = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[14])))
	gt = *(*int32)(unsafe.Add(a, uint32(br)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gs, br, gt)
	a = m.M
	if am == 0 {
		goto bm
	}
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < de {
		o = am
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = de + 1
	o = am
af:
	gx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gy = m.G32
	if gx == gy {
		goto bn
	}
	an = o
	N = 0
	dl = b + 84
	dm = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	dn = 0
	u = Fn261(m, an, dl, dm, dn)
	a = m.M
	if N == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	if u != 0 {
		goto bp
	}
	bM = 681
	bN = 0
	bO = f
	goto y
bm:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bq
	}
	gu = m.G20
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, df, gv)
	a = m.M
	if gw == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dg = Fn278(m, br)
	a = m.M
	if dg == 0 {
		goto R
	}
	o = dg
	goto af
bn:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dh + 1
br:
	di = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < di {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = di + 1
bs:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	an = bs
	N = bt
	dl = b + 80
	dm = 2
	goto bo
bp:
	gz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gA = m.G32
	if gz == gA {
		goto bt
	}
	r = 0
	dw = b + 80 | 4
	v = f
	dx = -2147483648
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	gB = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[15])))
	if w == 0 {
		goto bv
	}
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dy {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dy + 1
bw:
	j = m.Env.PyObject_Vectorcall(m, v, dw, dx, w)
	a = m.M
	if r == 0 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dH {
		goto al
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dI
	if dI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dL {
		goto an
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dM
	if dM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	if j != 0 {
		goto bx
	}
	dN = m.G1
	Fn277(m, dN+20986, 678, dN+2009)
	a = m.M
	bP = e
	bQ = h
	bR = 0
	bS = d
	goto u
bt:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ds {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ds + 1
by:
	dt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dt {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dt + 1
bz:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	r = bv
	dw = b + 80
	v = bu
	dx = 1
	goto bu
bv:
	dS = 678
	if r == 0 {
		bM = dS
		bN = u
		bO = v
		goto y
	}
	dT = e
	aR = r
	dU = dS
	dV = u
	dW = v
	dX = d
	dY = n
	dZ = i
	d0 = q
	goto V
bx:
	dO = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[16])))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bw, gD)
	a = m.M
	if ao == 0 {
		goto bA
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		g = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP + 1
	g = ao
	goto z
bA:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ap
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dQ, gF)
	a = m.M
	if gG != 0 {
		goto bB
	}
	D = e
	E = h
	F = 682
	G = j
	H = d
	goto a
ap:
	dR = Fn278(m, bw)
	a = m.M
	if dR != 0 {
		g = dR
		goto z
	}
	D = e
	E = h
	F = 682
	G = j
	H = d
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aA:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto aq
	}
	gJ = m.G20
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, d5, gK)
	a = m.M
	if gL != 0 {
		goto bC
	}
	ab = e
	ac = j
	ad = d
	ae = 682
	af = g
	goto g
aq:
	d6 = Fn278(m, bx)
	a = m.M
	if d6 != 0 {
		p = d6
		goto T
	}
	ab = e
	ac = j
	ad = d
	ae = 682
	af = g
	goto g
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aB:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d7 + 1
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d8 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d8 + 1
bE:
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto ar
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	aq = by
	eb = b + 80
	O = bz
	ec = 3
	goto aC
aD:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bF:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ej
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, gP, b+80, int32(-2147483647), ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if P == 0 {
		aT = e
		aU = j
		aV = d
		aW = 685
		aX = x
		aY = g
		goto Q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gR = m.G32
	if gQ == gR {
		goto bG
	}
	eq = b + 80 | 4
	y = 0
	Q = g
	er = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	gS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[18])))
	if z == 0 {
		eE = x
		eF = y
		eG = Q
		eH = P
		goto bI
	}
	es = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < es {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = es + 1
bJ:
	et = m.Env.PyObject_Vectorcall(m, Q, eq, er, z)
	a = m.M
	if y == 0 {
		goto J
	}
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	if et != 0 {
		aC = e
		aD = h
		aE = et
		aF = j
		aG = d
		goto M
	}
	aS = 0
	eE = aS
	eF = aS
	eG = aS
	eH = aS
bI:
	eI = 0
	bC = e
	bD = j
	bE = d
	bF = 682
	bG = eE
	bH = eF
	bI = eG
	bJ = eH
	bK = eI
	bL = eI
	goto S
bG:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < em {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = em + 1
bK:
	en = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < en {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = en + 1
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	eq = b + 80
	y = bB
	Q = bA
	er = 2
	goto bH
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, dT, b, dU, aI, aJ, bf, aK, dV, dW, H, aB, dX, dY, dZ, aC int32
	var bg, aL, bh, d0, aM, d1, Z, bi, aD, d2, d3, d4, bj, bk, bl, d5 int32
	var d6, d7, bm, l, d8, d9, aN, aO, bn, bo, bp, bq, Q, aa, br, bs int32
	var c, bt, bu, bv, bw, ea, eb, bx, ec, by, ed, ee, aP, bz, u, ef int32
	var bA, eg, bB, eh, ei, e, bC, bD, ej, ab, ek, el, aQ, em, en, eo int32
	var bE, n, bF, ep, eq, er, es, et, aR, bG, bH, bI, eu, ac, bJ, bK int32
	var ev, ew, ex, aS, ey, ez, eA, eB, eC, eD, eE, R, bL, bM, bN, I int32
	var bO, eF, aT, eG, ad, bP, bQ, eH, eI, eJ, bR, J, bS, bT, bU, bV int32
	var bW, aU, S, bX, v, bY, bZ, eK, b0, eL, b1, eM, eN, f, b2, b3 int32
	var b4, eO, ae, eP, eQ, aV, eR, eS, eT, b5, o, eU, eV, eW, eX, eY int32
	var aW, b6, b7, b8, eZ, af, b9, ca, cb, e0, aX, e1, ag, cc, cd, e2 int32
	var e3, e4, ce, cf, i, aY, ah, w, cg, ch, ci, e5, e6, e7, e8, e9 int32
	var fa, fb, ai, cj, ck, fc, fd, aZ, a0, cl, cm, cn, co, aj, cp, T int32
	var cq, U, cr, cs, ct, cu, cv, cw, aE, fe, cx, cy, cz, x, ff, cA int32
	var fg, cB, fh, fi, g, cC, cD, fj, ak, fk, fl, a1, fm, fn, fo, cE int32
	var p, fp, fq, fr, fs, ft, a2, cF, cG, cH, fu, al, cI, cJ, fv, fw int32
	var cK, fx, cL, fy, fz, fA, fB, V, cM, cN, K, cO, fC, a3, fD, am int32
	var cP, cQ, fE, fF, fG, cR, L, cS, cT, cU, cV, cW, W, y, cX, cY int32
	var fH, cZ, fI, c0, fJ, fK, h, c1, c2, fL, an, fM, fN, a4, fO, fP int32
	var fQ, c3, q, fR, fS, fT, fU, fV, a5, c4, c5, c6, fW, ao, c7, c8 int32
	var c9, fX, a6, fY, ap, da, db, fZ, f0, f1, dc, j, N, dd, de, df int32
	var f2, f3, f4, f5, f6, f7, f8, aq, dg, dh, f9, ga, a7, a8, di, dj int32
	var dk, dl, X, dm, dn, ar, Y, do, dp, dq, dr, ds, dt, du, gb, dv int32
	var dw, dx, gc, dy, gd, dz, ge, gf, a9, ba, bb, dA, as, at, dB, r int32
	var k, s, t, dC, dD, bc, z, A, B, C, dE, dF, au, av, aw, bd int32
	var dG, D, E, F, G, dH, dI, O, ax, ay, dJ, dK, aF, aG, dL, dM int32
	var d, dN, az, dO, dP, P, aH, dQ, dR, dS, aA int32
	var gg int64
	_, _, _, _ = dZ, d4, e9, f6
	be = 0
	dT = m.G0
	b = dT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	dU = m.G1
	gg = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gg
	if l3 == be {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto e
	}
	if aI == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 69920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 107542
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aD+106922, b+32)
	a = m.M
e:
	dS = m.G1
	Fn780(m, dS+69881, 584, dS+2244)
	a = m.M
	aA = 0
i:
	m.G0 = b + 96
	return aA
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH == 0 {
		aA = P
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		aA = P
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		aA = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aA = P
	goto i
u:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		P = az
		goto j
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		P = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = az
	goto j
a:
	dN = m.G1
	Fn780(m, dN+69881, d, dN+2244)
	a = m.M
	az = 0
	goto u
G:
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dL {
		d = aF
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM
	if dM != 0 {
		d = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aF
	goto a
k:
	if O == 0 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dJ {
		goto v
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dK
	if dK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if ay == 0 {
		d = ax
		goto a
	}
	aF = ax
	aG = ay
	goto G
f:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		O = D
		ax = F
		ay = G
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		O = D
		ax = F
		ay = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	O = D
	ax = F
	ay = G
	goto k
H:
	dG = 0
	D = dG
	E = I
	F = 592
	G = dG
	goto f
l:
	bd = 0
	if av == bd {
		O = au
		ax = aw
		ay = bd
		goto k
	}
	D = au
	E = av
	F = aw
	G = bd
	goto f
g:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		au = A
		av = B
		aw = C
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		au = A
		av = B
		aw = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	au = A
	av = B
	aw = C
	goto l
b:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bc = 0
	if r == bc {
		au = bc
		av = s
		aw = t
		goto l
	}
	z = r
	A = bc
	B = s
	C = t
	goto g
h:
	dB = 0
	r = dB
	k = as
	s = dB
	t = at
	goto b
c:
	x = Fn948(m, c, -1, 1)
	a = m.M
	if x != 0 {
		goto aB
	}
	d = 595
	goto a
J:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto c
w:
	aY = 594
	ah = 0
	w = Fn948(m, c, ah, ah)
	a = m.M
	if w != 0 {
		goto aC
	}
	z = i
	A = 0
	B = ah
	C = aY
	goto g
x:
	cf = m.G1
	Fn780(m, cf+69881, 586, cf+2244)
	a = m.M
	P = 0
	goto j
y:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aD
	}
	Q = 0
	aa = l
	br = b + 92
	bs = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	c = Fn772(m, aa, br, bs)
	a = m.M
	if Q == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	if c == 0 {
		goto x
	}
	ea = m.Env.PyObject_Size(m, c)
	a = m.M
	switch ea + 1 {
	case 0:
		d = 587
		goto a
	case 1:
		goto aF
	default:
	}
	bz = 0
	u = Fn948(m, c, bz, bz)
	a = m.M
	if u != 0 {
		goto aG
	}
	d = 589
	goto a
aH:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aI
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bl, d6)
	a = m.M
	if d7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bm = Fn783(m, aM)
	a = m.M
	if bm == 0 {
		goto x
	}
	l = bm
	goto y
aJ:
	if H == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
A:
	bh = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[20])))
	aM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[21])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aM, d1)
	a = m.M
	if Z == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		l = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
	l = Z
	goto y
E:
	if l2 != 1 {
		goto aA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aL = aC
	goto A
F:
	aK = 0
	dV = m.G1
	dW = Fn927(m, l3, l1+l2<<2, b+88, aK, b+84, l2, aI, dV+69920, aK)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dW < aK {
		goto aJ
	}
	if l2 != 0 {
		aL = H
		goto A
	}
	if H != 0 {
		aL = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 69920
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB + 107542
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, aB+106922, b+64)
	a = m.M
	goto e
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto F
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	Q = aO
	aa = aN
	br = b + 88
	bs = 2
	goto aE
aF:
	eb = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[22])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if by == 0 {
		goto aO
	}
	ed = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	aP = ed
aP:
	if aP != 0 {
		az = aP
		goto u
	}
	d = 588
	goto a
aO:
	ee = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	aP = ee
	goto aP
aG:
	ef = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[23])))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bB == 0 {
		goto aQ
	}
	eh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, u, bA)
	a = m.M
	e = eh
aR:
	if e != 0 {
		goto aS
	}
	as = u
	at = 589
	goto h
aQ:
	ei = m.Env.PyObject_GetAttr(m, u, bA)
	a = m.M
	e = ei
	goto aR
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	ej = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	ek = m.G5
	if ab != ek {
		goto aT
	}
	el = m.G5
	if e != el {
		goto m
	}
	ac = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if ac == 0 {
		goto aU
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = m.G11
	ex = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[25])))
	if ev != ew {
		goto aV
	}
	ey = Fn1014(m, c, aS)
	a = m.M
	R = ey
O:
	if R != 0 {
		goto aW
	}
	d = 590
	goto a
aX:
	eu = m.Env.PyUnicode_Equal(m, e, ab)
	a = m.M
	ac = base.B2i32(eu != 0)
	goto n
m:
	bE = 589
	n = m.Env.PyObject_RichCompare(m, e, ab, int32(2))
	a = m.M
	if n != 0 {
		goto aY
	}
	bF = 0
	D = bF
	E = e
	F = bE
	G = bF
	goto f
aT:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G25
	if aQ == em {
		goto m
	}
	en = m.G27
	if aQ != en {
		goto aZ
	}
	if e != ab {
		goto m
	}
	ac = 1
	goto n
aZ:
	eo = m.G33
	if aQ != eo {
		goto m
	}
	if e != ab {
		goto aX
	}
	ac = 1
	goto n
aY:
	ep = m.G26
	if n == ep {
		goto P
	}
	eq = m.G14
	if n == eq {
		goto P
	}
	er = m.G5
	if n != er {
		goto a0
	}
P:
	es = m.G26
	aR = base.B2i32(n == es)
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bI = 0
	if bI <= aR {
		ac = aR
		goto n
	}
	D = 0
	E = e
	F = bE
	G = bI
	goto f
a0:
	et = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aR = et
	goto a1
aU:
	bN = 0
	I = Fn948(m, c, bN, bN)
	a = m.M
	if I != 0 {
		goto a2
	}
	d = 592
	goto a
aV:
	ez = m.G5
	if aS == ez {
		eA = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		eB = Fn1015(m, c, eA)
		a = m.M
		R = eB
		goto O
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	eE = m.Env.PyObject_VectorcallMethod(m, eD, b+88, int32(-2147483646), int32(0))
	a = m.M
	R = eE
	goto O
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM == 0 {
		cz = R
		goto J
	}
	goto c
a2:
	bO = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[20])))
	aT = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[21])))
	eG = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aT, eG)
	a = m.M
	if ad == 0 {
		goto a3
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		J = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bP + 1
	J = ad
R:
	bS = m.Env.PyObject_IsInstance(m, I, J)
	a = m.M
	if bS != -1 {
		goto a4
	}
	r = 0
	k = J
	s = I
	t = 592
	goto b
a3:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a5
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bR = Fn783(m, aT)
	a = m.M
	if bR == 0 {
		goto H
	}
	J = bR
	goto R
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if bS == 0 {
		goto c
	}
	aU = 0
	S = Fn948(m, c, aU, aU)
	a = m.M
	if S == 0 {
		d = 593
		goto a
	}
	bX = 0
	v = Fn948(m, S, bX, bX)
	a = m.M
	if v == 0 {
		r = 0
		k = S
		s = aU
		t = 593
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[23])))
	eL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if b1 == 0 {
		goto a6
	}
	eM = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, v, b0)
	a = m.M
	f = eM
a7:
	if f != 0 {
		goto a8
	}
	b2 = 0
	D = b2
	E = v
	F = 593
	G = b2
	goto f
a6:
	eN = m.Env.PyObject_GetAttr(m, v, b0)
	a = m.M
	f = eN
	goto a7
a8:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	eO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[24])))
	eP = m.G5
	if ae != eP {
		goto a9
	}
	eQ = m.G5
	if f != eQ {
		goto o
	}
	af = 1
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if af == 0 {
		goto c
	}
	cb = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[21])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aX, e1)
	a = m.M
	if ag == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		i = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cc + 1
	i = ag
	goto w
bb:
	eZ = m.Env.PyUnicode_Equal(m, f, ae)
	a = m.M
	af = base.B2i32(eZ != 0)
	goto p
o:
	b5 = 593
	o = m.Env.PyObject_RichCompare(m, f, ae, int32(2))
	a = m.M
	if o == 0 {
		as = f
		at = b5
		goto h
	}
	eU = m.G26
	if o == eU {
		goto X
	}
	eV = m.G14
	if o == eV {
		goto X
	}
	eW = m.G5
	if o != eW {
		goto bc
	}
X:
	eX = m.G26
	aW = base.B2i32(o == eX)
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b8 = 0
	if b8 <= aW {
		af = aW
		goto p
	}
	r = 0
	k = f
	s = b8
	t = b5
	goto b
a9:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G25
	if aV == eR {
		goto o
	}
	eS = m.G27
	if aV != eS {
		goto be
	}
	if f != ae {
		goto o
	}
	af = 1
	goto p
be:
	eT = m.G33
	if aV != eT {
		goto o
	}
	if f != ae {
		goto bb
	}
	af = 1
	goto p
bc:
	eY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aW = eY
	goto bd
ba:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Z
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cd, e3)
	a = m.M
	if e4 != 0 {
		goto bf
	}
	d = 594
	goto a
Z:
	ce = Fn783(m, aX)
	a = m.M
	if ce != 0 {
		i = ce
		goto w
	}
	d = 594
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ch == 0 {
		goto bg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci != 0 {
		goto bh
	}
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	e6 = m.G1
	e7 = m.G16
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+71878, b+16)
	a = m.M
	z = i
	A = w
	B = ah
	C = aY
	goto g
bh:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[27])))
	ai = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, fb)
	a = m.M
	if ai == 0 {
		z = i
		A = w
		B = ah
		C = aY
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fd = m.G32
	if fc == fd {
		goto bi
	}
	aj = i
	cp = b + 92
	T = 0
	cq = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = Fn772(m, aj, cp, cq)
	a = m.M
	if T == 0 {
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	if U != 0 {
		goto bk
	}
	d = 594
	goto a
bi:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cl + 1
bl:
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cm + 1
bm:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	aj = aZ
	cp = b + 88
	T = a0
	cq = 2
	goto bj
bk:
	aE = 0
	fe = Fn1016(m, c, aE, U, aE)
	a = m.M
	if !(aE <= fe) {
		r = 0
		k = U
		s = aE
		t = 594
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto c
	}
	cz = U
	goto J
aB:
	ff = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[23])))
	fg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cB == 0 {
		goto bn
	}
	fh = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, x, cA)
	a = m.M
	g = fh
bo:
	if g != 0 {
		goto bp
	}
	as = x
	at = 595
	goto h
bn:
	fi = m.Env.PyObject_GetAttr(m, x, cA)
	a = m.M
	g = fi
	goto bo
bp:
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	fj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[24])))
	fk = m.G5
	if ak != fk {
		goto bq
	}
	fl = m.G5
	if g != fl {
		goto q
	}
	al = 1
r:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	if al == 0 {
		goto br
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G11
	if fv != fw {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cK <= fx>>1 {
		goto bt
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cL
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+cL<<2)))
	V = fz
ag:
	if V != 0 {
		goto bu
	}
	d = 596
	goto a
C:
	dA = 0
	z = ba
	A = dA
	B = dA
	C = bb
	goto g
bv:
	fu = m.Env.PyUnicode_Equal(m, g, ak)
	a = m.M
	al = base.B2i32(fu != 0)
	goto r
q:
	cE = 595
	p = m.Env.PyObject_RichCompare(m, g, ak, int32(2))
	a = m.M
	if p == 0 {
		ba = g
		bb = cE
		goto C
	}
	fp = m.G26
	if p == fp {
		goto ah
	}
	fq = m.G14
	if p == fq {
		goto ah
	}
	fr = m.G5
	if p != fr {
		goto bw
	}
ah:
	fs = m.G26
	a2 = base.B2i32(p == fs)
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	cH = 0
	if cH <= a2 {
		al = a2
		goto r
	}
	z = g
	A = cH
	B = 0
	C = cE
	goto g
bq:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fm = m.G25
	if a1 == fm {
		goto q
	}
	fn = m.G27
	if a1 != fn {
		goto by
	}
	if g != ak {
		goto q
	}
	al = 1
	goto r
by:
	fo = m.G33
	if a1 != fo {
		goto q
	}
	if g != ak {
		goto bv
	}
	al = 1
	goto r
bw:
	ft = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	a2 = ft
	goto bx
aj:
	ba = K
	bb = 598
	goto C
d:
	gc = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[22])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dz == 0 {
		goto bz
	}
	ge = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	a9 = ge
bA:
	if a9 != 0 {
		az = a9
		goto u
	}
	d = 601
	goto a
ak:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto d
br:
	K = Fn948(m, c, -1, 1)
	a = m.M
	if K != 0 {
		goto bB
	}
	d = 598
	goto a
bs:
	fB = Fn1018(m, c)
	a = m.M
	V = fB
	goto ag
bt:
	fA = Fn1017(m, c)
	a = m.M
	V = fA
	goto ag
bu:
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN == 0 {
		dx = V
		goto ak
	}
	goto d
bB:
	cO = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[20])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[21])))
	fD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a3, fD)
	a = m.M
	if am == 0 {
		goto bC
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		L = am
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cP + 1
	L = am
al:
	cS = m.Env.PyObject_IsInstance(m, K, L)
	a = m.M
	if cS != -1 {
		goto bD
	}
	r = K
	k = L
	s = 0
	t = 598
	goto b
bC:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bE
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cQ, fF)
	a = m.M
	if fG == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cR = Fn783(m, a3)
	a = m.M
	if cR == 0 {
		goto aj
	}
	L = cR
	goto al
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if cS == 0 {
		goto d
	}
	W = Fn948(m, c, -1, 1)
	a = m.M
	if W == 0 {
		d = 599
		goto a
	}
	y = Fn948(m, W, -1, 1)
	a = m.M
	if y == 0 {
		as = W
		at = 599
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	fH = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[23])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if c0 == 0 {
		goto bF
	}
	fJ = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, y, cZ)
	a = m.M
	h = fJ
bG:
	if h != 0 {
		goto bH
	}
	ba = y
	bb = 599
	goto C
bF:
	fK = m.Env.PyObject_GetAttr(m, y, cZ)
	a = m.M
	h = fK
	goto bG
bH:
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto ap
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	fL = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[24])))
	fM = m.G5
	if an != fM {
		goto bI
	}
	fN = m.G5
	if h != fN {
		goto s
	}
	ao = 1
t:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if ao == 0 {
		goto d
	}
	c9 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[20])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[21])))
	fY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fX, a6, fY)
	a = m.M
	if ap == 0 {
		goto bJ
	}
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		j = ap
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = da + 1
	j = ap
ar:
	N = Fn948(m, c, -1, 1)
	a = m.M
	if N != 0 {
		goto bK
	}
	aF = 600
	aG = j
	goto G
bL:
	fW = m.Env.PyUnicode_Equal(m, h, an)
	a = m.M
	ao = base.B2i32(fW != 0)
	goto t
s:
	c3 = 599
	q = m.Env.PyObject_RichCompare(m, h, an, int32(2))
	a = m.M
	if q == 0 {
		as = h
		at = c3
		goto h
	}
	fR = m.G26
	if q == fR {
		goto as
	}
	fS = m.G14
	if q == fS {
		goto as
	}
	fT = m.G5
	if q != fT {
		goto bM
	}
as:
	fU = m.G26
	a5 = base.B2i32(q == fU)
bN:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto at
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	c6 = 0
	if c6 <= a5 {
		ao = a5
		goto t
	}
	r = 0
	k = h
	s = c6
	t = c3
	goto b
bI:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fO = m.G25
	if a4 == fO {
		goto s
	}
	fP = m.G27
	if a4 != fP {
		goto bO
	}
	if h != an {
		goto s
	}
	ao = 1
	goto t
bO:
	fQ = m.G33
	if a4 != fQ {
		goto s
	}
	if h != an {
		goto bL
	}
	ao = 1
	goto t
bM:
	fV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a5 = fV
	goto bN
bJ:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto au
	}
	fZ = m.G20
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, db, f0)
	a = m.M
	if f1 != 0 {
		goto bP
	}
	d = 600
	goto a
au:
	dc = Fn783(m, a6)
	a = m.M
	if dc != 0 {
		j = dc
		goto ar
	}
	d = 600
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	dd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	if de == 0 {
		goto bQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if df != 0 {
		goto bR
	}
bQ:
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f2
	f3 = m.G1
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+71878, b)
	a = m.M
bS:
	D = 0
	E = N
	F = 600
	G = j
	goto f
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto av
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ga = m.G32
	if f9 == ga {
		goto bU
	}
	X = 0
	dm = b + 92
	dn = -2147483647
	ar = j
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	Y = Fn772(m, ar, dm, dn)
	a = m.M
	if X == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dp
	if dp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto aw
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto ax
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	if Y != 0 {
		goto bW
	}
	d = 600
	goto a
bR:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[28])))
	aq = m.T0[df].(func(*base.Module, int32, int32) int32)(m, N, f8)
	a = m.M
	if aq != 0 {
		goto bT
	}
	goto bS
bU:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = di + 1
bX:
	dj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dj {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dj + 1
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	X = a8
	dm = b + 88
	dn = 2
	ar = a7
	goto bV
bW:
	du = 0
	gb = Fn1016(m, c, -1, Y, 1)
	a = m.M
	if !(du <= gb) {
		r = 0
		k = Y
		s = du
		t = 600
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		goto d
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dw
	if dw != 0 {
		goto d
	}
	dx = Y
	goto ak
bz:
	gf = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	a9 = gf
	goto bA
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eo, b, aP, ep, av, bj, aQ, bk, aR, bl, aS, bm, aT, bn, aU, eq int32
	var er, aV, bo, aW, bp, aX, bq, aY, br, aw, es, et, eu, aZ, ev, ew int32
	var bs, bt, a0, bu, a1, ex, bv, bw, a2, L, N, ey, ez, eA, eB, bx int32
	var by, S, h, T, i, a3, c, eC, a4, eD, bz, eE, eF, eG, eH, k int32
	var bA, ax, bB, eI, eJ, bC, bD, bE, bF, eK, eL, bG, eM, a5, eN, U int32
	var bH, bI, eO, eP, eQ, bJ, q, eR, eS, a6, a7, bK, bL, bM, bN, bO int32
	var V, O, bP, bQ, l, bR, bS, bT, bU, W, eT, eU, eV, eW, bV, bW int32
	var bX, bY, bZ, b0, eX, eY, eZ, e0, b1, b2, b3, e1, a8, e2, X, b4 int32
	var b5, e3, e4, e5, b6, r, e6, b7, e7, b8, e8, e9, s, b9, ca, fa int32
	var fb, a9, ba, cb, cc, cd, ce, P, cf, D, cg, fc, E, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, bb, bc, cq, ay, cr, cs, fd, bd, fe, Y int32
	var ct, cu, ff, fg, fh, cv, t, fi, cw, fj, cx, fk, fl, j, cy, cz int32
	var cA, cB, cC, cD, cE, cF, fm, be, fn, Z, cG, cH, fo, fp, fq, cI int32
	var u, fr, cJ, fs, cK, ft, fu, n, cL, cM, fv, fw, bf, bg, cN, cO int32
	var cP, cQ, o, v, cR, cS, fx, F, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, az, c4, fy, fz, d, c5, fA, bh, c6, fB, fC, G, fD int32
	var c7, fE, c8, fF, fG, Q, c9, da, fH, fI, db, fJ, dc, fK, fL, aa int32
	var dd, de, w, df, fM, dg, fN, dh, fO, fP, H, fQ, I, di, fR, fS int32
	var x, dj, dk, dl, dm, dn, do, dp, aA, dq, fT, fU, aB, ab, R, aC int32
	var aD, dr, ds, ac, aE, dt, du, dv, dw, dx, dy, dz, dA, J, K, fV int32
	var dB, fW, dC, fX, fY, p, dD, aF, dE, fZ, f0, dF, dG, dH, dI, ad int32
	var ae, af, ag, dJ, dK, dL, dM, f1, f2, dN, dO, ah, ai, aj, ak, al int32
	var am, an, ao, ap, dP, dQ, y, z, A, B, dR, dS, dT, dU, dV, dW int32
	var bi, dX, dY, e, f, g, dZ, aq, ar, as, d0, d1, d2, d3, d4, d5 int32
	var C, aG, d6, d7, aH, d8, d9, aI, ea, eb, aJ, ec, ed, at, aK, f3 int32
	var f4, f5, aL, ee, ef, aM, eg, eh, aN, ei, ej, aO, ek, el, em, au int32
	var en, f6, f7 int64
	_, _ = eu, f5
	eo = m.G0
	b = eo - 112
	m.G0 = b
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	aP = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	f6 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	if l3 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto e
	}
	if av == 0 {
		goto B
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 75951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 29282
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aw+106922, b)
	a = m.M
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto m
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		goto m
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ek {
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = el
	if el != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	em = m.G1
	Fn1332(m, em+75924, 358, em+2799)
	a = m.M
	au = 0
g:
	m.G0 = b + 112
	return au
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 75951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 29282
	f3 = m.G16
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aK+106922, b+32)
	a = m.M
	goto e
az:
	at = N + 2
	goto c
aA:
	at = N + 3
	goto c
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a3 = 0
	c = m.Env.PyList_New(m, a3)
	a = m.M
	if c == a3 {
		goto aB
	}
	eC = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[32])))
	eD = m.G5
	if a4 == eD {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	eF = m.G33
	if bz == eF {
		goto F
	}
	if eE&268435456 == 0 {
		goto F
	}
aC:
	eG = m.Env.PyNumber_Remainder(m, a4, T)
	a = m.M
	k = eG
aD:
	if k != 0 {
		goto aE
	}
	dX = 360
aF:
	dY = 0
	e = dX
	f = dY
	g = dY
a:
	dZ = m.G1
	Fn1332(m, dZ+75924, e, dZ+2799)
	a = m.M
	aq = f
	ar = 0
	as = g
aG:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if as == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	if aq == 0 {
		C = ar
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		C = ar
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		C = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	C = ar
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ea {
		goto r
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eb
	if eb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		au = C
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		au = C
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		au = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	au = C
	goto g
H:
	bs = 0
	bt = (bs - l2) & 3
	if bt == bs {
		a2 = l2
		goto aH
	}
	a0 = b + 96 + l2<<2
	bu = bt
	a1 = l2
aI:
	ex = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ex == 0 {
		at = a1
		goto c
	}
	bv = a1 + 1
	bw = bu + -1
	if bw != 0 {
		a0 = a0 + 4
		bu = bw
		a1 = bv
		goto aI
	}
	a2 = bv
aH:
	if uint32(l2+-1) < 3 {
		goto h
	}
	L = b + 96 + a2<<2
	N = a2
aJ:
	ey = *(*int32)(unsafe.Add(a, uint32(L)))
	if ey == 0 {
		at = N
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if ez != 0 {
		goto aK
	}
	at = N + 1
	goto c
aw:
	aZ = 0
	ev = m.G1
	ew = Fn1408(m, l3, bj, b+64, aZ, b+96, l2, av, ev+75951, aZ)
	a = m.M
	if ew < aZ {
		goto e
	}
	goto H
B:
	if l2 != 4 {
		goto ay
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bo + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto h
C:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bn + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = 0
	eq = m.G1
	er = Fn1408(m, l3, bj, b+64, aU, b+96, l2, av, eq+75951, aU)
	a = m.M
	if er < aU {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto H
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	goto C
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	goto D
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	goto E
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eA == 0 {
		goto az
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if eB == 0 {
		goto aA
	}
	bx = 4
	by = N + bx
	if by != bx {
		L = L + 16
		N = by
		goto aJ
	}
	goto h
I:
	dX = 362
	goto aF
s:
	e = 364
	f = 0
	g = bi
	goto a
J:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	e = dU
	f = dV
	g = dW
	goto a
b:
	if y == 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		e = z
		f = A
		g = B
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dS
	if dS != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	dT = y
	dU = z
	dV = A
	dW = B
	goto J
t:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		y = al
		z = am
		A = an
		B = ao
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		y = al
		z = am
		A = an
		B = ao
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	y = al
	z = am
	A = an
	B = ao
	goto b
d:
	al = ah
	am = ai
	an = aj
	ao = 0
	ap = ak
	goto t
K:
	dO = 0
	ah = dO
	ai = 365
	aj = dO
	ak = j
	goto d
L:
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dL {
		goto M
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dM
	if dM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[33])))
	dN = m.Env.PyUnicode_Join(m, f2, c)
	a = m.M
	if dN == 0 {
		goto aT
	}
	aq = K
	ar = dN
	as = J
	goto aG
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		e = ae
		f = af
		g = ag
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK == 0 {
		dT = ad
		dU = ae
		dV = af
		dW = ag
		goto J
	}
	e = ae
	f = af
	g = ag
	goto a
N:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+87)))
	if eL&16 == 0 {
		goto aU
	}
	bG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[34])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a5, eN)
	a = m.M
	if U == 0 {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		q = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bH + 1
	q = U
P:
	eR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eS = m.G32
	if eR == eS {
		goto aW
	}
	bO = b + 68
	V = q
	O = 0
	bP = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bQ = 0
	l = Fn1326(m, V, bO, bP, bQ)
	a = m.M
	if O == bQ {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	W = 0
	if l != 0 {
		goto aY
	}
	e = 362
	f = 0
	g = W
	goto a
aB:
	bD = m.G1
	Fn1332(m, bD+75924, 359, bD+2799)
	a = m.M
	C = a3
	goto i
F:
	eH = m.Env.PyUnicode_Format(m, a4, T)
	a = m.M
	k = eH
	goto aD
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA <= ax {
		goto R
	}
	if ax <= bA>>1 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax + 1
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eI+ax<<2))) = k
	goto N
R:
	eJ = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eJ != -1 {
		goto N
	}
	bC = 0
	ad = k
	ae = 360
	af = bC
	ag = bC
	goto u
S:
	ad = dF
	ae = dG
	af = dI
	ag = dH
	goto u
j:
	fV = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[36])))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dC == 0 {
		goto a0
	}
	fX = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, i, dB)
	a = m.M
	p = fX
a1:
	if p != 0 {
		goto a2
	}
	e = 388
	f = K
	g = J
	goto a
T:
	dx = 0
	dy = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		J = dy
		K = dx
		goto j
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz + 1
	J = dA
	K = dx
	goto j
U:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto V
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	J = d
	K = w
	goto j
w:
	if aC != 0 {
		al = R
		am = aB
		an = aD
		ao = R
		ap = aC
		goto t
	}
	y = R
	z = aB
	A = aD
	B = R
	goto b
a3:
	ac = 0
	aE = 364
	if o == ac {
		ah = n
		ai = aE
		aj = ac
		ak = v
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		ah = n
		ai = aE
		aj = ac
		ak = v
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		ah = n
		ai = aE
		aj = ac
		ak = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ah = n
	ai = aE
	aj = ac
	ak = v
	goto d
x:
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto w
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto w
k:
	c5 = m.G5
	if d != c5 {
		goto a4
	}
	J = c5
	K = 0
	goto j
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if bY == 0 {
		goto a5
	}
	eX = m.G26
	if S == eX {
		goto Y
	}
	eY = m.G14
	if S == eY {
		goto Y
	}
	eZ = m.G5
	if S != eZ {
		goto a6
	}
Y:
	e0 = m.G26
	cr = base.B2i32(S == e0)
a7:
	if cr == 0 {
		goto a8
	}
	cs = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[37])))
	fe = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bd, fe)
	a = m.M
	if Y == 0 {
		goto a9
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		t = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct + 1
	t = Y
Z:
	fi = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[38])))
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cx == 0 {
		goto ba
	}
	fk = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, t, cw)
	a = m.M
	j = fk
bb:
	cy = 0
	if j != 0 {
		goto bc
	}
	cz = 364
	cA = t
	cB = cy
bd:
	cC = 0
	aB = cz
	ab = cA
	R = cB
	aC = cC
	aD = cC
	goto x
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bX + 1
	d = h
	goto k
aV:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto be
	}
	eO = m.G20
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bI, eP)
	a = m.M
	if eQ == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bJ = Fn1334(m, a5)
	a = m.M
	if bJ == 0 {
		goto I
	}
	q = bJ
	goto P
aW:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bK + 1
bf:
	bL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bL + 1
bg:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	bO = b + 64
	V = a6
	O = a7
	bP = 2
	goto aX
aY:
	eT = m.G26
	if l == eT {
		goto ab
	}
	eU = m.G14
	if l == eU {
		goto ab
	}
	eV = m.G5
	if l != eV {
		goto bh
	}
ab:
	eW = m.G26
	bY = base.B2i32(l == eW)
	goto W
bh:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bV <= bW {
		bY = bW
		goto W
	}
	ad = l
	ae = 362
	af = bV
	ag = 0
	goto u
a8:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c3 <= az {
		goto ac
	}
	if az <= c3>>1 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c4 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az + 1
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+az<<2))) = h
	goto T
bc:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	cF = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
	be = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39])))
	fn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fm, be, fn)
	a = m.M
	if Z == 0 {
		goto bj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		u = Z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG + 1
	u = Z
ae:
	fr = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[40])))
	fs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cK == 0 {
		goto bk
	}
	ft = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, u, cJ)
	a = m.M
	n = ft
bl:
	if n != 0 {
		goto bm
	}
	aB = 365
	ab = u
	R = cy
	aC = j
	aD = 0
	goto x
a5:
	b3 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a8, e2)
	a = m.M
	if X == 0 {
		goto bn
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		r = X
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
	r = X
af:
	e6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[38])))
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b8 == 0 {
		goto bo
	}
	e8 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, r, b7)
	a = m.M
	s = e8
bp:
	if s != 0 {
		goto bq
	}
	cz = 377
	cA = r
	cB = 0
	goto bd
a6:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if b1 <= b2 {
		cr = b2
		goto a7
	}
	e = 363
	f = b1
	g = 0
	goto a
ag:
	e = 377
	f = 0
	g = W
	goto a
bn:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto br
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b5, e4)
	a = m.M
	if e5 == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	b6 = Fn1334(m, a8)
	a = m.M
	if b6 == 0 {
		goto ag
	}
	r = b6
	goto af
bo:
	e9 = m.Env.PyObject_GetAttr(m, r, b7)
	a = m.M
	s = e9
	goto bp
bq:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto ah
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	fa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fb = m.G32
	if fa == fb {
		goto bs
	}
	P = s
	cf = b + 68
	D = 0
	cg = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	fc = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[41])))
	if E == 0 {
		bb = P
		bc = D
		goto bu
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ch + 1
bv:
	ci = m.Env.PyObject_Vectorcall(m, P, cf, cg, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto aj
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	if ci != 0 {
		d = ci
		goto k
	}
	cp = 0
	bb = cp
	bc = cp
bu:
	cq = 377
	ay = 0
	if bc != 0 {
		al = bb
		am = cq
		an = ay
		ao = ay
		ap = bc
		goto t
	}
	y = bb
	z = cq
	A = ay
	B = ay
	goto b
bs:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cb {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cb + 1
bw:
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cc + 1
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto ak
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	P = a9
	cf = b + 64
	D = ba
	cg = 2
	goto bt
a9:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto by
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cu, fg)
	a = m.M
	if fh == 0 {
		bi = W
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cv = Fn1334(m, bd)
	a = m.M
	if cv == 0 {
		bi = W
		goto s
	}
	t = cv
	goto Z
ba:
	fl = m.Env.PyObject_GetAttr(m, t, cw)
	a = m.M
	j = fl
	goto bb
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bz
	}
	fo = m.G20
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cH, fp)
	a = m.M
	if fq == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cI = Fn1334(m, be)
	a = m.M
	if cI == 0 {
		goto K
	}
	u = cI
	goto ae
bk:
	fu = m.Env.PyObject_GetAttr(m, u, cJ)
	a = m.M
	n = fu
	goto bl
bm:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto al
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G32
	if fv == fw {
		goto bA
	}
	o = 0
	v = j
	cR = b + 64 | 4
	cS = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	fx = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[42])))
	if F == 0 {
		goto a3
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cT + 1
bC:
	cU = m.Env.PyObject_Vectorcall(m, v, cR, cS, F)
	a = m.M
	if o == 0 {
		goto z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto am
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	if cY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto an
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto ao
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	if cU != 0 {
		d = cU
		goto k
	}
	bi = 0
	goto s
bA:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cN + 1
bD:
	cO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cO {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cO + 1
bE:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto ap
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	o = bg
	v = bf
	cR = b + 64
	cS = 2
	goto bB
ac:
	fz = m.Env.PyList_Append(m, c, h)
	a = m.M
	if fz != -1 {
		goto T
	}
	e = 374
	f = 0
	g = W
	goto a
a4:
	fA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[43])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c6 {
		G = bh
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c6 + 1
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[43])))
	G = fC
bF:
	fD = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[44])))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if c8 == 0 {
		goto bG
	}
	fF = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, i, c7)
	a = m.M
	Q = fF
bH:
	if Q != 0 {
		goto bI
	}
	e = 385
	f = G
	g = d
	goto a
bG:
	fG = m.Env.PyObject_GetAttr(m, i, c7)
	a = m.M
	Q = fG
	goto bH
bI:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	fH = m.G5
	if Q != fH {
		goto bJ
	}
	w = G
A:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
bK:
	fM = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[36])))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if dh == 0 {
		goto bL
	}
	fO = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, i, dg)
	a = m.M
	H = fO
bM:
	if H != 0 {
		goto bN
	}
	y = d
	z = 387
	A = w
	B = d
	goto b
bJ:
	fI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[44])))
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if dc == 0 {
		goto bO
	}
	fK = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, i, db)
	a = m.M
	aa = fK
bP:
	if aa != 0 {
		goto bQ
	}
	e = 386
	f = G
	g = d
	goto a
bO:
	fL = m.Env.PyObject_GetAttr(m, i, db)
	a = m.M
	aa = fL
	goto bP
bQ:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		w = aa
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		w = aa
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = aa
	goto A
bL:
	fP = m.Env.PyObject_GetAttr(m, i, dg)
	a = m.M
	H = fP
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[45])))
	if I == 0 {
		goto bR
	}
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = di + 1
bS:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[46])))
	x = m.Env.PyObject_VectorcallMethod(m, fS, b+64, int32(-2147483647), I)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	if x != 0 {
		goto bT
	}
	e = 387
	f = w
	g = d
	goto a
bR:
	aB = 387
	ab = H
	R = d
	aC = 0
	aD = w
	goto x
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp <= aA {
		goto au
	}
	if aA <= dp>>1 {
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dq + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA + 1
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fT+aA<<2))) = x
	goto U
au:
	fU = m.Env.PyList_Append(m, c, x)
	a = m.M
	if fU != -1 {
		goto U
	}
	dF = x
	dG = 387
	dH = d
	dI = w
	goto S
a0:
	fY = m.Env.PyObject_GetAttr(m, i, dB)
	a = m.M
	p = fY
	goto a1
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dD <= aF {
		goto av
	}
	if aF <= dD>>1 {
		goto av
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dE + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fZ+aF<<2))) = p
	goto L
av:
	f0 = m.Env.PyList_Append(m, c, p)
	a = m.M
	if f0 != -1 {
		goto L
	}
	dF = p
	dG = 388
	dH = J
	dI = K
	goto S
aT:
	e = 389
	f = K
	g = J
	goto a
}
func Fn2754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, fB, b, cB, aP, cC, bB, cD, bC, cE, bD, cF, bE, fC, fD, bF int32
	var cG, bG, cH, bH, cI, aQ, fE, fF, fG, bI, fH, fI, cJ, cK, bJ, bK int32
	var fJ, bL, bM, S, T, fK, fL, fM, fN, cL, fO, cM, fP, G, B, fQ int32
	var cN, fR, fS, D, cO, h, cP, cQ, fT, fU, cR, c, cS, bN, cT, cU int32
	var cV, an, fV, fW, fX, fY, cW, cX, cY, cZ, c0, bO, c1, aR, c2, aS int32
	var fZ, f0, e, c3, c4, bP, f1, bQ, c5, f2, f3, ao, f4, c6, f5, c7 int32
	var f6, f7, p, c8, f8, f9, c9, da, db, dc, dd, aT, de, ga, df, gb int32
	var bR, aU, aV, aW, dg, aX, d, ap, dh, di, dj, dk, f, k, O, l int32
	var gc, gd, dl, ge, bS, dm, bT, dn, bU, do, bV, dp, dq, gf, gg, gh int32
	var dr, ds, i, bW, dt, gi, gj, du, dv, aY, dw, gk, dx, bX, dy, dz int32
	var aq, gl, gm, gn, gp, dA, dB, dC, gq, gr, gs, aZ, dD, bY, dE, dF int32
	var bZ, dG, ar, as, dH, dI, C, dJ, dK, gt, b0, P, at, gu, gv, dL int32
	var dM, dN, dO, dP, g, n, dQ, dR, dS, dT, dU, dV, gw, gx, U, dW int32
	var dX, dY, dZ, d0, d1, gy, gz, V, b1, d2, d3, d4, gA, gB, gC, gD int32
	var gE, gF, gG, gH, d5, d6, gI, W, j, d7, d8, gJ, d9, gK, au, b2 int32
	var ea, b3, eb, ec, ed, ee, av, ef, b4, b5, b6, gL, gM, b7, eg, gN int32
	var gO, gP, gQ, b8, eh, gR, gS, aw, ei, a0, ej, H, I, J, K, gT int32
	var ek, gU, el, gV, gW, o, gX, em, gY, en, gZ, g0, E, eo, ep, g1 int32
	var g2, eq, F, er, b9, es, et, eu, ca, cb, cc, cd, ce, cf, cg, g3 int32
	var g4, ev, a1, ew, g5, g6, g7, g8, ex, a2, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, g9, X, eI, ha, hb, eJ, L, eK, eL, eM, hc, hd int32
	var eN, he, hf, hg, hh, eO, hi, hj, ax, eP, eQ, eR, ch, eS, eT, eU int32
	var ay, eV, eW, eX, eY, hk, eZ, e0, hl, hm, hn, ci, cj, ck, cl, cm int32
	var cn, a3, a4, a5, a6, a7, a8, a9, e1, e2, az, aA, aB, aC, aD, aE int32
	var aF, Y, Z, aa, ab, ac, ad, ae, e3, e4, ba, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, q, r, s, t, u, v, w, x, y, z, A, e5, e6, bm int32
	var bn, Q, bo, bp, bq, br, bs, bt, R, e7, e8, e9, fa, af, ag, ah int32
	var ai, aj, ak, al, am, fb, aG, N, aH, aI, aJ, aK, aL, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, bu, fm, fn, bv, fo, fp, bw, fq, fr int32
	var aM, bx, ho, hp, hq, by, fs, ft, bz, fu, fv, bA, fw, fx, fy, aN int32
	var aO int32
	var hr, hs, ht, hu, fz, fA int64
	var hv float64
	_, _, _, _, _, _ = fG, gp, gs, hh, hn, hq
	cA = 0
	fB = m.G0
	b = fB - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	cB = m.G1
	hr = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hs
	if l3 == cA {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto f
	}
	if aP == 0 {
		goto K
	}
	cC = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 92453
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 29282
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aQ+106922, b+64)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bz == 0 {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fv
	if fv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bA == 0 {
		goto q
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fw {
		goto q
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fx
	if fx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	fy = m.G1
	Fn2591(m, fy+92431, 433, fy+2886)
	a = m.M
	aN = b
	aO = 0
h:
	m.G0 = aN + 160
	return aO
f:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if by == 0 {
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fs {
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ft
	if ft != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx + 92453
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx + 29282
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bx+106922, b+96)
	a = m.M
	goto f
au:
	aM = T + 2
	goto b
av:
	aM = T + 3
	goto b
aw:
	aM = l2 + bK
	goto b
i:
	fO = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[49])))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	G = *(*int32)(unsafe.Add(a, uint32(b)+148))
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cN == 0 {
		goto ax
	}
	fR = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, B, cM)
	a = m.M
	D = fR
ay:
	cO = 439
	h = 0
	if D != 0 {
		goto az
	}
	cP = 0
	cY = cP
	cZ = cO
	c0 = cP
aA:
	bO = 0
	af = bO
	ag = b
	ah = bO
	ai = cY
	aj = cZ
	ak = h
	al = c0
	am = bO
c:
	fb = m.G1
	Fn2591(m, fb+92431, aj, fb+2886)
	a = m.M
	aG = af
	N = ag
	aH = ah
	aI = ai
	aJ = ak
	aK = al
	aL = am
aB:
	if aI == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fe {
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ff
	if ff != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fg {
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fh
	if fh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aG == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aH == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fk {
		goto v
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fl
	if fl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	bu = *(*int32)(unsafe.Add(a, uint32(N)+144))
	if bu == 0 {
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fm {
		goto w
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fn
	if fn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
w:
	bv = *(*int32)(unsafe.Add(a, uint32(N)+148))
	if bv == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto x
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fp
	if fp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	bw = *(*int32)(unsafe.Add(a, uint32(N)+152))
	if bw == 0 {
		aN = N
		aO = aJ
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fq {
		aN = N
		aO = aJ
		goto h
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fr
	if fr != 0 {
		aN = N
		aO = aJ
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aN = N
	aO = aJ
	goto h
N:
	cJ = 3
	cK = l2 & cJ
	if cK == cJ {
		bM = l2
		goto aC
	}
	bJ = b + 144 + l2<<2
	bK = 0
aD:
	fJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fJ == 0 {
		goto aw
	}
	bL = bK + 1
	if cK^bL != 3 {
		bJ = bJ + 4
		bK = bL
		goto aD
	}
	bM = l2 + bL
aC:
	if uint32(l2) < 3 {
		goto i
	}
	S = b + 144 + bM<<2
	T = bM
aE:
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if fK == 0 {
		aM = T
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fL != 0 {
		goto aF
	}
	aM = T + 1
	goto b
ar:
	bI = 0
	fH = m.G1
	fI = Fn2694(m, l3, cC, b+128, bI, b+144, l2, aP, fH+92453, bI)
	a = m.M
	if fI < bI {
		goto f
	}
	goto N
K:
	if l2 != 3 {
		goto at
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cG + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cH + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cI + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	goto i
L:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = 0
	fC = m.G1
	fD = Fn2694(m, l3, cC, b+128, bE, b+144, l2, aP, fC+92453, bE)
	a = m.M
	if fD < bE {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto N
M:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cE {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	goto L
as:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cD {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cD + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	goto M
aF:
	fM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fM == 0 {
		goto au
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fN == 0 {
		goto av
	}
	cL = T + 4
	if cL != 3 {
		S = S + 16
		T = cL
		goto aE
	}
	goto i
ax:
	fS = m.Env.PyObject_GetAttr(m, B, cM)
	a = m.M
	D = fS
	goto ay
O:
	if c1 != 0 {
		goto aM
	}
	aR = 0
	H = aR
	I = aR
	J = aR
	K = aR
y:
	gT = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[50])))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	el = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if el == 0 {
		goto aN
	}
	gV = m.T0[el].(func(*base.Module, int32, int32) int32)(m, B, ek)
	a = m.M
	o = gV
aO:
	if o != 0 {
		goto aP
	}
	af = H
	ag = b
	ah = I
	ai = c
	aj = 449
	ak = h
	al = J
	am = K
	goto c
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	cR = 0
	c = m.Env.PyObject_VectorcallMethod(m, fU, b+128, int32(-2147483646), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto z
	}
	bN = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		cU = bN
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT
aR:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	an = 0
	if c == an {
		af = an
		ag = b
		ah = an
		ai = cR
		aj = cO
		ak = h
		al = an
		am = an
		goto c
	}
	fV = m.G26
	if c == fV {
		goto P
	}
	fW = m.G14
	if c == fW {
		goto P
	}
	fX = m.G5
	if c != fX {
		goto aS
	}
P:
	fY = m.G26
	c1 = base.B2i32(c == fY)
	goto O
aS:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cW <= cX {
		c1 = cX
		goto O
	}
	cY = c
	cZ = 440
	c0 = cW
	goto aA
j:
	if Q == 0 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if R == 0 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	af = bm
	ag = bn
	ah = bo
	ai = bs
	aj = bp
	ak = bq
	al = br
	am = bt
	goto c
a:
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e5 {
		bm = q
		bn = r
		Q = s
		bo = u
		bp = v
		bq = w
		br = x
		bs = y
		bt = z
		R = A
		goto j
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e6
	if e6 != 0 {
		bm = q
		bn = r
		Q = s
		bo = u
		bp = v
		bq = w
		br = x
		bs = y
		bt = z
		R = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bm = q
	bn = r
	Q = s
	bo = u
	bp = v
	bq = w
	br = x
	bs = y
	bt = z
	R = A
	goto j
C:
	if be == 0 {
		bm = bb
		bn = bc
		Q = bd
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		R = bl
		goto j
	}
	q = bb
	r = bc
	s = bd
	t = be
	u = bf
	v = bg
	w = bh
	x = bi
	y = bj
	z = bk
	A = bl
	goto a
D:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	bb = cp
	bc = cq
	bd = cr
	be = cs
	bf = ct
	bg = cu
	bh = cv
	bi = cw
	bj = cx
	bk = cy
	bl = cz
	goto C
k:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if e3 <= 1073741823 {
		goto aT
	}
	bb = Z
	bc = b
	bd = 0
	be = aa
	bf = ab
	bg = ac
	bh = h
	bi = ad
	bj = c
	bk = ae
	bl = 0
	goto C
d:
	Y = az
	Z = aA
	aa = aC
	ab = aB
	ac = aD
	ad = aE
	ae = aF
	goto k
Q:
	e1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if e1 <= 1073741823 {
		goto aU
	}
	q = a4
	r = b
	s = a5
	t = d
	u = a6
	v = a7
	w = h
	x = e
	y = c
	z = a8
	A = a9
	goto a
R:
	cn = 0
	if ci != 0 {
		a3 = ci
		a4 = cj
		a5 = cn
		a6 = ck
		a7 = cl
		a8 = cm
		a9 = cn
		goto Q
	}
	q = cj
	r = b
	s = cn
	t = d
	u = ck
	v = cl
	w = h
	x = e
	y = c
	z = cm
	A = 0
	goto a
S:
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	hk = Fn2729(m)
	a = m.M
	if hk != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	eZ = m.G1
	if P != 0 {
		goto aW
	}
	e0 = 29282
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ + e0
	hl = m.G34
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, eZ+55781, b+48)
	a = m.M
aV:
	ci = P
	cj = k
	ck = l
	cl = 443
	cm = f
	goto R
U:
	q = g
	r = b
	s = 0
	t = d
	u = n
	v = eV
	w = h
	x = e
	y = c
	z = f
	A = 0
	goto a
l:
	g9 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[52])))
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	eJ = 0
	L = m.Env.PyObject_VectorcallMethod(m, hb, b+128, int32(-2147483645), eJ)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto V
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if L != 0 {
		goto aZ
	}
	q = g
	r = b
	s = 0
	t = d
	u = n
	v = 448
	w = h
	x = e
	y = c
	z = j
	A = eJ
	goto a
a0:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = m.G11
	if g3 != g4 {
		goto a1
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ev <= a1 {
		goto W
	}
	if a1 <= ev>>1 {
		goto W
	}
	ew = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ew {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ew + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a1 + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(g5+a1<<2))) = F
m:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	eE = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < eF {
		eH = eE
		goto a3
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF + 1
	eH = eG
a3:
	aG = H
	N = b
	aH = I
	aI = c
	aJ = eH
	aK = J
	aL = K
	goto aB
E:
	q = ca
	r = b
	s = 0
	t = cc
	u = cb
	v = cd
	w = h
	x = ce
	y = c
	z = cf
	A = cg
	goto a
aM:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c2 + 1
a4:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	e = m.Env.PyObject_VectorcallMethod(m, f0, b+128, int32(-2147483647), aS)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if e == 0 {
		bP = 0
		af = aS
		ag = b
		ah = bP
		ai = c
		aj = 441
		ak = h
		al = bP
		am = bP
		goto c
	}
	f1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[55])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		ao = bQ
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[55])))
	ao = f3
a5:
	f4 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[50])))
	f5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if c7 == 0 {
		goto a6
	}
	f6 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, B, c6)
	a = m.M
	p = f6
a7:
	if p != 0 {
		goto a8
	}
	af = aS
	ag = b
	ah = 0
	ai = c
	aj = 443
	ak = h
	al = e
	am = ao
	goto c
a6:
	f7 = m.Env.PyObject_GetAttr(m, B, c6)
	a = m.M
	p = f7
	goto a7
a8:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G11
	if c8 == f8 {
		goto a9
	}
	f9 = m.G13
	if c8 != f9 {
		goto ba
	}
a9:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c9 <= 1073741823 {
		goto bb
	}
	aX = 0
	d = p
	ap = 0
F:
	dh = 0
	di = dh
	dj = aX
	dk = dh
	f = ao
bc:
	k = di
	O = dj
	l = dk
bd:
	if ap != 0 {
		goto be
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gc != gd {
		goto bf
	}
	if dl <= O {
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ge+O<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dm < 1073741824 {
		bU = bS
		do = dm
		goto aa
	}
	bV = bS
ab:
	i = bV
	bW = O + 1
bg:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gi = m.G13
	if dt == gi {
		goto bh
	}
	gj = m.G11
	if dt != gj {
		goto bi
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if du != 2 {
		aq = du
		goto ac
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dw {
		dx = dv
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dw + 1
	gk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dx = gk
bj:
	bX = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dy <= 1073741823 {
		dF = aY
		bZ = bX
		dG = dy
		goto ad
	}
	ar = aY
	as = bX
ae:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		g = ar
		n = as
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI == 0 {
		dN = i
		dO = ar
		dP = as
		goto af
	}
	g = ar
	n = as
o:
	if k == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dU + 1
bk:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	U = m.Env.PyObject_VectorcallMethod(m, gx, b+128, int32(-2147483647), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ag
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if U != 0 {
		goto bl
	}
	eV = 444
	goto U
ah:
	if 1073741823 < bR {
		aX = aU
		d = aV
		ap = aW
		goto F
	}
	dg = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		aX = aU
		d = aV
		ap = aW
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aX = aU
	d = aV
	ap = aW
	goto F
ba:
	dc = 443
	dd = 0
	aT = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aT != 0 {
		goto bm
	}
	de = 0
	Y = p
	Z = dd
	aa = de
	ab = de
	ac = dc
	ad = e
	ae = ao
	goto k
bb:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	db = 0
	bR = da
	aU = db
	aV = p
	aW = db
	goto ah
bm:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	if df == 0 {
		Y = p
		Z = dd
		aa = aT
		ab = 0
		ac = dc
		ad = e
		ae = ao
		goto k
	}
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = gb
	aU = -1
	aV = aT
	aW = df
	goto ah
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gy = m.G27
	gz = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[56])))
	if d1 != gy {
		goto bo
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1&1 == 0 {
		goto bp
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d2 {
		j = V
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d2 + 1
	j = V
ai:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		goto aj
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	gJ = m.G5
	if j == gJ {
		goto ak
	}
	if j == c {
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = m.G27
	if d9 != gK {
		goto bq
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != b2 {
		goto br
	}
	av = int32(uint32(au) >> 3)
bs:
	if av == 0 {
		goto l
	}
	if av == 1 {
		goto bt
	}
	ef = av << 2
	b4 = av
	b5 = c + 8 + ef
	b6 = j + ef + 8
bu:
	gL = *(*int32)(unsafe.Add(a, uint32(b6)))
	gM = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = gL - gM
	if uint32(b4) < 2 {
		aw = b7
		goto al
	}
	eg = -4
	if b7 == 0 {
		b4 = b4 + -1
		b5 = b5 + eg
		b6 = b6 + eg
		goto bu
	}
	aw = b7
al:
	if aw == 0 {
		goto l
	}
	if au&2 != 0 {
		goto bv
	}
	ei = aw
bw:
	a0 = ei
I:
	ej = int32(uint32(a0^-1) >> 31)
bx:
	if ej == 0 {
		di = g
		dj = bW
		dk = n
		f = j
		goto bc
	}
	goto l
n:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		H = k
		I = l
		J = e
		K = f
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		H = k
		I = l
		J = e
		K = f
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	H = k
	I = l
	J = e
	K = f
	goto y
be:
	dp = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dp != 0 {
		i = dp
		bW = O
		goto bg
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto n
	}
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn2615(m, dq, gg)
	a = m.M
	if gh != 0 {
		goto by
	}
	ca = k
	cb = l
	cc = d
	cd = 443
	ce = e
	cf = f
	cg = 0
	goto E
aa:
	*(*int32)(unsafe.Add(a, uint32(bU))) = do + 1
	bV = bU
	goto ab
bf:
	if dl <= O {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+16+O<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dn {
		bV = bT
		goto ab
	}
	bU = bT
	do = dn
	goto aa
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
af:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	g = dO
	n = dP
	goto o
bi:
	C = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if C != 0 {
		goto bz
	}
	az = i
	aA = k
	aB = l
	aC = d
	aD = 443
	aE = e
	aF = f
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dG + 1
	ar = dF
	as = bZ
	goto ae
bA:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dD + 1
bB:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dE {
		ar = aZ
		as = bY
		goto ae
	}
	dF = aZ
	bZ = bY
	dG = dE
	goto ad
ac:
	if aq < 3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	gl = m.G1
	gm = m.G34
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, gl+107006, b+16)
	a = m.M
	az = i
	aA = k
	aB = l
	aC = d
	aD = 443
	aE = e
	aF = f
	goto d
bh:
	dz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dz == 2 {
		goto bA
	}
	aq = dz
	goto ac
bC:
	dA = 443
	if aq < 0 {
		az = i
		aA = k
		aB = l
		aC = d
		aD = dA
		aE = e
		aF = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	dB = m.G1
	if aq == 1 {
		goto bD
	}
	dC = 29282
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dB + dC
	gq = m.G34
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, dB+55781, b+32)
	a = m.M
	az = i
	aA = k
	aB = l
	aC = d
	aD = dA
	aE = e
	aF = f
	goto d
bD:
	dC = 107542
	goto bE
bz:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	gt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(gt)+112))
	P = m.T0[b0].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if P == 0 {
		eW = 0
		goto S
	}
	at = m.T0[b0].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if at == 0 {
		eW = 1
		goto S
	}
	gu = m.T0[b0].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	gv = Fn2728(m, gu, 2)
	a = m.M
	if !(0 <= gv) {
		a3 = P
		a4 = k
		a5 = at
		a6 = l
		a7 = 443
		a8 = f
		a9 = C
		goto Q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		g = P
		n = at
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		g = P
		n = at
		goto o
	}
	dN = C
	dO = P
	dP = at
	goto af
bl:
	dY = Fn2716(m, U, e)
	a = m.M
	if !(0 <= dY) {
		Y = U
		Z = g
		aa = d
		ab = n
		ac = 444
		ad = e
		ae = f
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d0
	if d0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if dY == 0 {
		k = g
		O = bW
		l = n
		goto bd
	}
	goto bn
e:
	if W != 0 {
		j = W
		goto ai
	}
	eV = 445
	goto U
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d3 != 0 {
		goto bG
	}
	d6 = d5
bH:
	gI = m.Env.PyLong_FromLong(m, d6+1)
	a = m.M
	W = gI
	goto e
bo:
	gF = m.G25
	if d1 != gF {
		goto bI
	}
	hv = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gG = m.Env.PyFloat_FromDouble(m, base.F64_add(hv, float64(1)))
	a = m.M
	W = gG
	goto e
bp:
	d3 = b1 & 2
	d4 = int32(uint32(b1) >> 3)
	if d4 == 1 {
		goto bF
	}
	if d4 != 2 {
		goto bJ
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fz = ht<<30 | hu
	if d3 != 0 {
		goto bK
	}
	fA = fz
bL:
	gA = m.Env.PyLong_FromLongLong(m, fA+1)
	a = m.M
	W = gA
	goto e
bJ:
	gB = m.G27
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+48))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	W = gE
	goto e
bK:
	fA = 0 - fz
	goto bL
bI:
	gH = m.Env.PyNumber_InPlaceAdd(m, f, V)
	a = m.M
	W = gH
	goto e
bG:
	d6 = 0 - d5
	goto bH
bt:
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = gR - gS
	goto al
ao:
	eh = 0
	if eh <= b8 {
		ej = b8
		goto bx
	}
	q = g
	r = b
	s = 0
	t = d
	u = n
	v = 446
	w = h
	x = e
	y = c
	z = j
	A = eh
	goto a
ak:
	gP = m.Env.PyObject_RichCompare(m, j, c, int32(5))
	a = m.M
	gQ = Fn2717(m, gP)
	a = m.M
	b8 = gQ
	goto ao
bq:
	gN = m.G25
	if d9 != gN {
		goto ak
	}
	gO = Fn2755(m, j, c)
	a = m.M
	b8 = gO
	goto ao
br:
	ea = 3
	b3 = au & ea
	eb = b2 & ea
	if !(uint32(b3) <= uint32(eb)) {
		a0 = -1
		goto I
	}
	if !(uint32(eb) <= uint32(b3)) {
		a0 = 1
		goto I
	}
	ec = 3
	ed = int32(uint32(au) >> (uint(ec) % 32))
	ee = (ed - int32(uint32(b2)>>(uint(ec)%32))) * (1 - b3)
	if ee != 0 {
		a0 = ee
		goto I
	}
	av = ed
	goto bs
bv:
	ei = 0 - aw
	goto bw
aN:
	gW = m.Env.PyObject_GetAttr(m, B, ek)
	a = m.M
	o = gW
	goto aO
aP:
	gX = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[49])))
	gY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if en == 0 {
		goto bM
	}
	gZ = m.T0[en].(func(*base.Module, int32, int32) int32)(m, B, em)
	a = m.M
	E = gZ
bN:
	eo = 449
	if E != 0 {
		goto bO
	}
	ca = H
	cb = I
	cc = o
	cd = eo
	ce = J
	cf = K
	cg = 0
	goto E
bM:
	g0 = m.Env.PyObject_GetAttr(m, B, em)
	a = m.M
	E = g0
	goto bN
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ep + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	eq = 0
	F = m.Env.PyObject_VectorcallMethod(m, g2, b+128, int32(-2147483645), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < er {
		goto J
	}
	b9 = er + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		et = b9
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto J
	}
	et = es
bQ:
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if F != 0 {
		goto a0
	}
	ca = H
	cb = I
	cc = o
	cd = eo
	ce = J
	cf = K
	cg = eq
	goto E
ap:
	az = F
	aA = H
	aB = I
	aC = o
	aD = 449
	aE = J
	aF = K
	goto d
a1:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ex = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, g8, b+128, int32(-2147483646), ex)
	a = m.M
	if a2 == ex {
		goto ap
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ey {
		goto m
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ez
	if ez != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto m
W:
	g6 = m.Env.PyList_Append(m, o, F)
	a = m.M
	if 0 <= g6 {
		goto m
	}
	goto ap
aZ:
	eM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hc = m.G33
	if eM == hc {
		goto bR
	}
	hd = m.G5
	if L != hd {
		eN = m.G1
		he = *(*int32)(unsafe.Add(a, uint32(eM)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eN + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = he
		hf = m.G16
		hg = *(*int32)(unsafe.Add(a, uint32(hf)))
		hh = m.Env.PyErr_Format(m, hg, eN+29047, b)
		a = m.M
		ci = L
		cj = g
		ck = n
		cl = 448
		cm = j
		goto R
	}
bR:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	hi = m.G34
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	ax = Fn2583(m, hj, b+132, -2147483647)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eP {
		goto aq
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eQ
	if eQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eR = 447
	if ax == 0 {
		q = g
		r = b
		s = 0
		t = d
		u = n
		v = eR
		w = h
		x = e
		y = c
		z = j
		A = eO
		goto a
	}
	ch = 0
	Fn2626(m, ax, ch, ch)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if !(eS <= 1073741823) {
		q = g
		r = b
		s = 0
		t = d
		u = n
		v = eR
		w = h
		x = e
		y = c
		z = j
		A = ch
		goto a
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eT
	eU = 447
	ay = 0
	if eT == ay {
		co = ax
		cp = g
		cq = b
		cr = ay
		cs = d
		ct = n
		cu = eU
		cv = h
		cw = e
		cx = c
		cy = j
		cz = ay
		goto D
	}
	q = g
	r = b
	s = ay
	t = d
	u = n
	v = eU
	w = h
	x = e
	y = c
	z = j
	A = ay
	goto a
aW:
	e0 = 107542
	goto aX
aU:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e2
	if e2 != 0 {
		q = a4
		r = b
		s = a5
		t = d
		u = a6
		v = a7
		w = h
		x = e
		y = c
		z = a8
		A = a9
		goto a
	}
	co = a3
	cp = a4
	cq = b
	cr = a5
	cs = d
	ct = a6
	cu = a7
	cv = h
	cw = e
	cx = c
	cy = a8
	cz = a9
	goto D
aT:
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	ba = 0
	if e4 != 0 {
		bb = Z
		bc = b
		bd = ba
		be = aa
		bf = ab
		bg = ac
		bh = h
		bi = ad
		bj = c
		bk = ae
		bl = ba
		goto C
	}
	co = Y
	cp = Z
	cq = b
	cr = ba
	cs = aa
	ct = ab
	cu = ac
	cv = h
	cw = ad
	cx = c
	cy = ae
	cz = ba
	goto D
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eM, b, bw, eN, aC, bx, aU, by, aV, bz, eO, eP, aW, bA, aX, bB int32
	var aD, eQ, eR, eS, eT, eU, bC, aY, aZ, bD, eV, bE, bF, a0, F, G int32
	var eW, eX, eY, eZ, bG, bH, f, bI, e0, a1, e1, Y, bJ, bK, e2, e3 int32
	var e4, bL, u, e5, e6, a2, a3, bM, bN, bO, bP, H, bQ, Z, bR, bS int32
	var I, bT, bU, bV, bW, e7, bX, e8, a4, e9, aa, bY, bZ, fa, fb, fc int32
	var b0, v, fd, fe, a5, a6, b1, b2, b3, b4, ab, J, b5, b6, b7, h int32
	var b8, b9, ca, cb, cc, ff, fg, cd, ce, cf, cg, ch, aE, fh, ci, fi int32
	var a7, aF, aG, aH, cj, aI, d, ac, aJ, e, g, fj, fk, ck, fl, a8 int32
	var cl, a9, cm, cn, ba, bb, co, cp, fm, fn, fo, ad, cq, cr, c, z int32
	var cs, ct, cu, fp, bc, fq, ae, cv, cw, fr, fs, ft, cx, i, cy, fu int32
	var bd, fv, af, cz, cA, fw, fx, fy, cB, ag, cC, fz, be, fA, ah, cD int32
	var cE, fB, fC, fD, cF, aK, cG, A, cH, fE, fF, bf, bg, cI, cJ, cK int32
	var cL, ai, cM, K, cN, cO, j, cP, cQ, cR, cS, cT, cU, bh, fG, fH int32
	var fI, fJ, cV, cW, cX, cY, aj, cZ, c0, fK, fL, aL, c1, c2, c3, c4 int32
	var c5, fM, bi, fN, ak, c6, c7, fO, fP, fQ, c8, k, c9, fR, bj, fS int32
	var al, da, db, fT, fU, fV, dc, L, fW, fX, bk, bl, dd, de, df, dg int32
	var am, dh, N, di, dj, l, dk, dl, dm, dn, do, dp, dq, fY, fZ, f0 int32
	var f1, dr, ds, f2, bm, f3, an, dt, du, f4, f5, f6, dv, w, f7, f8 int32
	var bn, bo, dw, dx, dy, dz, O, dA, dB, B, f9, C, dC, aM, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bp, dM, dN, dO, dP, dQ, dR, ga, bq int32
	var gb, ao, dS, dT, gc, gd, ge, dU, x, gf, gg, br, bs, dV, dW, dX int32
	var dY, dZ, D, d0, P, gh, E, d1, aN, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, bt, eb, ec, ed, ap, ee, Q, aq, ar, as, ef, eg, bu, aO int32
	var R, S, T, U, at, au, av, aw, ax, bv, n, o, p, q, r, y int32
	var s, t, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, ay, az int32
	var et, eu, ev, ew, ex, ey, V, W, X, ez, eA, eB, eC, aP, eD, eE int32
	var aQ, eF, eG, aA, aR, gi, gj, gk, aS, eH, eI, aT, eJ, eK, eL, aB int32
	var gl int64
	_, _ = eS, gk
	eM = m.G0
	b = eM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	gl = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	if l3 == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto F
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto G
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 48949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 29282
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aD+106922, b)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eJ {
		goto m
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eK
	if eK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	eL = m.G1
	Fn3552(m, eL+48930, 509, eL+3459)
	a = m.M
	aB = 0
i:
	m.G0 = b + 80
	return aB
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto h
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 48949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 29282
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, aR+106922, b+32)
	a = m.M
	goto g
aH:
	aA = F + 2
	goto d
aI:
	aA = F + 3
	goto d
j:
	bH = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[61])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[62])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a1, e1)
	a = m.M
	if Y == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		u = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
	u = Y
H:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e6 = m.G32
	if e5 == e6 {
		goto aK
	}
	H = 0
	bQ = b + 68
	Z = u
	bR = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bS = 0
	I = Fn3548(m, Z, bQ, bR, bS)
	a = m.M
	if H == bS {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto I
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	if I == 0 {
		goto o
	}
	e7 = m.G5
	if I != e7 {
		goto aM
	}
	ap = 0
p:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		V = ap
		W = f
		X = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ee + 1
	V = ap
	W = f
	X = I
J:
	if X == 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		aB = W
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		aB = W
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		aB = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aB = W
	goto i
K:
	bC = (2 - l2) & 3
	if bC == 0 {
		a0 = l2
		goto aN
	}
	aY = l2
	aZ = b + 56 + l2<<2
	bD = bC
aO:
	eV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eV == 0 {
		aA = aY
		goto d
	}
	bE = aY + 1
	bF = bD + -1
	if bF != 0 {
		aY = bE
		aZ = aZ + 4
		bD = bF
		goto aO
	}
	a0 = bE
aN:
	if uint32(l2+1) < 3 {
		goto j
	}
	F = a0
	G = b + 56 + a0<<2
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if eW == 0 {
		aA = F
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if eX != 0 {
		goto aQ
	}
	aA = F + 1
	goto d
aE:
	eT = m.G1
	eU = Fn3650(m, l3, bx, b+64, b+56, l2, aC, eT+48949)
	a = m.M
	if eU < 0 {
		goto g
	}
	goto K
F:
	if l2 != 2 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bB + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto j
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	eO = m.G1
	eP = Fn3650(m, l3, bx, b+64, b+56, l2, aC, eO+48949)
	a = m.M
	if eP < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto K
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto G
aQ:
	eY = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if eY == 0 {
		goto aH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if eZ == 0 {
		goto aI
	}
	bG = F + 4
	if bG != 2 {
		F = bG
		G = G + 16
		goto aP
	}
	goto j
L:
	ey = m.G1
	Fn3552(m, ey+48930, ex, ey+3459)
	a = m.M
	V = ev
	W = 0
	X = ew
	goto J
M:
	ev = 0
	ew = et
	ex = eu
	goto L
o:
	et = 0
	eu = 512
	goto M
aJ:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aV
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, bK, e3)
	a = m.M
	if e4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bL = Fn3555(m, a1)
	a = m.M
	if bL == 0 {
		goto o
	}
	u = bL
	goto H
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN + 1
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	H = a3
	bQ = b + 64
	Z = a2
	bR = 2
	goto aL
t:
	et = I
	eu = 514
	goto M
e:
	ev = ay
	ew = I
	ex = az
	goto L
a:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if t == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto w
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if o == 0 {
		ay = p
		az = s
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		ay = p
		az = s
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		ay = p
		az = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ay = p
	az = s
	goto e
f:
	bv = 0
	n = bv
	o = at
	p = au
	q = av
	r = bv
	y = aw
	s = ax
	t = bv
	goto a
c:
	at = R
	au = S
	av = 0
	aw = T
	ax = U
	goto f
P:
	R = 0
	S = c
	T = d
	U = 515
	goto c
Q:
	aO = 0
	n = i
	o = aO
	p = c
	q = aO
	r = aO
	y = d
	s = 515
	t = aO
	goto a
R:
	bu = 0
	n = i
	o = bu
	p = c
	q = bu
	r = ag
	y = d
	s = 515
	t = bu
	goto a
k:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if ar == 0 {
		ay = aq
		az = as
		goto e
	}
	R = 0
	S = aq
	T = ar
	U = as
	goto c
T:
	at = 0
	au = c
	av = aj
	aw = d
	ax = 518
	goto f
U:
	at = k
	au = c
	av = aj
	aw = d
	ax = 518
	goto f
V:
	R = dq
	S = c
	T = d
	U = 519
	goto c
aM:
	bX = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[61])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[63])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e8, a4, e9)
	a = m.M
	if aa == 0 {
		goto aY
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bY {
		v = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY + 1
	v = aa
W:
	fd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fe = m.G32
	if fd == fe {
		goto aZ
	}
	ab = v
	J = 0
	b5 = b + 68
	b6 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	b7 = 0
	h = Fn3548(m, ab, b5, b6, b7)
	a = m.M
	if J == b7 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	if h == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ff = m.G11
	if cc == ff {
		goto a1
	}
	fg = m.G13
	if cc != fg {
		goto a2
	}
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto a3
	}
	aI = 0
	d = h
	ac = 0
z:
	aJ = b + 68
	e = 0
	g = aI
b:
	if ac != 0 {
		goto a4
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fj != fk {
		goto a5
	}
	if ck <= g {
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fl+g<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cl < 1073741824 {
		cn = cl
		ba = a8
		goto Y
	}
	bb = a8
Z:
	c = bb
	z = g + 1
a6:
	if e == 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cu = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[61])))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[64])))
	fq = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bc, fq)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		i = ae
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	i = ae
aa:
	cy = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[61])))
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[65])))
	fv = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bd, fv)
	a = m.M
	if af == 0 {
		goto a8
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		ag = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
	ag = af
ab:
	cC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[61])))
	be = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[66])))
	fA = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fz, be, fA)
	a = m.M
	if ah == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		aK = ah
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD + 1
	aK = ah
ac:
	cG = 515
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto ba
	}
	cH = 0
	n = i
	o = cH
	p = c
	q = aK
	r = ag
	y = d
	s = cG
	t = cH
	goto a
aY:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bb
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bZ, fb)
	a = m.M
	if fc == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	b0 = Fn3555(m, a4)
	a = m.M
	if b0 == 0 {
		goto t
	}
	v = b0
	goto W
aZ:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b1 + 1
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b2 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2 + 1
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto ad
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	ab = a5
	J = a6
	b5 = b + 64
	b6 = 2
	goto a0
ae:
	if 1073741823 < a7 {
		aI = aF
		d = aG
		ac = aH
		goto z
	}
	cj = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		aI = aF
		d = aG
		ac = aH
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aI = aF
	d = aG
	ac = aH
	goto z
a2:
	cg = 514
	ch = 0
	aE = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aE != 0 {
		goto be
	}
	Q = h
	aq = ch
	ar = 0
	as = cg
	goto k
a3:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	cf = 0
	a7 = ce
	aF = cf
	aG = h
	aH = cf
	goto ae
be:
	fh = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	if ci == 0 {
		Q = h
		aq = ch
		ar = aE
		as = cg
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = fi
	aF = -1
	aG = aE
	aH = ci
	goto ae
l:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		ap = e
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		ap = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = e
	goto p
a4:
	co = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if co != 0 {
		c = co
		z = g
		goto a6
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto l
	}
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn3576(m, cp, fn)
	a = m.M
	if fo != 0 {
		goto bf
	}
	ad = 0
	n = ad
	o = ad
	p = e
	q = ad
	r = ad
	y = d
	s = 514
	t = ad
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cn + 1
	bb = ba
	goto Z
a5:
	if ck <= g {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		bb = a9
		goto Z
	}
	cn = cm
	ba = a9
	goto Y
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a7:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bg
	}
	fr = m.G20
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cw, fs)
	a = m.M
	if ft == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cx = Fn3555(m, bc)
	a = m.M
	if cx == 0 {
		goto P
	}
	i = cx
	goto aa
a8:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bh
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cA, fx)
	a = m.M
	if fy == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cB = Fn3555(m, bd)
	a = m.M
	if cB == 0 {
		goto Q
	}
	ag = cB
	goto ab
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bi
	}
	fB = m.G20
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cE, fC)
	a = m.M
	if fD == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cF = Fn3555(m, be)
	a = m.M
	if cF == 0 {
		goto R
	}
	aK = cF
	goto ac
ba:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ag
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fF = m.G32
	if fE == fF {
		goto bj
	}
	ai = i
	cM = -2147483646
	K = 0
	cN = aJ
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	cO = 0
	j = Fn3548(m, ai, cN, cM, cO)
	a = m.M
	if K == cO {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	bh = 0
	if j == bh {
		R = bh
		S = c
		T = d
		U = cG
		goto c
	}
	fG = m.G26
	if j == fG {
		goto ah
	}
	fH = m.G14
	if j == fH {
		goto ah
	}
	fI = m.G5
	if j != fI {
		goto bl
	}
ah:
	fJ = m.G26
	cW = base.B2i32(j == fJ)
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if cW == 0 {
		goto bn
	}
	aj = 0
	cZ = m.Env.PySequence_Contains(m, f, c)
	a = m.M
	if aj <= cZ {
		goto bo
	}
	at = 0
	au = c
	av = aj
	aw = d
	ax = 516
	goto f
bj:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cJ + 1
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto aj
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	ai = bf
	cM = 3
	K = bg
	cN = b + 64
	goto bk
bl:
	cV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cV {
		cW = cV
		goto bm
	}
	Q = j
	aq = c
	ar = d
	as = 515
	goto k
ak:
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	e = c
	g = z
	goto b
al:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if dO == 0 {
		e = c
		g = z
		goto b
	}
	dR = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[61])))
	bq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[67])))
	gb = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bq, gb)
	a = m.M
	if ao == 0 {
		goto br
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		x = ao
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dS + 1
	x = ao
an:
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gg = m.G32
	if gf == gg {
		goto bs
	}
	dZ = -2147483647
	D = 0
	d0 = aJ
	P = x
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	gh = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[68])))
	if E == 0 {
		d9 = D
		ea = P
		goto bu
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
bv:
	aN = m.Env.PyObject_Vectorcall(m, P, d0, dZ, E)
	a = m.M
	if D == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	if aN != 0 {
		goto bw
	}
	d8 = 0
	d9 = d8
	ea = d8
bu:
	bt = 0
	n = bt
	o = d9
	p = c
	q = bt
	r = bt
	y = d
	s = 519
	t = ea
	goto a
bn:
	ds = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[61])))
	bm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[69])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bm, f3)
	a = m.M
	if an == 0 {
		goto bx
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		w = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	w = an
aq:
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f8 = m.G32
	if f7 == f8 {
		goto by
	}
	O = w
	dA = -2147483647
	dB = aJ
	B = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	f9 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[68])))
	if C == 0 {
		dK = O
		dL = B
		goto bA
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dC + 1
bB:
	aM = m.Env.PyObject_Vectorcall(m, O, dB, dA, C)
	a = m.M
	if B == 0 {
		goto D
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto D
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	if aM != 0 {
		goto bC
	}
	dJ = 0
	dK = dJ
	dL = dJ
bA:
	bp = 0
	n = dK
	o = bp
	p = c
	q = bp
	r = bp
	y = d
	s = 521
	t = dL
	goto a
bo:
	if cZ != 0 {
		e = c
		g = z
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c0 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aL = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto at
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if aL == 0 {
		at = 0
		au = c
		av = aj
		aw = d
		ax = 517
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c3 {
		goto au
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4
	if c4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	c5 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[61])))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	fN = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bi, fN)
	a = m.M
	if ak == 0 {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		k = ak
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c6 + 1
	k = ak
av:
	c9 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61])))
	bj = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[65])))
	fS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bj, fS)
	a = m.M
	if al == 0 {
		goto bF
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		L = al
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = da + 1
	L = al
aw:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fX = m.G32
	if fW == fX {
		goto bG
	}
	am = k
	dh = -2147483646
	N = 0
	di = aJ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	dj = 0
	l = Fn3548(m, am, di, dh, dj)
	a = m.M
	if N == dj {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto ay
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ay:
	dq = 0
	if l != 0 {
		goto bI
	}
	R = dq
	S = c
	T = d
	U = 518
	goto c
bE:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bJ
	}
	fO = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c7, fP)
	a = m.M
	if fQ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	c8 = Fn3555(m, bi)
	a = m.M
	if c8 == 0 {
		goto T
	}
	k = c8
	goto av
bF:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bK
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, db, fU)
	a = m.M
	if fV == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dc = Fn3555(m, bj)
	a = m.M
	if dc == 0 {
		goto U
	}
	L = dc
	goto aw
bG:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dd + 1
bL:
	de = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < de {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = de + 1
bM:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto az
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	am = bk
	dh = 3
	N = bl
	di = b + 64
	goto bH
bI:
	fY = m.G26
	if l == fY {
		goto aA
	}
	fZ = m.G14
	if l == fZ {
		goto aA
	}
	f0 = m.G5
	if l != f0 {
		goto bN
	}
aA:
	f1 = m.G26
	dO = base.B2i32(l == f1)
	goto al
bN:
	dr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dr {
		dO = dr
		goto al
	}
	Q = l
	aq = c
	ar = d
	as = 518
	goto k
aB:
	R = bh
	S = c
	T = d
	U = 521
	goto c
bx:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bO
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, du, f5)
	a = m.M
	if f6 == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dv = Fn3555(m, bm)
	a = m.M
	if dv == 0 {
		goto aB
	}
	w = dv
	goto aq
by:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dw + 1
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dx + 1
bQ:
	dy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dy {
		goto aC
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dz
	if dz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	O = bn
	dA = 2
	dB = b + 64
	B = bo
	goto bz
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		e = c
		g = z
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		e = c
		g = z
		goto b
	}
	ed = aM
	goto ak
br:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bR
	}
	gc = m.G20
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dT, gd)
	a = m.M
	if ge == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dU = Fn3555(m, bq)
	a = m.M
	if dU == 0 {
		goto V
	}
	x = dU
	goto an
bs:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dV {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dV + 1
bS:
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dW + 1
bT:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto aD
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	dZ = 2
	D = bs
	d0 = b + 64
	P = br
	goto bt
bw:
	eb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eb {
		e = c
		g = z
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ec
	if ec != 0 {
		e = c
		g = z
		goto b
	}
	ed = aN
	goto ak
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fR, c, b, fS, fT, cn, fU, fV, fW, co, ab, cp, fX, fY, cq, cr int32
	var aT, fZ, cs, ct, aU, by, aV, bz, bA, cu, cv, cw, bB, f0, f1, d int32
	var H, ac, cx, p, f2, f3, cy, f4, bC, cz, bD, cA, cB, bE, bF, cC int32
	var cD, f5, f6, f7, cE, cF, cG, f8, bG, f9, ad, cH, cI, ga, gb, gc int32
	var cJ, q, gd, ge, ae, af, cK, cL, bH, bI, cM, cN, I, D, aW, aX int32
	var gf, gg, cO, h, cP, cQ, cR, cS, cT, gh, gi, cU, cV, cW, cX, cY int32
	var aY, gj, cZ, gk, bJ, aZ, a0, a1, c0, ag, c1, a2, c2, c3, c4, gl int32
	var bK, gm, ah, c5, c6, gn, gp, gq, c7, r, gr, gs, bL, bM, c8, c9 int32
	var da, db, N, ai, dc, dd, gt, de, i, df, dg, dh, di, s, J, dj int32
	var gu, gv, dk, dl, dm, a3, bN, gw, dn, gx, bO, a4, a5, a6, do, e int32
	var a7, O, t, gy, gz, dp, gA, bP, dq, bQ, dr, ds, bR, bS, dt, du int32
	var gB, gC, gD, dv, dw, f, aj, dx, gE, gF, dy, dz, a8, dA, gG, dB int32
	var bT, dC, dD, ak, gH, gI, gJ, gK, bU, dE, dF, gL, gM, gN, a9, dG int32
	var bV, dH, bW, dI, dJ, al, am, dK, dL, j, dM, dN, gO, bX, E, an int32
	var dO, gP, gQ, dP, dQ, dR, dS, dT, ao, ap, ba, dU, dV, bb, dW, dX int32
	var gR, gS, gT, dY, gU, bY, gV, aq, dZ, d0, gW, gX, gY, d1, u, gZ int32
	var g0, bZ, b0, d2, d3, d4, d5, K, P, d6, d7, g1, g2, g3, g4, L int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bc, ej, ek, el, g5 int32
	var b1, g6, ar, em, g7, en, eo, g8, g9, ha, b2, hb, as, b3, ep, eq int32
	var at, b4, er, hc, es, b5, et, hd, eu, b6, ev, he, ew, bd, ex, ey int32
	var v, Q, au, F, R, hf, hg, ez, hh, b7, eA, b8, eB, eC, b9, ca int32
	var eD, eE, hi, hj, hk, S, eF, eG, eH, eI, eJ, g, w, eK, eL, eM int32
	var hl, hm, eN, eO, be, eP, hn, eQ, cb, eR, eS, av, ho, hp, hq, hr int32
	var cc, eT, eU, eV, hs, ht, hu, bf, eW, cd, eX, eY, ce, eZ, aw, ax int32
	var e0, e1, k, e2, e3, hv, cf, G, ay, e4, hw, hx, e5, e6, e7, e8 int32
	var e9, az, aA, bg, fa, fb, bh, fc, fd, aB, cg, fe, hy, ff, ch, fg int32
	var hz, fh, hA, fi, hB, hC, bi, fj, fk, fl, fm, fn, fo, fp, hD, fq int32
	var fr, hE, hF, hG, fs, ft, fu, bj, bk, bl, bm, fv, T, U, V, W int32
	var ci, fw, fx, fy, cj, hH, fz, fA, hI, hJ, hK, X, Y, Z, aa, fB int32
	var aC, aD, aE, fC, ck, cl, cm, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, bn, bo, bp, bq, br, bs, bt, fD, fE, x, y, z int32
	var A, B, C, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, l, n, o int32
	var hL, fP, fQ, aS, bu, bv, bw, bx int32
	_, _, _, _, _, _ = gK, gN, hr, hu, hG, hK
	fR = m.G0
	c = fR - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fS {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
		bw = c
		bx = 0
	}
q:
	m.G0 = bw + 112
	return bx
h:
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = -1
	Fn4670(m, aS)
	a = m.M
	bw = bu
	bx = bv
	goto q
a:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hL != 0 {
		goto aH
	}
	aS = l
	bu = n
	bv = 0
	goto h
b:
	if A == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if B == 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		l = l0
		n = c
		o = z
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = l0
	n = c
	o = z
	goto a
L:
	fD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fD {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE
	if fE != 0 {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	x = bn
	y = bo
	z = bp
	A = br
	B = bs
	C = bt
	goto b
i:
	if aO == 0 {
		x = aL
		y = aM
		z = aN
		A = aP
		B = aQ
		C = aR
		goto b
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	goto L
e:
	aL = aF
	aM = aG
	aN = aH
	aO = aI
	aP = 0
	aQ = aJ
	aR = aK
	goto i
v:
	cm = 0
	aF = cm
	aG = cm
	aH = ck
	aI = d
	aJ = cl
	aK = cm
	goto e
M:
	ck = 1223
	cl = 0
	goto v
f:
	fC = 0
	aL = fC
	aM = fC
	aN = J
	aO = d
	aP = aC
	aQ = aD
	aR = aE
	goto i
c:
	fB = 0
	aF = fB
	aG = fB
	aH = X
	aI = Y
	aJ = Z
	aK = aa
	goto e
N:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = 0
	hH = Fn4931(m)
	a = m.M
	if hH == cj {
		goto aI
	}
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
P:
	X = 1225
	Y = d
	Z = s
	aa = e
	goto c
Q:
	X = 1226
	Y = d
	Z = 0
	aa = e
	goto c
d:
	ci = 0
	bn = ci
	bo = T
	bp = U
	bq = V
	br = W
	bs = ci
	bt = ci
	goto L
j:
	fv = 0
	x = fv
	y = bj
	z = bk
	A = bl
	B = fv
	C = bm
	goto b
R:
	fu = 0
	bj = fu
	bk = fs
	bl = ft
	bm = fu
	goto j
S:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = m.G13
	if eM == hl {
		goto aJ
	}
	hm = m.G11
	if eM != hm {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN != 2 {
		av = eN
		goto T
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eP {
		eQ = eO
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eP + 1
	hn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eQ = hn
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eR <= 1073741823 {
		eY = eR
		ce = cb
		eZ = be
		goto U
	}
	aw = cb
	ax = be
V:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		az = aw
		aA = ax
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 == 0 {
		e7 = aw
		e8 = g
		e9 = ax
		goto W
	}
	az = aw
	aA = ax
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if bg == 0 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if bh == 0 {
		goto x
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto x
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	aB = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aB != 0 {
		goto aM
	}
	fs = 1231
	ft = w
	goto R
l:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aS = l0
		bu = c
		bv = eH
		goto h
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aS = l0
	bu = c
	bv = eJ
	goto h
aN:
	eD = m.T0[Q].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if eD != 0 {
		g = eD
		w = v
		eK = Q
		eL = au
		goto S
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		S = v
		goto l
	}
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn4694(m, eE, hj)
	a = m.M
	if hk != 0 {
		goto aO
	}
	fs = 1230
	ft = v
	goto R
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hg = m.G11
	ez = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hf != hg {
		goto aP
	}
	if ez <= R {
		S = F
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh+R<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eA < 1073741824 {
		eC = eA
		b9 = b7
		goto Z
	}
	ca = b7
aa:
	g = ca
	w = F
	eK = 0
	eL = R + 1
	goto S
m:
	if Q != 0 {
		goto aN
	}
	F = v
	R = au
	goto Y
g:
	cx = c + 100
	p = ac
y:
	if H != 0 {
		goto aQ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto aR
	}
	if cy <= p {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(f4+p<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cz < 1073741824 {
		cB = cz
		bE = bC
		goto ab
	}
	bF = bC
ac:
	ag = p + 1
	c1 = bF
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if a2 == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[71])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[72])))
	gm = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bK, gm)
	a = m.M
	if ah == 0 {
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		r = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	r = ah
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gs = m.G32
	if gr == gs {
		goto aU
	}
	N = 0
	ai = r
	dc = -2147483647
	dd = cx
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gt
	de = 0
	i = Fn4655(m, ai, dd, dc, de)
	a = m.M
	if N == de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto ae
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	s = 0
	J = 1223
	if i == s {
		ck = J
		cl = s
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gu = m.G11
	if dj == gu {
		goto aW
	}
	gv = m.G13
	if dj != gv {
		goto aX
	}
aW:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if dk <= 1073741823 {
		goto aY
	}
	e = i
	a7 = 0
	O = 0
B:
	t = a7
C:
	if O != 0 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gy != gz {
		goto a0
	}
	if dp <= t {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gA+t<<2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dq < 1073741824 {
		ds = dq
		bR = bP
		goto af
	}
	bS = bP
ag:
	f = bS
	aj = t + 1
a1:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G13
	if dx == gE {
		goto a2
	}
	gF = m.G11
	if dx != gF {
		goto a3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dy != 2 {
		ak = dy
		goto ah
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		dB = dz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	gG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dB = gG
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dC <= 1073741823 {
		bW = bT
		dI = a8
		dJ = dC
		goto ai
	}
	al = bT
	am = a8
aj:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		ao = al
		ap = am
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL == 0 {
		dR = al
		dS = am
		dT = f
		goto ak
	}
	ao = al
	ap = am
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if ba == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if bb == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gT = m.Env.PySet_Add(m, gR, gS)
	a = m.M
	if gT != -1 {
		goto a5
	}
	X = 1224
	Y = d
	Z = s
	aa = e
	goto c
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	if l2 == bB {
		goto a6
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = cw
	Q = f0
	au = f1
	goto m
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	if l2 != 0 {
		goto a7
	}
	X = 1227
	Y = aU
	Z = by
	aa = aV
	goto c
aE:
	fT = m.G5
	if l2 == fT {
		goto a8
	}
	cn = 1216
	if l2 == 0 {
		l = l0
		n = c
		o = cn
		goto a
	}
	fU = m.G1
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+38944)
	a = m.M
	l = l0
	n = c
	o = cn
	goto a
a8:
	co = m.Env.PySet_New(m, int32(0))
	a = m.M
	if co == 0 {
		l = l0
		n = c
		o = 1220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fX = m.G11
	if cp == fX {
		goto a9
	}
	fY = m.G13
	if cp != fY {
		goto ba
	}
a9:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		cr = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq + 1
	cr = 0
bb:
	d = ab
	H = cr
	ac = 0
	goto g
ba:
	aT = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if aT == 0 {
		l = l0
		n = c
		o = 1222
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	if cs != 0 {
		d = aT
		H = cs
		ac = -1
		goto g
	}
	ct = 0
	T = ct
	U = 1222
	V = aT
	W = ct
	goto d
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aU
	H = bz
	ac = bA
	goto g
a6:
	bj = bB
	bk = 1231
	bl = cw
	bm = 0
	goto j
bc:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto bd
	}
	X = 1227
	Y = d
	Z = 0
	aa = e
	goto c
n:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto al
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[71])))
	bG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[73])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bG, f9)
	a = m.M
	if ad == 0 {
		goto be
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		q = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH + 1
	q = ad
am:
	gd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = m.G32
	if gd == ge {
		goto bf
	}
	I = q
	D = 0
	aW = -2147483646
	aX = cx
F:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	gf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gg
	cO = 0
	h = Fn4655(m, I, aX, aW, cO)
	a = m.M
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto an
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	if h != 0 {
		goto bg
	}
	l = l0
	n = c
	o = 1230
	goto a
aQ:
	cC = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cC != 0 {
		ag = p
		c1 = cC
		goto aS
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto n
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn4694(m, cD, f6)
	a = m.M
	if f7 != 0 {
		goto bh
	}
	ck = 1222
	cl = 0
	goto v
ab:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cB + 1
	bF = bE
	goto ac
aR:
	if cy <= p {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cA {
		bF = bD
		goto ac
	}
	cB = cA
	bE = bD
	goto ab
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
be:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ao
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bi
	}
	l = l0
	n = c
	o = 1230
	goto a
ao:
	cJ = Fn4666(m, bG)
	a = m.M
	if cJ != 0 {
		q = cJ
		goto am
	}
	l = l0
	n = c
	o = 1230
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bf:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL + 1
bk:
	bH = 3
	bI = c + 96
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = ae
	D = af
	aW = bH
	aX = bI
	goto F
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G11
	if cT == gh {
		goto bl
	}
	gi = m.G13
	if cT != gi {
		goto bm
	}
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bn
	}
	F = h
	R = 0
	goto Y
ap:
	if 1073741823 < bJ {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	c0 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = aZ
	Q = a0
	au = a1
	goto m
bm:
	cX = 1230
	cY = 0
	aY = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aY != 0 {
		goto bo
	}
	T = cY
	U = cX
	V = h
	W = 0
	goto d
bn:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	bJ = cV
	aZ = h
	a0 = cW
	a1 = cW
	goto ap
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cZ == 0 {
		T = cY
		U = cX
		V = h
		W = aY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = gk
	aZ = aY
	a0 = cZ
	a1 = -1
	goto ap
aT:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn4666(m, bK)
	a = m.M
	if c7 == 0 {
		goto M
	}
	r = c7
	goto ad
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	N = bM
	ai = bL
	dc = 2
	dd = c + 96
	goto aV
ar:
	if 1073741823 < bO {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	do = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = a4
	a7 = a5
	O = a6
	goto B
aX:
	a3 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if a3 != 0 {
		goto bs
	}
	bN = 0
	aL = bN
	aM = bN
	aN = J
	aO = d
	aP = i
	aQ = s
	aR = bN
	goto i
aY:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	dm = 0
	bO = dl
	a4 = i
	a5 = dm
	a6 = dm
	goto ar
bs:
	gw = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	if dn == 0 {
		aC = i
		aD = s
		aE = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = gx
	a4 = a3
	a5 = -1
	a6 = dn
	goto ar
o:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		p = ag
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		p = ag
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ag
	goto y
aZ:
	dt = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dt != 0 {
		f = dt
		aj = t
		goto a1
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto o
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = Fn4694(m, du, gC)
	a = m.M
	if gD == 0 {
		X = J
		Y = d
		Z = s
		aa = e
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ds + 1
	bS = bR
	goto ag
a0:
	if dp <= t {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dr {
		bS = bQ
		goto ag
	}
	ds = dr
	bR = bQ
	goto af
ak:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	ao = dR
	ap = dS
	goto p
a3:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j == 0 {
		aC = f
		aD = s
		aE = e
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto as
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(gO)+112))
	E = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if E != 0 {
		goto bt
	}
	fw = 0
	goto N
ai:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	al = bW
	am = dI
	goto aj
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dG + 1
bv:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dH {
		al = bV
		am = a9
		goto aj
	}
	bW = bV
	dI = a9
	dJ = dH
	goto ai
ah:
	if ak < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	gH = m.G1
	gI = m.G34
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, gH+107006, c)
	a = m.M
	aC = f
	aD = s
	aE = e
	goto f
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dD == 2 {
		goto bu
	}
	ak = dD
	goto ah
bw:
	bU = 0
	if ak < bU {
		aC = f
		aD = bU
		aE = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dE = m.G1
	if ak == 1 {
		goto bx
	}
	dF = 29282
by:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE + dF
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, dE+55781, c+16)
	a = m.M
	aC = f
	aD = bU
	aE = e
	goto f
bx:
	dF = 107542
	goto by
bt:
	an = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if an == 0 {
		fw = 1
		goto N
	}
	dO = 0
	gP = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gQ = Fn4934(m, gP, 2)
	a = m.M
	if !(dO <= gQ) {
		aL = an
		aM = E
		aN = J
		aO = d
		aP = dO
		aQ = j
		aR = e
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		ao = an
		ap = E
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		ao = an
		ap = E
		goto p
	}
	dR = an
	dS = E
	dT = j
	goto ak
a5:
	dY = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[71])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[74])))
	gV = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bY, gV)
	a = m.M
	if aq == 0 {
		goto bz
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		u = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	u = aq
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g0 = m.G32
	if gZ == g0 {
		goto bA
	}
	K = 0
	P = u
	d6 = -2147483646
	d7 = c + 96 | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g3
	g4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[75])))
	if L == 0 {
		eh = K
		ei = P
		goto bC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d8 + 1
bD:
	d9 = m.Env.PyObject_Vectorcall(m, P, d7, d6, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if d9 != 0 {
		goto bE
	}
	eg = 0
	eh = eg
	ei = eg
bC:
	aF = eh
	aG = ei
	aH = 1225
	aI = d
	aJ = 0
	aK = e
	goto e
bz:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bF
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, d0, gX)
	a = m.M
	if gY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d1 = Fn4666(m, bY)
	a = m.M
	if d1 == 0 {
		goto P
	}
	u = d1
	goto at
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d2 + 1
bG:
	d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + 1
bH:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto aw
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	K = b0
	P = bZ
	d6 = 3
	d7 = c + 96
	goto bB
bE:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if bc == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	el = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[71])))
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[76])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b1, g6)
	a = m.M
	if ar == 0 {
		goto bI
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if em < 1073741824 {
		goto bJ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g7 == ar {
		t = aj
		goto C
	}
ax:
	goto bc
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 1073741823 < b3 {
		goto az
	}
	eq = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bI:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bK
	}
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, eo, g9)
	a = m.M
	if ha == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	b2 = Fn4666(m, b1)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b2
	b3 = hb
	goto ay
bJ:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	as = ar
	b3 = en
	goto ay
az:
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bd:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < er {
		es = b4
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = er + 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hc
bL:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = es
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < et {
		eu = b5
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = et + 1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eu = hd
bM:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eu
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ev {
		ew = b6
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ev + 1
	he = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = he
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bw = c
	bx = at
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	ca = b9
	goto aa
aP:
	if ez <= R {
		S = F
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F+R<<2+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eB {
		ca = b8
		goto aa
	}
	eC = eB
	b9 = b8
	goto Z
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	S = v
	goto l
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	fo = 1230
	fp = 0
	hD = Fn4931(m)
	a = m.M
	if hD != 0 {
		bj = fp
		bk = fo
		bl = w
		bm = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fl
	fq = m.G1
	if G != 0 {
		goto bO
	}
	fr = 29282
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fq + fr
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, fq+55781, c+80)
	a = m.M
	bj = fp
	bk = fo
	bl = w
	bm = G
	goto j
W:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	az = e7
	aA = e9
	goto k
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	G = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G != 0 {
		goto bR
	}
	fl = 0
	goto aA
aD:
	T = 0
	U = 1230
	V = g
	W = w
	goto d
aK:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bQ
	}
	goto aD
U:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY + 1
	aw = ce
	ax = eZ
	goto V
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eW + 1
bT:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= eX {
		aw = cd
		ax = bf
		goto V
	}
	eY = eX
	ce = cd
	eZ = bf
	goto U
T:
	if av < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+107006, c+48)
	a = m.M
	goto aD
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eS == 2 {
		goto bS
	}
	av = eS
	goto T
bU:
	cc = 0
	eT = 1230
	if av < cc {
		T = cc
		U = eT
		V = g
		W = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	eU = m.G1
	if av == 1 {
		goto bV
	}
	eV = 29282
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU + eV
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, eU+55781, c+64)
	a = m.M
	T = cc
	U = eT
	V = g
	W = w
	goto d
bV:
	eV = 107542
	goto bW
bR:
	ay = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ay == 0 {
		fl = 1
		goto aA
	}
	e4 = 0
	hw = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hx = Fn4934(m, hw, 2)
	a = m.M
	if !(e4 <= hx) {
		x = e4
		y = ay
		z = 1230
		A = w
		B = k
		C = G
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		az = ay
		aA = G
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		az = ay
		aA = G
		goto k
	}
	e7 = ay
	e8 = k
	e9 = G
	goto W
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		ff = cg
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ff = hy
bX:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ff
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fg {
		fh = ch
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fg + 1
	hz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fh = hz
bY:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = fh
	hA = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < fi {
		goto bZ
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = fi + 1
bZ:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto K
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	if fk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bw = c
	bx = aB
	goto q
bO:
	fr = 107542
	goto bP
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fw
	fz = m.G1
	if E != 0 {
		goto b0
	}
	fA = 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fz + fA
	hI = m.G34
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, fz+55781, c+32)
	a = m.M
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
b0:
	fA = 107542
	goto b1
aH:
	fP = 0
	Fn4949(m, fP)
	a = m.M
	fQ = m.G1
	Fn4659(m, fQ+21322, o, fQ+1823)
	a = m.M
	aS = l
	bu = n
	bv = fP
	goto h
}
func Fn8408(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8404(m, l0)
	return a
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, fb, b, cl, aV, cm, br, cn, bs, co, bt, cp, fc, fd, bu, cq int32
	var bv, cr, bw, cs, aW, fe, ff, fg, fh, fi, ct, cu, bx, by, fj, bz int32
	var bA, I, J, fk, fl, fm, fn, cv, fo, g, k, cw, B, cx, fp, fq int32
	var fr, cy, fs, cz, bB, cA, ft, fu, K, bC, cB, cC, cD, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, cE, fG, fH, w, fI, fJ, cF, cG int32
	var cH, cI, fK, L, cJ, z, fL, aX, bD, bE, cK, d, fM, fN, cL, cM int32
	var f, cN, cO, C, fO, fP, fQ, cP, fR, cQ, fS, fT, cR, D, i, N int32
	var cS, cT, cU, cV, bF, e, cW, cX, fU, bG, fV, Y, cY, cZ, fW, fX int32
	var fY, c0, x, fZ, f0, bH, bI, c1, c2, c3, c4, Z, O, c5, c6, h int32
	var c7, c8, c9, da, db, f1, f2, dc, dd, aY, de, f3, df, bJ, dg, dh int32
	var aa, f4, f5, f6, f7, bK, di, dj, dk, f8, f9, ga, aZ, dl, bL, dm int32
	var dn, bM, do, ab, ac, dp, dq, o, dr, ds, gb, bN, E, ad, dt, gc int32
	var gd, du, dv, dw, dx, dy, dz, j, c, ge, gf, dA, dB, F, dC, dD int32
	var dE, n, dF, gg, gh, P, bO, dG, dH, dI, gi, gj, gk, gl, gm, gn int32
	var gp, gq, dJ, dK, gr, Q, l, gs, gt, dL, gu, a0, bP, dM, dN, dO int32
	var dP, dQ, ae, dR, bQ, bR, bS, gv, gw, bT, dS, gx, gy, gz, gA, bU int32
	var dT, gB, gC, bV, G, dU, dV, dW, dX, gD, gE, gF, dY, bW, dZ, d0 int32
	var d1, d2, gG, gH, gI, gJ, gK, gL, d3, bX, d4, d5, gM, af, gN, bY int32
	var a1, d6, ag, d7, gO, gP, R, bZ, d8, d9, ea, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, eb, ec, gY, S, b0, ed, ee, T, U, ah, ef, eg, eh int32
	var ei, ej, ek, el, gZ, em, en, g0, g1, g2, b1, b2, b3, eo, b4, V int32
	var b5, W, b6, b7, ai, a2, aj, ep, eq, y, g3, er, g4, g5, g6, b8 int32
	var es, g7, g8, et, a3, a4, X, a5, a6, a7, a8, a9, ba, bb, bc, eu int32
	var ev, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, ew, ex, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, ey, ez, bd, be, bf, bg, H int32
	var bh, bi, bj, eA, eB, p, q, r, s, t, u, v, eC, aM, aN, aO int32
	var aP, aQ, aR, aS, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var A, bk, eP, eQ, bl, eR, eS, bm, eT, eU, aT, bn, g9, ha, hb, bo int32
	var eV, eW, bp, eX, eY, bq, eZ, e0, e1, aU int32
	var hc, hd, he, hf, e2, e3, hg, hh, e4, e5, hi, hj, e6, cj, e7, e8 int64
	var hk, hl, e9, fa int64
	var hm, hn, ho, hp float64
	_, _, _, _, _ = fg, f7, ga, g2, hb
	ck = 0
	fb = m.G0
	b = fb - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cl = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hd
	if l3 == ck {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto g
	}
	if aV == 0 {
		goto J
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 25711
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 29282
	fe = m.G16
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, aW+106922, b+48)
	a = m.M
h:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bp == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
p:
	e1 = m.G1
	Fn8618(m, e1+25701, 102, e1+1614)
	a = m.M
	aU = 0
i:
	m.G0 = b + 144
	return aU
g:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo == 0 {
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eV {
		goto h
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eW
	if eW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn + 25711
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn + 29282
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bn+106922, b+80)
	a = m.M
	goto g
az:
	aT = J + 2
	goto c
aA:
	aT = J + 3
	goto c
aB:
	aT = l2 + by
	goto c
j:
	fo = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[79])))
	if k == cw {
		goto aC
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = m.G27
	if cx != fp {
		goto aD
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = fq & 1
M:
	if bB == 0 {
		goto aE
	}
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ft = m.G27
	fu = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[80])))
	if cA != ft {
		goto aF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bC&1 == 0 {
		goto aG
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		a2 = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cB + 1
	a2 = K
N:
	aj = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aj != 0 {
		goto aH
	}
	ep = a2
	eq = 120
aI:
	y = 0
	a3 = y
	a4 = y
	X = ep
	a5 = y
	a6 = y
	a7 = y
	a8 = y
	a9 = eq
	ba = y
	bb = y
	bc = y
q:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	b9 = a3
	ca = a4
	cb = a5
	cc = bc
	cd = a6
	ce = a7
	cf = a8
	cg = a9
	ch = ba
	ci = bb
aJ:
	if cb == 0 {
		au = b9
		av = ca
		aw = cc
		ax = cd
		ay = ce
		az = cf
		aA = cg
		aB = ch
		aC = ci
		goto r
	}
	ak = b9
	al = ca
	am = cb
	an = cc
	ao = cd
	ap = ce
	aq = cf
	ar = cg
	as = ch
	at = ci
P:
	ew = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ew {
		au = ak
		av = al
		aw = an
		ax = ao
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ex
	if ex != 0 {
		au = ak
		av = al
		aw = an
		ax = ao
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	au = ak
	av = al
	aw = an
	ax = ao
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = at
r:
	if au == 0 {
		bd = av
		be = aw
		bf = ax
		bg = ay
		H = az
		bh = aA
		bi = aB
		bj = aC
		goto s
	}
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	aK = aB
	aL = aC
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ey {
		bd = aE
		be = aF
		bf = aG
		bg = aH
		H = aI
		bh = aJ
		bi = aK
		bj = aL
		goto s
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ez
	if ez != 0 {
		bd = aE
		be = aF
		bf = aG
		bg = aH
		H = aI
		bh = aJ
		bi = aK
		bj = aL
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bd = aE
	be = aF
	bf = aG
	bg = aH
	H = aI
	bh = aJ
	bi = aK
	bj = aL
s:
	if H == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	p = bd
	q = bi
	r = be
	s = bf
	t = bg
	u = bh
	v = bj
a:
	eC = m.G1
	Fn8618(m, eC+25701, u, eC+1614)
	a = m.M
	aM = 0
	aN = p
	aO = q
	aP = r
	aQ = s
	aR = t
	aS = v
aK:
	if aN == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	if aR == 0 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	if aS == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
w:
	if aQ == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto x
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	if aO == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	if aP == 0 {
		A = aM
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		A = aM
		goto k
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		A = aM
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	A = aM
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bk == 0 {
		goto z
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eP {
		goto z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eQ
	if eQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bl == 0 {
		goto A
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eR {
		goto A
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eS
	if eS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		aU = A
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eT {
		aU = A
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eU
	if eU != 0 {
		aU = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aU = A
	goto i
R:
	ct = 3
	cu = l2 & ct
	if cu == ct {
		bA = l2
		goto aL
	}
	bx = b + 112 + l2<<2
	by = 0
aM:
	fj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fj == 0 {
		goto aB
	}
	bz = by + 1
	if cu^bz != 3 {
		bx = bx + 4
		by = bz
		goto aM
	}
	bA = l2 + bz
aL:
	if uint32(l2) < 3 {
		goto j
	}
	I = b + 112 + bA<<2
	J = bA
aN:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if fk == 0 {
		aT = J
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if fl != 0 {
		goto aO
	}
	aT = J + 1
	goto c
aw:
	fh = m.G1
	fi = Fn8719(m, l3, cm, b+128, b+112, l2, aV, fh+25711)
	a = m.M
	if fi < 0 {
		goto g
	}
	goto R
J:
	if l2 != 3 {
		goto ay
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cr {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cr + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cs {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cs + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	goto j
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	fc = m.G1
	fd = Fn8719(m, l3, cm, b+128, b+112, l2, aV, fc+25711)
	a = m.M
	if fd < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto R
L:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = co + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	goto K
ax:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cn {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cn + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	goto L
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if fm == 0 {
		goto az
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if fn == 0 {
		goto aA
	}
	cv = J + 4
	if cv != 3 {
		I = I + 16
		J = cv
		goto aN
	}
	goto j
aH:
	g3 = m.G14
	er = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < er {
		goto aV
	}
	g4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(g4))) = er + 1
aV:
	g5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = g5
	g6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[79])))
	es = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < es {
		et = b8
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = es + 1
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[79])))
	et = g8
aW:
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = et
	A = aj
	goto k
B:
	ai = 0
	p = ai
	q = ai
	r = b6
	s = ai
	t = ai
	u = b7
	v = ai
	goto a
d:
	if W != 0 {
		a2 = W
		goto N
	}
	b6 = 0
	b7 = 120
	goto B
l:
	fM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fN = m.G33
	if fM != fN {
		goto aX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		f = B
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
	f = B
S:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cN == -1 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cO == -1 {
		goto C
	}
	C = m.Env.PyLong_FromSsize_t(m, cN-cO)
	a = m.M
	if C == 0 {
		goto C
	}
	fO = m.G5
	if d == fO {
		goto T
	}
	fP = m.G5
	if f == fP {
		goto T
	}
	fQ = m.G26
	if f == d {
		D = fQ
		goto D
	}
	cP = m.Env.PyUnicode_Compare(m, f, d)
	a = m.M
	if cP != -1 {
		goto U
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto U
	}
aY:
	V = 0
	ak = V
	al = d
	am = C
	an = V
	ao = V
	ap = f
	aq = V
	ar = 125
	as = V
	at = V
	goto P
V:
	if 1073741823 < bE {
		d = aX
		goto l
	}
	cK = bE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = cK
	if cK != 0 {
		d = aX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	d = aX
	goto l
E:
	cJ = m.Env.PyObject_Str(m, L)
	a = m.M
	if cJ != 0 {
		goto aZ
	}
	z = 0
	ak = z
	al = z
	am = L
	an = z
	ao = z
	ap = z
	aq = z
	ar = 124
	as = z
	at = z
	goto P
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cC != 0 {
		goto a1
	}
	cI = 0 - cH
a2:
	fK = m.Env.PyLong_FromLong(m, cI+1)
	a = m.M
	W = fK
	goto d
aE:
	fD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fE = m.G27
	if fD != fE {
		goto a3
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if fF&2 != 0 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		L = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cE + 1
	L = k
	goto E
aD:
	fr = m.G25
	if cx == fr {
		hm = *(*float64)(unsafe.Add(a, uint32(k)+8))
		bB = base.F64_eq(hm, float64(0))
		goto M
	}
	cy = 0
	fs = m.Env.PyObject_RichCompare(m, k, cw, int32(2))
	a = m.M
	cz = Fn8726(m, fs)
	a = m.M
	if cy <= cz {
		bB = cz
		goto M
	}
	b6 = cy
	b7 = 119
	goto B
aF:
	fA = m.G25
	if cA != fA {
		goto a5
	}
	hn = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fB = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), hn))
	a = m.M
	W = fB
	goto d
aG:
	cC = bC & 2
	cD = int32(uint32(bC) >> 3)
	if cD == 1 {
		goto a0
	}
	if cD != 2 {
		goto a6
	}
	he = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	e2 = he<<30 | hf
	if cC != 0 {
		goto a7
	}
	e3 = 0 - e2
a8:
	fv = m.Env.PyLong_FromLongLong(m, e3+1)
	a = m.M
	W = fv
	goto d
a6:
	fw = m.G27
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fz = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, K, g)
	a = m.M
	W = fz
	goto d
a7:
	e3 = e2
	goto a8
a5:
	fC = m.Env.PyNumber_Subtract(m, K, g)
	a = m.M
	W = fC
	goto d
W:
	if w != 0 {
		goto a9
	}
	b6 = 0
	b7 = 124
	goto B
a3:
	fH = m.Env.PyNumber_Absolute(m, k)
	a = m.M
	w = fH
	goto W
a4:
	fG = Fn8721(m, k)
	a = m.M
	w = fG
	goto W
a9:
	fI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fJ = m.G33
	if fI != fJ {
		L = w
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(cF <= 1073741823) {
		d = w
		goto l
	}
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	aX = w
	bD = w
	bE = cG
	goto V
a1:
	cI = cH
	goto a2
aZ:
	fL = *(*int32)(unsafe.Add(a, uint32(L)))
	aX = cJ
	bD = L
	bE = fL
	goto V
aX:
	cM = m.Env.PyObject_Str(m, B)
	a = m.M
	if cM != 0 {
		f = cM
		goto S
	}
	ep = d
	eq = 124
	goto aI
C:
	b5 = 0
	p = d
	q = b5
	r = 0
	s = b5
	t = f
	u = 125
	v = b5
	goto a
D:
	i = Fn8740(m, C, D)
	a = m.M
	if i != 0 {
		goto ba
	}
	N = 0
	a3 = N
	a4 = d
	X = D
	a5 = C
	a6 = N
	a7 = f
	a8 = N
	a9 = 125
	ba = N
	bb = N
	bc = N
	goto q
U:
	fS = m.G14
	fT = m.G26
	if cP < 1 {
		goto bb
	}
	cR = fS
bc:
	D = cR
	goto D
T:
	cQ = m.Env.PyObject_RichCompare(m, f, d, int32(1))
	a = m.M
	if cQ == 0 {
		goto aY
	}
	D = cQ
	goto D
bb:
	cR = fT
	goto bc
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bF = 0
	e = Fn8741(m, i, g)
	a = m.M
	if e == 0 {
		cW = 0
		p = d
		q = cW
		r = bF
		s = cW
		t = f
		u = 129
		v = i
		goto a
	}
	cX = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[81])))
	bG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[82])))
	fV = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bG, fV)
	a = m.M
	if Y == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		x = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
	x = Y
Z:
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f0 = m.G32
	if fZ == f0 {
		goto be
	}
	Z = x
	O = 0
	c5 = b + 128 | 4
	c6 = -2147483645
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	h = Fn8604(m, Z, c5, c6)
	a = m.M
	if O == 0 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c9 {
		goto aa
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = da
	if da != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if h != 0 {
		goto bg
	}
	b4 = 0
ab:
	p = d
	q = 0
	r = b4
	s = e
	t = f
	u = 130
	v = i
	goto a
bd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bh
	}
	fW = m.G20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, cZ, fX)
	a = m.M
	if fY == 0 {
		b4 = bF
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c0 = Fn8614(m, bG)
	a = m.M
	if c0 == 0 {
		b4 = bF
		goto ab
	}
	x = c0
	goto Z
be:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c1 + 1
bi:
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c2 + 1
bj:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto ac
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	Z = bH
	O = bI
	c5 = b + 128
	c6 = 4
	goto bf
bg:
	db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f1 = m.G13
	if db == f1 {
		goto bk
	}
	f2 = m.G11
	if db != f2 {
		goto bl
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dc != 2 {
		aa = dc
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < de {
		df = dd
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = de + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	df = f3
bm:
	bJ = *(*int32)(unsafe.Add(a, uint32(df)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dg <= 1073741823 {
		dn = aY
		bM = bJ
		do = dg
		goto ae
	}
	ab = aY
	ac = bJ
af:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		j = ab
		c = ac
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq == 0 {
		dx = h
		dy = ab
		dz = ac
		goto ag
	}
	j = ab
	c = ac
m:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = m.G33
	if ge != gf {
		goto bn
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		F = c
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
	F = c
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dC == -1 {
		ei = F
		goto ai
	}
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	n = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if n != 0 {
		goto bo
	}
	p = d
	q = j
	r = c
	s = e
	t = f
	u = 134
	v = i
	goto a
G:
	eo = 0
	aD = h
	aE = d
	aF = eo
	aG = e
	aH = f
	aI = eo
	aJ = b2
	aK = b3
	aL = i
	goto Q
ak:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto al
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	gZ = Fn8617(m)
	a = m.M
	if gZ != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ej
	em = m.G1
	if E != 0 {
		goto bq
	}
	en = 29282
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = em + en
	g0 = m.G34
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, em+55781, b+32)
	a = m.M
bp:
	b1 = 0
	b9 = b1
	ca = d
	cb = E
	cc = b1
	cd = e
	ce = f
	cf = b1
	cg = 130
	ch = 0
	ci = i
	goto aJ
ag:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	j = dy
	c = dz
	goto m
bs:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	gb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	E = m.T0[bN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E != 0 {
		goto bt
	}
	ej = 0
	goto ak
an:
	b2 = 130
	b3 = 0
	goto G
bl:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto bs
	}
	goto an
ae:
	*(*int32)(unsafe.Add(a, uint32(bM))) = do + 1
	ab = dn
	ac = bM
	goto af
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dl + 1
bv:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= dm {
		ab = aZ
		ac = bL
		goto af
	}
	dn = aZ
	bM = bL
	do = dm
	goto ae
ad:
	if aa < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f4 = m.G1
	f5 = m.G34
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, f4+107006, b)
	a = m.M
	goto an
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dh == 2 {
		goto bu
	}
	aa = dh
	goto ad
bw:
	bK = 0
	di = 130
	if aa < bK {
		b2 = di
		b3 = bK
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	dj = m.G1
	if aa == 1 {
		goto bx
	}
	dk = 29282
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj + dk
	f8 = m.G34
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, dj+55781, b+16)
	a = m.M
	b2 = di
	b3 = bK
	goto G
bx:
	dk = 107542
	goto by
bt:
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ad == 0 {
		ej = 1
		goto ak
	}
	dt = 0
	gc = m.T0[bN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gd = Fn8612(m, gc, 2)
	a = m.M
	if !(dt <= gd) {
		du = 0
		a3 = du
		a4 = d
		X = ad
		a5 = E
		a6 = e
		a7 = f
		a8 = o
		a9 = 130
		ba = dt
		bb = i
		bc = du
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		j = E
		c = ad
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		j = E
		c = ad
		goto m
	}
	dx = o
	dy = E
	dz = ad
	goto ag
bn:
	dB = m.Env.PyObject_Str(m, c)
	a = m.M
	if dB != 0 {
		F = dB
		goto ah
	}
	p = d
	q = j
	r = c
	s = e
	t = f
	u = 134
	v = i
	goto a
ai:
	aD = ei
	aE = d
	aF = c
	aG = e
	aH = f
	aI = 0
	aJ = 134
	aK = j
	aL = i
	goto Q
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gg = m.G27
	gh = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[80])))
	if dF != gg {
		goto bz
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bO&1 == 0 {
		goto bA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dG {
		l = P
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dG + 1
	l = P
ao:
	gs = m.G5
	if n != gs {
		goto bB
	}
	gt = m.G5
	if l != gt {
		goto ap
	}
	G = 1
b:
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if G == 0 {
		T = c
		U = e
		goto bC
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = m.G27
	gF = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[83])))
	if gD != gE {
		goto bD
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW&1 == 0 {
		goto bE
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto bF
	}
	ag = c
H:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = m.G27
	gP = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[80])))
	if d7 != gO {
		goto bG
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ&1 == 0 {
		goto bH
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d8 {
		b0 = R
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d8 + 1
	b0 = R
as:
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto at
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	T = ag
	U = b0
bC:
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah != 0 {
		goto bI
	}
	p = d
	q = j
	r = T
	s = U
	t = f
	u = 138
	v = i
	goto a
e:
	if Q == 0 {
		ei = n
		goto ai
	}
	l = Q
	goto ao
bJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dH != 0 {
		goto bK
	}
	dK = dJ
bL:
	gr = m.Env.PyLong_FromLong(m, dK+1)
	a = m.M
	Q = gr
	goto e
bz:
	gn = m.G25
	if dF != gn {
		goto bM
	}
	ho = *(*float64)(unsafe.Add(a, uint32(g)+8))
	gp = m.Env.PyFloat_FromDouble(m, base.F64_add(ho, float64(1)))
	a = m.M
	Q = gp
	goto e
bA:
	dH = bO & 2
	dI = int32(uint32(bO) >> 3)
	if dI == 1 {
		goto bJ
	}
	if dI != 2 {
		goto bN
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hh = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	e4 = hg<<30 | hh
	if dH != 0 {
		goto bO
	}
	e5 = e4
bP:
	gi = m.Env.PyLong_FromLongLong(m, e5+1)
	a = m.M
	Q = gi
	goto e
bN:
	gj = m.G27
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+48))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	Q = gm
	goto e
bO:
	e5 = 0 - e4
	goto bP
bM:
	gq = m.Env.PyNumber_Add(m, g, P)
	a = m.M
	Q = gq
	goto e
bK:
	dK = 0 - dJ
	goto bL
I:
	G = base.B2i32(bV == 0)
	goto b
bQ:
	gB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = gB - gC
	goto I
au:
	dT = 0
	if dT <= bU {
		G = bU
		goto b
	}
	a3 = n
	a4 = d
	X = l
	a5 = 0
	a6 = e
	a7 = f
	a8 = dT
	a9 = 134
	ba = j
	bb = i
	bc = c
	goto q
ap:
	gz = m.Env.PyObject_RichCompare(m, n, l, int32(2))
	a = m.M
	gA = Fn8726(m, gz)
	a = m.M
	bU = gA
	goto au
bB:
	if n == l {
		G = 1
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gu = m.G27
	if dL != gu {
		goto bR
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a0 != bP {
		goto bS
	}
	ae = int32(uint32(a0) >> 3)
bT:
	if ae == 0 {
		G = 1
		goto b
	}
	if ae == 1 {
		goto bQ
	}
	dR = ae<<2 + 8
	bQ = ae
	bR = n + dR
	bS = l + dR
bU:
	gv = *(*int32)(unsafe.Add(a, uint32(bR)))
	gw = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = gv - gw
	if uint32(bQ) < 2 {
		bV = bT
		goto I
	}
	dS = -4
	if bT == 0 {
		bQ = bQ + -1
		bR = bR + dS
		bS = bS + dS
		goto bU
	}
	bV = bT
	goto I
bR:
	gx = m.G25
	if dL != gx {
		goto ap
	}
	gy = Fn8742(m, n, l)
	a = m.M
	bU = gy
	goto au
bS:
	dM = 3
	dN = a0 & dM
	if dN != bP&dM {
		G = 0
		goto b
	}
	dO = 0
	dP = 3
	dQ = int32(uint32(a0) >> (uint(dP) % 32))
	if base.B2i32(dQ-int32(uint32(bP)>>(uint(dP)%32)) != dO)&base.B2i32(dN != 1) != 0 {
		G = dO
		goto b
	}
	ae = dQ
	goto bT
av:
	if 1073741823 < bY {
		ag = a1
		goto H
	}
	d6 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		ag = a1
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ag = a1
	goto H
n:
	if af != 0 {
		goto bV
	}
	p = d
	q = j
	r = c
	s = e
	t = f
	u = 135
	v = i
	goto a
bW:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d1 != 0 {
		goto bX
	}
	bX = d3
bY:
	d4 = 10
	d5 = base.I32_div_s(bX, d4)
	gM = m.Env.PyLong_FromLong(m, d5-base.B2i32(bX < d5*d4))
	a = m.M
	af = gM
	goto n
bD:
	gL = m.Env.PyNumber_InPlaceFloorDivide(m, c, dY)
	a = m.M
	af = gL
	goto n
bE:
	d1 = bW & 2
	d2 = int32(uint32(bW) >> 3)
	if d2 == 1 {
		goto bW
	}
	if d2 != 2 {
		goto bZ
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	e6 = hi<<30 | hj
	if d1 != 0 {
		goto b0
	}
	cj = e6
b1:
	e7 = 10
	e8 = base.I64_div_s(cj, e7)
	gG = m.Env.PyLong_FromLongLong(m, e8-base.I64_extend_i32_u(base.B2i32(cj < e8*e7)))
	a = m.M
	af = gG
	goto n
bF:
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	bY = d0
	a1 = c
	goto av
bZ:
	gH = m.G27
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+116))
	gK = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	af = gK
	goto n
b0:
	cj = 0 - e6
	goto b1
bX:
	bX = 0 - d3
	goto bY
bV:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = gN
	a1 = af
	goto av
f:
	if S != 0 {
		b0 = S
		goto as
	}
	p = d
	q = j
	r = ag
	s = e
	t = f
	u = 136
	v = i
	goto a
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d9 != 0 {
		goto b3
	}
	ec = eb
b4:
	gY = m.Env.PyLong_FromLong(m, ec+1)
	a = m.M
	S = gY
	goto f
bG:
	gV = m.G25
	if d7 != gV {
		goto b5
	}
	hp = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gW = m.Env.PyFloat_FromDouble(m, base.F64_add(hp, float64(1)))
	a = m.M
	S = gW
	goto f
bH:
	d9 = bZ & 2
	ea = int32(uint32(bZ) >> 3)
	if ea == 1 {
		goto b2
	}
	if ea != 2 {
		goto b6
	}
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	e9 = hk<<30 | hl
	if d9 != 0 {
		goto b7
	}
	fa = e9
b8:
	gQ = m.Env.PyLong_FromLongLong(m, fa+1)
	a = m.M
	S = gQ
	goto f
b6:
	gR = m.G27
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+48))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	S = gU
	goto f
b7:
	fa = 0 - e9
	goto b8
b5:
	gX = m.Env.PyNumber_InPlaceAdd(m, e, R)
	a = m.M
	S = gX
	goto f
b3:
	ec = 0 - eb
	goto b4
bI:
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = j
	eg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eg {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eg + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = T
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eh + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = U
	aM = ah
	aN = d
	aO = j
	aP = T
	aQ = U
	aR = f
	aS = i
	goto aK
bq:
	en = 107542
	goto br
}
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ea, b, Q, aT, ax, ay, aU, az, aV, aA, aW, aB, aX, aC, aY int32
	var aD, aZ, aE, eb, ec, a0, ed, a1, ee, a2, R, a3, S, a4, T, a5 int32
	var ef, a6, eg, a7, U, a8, eh, V, a9, W, ba, ei, bb, ej, bc, X int32
	var ek, aF, el, u, Y, bd, be, Z, bf, bg, bh, aa, bi, bj, bk, bl int32
	var ab, bm, aG, aH, aI, aJ, aK, bn, aL, bo, em, bp, en, bq, br, ac int32
	var bs, bt, eo, bu, ep, bv, bw, eq, ad, bx, by, er, bz, es, bA, y int32
	var et, bB, bC, eu, ev, ew, z, ae, A, B, C, ex, bD, ey, c, ez int32
	var bE, eA, eB, bF, bG, eC, bH, eD, bI, eE, eF, bJ, eG, bK, eH, bL int32
	var eI, eJ, bM, eK, bN, eL, bO, eM, eN, eO, eP, bP, p, eQ, bQ, eR int32
	var bR, eS, eT, bS, bT, bU, eU, bV, eV, bW, eW, eX, eY, eZ, bX, bY int32
	var e0, aM, e1, D, bZ, b0, e2, e3, e4, b1, k, e5, b2, e6, b3, e7 int32
	var e8, b4, b5, b6, e9, b7, fa, b8, fb, fc, fd, fe, b9, ff, ca, fg int32
	var cb, fh, fi, fj, fk, cc, fl, cd, fm, ce, fn, fo, fp, fq, cf, q int32
	var fr, cg, fs, ch, ft, fu, ci, cj, ck, fv, cl, fw, cm, fx, fy, fz int32
	var fA, cn, fB, co, fC, cp, fD, fE, cq, cr, fF, fG, e, cs, ct, cu int32
	var fH, fI, cv, cw, af, cx, fJ, cy, aN, cz, cA, E, fK, fL, fM, fN int32
	var cB, cC, cD, fO, fP, fQ, ag, cE, aO, cF, aP, cG, cH, F, G, cI int32
	var cJ, f, cK, cL, fR, aQ, l, H, fS, fT, cM, cN, cO, cP, cQ, g int32
	var h, fU, cR, fV, cS, fW, fX, cT, cU, cV, cW, fY, cX, fZ, cY, f0 int32
	var f1, cZ, aR, c0, c1, c2, f2, c3, f3, c4, f4, f5, v, f6, f7, ah int32
	var c5, c6, c7, c8, c9, da, f8, f9, n, ga, db, gb, dc, gc, gd, o int32
	var dd, de, ge, df, gf, dg, gg, gh, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, gi, dr, ds, gj, gk, gl, dt, du, I, J, w, K, dv, dw int32
	var L, N, O, dx, dy, r, s, dz, dA, i, j, dB, dC, dD, dE, d int32
	var dF, x, ai, dG, dH, aj, dI, dJ, ak, dK, dL, al, dM, dN, am, dO int32
	var dP, an, dQ, dR, ao, dS, dT, dU, ap, gm, gn, gp, aq, dV, dW, ar int32
	var dX, dY, as, dZ, d0, at, d1, d2, au, d3, d4, av, d5, d6, aw, d7 int32
	var d8, d9, P int32
	var aS, gq, gr, gs, gt int64
	_, _, _, _, _, _ = et, ew, fN, fQ, gl, gp
	t = 0
	ea = m.G0
	b = ea - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Q = m.G1
	gq = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gt
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto g
	}
	if ax == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	et = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = y + 7868
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if l2 < 2 {
		goto ai
	}
	bC = 6
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, y+106922, b)
	a = m.M
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ar == 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto h
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if as == 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dZ {
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d0
	if d0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at == 0 {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto j
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if au == 0 {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d3 {
		goto k
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	if d4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if av == 0 {
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aw == 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	d9 = m.G1
	Fn10062(m, d9+85663, 917, d9+1036)
	a = m.M
	P = 0
d:
	m.G0 = b + 176
	return P
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aq == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dV {
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dW
	if dW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 29282
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, ap+106922, b+80)
	a = m.M
	goto g
e:
	ex = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[89])))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if bE == 0 {
		goto ak
	}
	eA = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, B)
	a = m.M
	bF = eA
al:
	bG = 0
	if bG <= bF {
		goto am
	}
	d = 919
a:
	dF = m.G1
	Fn10062(m, dF+85663, d, dF+1036)
	a = m.M
	x = bG
D:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ai == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ak == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if al == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if am == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ao == 0 {
		P = x
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		P = x
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		P = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	P = x
	goto d
v:
	u = 0
	switch l2 + -2 {
	case 0:
		aG = u
		aH = u
		aI = t
		aJ = u
		goto E
	case 1:
		bj = t
		bk = u
		bl = u
		goto F
	case 2:
		bg = t
		bh = u
		goto G
	case 3:
		be = t
		goto H
	case 4:
		goto an
	default:
		goto af
	}
w:
	aE = 0
	eb = m.G1
	ec = Fn10163(m, l3, l1+l2<<2, b+112, aE, b+144, l2, ax, eb+87399, aE)
	a = m.M
	if ec < aE {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 != 0 {
		R = a0
		goto ao
	}
	ed = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a1 {
		goto ap
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a1 + 1
ap:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	R = a2
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 != 0 {
		T = a3
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	T = S
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a5 != 0 {
		U = a5
		goto as
	}
	ef = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < a6 {
		goto at
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	U = a7
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a8 != 0 {
		W = a8
		goto au
	}
	eh = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	W = V
au:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ba != 0 {
		X = ba
		goto aw
	}
	ei = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bb {
		goto ax
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bb + 1
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	X = bc
aw:
	if 1 < uint32(l2) {
		z = U
		ae = R
		A = W
		B = T
		C = X
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if ek == 0 {
		dU = l2
		goto C
	}
	aF = l2 + 1
	if aF == 2 {
		z = U
		ae = R
		A = W
		B = T
		C = X
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(b+144+aF<<2)))
	if el == 0 {
		dU = aF
		goto C
	}
	z = U
	ae = R
	A = W
	B = T
	C = X
	goto e
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	goto w
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aY + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	goto x
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aX + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	goto y
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aW {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aW + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	goto z
B:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	goto A
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ay
	goto B
E:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	if aH != 0 {
		br = aH
		goto aG
	}
	em = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bp {
		goto aH
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bp + 1
aH:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	br = bq
aG:
	if aJ != 0 {
		bt = aJ
		goto aI
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	bt = ac
aI:
	if aG != 0 {
		bw = aG
		goto aK
	}
	eo = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bu {
		goto aL
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bu + 1
aL:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = bv
aK:
	if aI != 0 {
		by = aI
		goto aM
	}
	eq = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[88])))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
	by = ad
aM:
	er = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bz {
		goto aO
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bz + 1
aO:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	z = bw
	ae = br
	A = by
	B = bt
	C = bA
	goto e
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	aG = bk
	aH = ab
	aI = bj
	aJ = bl
	goto E
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bi {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	bj = bg
	bk = bh
	bl = aa
	goto F
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	bg = be
	bh = Z
	goto G
an:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	be = Y
	goto H
ag:
	bB = y + 8549
	goto ah
ai:
	bC = 2
	goto aj
ak:
	eB = m.Env.PyObject_SetAttr(m, c, bD, B)
	a = m.M
	bF = eB
	goto al
am:
	eC = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[90])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if bI == 0 {
		goto aT
	}
	eE = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, z)
	a = m.M
	bJ = eE
aU:
	if 0 <= bJ {
		goto aV
	}
	d = 920
	goto a
aT:
	eF = m.Env.PyObject_SetAttr(m, c, bH, z)
	a = m.M
	bJ = eF
	goto aU
aV:
	eG = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[91])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bL == 0 {
		goto aW
	}
	eI = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, A)
	a = m.M
	bM = eI
aX:
	if 0 <= bM {
		goto aY
	}
	d = 921
	goto a
aW:
	eJ = m.Env.PyObject_SetAttr(m, c, bK, A)
	a = m.M
	bM = eJ
	goto aX
aY:
	eK = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[92])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if bO == 0 {
		goto aZ
	}
	eM = m.G5
	eN = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, eM)
	a = m.M
	bP = eN
a0:
	if 0 <= bP {
		goto a1
	}
	d = 922
	goto a
aZ:
	eO = m.G5
	eP = m.Env.PyObject_SetAttr(m, c, bN, eO)
	a = m.M
	bP = eP
	goto a0
a1:
	p = m.Env.PyList_New(m, int32(0))
	a = m.M
	if p == 0 {
		d = 923
		goto a
	}
	eQ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[93])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if bR == 0 {
		goto a2
	}
	eS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, p)
	a = m.M
	bS = eS
a3:
	if 0 <= bS {
		goto a4
	}
	i = 923
	j = p
b:
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		d = i
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		d = i
		goto a
	}
	dD = i
	dE = j
a5:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	d = dD
	goto a
a2:
	eT = m.Env.PyObject_SetAttr(m, c, bQ, p)
	a = m.M
	bS = eT
	goto a3
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	eU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[94])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eV)+76))
	if bW == 0 {
		goto a6
	}
	eW = m.G5
	eX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, eW)
	a = m.M
	bX = eX
a7:
	if 0 <= bX {
		goto a8
	}
	d = 924
	goto a
a6:
	eY = m.G5
	eZ = m.Env.PyObject_SetAttr(m, c, bV, eY)
	a = m.M
	bX = eZ
	goto a7
a8:
	bY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aM, e1)
	a = m.M
	if D == 0 {
		goto a9
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		k = D
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ + 1
	k = D
J:
	e5 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[97])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if b3 == 0 {
		goto ba
	}
	e7 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, k)
	a = m.M
	b4 = e7
bb:
	if 0 <= b4 {
		goto bc
	}
	i = 925
	j = k
	goto b
a9:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto K
	}
	e2 = m.G20
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, b0, e3)
	a = m.M
	if e4 != 0 {
		goto bd
	}
	d = 925
	goto a
K:
	b1 = Fn10065(m, aM)
	a = m.M
	if b1 != 0 {
		k = b1
		goto J
	}
	d = 925
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ba:
	e8 = m.Env.PyObject_SetAttr(m, c, b2, k)
	a = m.M
	b4 = e8
	goto bb
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	e9 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[98])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if b8 == 0 {
		goto be
	}
	fb = m.G5
	fc = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, fb)
	a = m.M
	b9 = fc
bf:
	if 0 <= b9 {
		goto bg
	}
	d = 926
	goto a
be:
	fd = m.G5
	fe = m.Env.PyObject_SetAttr(m, c, b7, fd)
	a = m.M
	b9 = fe
	goto bf
bg:
	ff = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[99])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if cb == 0 {
		goto bh
	}
	fh = m.G5
	fi = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, fh)
	a = m.M
	cc = fi
bi:
	if 0 <= cc {
		goto bj
	}
	d = 927
	goto a
bh:
	fj = m.G5
	fk = m.Env.PyObject_SetAttr(m, c, ca, fj)
	a = m.M
	cc = fk
	goto bi
bj:
	fl = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[100])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fm)+76))
	if ce == 0 {
		goto bk
	}
	fn = m.G5
	fo = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, fn)
	a = m.M
	cf = fo
bl:
	if 0 <= cf {
		goto bm
	}
	d = 928
	goto a
bk:
	fp = m.G5
	fq = m.Env.PyObject_SetAttr(m, c, cd, fp)
	a = m.M
	cf = fq
	goto bl
bm:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		d = 929
		goto a
	}
	fr = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[101])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if ch == 0 {
		goto bn
	}
	ft = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, q)
	a = m.M
	ci = ft
bo:
	if 0 <= ci {
		goto bp
	}
	i = 929
	j = q
	goto b
bn:
	fu = m.Env.PyObject_SetAttr(m, c, cg, q)
	a = m.M
	ci = fu
	goto bo
bp:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	fv = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[102])))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+76))
	if cm == 0 {
		goto bq
	}
	fx = m.G5
	fy = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, fx)
	a = m.M
	cn = fy
br:
	if 0 <= cn {
		goto bs
	}
	d = 930
	goto a
bq:
	fz = m.G5
	fA = m.Env.PyObject_SetAttr(m, c, cl, fz)
	a = m.M
	cn = fA
	goto br
bs:
	fB = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[103])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cp == 0 {
		goto bt
	}
	fD = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, C)
	a = m.M
	cq = fD
bu:
	if 0 <= cq {
		goto bv
	}
	d = 931
	goto a
bt:
	fE = m.Env.PyObject_SetAttr(m, c, co, C)
	a = m.M
	cq = fE
	goto bu
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, fG, b+112, int32(-2147483645), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if e == 0 {
		d = 933
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fH = m.G13
	if cu == fH {
		goto bx
	}
	fI = m.G11
	if cu != fI {
		goto by
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv != 2 {
		E = cv
		goto O
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cx {
		cy = cw
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cx + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = fJ
bz:
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cz <= 1073741823 {
		aP = aN
		cG = cz
		cH = af
		goto P
	}
	F = aN
	G = af
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		g = F
		h = G
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ == 0 {
		cO = F
		cP = G
		cQ = e
		goto R
	}
	g = F
	h = G
f:
	fU = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[105])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if cS == 0 {
		goto bA
	}
	fW = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, c, cR, h)
	a = m.M
	cT = fW
bB:
	cU = 0
	if cU <= cT {
		goto bC
	}
	I = g
	J = 933
	w = h
	K = cU
t:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if I == 0 {
		r = J
		s = K
		goto u
	}
	L = I
	N = J
	O = K
T:
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		r = N
		s = O
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		r = N
		s = O
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = N
	s = O
u:
	if s == 0 {
		d = r
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		d = r
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA != 0 {
		d = r
		goto a
	}
	dD = r
	dE = s
	goto a5
U:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto V
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	gi = Fn10066(m)
	a = m.M
	if gi != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	dr = m.G1
	if l != 0 {
		goto bE
	}
	ds = 29282
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr + ds
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, dr+55781, b+64)
	a = m.M
bD:
	dt = 933
	if l == 0 {
		d = dt
		goto a
	}
	du = 0
	I = du
	J = dt
	w = l
	K = du
	goto t
R:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	g = cO
	h = cP
	goto f
by:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto bG
	}
	i = 933
	j = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(aP))) = cG + 1
	F = aP
	G = cH
	goto Q
bH:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE + 1
bI:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= cF {
		F = aO
		G = ag
		goto Q
	}
	aP = aO
	cG = cF
	cH = ag
	goto P
O:
	if E < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fK = m.G1
	fL = m.G34
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+107006, b+32)
	a = m.M
	i = 933
	j = e
	goto b
bx:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cA == 2 {
		goto bH
	}
	E = cA
	goto O
bJ:
	cB = 933
	if E < 0 {
		i = cB
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	cC = m.G1
	if E == 1 {
		goto bK
	}
	cD = 29282
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC + cD
	fO = m.G34
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cC+55781, b+48)
	a = m.M
	i = cB
	j = e
	goto b
bK:
	cD = 107542
	goto bL
bG:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto W
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	l = m.T0[aQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l == 0 {
		do = 0
		goto U
	}
	H = m.T0[aQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		do = 1
		goto U
	}
	fS = m.T0[aQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fT = Fn10161(m, fS, 2)
	a = m.M
	if !(0 <= fT) {
		I = H
		J = 933
		w = l
		K = f
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		g = H
		h = l
		goto f
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		g = H
		h = l
		goto f
	}
	cO = H
	cP = l
	cQ = f
	goto R
bA:
	fX = m.Env.PyObject_SetAttr(m, c, cR, h)
	a = m.M
	cT = fX
	goto bB
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	fY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[106])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fZ)+76))
	if cY == 0 {
		goto bM
	}
	f0 = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, g)
	a = m.M
	cZ = f0
bN:
	aR = 0
	if aR <= cZ {
		goto bO
	}
	L = g
	N = 933
	O = aR
	goto T
bM:
	f1 = m.Env.PyObject_SetAttr(m, c, cX, g)
	a = m.M
	cZ = f1
	goto bN
bO:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bP:
	f2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[105])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if c4 == 0 {
		goto bQ
	}
	f4 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	v = f4
bR:
	if v != 0 {
		goto bS
	}
	L = c
	N = 935
	O = aR
	goto T
bQ:
	f5 = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	v = f5
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, f7, b+112, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto Z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if ah == 0 {
		d = 935
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[108])))
	n = Fn10043(m, f9)
	a = m.M
	if n == 0 {
		d = 939
		goto a
	}
	ga = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[109])))
	gb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dc == 0 {
		goto bT
	}
	gc = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, n, db)
	a = m.M
	o = gc
bU:
	if o != 0 {
		goto bV
	}
	i = 939
	j = n
	goto b
bT:
	gd = m.Env.PyObject_GetAttr(m, n, db)
	a = m.M
	o = gd
	goto bU
bV:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto ac
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	ge = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[110])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if dg == 0 {
		goto bW
	}
	gg = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, o)
	a = m.M
	dh = gg
bX:
	di = 0
	if di <= dh {
		goto bY
	}
	I = di
	J = 939
	w = o
	K = 0
	goto t
bW:
	gh = m.Env.PyObject_SetAttr(m, c, df, o)
	a = m.M
	dh = gh
	goto bX
bY:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ad
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	dl = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		x = dl
		goto D
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	x = dn
	goto D
bE:
	ds = 107542
	goto bF
}
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eC, b, aJ, eD, aK, aL, bf, aM, bg, aN, bh, aO, bi, aP, eE, eF int32
	var bj, eG, bk, eH, bl, aj, bm, eI, bn, eJ, bo, ak, eK, aQ, eL, aR int32
	var al, bp, bq, am, br, aS, aT, aU, bs, aV, bt, eM, bu, eN, bv, aW int32
	var eO, bw, eP, bx, O, eQ, by, bz, eR, eS, eT, g, P, eU, bA, eV int32
	var c, eW, bB, eX, eY, j, eZ, e0, e1, e2, bC, bD, bE, bF, bG, an int32
	var e3, e4, bH, e5, e6, Q, ao, bI, bJ, bK, bL, bM, e7, e8, bN, f int32
	var bO, bP, bQ, e9, fa, bR, bS, ap, bT, fb, bU, aX, bV, bW, R, fc int32
	var fd, fe, ff, aY, bX, bY, bZ, fg, fh, fi, aq, b0, aZ, b1, b2, b3 int32
	var a0, S, T, b4, b5, h, b6, b7, fj, a1, y, U, b8, fk, fl, b9 int32
	var ca, cb, cc, cd, p, k, fm, ce, fn, cf, fo, fp, cg, ch, ci, cj int32
	var fq, ck, fr, cl, fs, ft, cm, cn, co, cp, fu, fv, fw, fx, cq, cr int32
	var cs, ct, a2, fy, fz, z, cu, cv, fA, cw, fB, cx, fC, fD, cy, cz int32
	var cA, cB, fE, cC, fF, cD, fG, fH, l, cE, cF, a3, fI, fJ, ar, cG int32
	var a4, cH, cI, cJ, cK, cL, cM, fK, cN, fL, cO, fM, fN, n, cP, as int32
	var cQ, fO, cR, cS, V, fP, fQ, cT, cU, cV, cW, A, cX, fR, W, fS int32
	var fT, fU, fV, fW, t, cY, cZ, c0, c1, fX, fY, a5, fZ, f0, f1, X int32
	var at, c2, a6, c3, c4, f2, f3, c5, q, c6, c7, c8, c9, f4, f5, f6 int32
	var f7, da, db, dc, dd, de, f8, df, f9, dg, ga, gb, o, a7, dh, di int32
	var gc, gd, dj, r, dk, a8, dl, dm, dn, do, dp, ge, gf, dq, i, dr int32
	var a9, ds, dt, du, gg, dv, au, gh, gi, gj, dw, s, gk, dx, gl, dy int32
	var gm, gn, B, dz, dA, gp, gq, gr, x, dB, dC, gs, gt, dD, gu, gv int32
	var dE, dF, dG, dH, dI, C, dJ, dK, dL, dM, gw, dN, gx, dO, gy, gz int32
	var D, dP, gA, gB, gC, dQ, dR, dS, dT, av, dU, dV, dW, dX, dY, dZ int32
	var d0, gD, d1, d2, gE, gF, gG, u, v, w, d3, N, aw, ax, ay, az int32
	var d4, d5, ba, bb, bc, bd, be, E, F, G, H, I, d6, d7, Y, Z int32
	var aa, ab, ac, ad, ae, af, d8, d9, J, K, L, ea, eb, ec, ed, ee int32
	var d, e, ef, ag, ah, eg, eh, aA, ei, ej, aB, ek, el, aC, em, en int32
	var aD, eo, ep, eq, aE, gH, gI, gJ, aF, er, es, aG, et, eu, aH, ev int32
	var ew, aI, ex, ey, ez, ai int32
	var eA, gK, gL, eB int64
	_, _, _, _, _, _, _, _ = eQ, eT, ff, fi, fP, f3, gG, gJ
	eC = m.G0
	b = eC - 160
	m.G0 = b
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	aJ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eD
	gK = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gL
	if l3 == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto m
	}
	if aK == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 53371
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29282
	eQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	by = O + 7868
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 2 {
		goto ao
	}
	bz = 4
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, O+106922, b)
	a = m.M
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aG == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aH == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aI == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	ez = m.G1
	Fn10062(m, ez+53344, 941, ez+1036)
	a = m.M
	ai = 0
g:
	m.G0 = b + 160
	return ai
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aF == 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		goto f
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	if es != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 53371
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 29282
	gH = m.G16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aE+106922, b+80)
	a = m.M
	goto m
c:
	eU = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[92])))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bB == 0 {
		goto aq
	}
	eX = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	j = eX
ar:
	if j != 0 {
		goto as
	}
	d = 963
	e = 0
a:
	ef = m.G1
	Fn10062(m, ef+53344, d, ef+1036)
	a = m.M
	ag = e
	ah = 0
at:
	if ag == 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA == 0 {
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto r
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ek {
		goto s
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aC == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aD == 0 {
		ai = ah
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eo {
		ai = ah
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ep
	if ep != 0 {
		ai = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ai = ah
	goto g
z:
	aR = 0
	switch l2 + -2 {
	case 0:
		aS = aR
		aT = aR
		goto F
	case 1:
		bq = aR
		goto G
	case 2:
		goto au
	default:
		goto al
	}
A:
	aP = 0
	eE = m.G1
	eF = Fn10163(m, l3, l1+l2<<2, b+112, aP, b+144, l2, aK, eE+53371, aP)
	a = m.M
	if eF < aP {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bj != 0 {
		aj = bj
		goto av
	}
	eG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < bk {
		goto aw
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = bk + 1
aw:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	aj = bl
av:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bm != 0 {
		ak = bm
		goto ax
	}
	eI = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < bn {
		goto ay
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bn + 1
ay:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	ak = bo
ax:
	if 1 < uint32(l2) {
		g = ak
		P = aj
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if eK == 0 {
		eq = l2
		goto E
	}
	aQ = l2 + 1
	if aQ == 2 {
		g = ak
		P = aj
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+144+aQ<<2)))
	if eL == 0 {
		eq = aQ
		goto E
	}
	g = ak
	P = aj
	goto c
B:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	goto A
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	goto B
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	goto C
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bf + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	goto D
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	if aT != 0 {
		aW = aT
		goto aF
	}
	eM = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < bu {
		goto aG
	}
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN))) = bu + 1
aG:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	aW = bv
aF:
	if aS != 0 {
		g = aS
		P = aW
		goto c
	}
	eO = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < bw {
		goto aH
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = bw + 1
aH:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bx
	g = bx
	P = aW
	goto c
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	aS = bq
	aT = am
	goto F
au:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	bq = al
	goto G
am:
	by = O + 8549
	goto an
ao:
	bz = 2
	goto ap
aq:
	eY = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	j = eY
	goto ar
as:
	eZ = m.G26
	if j == eZ {
		goto H
	}
	e0 = m.G14
	if j == e0 {
		goto H
	}
	e1 = m.G5
	if j != e1 {
		goto aK
	}
H:
	e2 = m.G26
	bE = base.B2i32(j == e2)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if bE == 0 {
		goto aM
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e4
	bH = 964
	e5 = m.G6
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	Q = Fn10046(m, e6, b+116, -2147483647, an)
	a = m.M
	if Q == an {
		d = bH
		e = an
		goto a
	}
	ao = 0
	Fn10099(m, Q, ao, ao, ao)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		d = bH
		e = ao
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	bK = 0
	bL = 964
	if bJ != 0 {
		d = bL
		e = bK
		goto a
	}
	ec = bL
	ed = bK
	ee = Q
aN:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	d = ec
	e = ed
	goto a
h:
	if L == 0 {
		d = J
		e = K
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ea {
		d = J
		e = K
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eb
	if eb != 0 {
		d = J
		e = K
		goto a
	}
	ec = J
	ed = K
	ee = L
	goto aN
u:
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d8 {
		J = ac
		K = ad
		L = af
		goto h
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d9
	if d9 != 0 {
		J = ac
		K = ad
		L = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	J = ac
	K = ad
	L = af
	goto h
i:
	if aa == 0 {
		J = Y
		K = Z
		L = ab
		goto h
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
	goto u
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d6 {
		Y = E
		Z = F
		aa = H
		ab = I
		goto i
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d7
	if d7 != 0 {
		Y = E
		Z = F
		aa = H
		ab = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Y = E
	Z = F
	aa = H
	ab = I
	goto i
J:
	be = 0
	if bc == be {
		Y = ba
		Z = bb
		aa = bd
		ab = be
		goto i
	}
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	goto d
j:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	ba = aw
	bb = ay
	bc = ax
	bd = az
	goto J
b:
	d3 = 0
	N = u
	aw = v
	ax = d3
	ay = w
	az = d3
	goto j
aK:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bC <= bD {
		bE = bD
		goto aL
	}
	u = j
	v = 963
	w = bC
	goto b
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eV
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bN = 0
	f = m.Env.PyObject_VectorcallMethod(m, e8, b+112, int32(-2147483645), bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if f == 0 {
		d = 966
		e = bN
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e9 = m.G13
	if bQ == e9 {
		goto aP
	}
	fa = m.G11
	if bQ != fa {
		goto aQ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bR != 2 {
		R = bR
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		bU = bS
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
	fb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = fb
aR:
	aX = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bV <= 1073741823 {
		b2 = bV
		b3 = ap
		a0 = aX
		goto N
	}
	S = ap
	T = aX
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		p = S
		k = T
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == 0 {
		cb = f
		cc = S
		cd = T
		goto P
	}
	p = S
	k = T
k:
	fm = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[99])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if cf == 0 {
		goto aS
	}
	fo = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, p)
	a = m.M
	cg = fo
aT:
	ch = 0
	if ch <= cg {
		goto aU
	}
	E = 966
	F = 0
	G = p
	H = k
	I = ch
	goto d
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	gD = Fn10066(m)
	a = m.M
	if gD != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if y != 0 {
		goto aW
	}
	d2 = 29282
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	gE = m.G34
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, d1+55781, b+64)
	a = m.M
aV:
	ba = 966
	bb = 0
	bc = y
	bd = 0
	goto J
P:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	p = cc
	k = cd
	goto k
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	y = m.T0[a1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if y != 0 {
		goto aZ
	}
	dY = 0
	goto Q
T:
	u = f
	v = 966
	w = 0
	goto b
aQ:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto aY
	}
	goto T
N:
	*(*int32)(unsafe.Add(a, uint32(a0))) = b2 + 1
	S = b3
	T = a0
	goto O
a0:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0 + 1
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= b1 {
		S = aq
		T = aZ
		goto O
	}
	b2 = b1
	b3 = aq
	a0 = aZ
	goto N
M:
	if R < 3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fc = m.G1
	fd = m.G34
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+107006, b+32)
	a = m.M
	goto T
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bW == 2 {
		goto a0
	}
	R = bW
	goto M
a2:
	aY = 0
	bX = 966
	if R < aY {
		u = f
		v = bX
		w = aY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	bY = m.G1
	if R == 1 {
		goto a3
	}
	bZ = 29282
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY + bZ
	fg = m.G34
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, bY+55781, b+48)
	a = m.M
	u = f
	v = bX
	w = aY
	goto b
a3:
	bZ = 107542
	goto a4
aZ:
	U = m.T0[a1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U == 0 {
		dY = 1
		goto Q
	}
	b8 = 0
	fk = m.T0[a1].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fl = Fn10161(m, fk, 2)
	a = m.M
	if !(b8 <= fl) {
		E = 966
		F = b8
		G = y
		H = U
		I = h
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		p = y
		k = U
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		p = y
		k = U
		goto k
	}
	cb = h
	cc = y
	cd = U
	goto P
aS:
	fp = m.Env.PyObject_SetAttr(m, c, ce, p)
	a = m.M
	cg = fp
	goto aT
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	fq = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[100])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if cl == 0 {
		goto a5
	}
	fs = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, k)
	a = m.M
	cm = fs
a6:
	cn = 0
	if cn <= cm {
		goto a7
	}
	ac = 966
	ad = cn
	ae = k
	af = 0
	goto u
a5:
	ft = m.Env.PyObject_SetAttr(m, c, ck, k)
	a = m.M
	cm = ft
	goto a6
a7:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	fu = m.G26
	if g == fu {
		goto W
	}
	fv = m.G14
	if g == fv {
		goto W
	}
	fw = m.G5
	if g != fw {
		goto a8
	}
W:
	fx = m.G26
	cs = base.B2i32(g == fx)
a9:
	if cs == 0 {
		goto ba
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
bb:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	z = m.Env.PyObject_VectorcallMethod(m, fz, b+112, int32(-2147483647), a2)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if z != 0 {
		goto bc
	}
	d = 968
	e = a2
	goto a
a8:
	cq = 0
	cr = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cq <= cr {
		cs = cr
		goto a9
	}
	d = 967
	e = cq
	goto a
e:
	fK = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[101])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cO == 0 {
		goto bd
	}
	fM = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	n = fM
be:
	if n != 0 {
		goto bf
	}
	d = 972
	e = 0
	goto a
Y:
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto e
ba:
	fE = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[101])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cD == 0 {
		goto bg
	}
	fG = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	l = fG
bh:
	cE = 970
	if l != 0 {
		goto bi
	}
	d = cE
	e = 0
	goto a
bc:
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[101])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if cx == 0 {
		goto bj
	}
	fC = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, z)
	a = m.M
	cy = fC
bk:
	cz = 0
	if cz <= cy {
		goto bl
	}
	u = z
	v = 968
	w = cz
	goto b
bj:
	fD = m.Env.PyObject_SetAttr(m, c, cw, z)
	a = m.M
	cy = fD
	goto bk
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB == 0 {
		cM = z
		goto Y
	}
	goto e
bg:
	fH = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	l = fH
	goto bh
bi:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cF + 1
bm:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	ar = m.Env.PyObject_VectorcallMethod(m, fJ, b+112, int32(-2147483647), a3)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto v
	}
	a4 = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		cI = a4
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH
bn:
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ar == 0 {
		d = cE
		e = a3
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cL
	if cL != 0 {
		goto e
	}
	cM = ar
	goto Y
bd:
	fN = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	n = fN
	goto be
bf:
	cP = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[117])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[118])))
	if cQ < 1 {
		goto Z
	}
	fO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if fO != 16 {
		goto Z
	}
	cR = m.G1
	cS = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[118]))) = cS
	V = *(*int32)(unsafe.Add(a, uint32(cR+1013668+cS<<2)+2780))
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(V))) = eB
	fP = m.Env.PyObject_Init(m, V, as)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	A = V
bo:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cX + 1
bp:
	fR = m.G2
	W = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119])))
	fT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	fU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121])))
	fV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[122])))
	fW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[123])))
	t = Fn10272(m, fS, fR+5723, fT, A, fU, fV, fW)
	a = m.M
	if t == 0 {
		X = A
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(fY)
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	if fX == a5 {
		goto bq
	}
	fZ = m.G1
	f0 = m.G34
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+58378)
	a = m.M
	c6 = a5
br:
	c7 = 0
	E = 972
	F = c7
	G = t
	H = c6
	I = c7
	goto d
bs:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	f4 = m.G26
	if q == f4 {
		goto ad
	}
	f5 = m.G14
	if q == f5 {
		goto ad
	}
	f6 = m.G5
	if q != f6 {
		goto bt
	}
ad:
	f7 = m.G26
	dc = base.B2i32(q == f7)
bu:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	if dc != 0 {
		av = 0
		goto l
	}
	f8 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[99])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if dg == 0 {
		goto bv
	}
	ga = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	o = ga
bw:
	a7 = 973
	if o != 0 {
		goto bx
	}
	d = a7
	e = 0
	goto a
bq:
	f2 = m.G5
	f3 = Fn10084(m, t, f2, b+112)
	a = m.M
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(c5)
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q != 0 {
		goto bs
	}
	c6 = c5
	goto br
w:
	at = 972
	c2 = m.G1
	Fn10062(m, c2+35833, at, c2+1036)
	a = m.M
	a6 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		u = n
		v = at
		w = a6
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		u = n
		v = at
		w = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	u = n
	v = at
	w = a6
	goto b
Z:
	fQ = *(*int32)(unsafe.Add(a, uint32(as)+152))
	cT = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	if cT != 0 {
		A = cT
		goto bo
	}
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		X = cU
		goto w
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	X = cW
	goto w
bt:
	da = 0
	db = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if da <= db {
		dc = db
		goto bu
	}
	u = q
	v = 972
	w = da
	goto b
l:
	dU = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < dV {
		dX = dU
		goto by
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV + 1
	dX = dW
by:
	ag = av
	ah = dX
	goto at
bv:
	gb = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	o = gb
	goto bw
bx:
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dh + 1
bz:
	di = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dj = 0
	r = m.Env.PyObject_VectorcallMethod(m, gd, b+112, int32(-2147483646), dj)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto x
	}
	a8 = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		dm = a8
		goto bA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto x
	}
	dm = dl
bA:
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if r == 0 {
		d = a7
		e = dj
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = do + 1
bB:
	dp = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	dq = 0
	i = m.Env.PyObject_VectorcallMethod(m, gf, b+112, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto y
	}
	a9 = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		dt = a9
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto y
	}
	dt = ds
bC:
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if i == 0 {
		d = a7
		e = dq
		goto a
	}
	gg = m.G1
	dv = 975
	au = m.Env.PyObject_Str(m, i)
	a = m.M
	if au == 0 {
		d = dv
		e = i
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[128])))
	gi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gj = m.G33
	if gi == gj {
		s = au
		goto af
	}
	dw = Fn10165(m, au, gh)
	a = m.M
	if dw != 0 {
		s = dw
		goto af
	}
	d = dv
	e = i
	goto a
af:
	gk = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[100])))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if dy == 0 {
		goto bD
	}
	gm = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	B = gm
bE:
	dz = 0
	dA = 975
	if B != 0 {
		goto bF
	}
	N = s
	aw = dA
	ax = 0
	ay = i
	az = dz
	goto j
bD:
	gn = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	B = gn
	goto bE
bF:
	gp = m.G1
	gq = Fn10273(m, B)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[129])))
	x = Fn10165(m, gq, gr)
	a = m.M
	if x == 0 {
		N = s
		aw = dA
		ax = 0
		ay = i
		az = B
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	dD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	gu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dF = 25
	dG = 31
	dH = 2
	dI = 7
	C = Fn10166(m, b+112, 3, gu+gv+1, dE<<(uint(dF)%32)>>(uint(dG)%32)+int32(uint32(dE)>>(uint(dH)%32))&dI|(dD<<(uint(dF)%32)>>(uint(dG)%32)+int32(uint32(dD)>>(uint(dH)%32))&dI))
	a = m.M
	if C == 0 {
		N = s
		aw = 974
		ax = x
		ay = i
		az = dz
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto ah
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto ai
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	gw = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[101])))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dO == 0 {
		goto bG
	}
	gy = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	D = gy
bH:
	if D != 0 {
		goto bI
	}
	ac = 974
	ad = i
	ae = C
	af = 0
	goto u
bG:
	gz = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	D = gz
	goto bH
bI:
	dP = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[131])))
	gC = m.Env.PyObject_SetItem(m, D, gB, C)
	a = m.M
	if !(dP <= gC) {
		E = 974
		F = i
		G = D
		H = C
		I = dP
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto aj
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		av = i
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		av = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	av = i
	goto l
aW:
	d2 = 107542
	goto aX
}
func Fn11693(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, h, eh, bm, ei, ej, ek, bn, bo, aB, aS, bp, bq, br, bs, bt int32
	var bu, aT, el, em, en, eo, aU, bv, aV, bw, ep, bx, aW, eq, by, er int32
	var bz, bA, bB, bC, bD, bE, bF, aX, q, X, bG, bH, aY, es, et, R int32
	var aC, I, eu, ev, bI, bJ, ew, bK, bL, aZ, Y, ex, ey, a0, aD, a1 int32
	var a2, aE, aF, a3, aG, a4, a5, ez, eA, bM, bN, aH, eB, aI, bO, bP int32
	var eC, bQ, bR, eD, z, bS, eE, bT, eF, bU, eG, bV, eH, bW, eI, bX int32
	var eJ, bY, eK, bZ, b0, b1, a6, b2, eL, eM, eN, b3, a7, eO, b4, eP int32
	var b5, Z, b6, b7, b8, b9, eQ, eR, ca, eS, eT, eU, eV, a8, eW, eX int32
	var eY, eZ, a9, e0, e1, cb, e2, e3, e4, e5, e6, e7, S, e8, e9, T int32
	var cc, fa, fb, fc, cd, ce, ba, fd, bb, fe, ff, J, cf, fg, cg, U int32
	var ch, ci, cj, bc, fh, fi, fj, ck, cl, cm, cn, fk, co, i, cp, aJ int32
	var c, cq, cr, cs, d, ct, bd, cu, fl, fm, b, cv, fn, fo, cw, cx int32
	var cy, e, cz, aa, fp, fq, fr, fs, A, ft, fu, fv, fw, cA, fx, fy int32
	var cB, cC, cD, cE, cF, ab, fz, fA, fB, fC, B, fD, fE, fF, fG, cG int32
	var fH, fI, cH, cI, cJ, cK, cL, ac, fJ, fK, fL, fM, C, fN, fO, fP int32
	var fQ, cM, fR, fS, cN, cO, cP, cQ, cR, ad, fT, fU, fV, fW, D, fX int32
	var fY, fZ, f0, cS, f1, f2, cT, cU, cV, cW, cX, ae, f3, f4, f5, f6 int32
	var E, f7, f8, f9, ga, cY, gb, gc, cZ, c0, c1, c2, c3, af, gd, ge int32
	var gf, gg, x, gh, gi, gj, gk, gl, c4, gm, gn, c5, c6, c7, c8, c9 int32
	var ag, gp, gq, gr, gs, F, gt, gu, gv, gw, da, gx, gy, db, dc, dd int32
	var de, aK, be, gz, gA, V, ah, gB, gC, gD, gE, K, gF, gG, L, df int32
	var dg, dh, di, gH, gI, gJ, dj, gK, gL, dk, dl, dm, dn, do, ai, gM int32
	var gN, gO, gP, G, gQ, gR, gS, gT, dp, gU, gV, dq, dr, ds, dt, du int32
	var aj, gW, gX, gY, gZ, y, g0, g1, bf, dv, g2, g3, g4, dw, g5, g6 int32
	var dx, dy, dz, dA, g7, g8, H, g9, dB, dC, dD, dE, ha, hb, hc, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, W, dN, dO, hd, he, hf, dP, dQ, dR int32
	var j, k, l, n, o, ak, al, am, an, ao, ap, r, s, p, t, u int32
	var v, w, dS, dT, aq, ar, as, at, au, av, dU, dV, aw, ax, ay, az int32
	var aA, aL, aM, aN, aO, aP, dW, dX, N, O, P, Q, dY, dZ, d0, d1 int32
	var aQ, d2, d3, d4, bg, bh, d5, d6, hg, hh, hi, bi, bj, d7, d8, d9 int32
	var ea, f, g, hj, eb, hk, hl, bk, ec, aR, hm, ed, ee, hn, ho, hp int32
	var hq, hr, hs, ef, bl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ep, ft, fD, fN, fX, f7, gh, gi, gt, gF, gG, gQ, g0, g9
	eg = m.G0
	h = eg - 256
	m.G0 = h
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[132])))
	if bm == 0 {
		goto Q
	}
	if bm != l0 {
		goto R
	}
	bl = 0
l:
	m.G0 = h + 256
	return bl
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + 1
S:
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[132]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[133]))) = aB
	aS = 0
	if aB != 0 {
		goto T
	}
	f = aS
	g = 1
a:
	hj = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[132])))
	if eb == 0 {
		goto U
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[133])))
	if f^1|base.B2i32(hl == 0) != 0 {
		aR = eb
		goto V
	}
	bk = m.G1
	Fn11709(m, bk+7201, g, bk+934)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[132])))
	if ec == 0 {
		goto e
	}
	aR = ec
V:
	hm = m.G1
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[132]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
e:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[132])))
	if hs != 0 {
		goto W
	}
	ef = -1
X:
	bl = ef
	goto l
R:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+100347)
	a = m.M
	bl = -1
	goto l
T:
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bp {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp + 1
Y:
	bq = m.G1
	br = m.Env.PyImport_AddModuleRef(m, bq+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[134]))) = br
	if br == 0 {
		f = aS
		g = 1
		goto a
	}
	bs = m.G1
	bt = m.Env.PyImport_AddModuleRef(m, bs+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[135]))) = bt
	if bt == 0 {
		f = aS
		g = 1
		goto a
	}
	bu = 0
	aT = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[132])))
	em = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[134])))
	en = m.Env.PyObject_SetAttrString(m, el, aT+88690, em)
	a = m.M
	if !(bu <= en) {
		f = bu
		g = 1
		goto a
	}
	eo = m.G7
	aU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aU&-65536 == 51314688 {
		goto Z
	}
	bv = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(aU) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(aU)>>(uint(bv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aV + 7206
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aV + 58180
	bw = h + 48
	ep = m.Env.PyOS_snprintf(m, bw, int32(200), aV+79676, h+bv)
	a = m.M
	bx = 1
	aW = 0
	eq = m.Env.PyErr_WarnEx(m, aW, bw, bx)
	a = m.M
	if eq < aW {
		f = aW
		g = bx
		goto a
	}
Z:
	by = 0
	er = m.G1
	bz = m.Env.PyTuple_New(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[136]))) = bz
	if bz == 0 {
		f = by
		g = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, bB+107542, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[137]))) = bC
	if bC == 0 {
		f = bA
		g = 1
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, bE+107542, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[138]))) = bF
	if bF == 0 {
		f = bD
		g = 1
		goto a
	}
	aX = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aX, int32(1930))
	a = m.M
	if q == aX {
		f = aX
		g = 1
		goto a
	}
	X = q + 16
	bG = 0
	bH = bG
	aY = bG
aa:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+642592+aY))))
	R = bH
	aC = et | 65280
	I = aY + 1
ab:
	if aC&1 == 0 {
		goto ac
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+642592+I))))
	*(*uint8)(unsafe.Add(a, uint32(X+R))) = uint8(ev)
	bI = 1
	aE = R + bI
	aF = I + bI
ad:
	if 1930 <= uint32(aE) {
		goto ae
	}
	if aC&512 == 0 {
		bH = aE
		aY = aF
		goto aa
	}
	R = aE
	aC = int32(uint32(aC) >> 1)
	I = aF
	goto ab
ae:
	if aF != 1162 {
		goto af
	}
	a3 = 0
	aG = a3
	a4 = a3
	a5 = a3
ag:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+642352+aG))))
	bM = eA & 2047
	bN = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, X+a4, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = aH
	if aH == bN {
		aI = aH
		goto m
	}
	if uint32(a5) < 6 {
		aI = aH
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	aI = eB
m:
	if aI != 0 {
		goto ah
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	f = 0
	g = 1
	goto a
ac:
	bJ = I + 2
	ew = m.G1
	bK = ew + 642592 + I
	bL = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	aZ = bL & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bK+1))))
	if bL <= -1 {
		goto ai
	}
	a0 = bJ
	aD = Y
	a1 = aZ
o:
	a2 = aD + 3
	if a2 == 0 {
		goto aj
	}
	base.MemoryCopy(m, X+R, X+(R-(a1+aD))+-3, a2)
aj:
	aE = a2 + R
	aF = a0
	goto ad
ai:
	if !(base.I32_extend8_s(Y) < 0) {
		a0 = bJ
		aD = Y & 31
		a1 = Y<<2&384 + aZ
		goto o
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+642592+I+2))))
	a0 = I + 3
	aD = ey
	a1 = Y<<7&16256 + aZ
	goto o
p:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = d9
	g = ea
	goto a
af:
	hg = m.G1
	hh = m.G6
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+78180)
	a = m.M
	bi = 0
	bj = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		f = bi
		g = bj
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		f = bi
		g = bj
		goto a
	}
	d9 = bi
	ea = bj
	goto p
ak:
	eD = m.G1
	z = X + bQ
	bS = m.Env.PyBytes_FromStringAndSize(m, z, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[139]))) = bS
	if bS == 0 {
		goto f
	}
	eE = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, z+15, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[140]))) = bT
	if bT == 0 {
		goto f
	}
	eF = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, z+36, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[141]))) = bU
	if bU == 0 {
		goto f
	}
	eG = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, z+55, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[142]))) = bV
	if bV == 0 {
		goto f
	}
	eH = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, z+74, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[143]))) = bW
	if bW == 0 {
		goto f
	}
	eI = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, z+97, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[144]))) = bX
	if bX == 0 {
		goto f
	}
	eJ = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, z+110, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[145]))) = bY
	if bY == 0 {
		goto f
	}
	eK = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, z+125, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[146]))) = bZ
	if bZ == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	a6 = 128
al:
	b2 = 1
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL+1027636+a6)))
	eN = m.Env.PyObject_Hash(m, eM)
	a = m.M
	if eN == -1 {
		goto am
	}
	b3 = a6 + 4
	if b3 == 400 {
		goto an
	}
	a6 = b3
	goto al
ah:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+1027636+aG+128))) = aI
	bQ = a4 + bM
	bR = a5 + 1
	if bR != 60 {
		aG = aG + 4
		a4 = bQ
		a5 = bR
		goto ag
	}
	goto ak
f:
	bg = 0
	bh = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d5 {
		f = bg
		g = bh
		goto a
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d6
	if d6 == 0 {
		d9 = bg
		ea = bh
		goto p
	}
	f = bg
	g = bh
	goto a
an:
	a7 = 0
	eO = m.G1
	b4 = m.Env.PyLong_FromLong(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[147]))) = b4
	if b4 == a7 {
		f = a7
		g = b2
		goto a
	}
	eP = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	b5 = 1
	Z = m.Env.PyTuple_Pack(m, b5, h)
	a = m.M
	if Z == 0 {
		goto ao
	}
	b6 = m.G1
	b7 = Fn11694(m, 0, b6+895312, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[148]))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		ca = b7
		goto ap
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[148])))
	ca = eR
ap:
	if ca != 0 {
		goto r
	}
ao:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto r
	}
	f = 1
	g = b5
	goto a
am:
	f = 0
	g = b2
	goto a
r:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT != 0 {
		goto d
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[149])))
	if eV == 0 {
		goto ar
	}
	a8 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[150])))
	eY = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[151])))
	eZ = m.Env.PyObject_SetAttr(m, eW, eX, eY)
	a = m.M
	if eZ < 0 {
		goto d
	}
ar:
	a9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a9 == 0 {
		goto d
	}
	e0 = m.G1
	e1 = m.Env.PyDict_GetItemString(m, a9, e0+7206)
	a = m.M
	if e1 != 0 {
		goto as
	}
	cb = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[132])))
	e3 = m.Env.PyDict_SetItemString(m, a9, cb+7206, e2)
	a = m.M
	if e3 < 0 {
		goto d
	}
as:
	e4 = Fn11695(m)
	a = m.M
	if e4 < 0 {
		goto d
	}
	e5 = Fn11696(m)
	a = m.M
	if e5 < 0 {
		goto d
	}
	e6 = Fn11697(m)
	a = m.M
	if e6 < 0 {
		goto d
	}
	e7 = Fn11698(m)
	a = m.M
	if e7 < 0 {
		goto d
	}
	S = 0
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[152])))
	T = Fn11699(m, e9, S, S, S, S)
	a = m.M
	if T == S {
		goto d
	}
	cc = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133])))
	fb = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[152])))
	fc = m.Env.PyDict_SetItem(m, fa, fb, T)
	a = m.M
	if 0 <= fc {
		goto at
	}
	ch = 1
	ci = T
au:
	cj = 0
	j = ch
	k = ci
	l = S
	n = cj
	o = cj
b:
	ak = 0
	al = j
	am = k
	an = l
	ao = n
	ap = o
g:
	r = ak
	s = al
	p = am
	t = an
	u = ao
	v = ap
	w = 0
c:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if t == 0 {
		aw = r
		ax = s
		ay = u
		az = v
		aA = w
		goto h
	}
	aq = r
	ar = s
	as = t
	at = u
	au = v
	av = w
t:
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		aw = aq
		ax = ar
		ay = at
		az = au
		aA = av
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		aw = aq
		ax = ar
		ay = at
		az = au
		aA = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aw = aq
	ax = ar
	ay = at
	az = au
	aA = av
h:
	if az == 0 {
		N = aw
		O = ax
		P = ay
		Q = aA
		goto i
	}
	aL = aw
	aM = ax
	aN = ay
	aO = az
	aP = aA
av:
	dW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dW {
		N = aL
		O = aM
		P = aN
		Q = aP
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dX
	if dX != 0 {
		N = aL
		O = aM
		P = aN
		Q = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	N = aL
	O = aM
	P = aN
	Q = aP
i:
	if P == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	aQ = 1
	if Q == 0 {
		f = aQ
		g = O
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		f = aQ
		g = O
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		f = aQ
		g = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = aQ
	g = O
	goto a
d:
	d4 = 1
	f = d4
	g = d4
	goto a
aw:
	bc = 0
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[133])))
	fj = m.Env.PyDict_SetItem(m, fi, cg, U)
	a = m.M
	if bc <= fj {
		goto ax
	}
	j = cf
	k = J
	l = U
	n = bc
	o = 0
	goto b
at:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	ba = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fd
	bb = 1
	fe = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[154])))
	ff = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[155])))
	J = Fn11699(m, fe, h+48, bb, ff, bb)
	a = m.M
	if J == 0 {
		f = bb
		g = 3
		goto a
	}
	cf = 3
	fg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[153])))
	U = Fn11700(m, J, cg)
	a = m.M
	if U != 0 {
		goto aw
	}
	ch = cf
	ci = J
	goto au
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	fk = m.G33
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fk
	co = 1
	i = m.Env.PyTuple_FromArray(m, h+48, co)
	a = m.M
	if i == 0 {
		f = co
		g = 7
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
ay:
	aJ = 7
	c = Fn11701(m, i)
	a = m.M
	if c == 0 {
		j = aJ
		k = i
		l = i
		n = bc
		o = 0
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto x
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	cs = 0
	d = Fn11702(m, c)
	a = m.M
	if d == 0 {
		ct = 0
		ak = cs
		al = aJ
		am = i
		an = ct
		ao = ct
		ap = c
		goto g
	}
	bd = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[156])))
	fl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[157])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[158])))
	b = Fn11703(m, d, c, cu, cu, fl, fm)
	a = m.M
	if b == 0 {
		ak = cs
		al = aJ
		am = i
		an = d
		ao = 0
		ap = c
		goto g
	}
	if c == i {
		goto az
	}
	cv = 0
	fn = m.G1
	fo = m.Env.PyDict_SetItemString(m, b, fn+89022, i)
	a = m.M
	if fo < cv {
		ak = cv
		al = aJ
		am = i
		an = d
		ao = b
		ap = c
		goto g
	}
az:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cy = 0
	e = m.Env.PyList_New(m, cy)
	a = m.M
	if e == 0 {
		aq = cy
		ar = 7
		as = d
		at = b
		au = c
		av = 0
		goto t
	}
	cz = 67
	aa = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[159])))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[157])))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[133])))
	fs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[160])))
	A = Fn11704(m, aa+895152, fp, fq, fr, fs)
	a = m.M
	if A == 0 {
		j = cz
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = m.G9
	fw = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[161])))
	if fu != fv {
		goto aA
	}
	fx = m.Env.PyDict_SetItem(m, b, cA, A)
	a = m.M
	cB = fx
aB:
	cC = 0
	if cB < cC {
		r = A
		s = cz
		p = e
		t = d
		u = b
		v = c
		w = cC
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	cF = 70
	ab = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[157])))
	fB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[133])))
	fC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[163])))
	B = Fn11704(m, ab+895168, fz, fA, fB, fC)
	a = m.M
	if B == 0 {
		j = cF
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	fD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = m.G9
	fG = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[164])))
	if fE != fF {
		goto aC
	}
	fH = m.Env.PyDict_SetItem(m, b, cG, B)
	a = m.M
	cH = fH
aD:
	cI = 0
	if cH < cI {
		r = B
		s = cF
		p = e
		t = d
		u = b
		v = c
		w = cI
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	cL = 73
	ac = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[165])))
	fK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[157])))
	fL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[133])))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[166])))
	C = Fn11704(m, ac+895184, fJ, fK, fL, fM)
	a = m.M
	if C == 0 {
		j = cL
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	fN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = m.G9
	fQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[167])))
	if fO != fP {
		goto aE
	}
	fR = m.Env.PyDict_SetItem(m, b, cM, C)
	a = m.M
	cN = fR
aF:
	cO = 0
	if cN < cO {
		r = C
		s = cL
		p = e
		t = d
		u = b
		v = c
		w = cO
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto B
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	cR = 76
	ad = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[168])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[157])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[133])))
	fW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[169])))
	D = Fn11704(m, ad+895200, fT, fU, fV, fW)
	a = m.M
	if D == 0 {
		j = cR
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	fX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fZ = m.G9
	f0 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[170])))
	if fY != fZ {
		goto aG
	}
	f1 = m.Env.PyDict_SetItem(m, b, cS, D)
	a = m.M
	cT = f1
aH:
	cU = 0
	if cT < cU {
		r = D
		s = cR
		p = e
		t = d
		u = b
		v = c
		w = cU
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cX = 79
	ae = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[171])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[157])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[133])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[172])))
	E = Fn11704(m, ae+895216, f3, f4, f5, f6)
	a = m.M
	if E == 0 {
		j = cX
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	f7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f9 = m.G9
	ga = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[173])))
	if f8 != f9 {
		goto aI
	}
	gb = m.Env.PyDict_SetItem(m, b, cY, E)
	a = m.M
	cZ = gb
aJ:
	c0 = 0
	if cZ < c0 {
		r = E
		s = cX
		p = e
		t = d
		u = b
		v = c
		w = c0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	c3 = 82
	af = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[174])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[157])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[133])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	x = Fn11704(m, af+895232, gd, ge, gf, gg)
	a = m.M
	if x == 0 {
		j = c3
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	gi = m.Env.PyList_Append(m, e, x)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gk = m.G9
	gl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[176])))
	if gj != gk {
		goto aK
	}
	gm = m.Env.PyDict_SetItem(m, b, c4, x)
	a = m.M
	c5 = gm
aL:
	c6 = 0
	if c5 < c6 {
		r = x
		s = c3
		p = e
		t = d
		u = b
		v = c
		w = c6
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	c9 = 85
	ag = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[177])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	gr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[133])))
	gs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[178])))
	F = Fn11704(m, ag+895248, gp, gq, gr, gs)
	a = m.M
	if F == 0 {
		j = c9
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gv = m.G9
	gw = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[179])))
	if gu != gv {
		goto aM
	}
	gx = m.Env.PyDict_SetItem(m, b, da, F)
	a = m.M
	db = gx
aN:
	dc = 0
	if db < dc {
		r = F
		s = c9
		p = e
		t = d
		u = b
		v = c
		w = dc
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto F
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	aK = 90
	be = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[153])))
	V = Fn11705(m, gA)
	a = m.M
	if V == be {
		ak = be
		al = aK
		am = e
		an = d
		ao = b
		ap = c
		goto g
	}
	ah = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[180])))
	gC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
	gD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[133])))
	gE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[181])))
	K = Fn11704(m, ah+895264, gB, gC, gD, gE)
	a = m.M
	if K == 0 {
		r = be
		s = aK
		p = e
		t = d
		u = b
		v = c
		w = V
		goto c
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	gG = m.Env.PyList_Append(m, e, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	L = Fn11706(m, V, h+52, -2147483647)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		goto G
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto H
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	if L == 0 {
		j = aK
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = m.G9
	gJ = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[182])))
	if gH != gI {
		goto aO
	}
	gK = m.Env.PyDict_SetItem(m, b, dj, L)
	a = m.M
	dk = gK
aP:
	dl = 0
	if dk < dl {
		r = L
		s = aK
		p = e
		t = d
		u = b
		v = c
		w = dl
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	do = 94
	ai = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[183])))
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[157])))
	gO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	gP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[184])))
	G = Fn11704(m, ai+895280, gM, gN, gO, gP)
	a = m.M
	if G == 0 {
		j = do
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G9
	gT = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[185])))
	if gR != gS {
		goto aQ
	}
	gU = m.Env.PyDict_SetItem(m, b, dp, G)
	a = m.M
	dq = gU
aR:
	dr = 0
	if dq < dr {
		r = G
		s = do
		p = e
		t = d
		u = b
		v = c
		w = dr
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	du = 97
	aj = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[186])))
	gX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157])))
	gY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[133])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[187])))
	y = Fn11704(m, aj+895296, gW, gX, gY, gZ)
	a = m.M
	if y == 0 {
		j = du
		k = e
		l = d
		n = b
		o = c
		goto b
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	g1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bf
	dv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dv + 1
aS:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g3 = m.G9
	g4 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[189])))
	if g2 != g3 {
		goto aT
	}
	g5 = m.Env.PyDict_SetItem(m, b, dw, y)
	a = m.M
	dx = g5
aU:
	dy = 0
	if dx < dy {
		r = y
		s = du
		p = e
		t = d
		u = b
		v = c
		w = dy
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[156])))
	H = Fn11707(m, d, g8, c, b)
	a = m.M
	if H != 0 {
		goto aV
	}
	j = 7
	k = e
	l = d
	n = b
	o = c
	goto b
aA:
	fy = m.Env.PyObject_SetItem(m, b, cA, A)
	a = m.M
	cB = fy
	goto aB
aC:
	fI = m.Env.PyObject_SetItem(m, b, cG, B)
	a = m.M
	cH = fI
	goto aD
aE:
	fS = m.Env.PyObject_SetItem(m, b, cM, C)
	a = m.M
	cN = fS
	goto aF
aG:
	f2 = m.Env.PyObject_SetItem(m, b, cS, D)
	a = m.M
	cT = f2
	goto aH
aI:
	gc = m.Env.PyObject_SetItem(m, b, cY, E)
	a = m.M
	cZ = gc
	goto aJ
aK:
	gn = m.Env.PyObject_SetItem(m, b, c4, x)
	a = m.M
	c5 = gn
	goto aL
aM:
	gy = m.Env.PyObject_SetItem(m, b, da, F)
	a = m.M
	db = gy
	goto aN
aO:
	gL = m.Env.PyObject_SetItem(m, b, dj, L)
	a = m.M
	dk = gL
	goto aP
aQ:
	gV = m.Env.PyObject_SetItem(m, b, dp, G)
	a = m.M
	dq = gV
	goto aR
aT:
	g6 = m.Env.PyObject_SetItem(m, b, dw, y)
	a = m.M
	dx = g6
	goto aU
aV:
	g9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	Fn11708(m, e, H)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto L
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	dD = 0
	dE = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[133])))
	hb = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[156])))
	hc = m.Env.PyDict_SetItem(m, ha, hb, H)
	a = m.M
	if !(dD <= hc) {
		aq = H
		ar = 7
		as = d
		at = b
		au = c
		av = dD
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto P
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto d
	}
	dN = 0
	dO = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[133])))
	he = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[190])))
	hf = m.Env.PyDict_SetItem(m, hd, he, W)
	a = m.M
	if !(dN <= hf) {
		dP = 0
		aL = dP
		aM = 1
		aN = dP
		aO = W
		aP = dN
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dQ {
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dR
	if dR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
U:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn != 0 {
		goto e
	}
	ho = m.G1
	hp = m.G3
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+7201)
	a = m.M
	goto e
W:
	ef = 0
	goto X
}
func Fn12106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aC, cl, S, aD, ad, aE, ae, aF, cm, cn, af, aG, ag, aH int32
	var T, co, cp, cq, cr, cs, aI, ah, ai, aJ, ct, aK, aL, aj, o, p int32
	var cu, cv, cw, cx, aM, aN, j, h, cy, ak, cz, C, aO, aP, cA, cB int32
	var cC, aQ, g, cD, aR, cE, aS, cF, cG, q, al, cH, cI, am, an, aT int32
	var aU, aV, aW, D, aX, r, aY, s, aZ, a0, a1, a2, a3, a4, cJ, a5 int32
	var cK, a6, cL, cM, l, t, d, a7, a8, a9, ba, i, U, cN, cO, c int32
	var ao, bb, cP, cQ, bc, ap, cR, bd, be, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, bf, bg, bh, c0, e, bi, bj, bk, bl, c1, bm, c2, bn, c3, c4 int32
	var n, c5, c6, V, bo, bp, bq, br, c7, c8, bs, E, bt, bu, c9, aq int32
	var bv, da, db, F, dc, bw, dd, de, df, dg, u, dh, di, G, bx, by int32
	var ar, bz, bA, bB, bC, bD, bE, W, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, v, w, x, y, z, A, B, bQ, as, bR, X, at, au int32
	var bS, bT, bU, f, av, H, aw, ax, ay, az, aA, aB, bV, bW, I, J int32
	var K, L, N, O, P, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, k, Y, b9, ca, Z, cb, cc, Q, aa, dj, dk, dl, ab, cd, ce int32
	var ac, cf, cg, ch, R int32
	var dm, dn, do, ci, cj int64
	var dp float64
	_, _ = cq, dl
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto s
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 9517
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29282
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, T+106922, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ch = m.G1
	Fn11831(m, ch+9492, 436, ch+1278)
	a = m.M
	R = 0
f:
	m.G0 = b + 80
	return R
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 9517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 29282
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+106922, b+32)
	a = m.M
	goto d
O:
	Q = o + 2
	goto c
P:
	Q = o + 3
	goto c
g:
	aN = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[193])))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[194])))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ak, cz)
	a = m.M
	if C == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		g = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	g = C
u:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[195])))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto R
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	q = cF
S:
	if q != 0 {
		goto T
	}
	al = 0
	as = al
	bR = 450
	X = g
	at = al
	au = al
U:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	bU = m.G1
	Fn11831(m, bU+9492, bR, bU+1278)
	a = m.M
	f = 0
	if at == f {
		I = as
		J = f
		K = f
		L = f
		N = f
		O = au
		P = f
		goto V
	}
	av = as
	H = at
	aw = f
	ax = au
	ay = f
	az = f
	aA = f
	aB = f
w:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = av
	J = aB
	K = az
	L = aw
	N = aA
	O = ax
	P = ay
V:
	if I == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if P == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if J == 0 {
		k = K
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		k = K
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		k = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = K
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		R = k
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		R = k
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		R = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	R = k
	goto f
y:
	aI = (2 - l2) & 3
	if aI == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 56 + l2<<2
	aJ = aI
X:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		Q = ah
		goto c
	}
	aK = ah + 1
	aL = aJ + -1
	if aL != 0 {
		ah = aK
		ai = ai + 4
		aJ = aL
		goto X
	}
	aj = aK
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = aj
	p = b + 56 + aj<<2
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if cu == 0 {
		Q = o
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cv != 0 {
		goto Z
	}
	Q = o + 1
	goto c
L:
	cr = m.G1
	cs = Fn12017(m, l3, aD, b+64, b+56, l2, S, cr+9517)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cm = m.G1
	cn = Fn12017(m, l3, aD, b+64, b+56, l2, S, cm+9517)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto t
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cw == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cx == 0 {
		goto P
	}
	aM = o + 4
	if aM != 2 {
		o = aM
		p = p + 16
		goto Y
	}
	goto g
a:
	bQ = m.G1
	Fn11831(m, bQ+9492, w, bQ+1278)
	a = m.M
	av = v
	H = s
	aw = x
	ax = y
	ay = z
	az = 0
	aA = A
	aB = B
	goto w
z:
	bP = 0
	av = d
	H = s
	aw = bL
	ax = bM
	ay = bP
	az = bN
	aA = bP
	aB = bO
	goto w
A:
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	bJ = m.G1
	Fn11831(m, bJ+9492, bE, bJ+1278)
	a = m.M
	bK = 0
	bL = bF
	bM = bG
	bN = bK
	bO = bK
	goto z
b:
	if e != 0 {
		goto ae
	}
	as = d
	bR = 453
	X = c
	at = s
	au = i
	goto U
af:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		goto ag
	}
	bh = bg
ah:
	c0 = m.Env.PyLong_FromLong(m, bh+-1)
	a = m.M
	e = c0
	goto b
q:
	bf = m.G1
	Fn11831(m, bf+9492, 449, bf+1278)
	a = m.M
	k = 0
	goto h
Q:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ai
	}
	cA = m.G20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aQ = Fn11838(m, ak)
	a = m.M
	if aQ == 0 {
		goto q
	}
	g = aQ
	goto u
R:
	cG = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	q = cG
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G32
	if cH == cI {
		goto aj
	}
	D = g
	aX = b + 68
	r = 0
	aY = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn11824(m, D, aX, aY)
	a = m.M
	if r == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if s == 0 {
		goto q
	}
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[195])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto al
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	l = cL
am:
	if l != 0 {
		goto an
	}
	t = 0
	v = t
	w = 451
	x = t
	y = t
	z = t
	A = t
	B = t
	goto a
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	D = am
	aX = b + 64
	r = an
	aY = 3
	goto ak
al:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	l = cM
	goto am
an:
	d = Fn12064(m, l, s)
	a = m.M
	if d == 0 {
		a7 = 0
		bE = 451
		W = l
		bF = a7
		bG = a7
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = 0
	i = m.Env.PyNumber_Rshift(m, j, s)
	a = m.M
	if i == 0 {
		U = 0
		v = d
		w = 452
		x = U
		y = U
		z = ba
		A = U
		B = U
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[196])))
	c = m.Env.PyNumber_Lshift(m, cO, d)
	a = m.M
	if c == 0 {
		ao = 0
		v = d
		w = 453
		x = ao
		y = i
		z = ba
		A = ao
		B = ao
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G27
	cQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[196])))
	if bb != cP {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&1 == 0 {
		goto ar
	}
	cR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = cR
	goto b
aq:
	cX = m.G25
	if bb != cX {
		goto as
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(dp, float64(-1)))
	a = m.M
	e = cY
	goto b
ar:
	bd = ap & 2
	be = int32(uint32(ap) >> 3)
	if be == 1 {
		goto af
	}
	if be != 2 {
		goto at
	}
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ci = dn<<30 | do
	if bd != 0 {
		goto au
	}
	cj = ci
av:
	cS = m.Env.PyLong_FromLongLong(m, cj+-1)
	a = m.M
	e = cS
	goto b
at:
	cT = m.G27
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	e = cW
	goto b
au:
	cj = 0 - ci
	goto av
as:
	cZ = m.Env.PyNumber_Subtract(m, c, bc)
	a = m.M
	e = cZ
	goto b
ag:
	bh = 0 - bg
	goto ah
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = 0
	bl = Fn12038(m, i, e)
	a = m.M
	if bk <= bl {
		goto aw
	}
	bC = 454
ax:
	bD = 0
	v = d
	w = bC
	x = e
	y = i
	z = bk
	A = bD
	B = bD
	goto a
aw:
	if bl == 0 {
		goto ay
	}
	c1 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[195])))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn == 0 {
		goto az
	}
	c3 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = c3
aA:
	if n != 0 {
		goto aB
	}
	bC = 455
	goto ax
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aC:
	bL = e
	bM = i
	bN = d
	bO = 0
	goto z
az:
	c4 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = c4
	goto aA
aB:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[197])))
	V = Fn12107(m, n, c6, 8)
	a = m.M
	if V == 0 {
		bE = 455
		W = n
		bF = e
		bG = i
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	br = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	E = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483645), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if E == 0 {
		v = d
		w = 456
		x = e
		y = i
		z = V
		A = bs
		B = 0
		goto a
	}
	c9 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[200])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		F = aq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[200])))
	F = db
aE:
	dc = m.G5
	if F == dc {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	de = m.G33
	if bw == de {
		goto J
	}
	if dd&268435456 == 0 {
		goto J
	}
aF:
	df = m.Env.PyNumber_Remainder(m, F, E)
	a = m.M
	u = df
aG:
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	dh = m.G34
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	G = Fn11824(m, di, b+68, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if G == 0 {
		goto i
	}
	ar = 0
	Fn11865(m, G, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	v = d
	w = 458
	x = e
	y = i
	z = V
	A = E
	B = F
	goto a
J:
	dg = m.Env.PyUnicode_Format(m, F, E)
	a = m.M
	u = dg
	goto aG
}
