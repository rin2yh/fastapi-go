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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 20774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 106951
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aM+106331, b)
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
	Fn277(m, cf+20770, 659, cf+2009)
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
	Fn277(m, eY+20770, F, eY+2009)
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
	Fn277(m, eW+20770, a2, eW+2009)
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
	Fn277(m, c0+20770, 670, c0+2009)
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
	fl = Fn411(m, l3, l1+l2<<2, b+80, bb, b+64, l2, a9, fk+20774, bb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 20774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 106951
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, aI+106331, b+32)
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
	Fn277(m, dN+20770, 678, dN+2009)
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
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, eQ, c, eR, bh, bi, bX, bj, eS, eT, G, aG, eU, eV, eW, aH int32
	var bY, t, eX, bZ, eY, eZ, bk, b0, e0, e1, aI, b1, bl, e2, e3, o int32
	var b2, b3, e4, aJ, e5, e6, e7, b4, b5, b6, e8, e9, b7, b8, b9, fa int32
	var aK, fb, ca, fc, cb, cc, cd, fd, bm, aL, aM, aN, ce, aO, h, ae int32
	var fe, cf, e, b, i, q, n, ff, fg, cg, fh, bn, ch, bo, ci, bp int32
	var cj, bq, ck, cl, fi, fj, fk, cm, cn, fl, fm, fn, fo, co, cp, cq int32
	var fp, fq, W, br, cr, cs, ct, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var bs, cu, fA, fB, cv, cw, fC, X, k, cx, fD, bt, fE, af, cy, cz int32
	var fF, fG, fH, cA, H, bu, cB, cC, bv, Y, cD, cE, cF, cG, cH, cI int32
	var cJ, fI, bw, aP, cK, l, cL, fJ, fK, Z, bx, cM, cN, cO, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, cP, cQ, fT, aa, cR, ag, cS, cT, ah, aQ int32
	var aR, cU, cV, cW, cX, cY, j, aS, cZ, c0, c1, aT, c2, fU, c3, c4 int32
	var ai, fV, fW, c5, c6, c7, c8, I, c9, fX, aj, fY, fZ, f0, f1, f2 int32
	var p, da, db, f3, f4, dc, f5, f6, f7, ak, dd, de, df, dg, dh, di int32
	var f8, f9, dj, ab, dk, dl, J, dm, dn, do, dp, dq, aU, dr, ga, ds int32
	var dt, K, gb, gc, du, dv, dw, dx, L, dy, gd, al, ge, gf, gg, gh int32
	var gi, am, dz, dA, dB, gj, gk, d, dC, dD, an, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, by, bz, bA, dN, dO, dP, bB, dQ, g, ao, gl, dR int32
	var gm, gn, gp, gq, dS, gr, ap, bC, dT, bD, dU, dV, dW, dX, aq, dY int32
	var dZ, bE, bF, bG, gs, gt, bH, d0, gu, bI, gv, d1, r, gw, gx, gy int32
	var gz, gA, aV, d2, d3, gB, gC, gD, d4, gE, gF, d5, gG, aW, bJ, aX int32
	var gH, gI, bK, d6, gJ, aY, d7, gK, aZ, bL, a0, gL, d8, gM, bM, gN int32
	var a1, d9, gO, ea, gP, a2, bN, a3, eb, gQ, ec, gR, bO, gS, a4, ed int32
	var gT, a5, bP, a6, ee, gU, gV, bQ, gW, a7, ef, s, gX, gY, gZ, g0 int32
	var g1, a8, eg, eh, u, g2, g3, ar, ei, ej, as, g4, f, ek, el, bR int32
	var g5, bS, v, em, en, eo, at, ep, eq, bT, bU, N, O, P, Q, w int32
	var R, S, T, U, er, es, x, y, z, A, B, C, D, E, V, et int32
	var eu, ev, ew, au, av, F, aw, ax, ay, az, ex, ey, ez, a9, ba, bb int32
	var bc, bd, be, eA, aA, ac, bf, aB, aC, aD, eB, eC, eD, eE, eF, eG int32
	var eH, eI, bg, eJ, eK, aE, aF int32
	var g6, g7, g8, eL, eM, g9, ha, eN, eO, eP, bV int64
	var hb, hc, hd, he, ad float64
	_, _, _, _, _ = eW, e7, fV, f9, gb
	bW = 0
	eQ = m.G0
	c = eQ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bW
	eR = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g6
	if l3 == bW {
		goto I
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto d
	}
	if bh == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 56135
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ + 106951
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aJ+106331, c)
	a = m.M
d:
	ez = m.G1
	Fn277(m, ez+56131, 891, ez+2009)
	a = m.M
	aE = 0
	aF = c
k:
	m.G0 = aF + 64
	return aE
K:
	eB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
L:
	if aB == 0 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eD {
		goto r
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eE
	if eE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if aD == 0 {
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if bg == 0 {
		aE = aA
		aF = ac
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eJ {
		aE = aA
		aF = ac
		goto k
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eK
	if eK != 0 {
		aE = aA
		aF = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aE = aA
	aF = ac
	goto k
l:
	eA = m.G1
	Fn277(m, eA+56131, bd, eA+2009)
	a = m.M
	aA = 0
	ac = a9
	bf = ba
	aB = bb
	aC = bc
	aD = be
	goto K
aw:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e8 = m.G11
	if b6 == e8 {
		goto ax
	}
	e9 = m.G13
	if b6 != e9 {
		goto ay
	}
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b7 <= 1073741823 {
		goto az
	}
	aO = 0
	h = o
	ae = 0
u:
	fe = m.G14
	cf = 0
	e = fe
	b = aI
	i = cf
	q = aO
	n = cf
v:
	if ae != 0 {
		goto aA
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fg = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ff != fg {
		goto aB
	}
	if cg <= q {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fh+q<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ch < 1073741824 {
		bp = bn
		cj = ch
		goto M
	}
	bq = bn
N:
	j = bq
	aS = q + 1
aC:
	if n == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	c1 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[20])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[21])))
	if c2 < 1 {
		goto O
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if fU != 16 {
		goto O
	}
	c3 = m.G1
	c4 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[21]))) = c4
	ai = *(*int32)(unsafe.Add(a, uint32(c3+905140+c4<<2)+3124))
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(ai))) = eP
	fV = m.Env.PyObject_Init(m, ai, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, ai)
	a = m.M
	I = ai
aD:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
aE:
	fX = m.G2
	aj = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[23])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	p = Fn467(m, fY, fX+31, fZ, I, f0, f1, f2)
	a = m.M
	if p == 0 {
		ak = I
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+60)))
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(f4)
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dc
	if f3 == dc {
		goto aF
	}
	f5 = m.G1
	f6 = m.G34
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+57901)
	a = m.M
	N = j
	O = b
	P = 0
	Q = c
	w = p
	R = e
	S = i
	T = 900
	U = h
f:
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	if U == 0 {
		au = N
		av = O
		F = P
		aw = Q
		ax = R
		ay = S
		az = T
		goto n
	}
	x = N
	y = O
	z = P
	A = Q
	B = R
	C = 0
	D = S
	E = T
	V = U
o:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	if C == 0 {
		au = x
		av = y
		F = z
		aw = A
		ax = B
		ay = D
		az = E
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		au = x
		av = y
		F = z
		aw = A
		ax = B
		ay = D
		az = E
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		au = x
		av = y
		F = z
		aw = A
		ax = B
		ay = D
		az = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	au = x
	av = y
	F = z
	aw = A
	ax = B
	ay = D
	az = E
n:
	if F == 0 {
		goto y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	a9 = aw
	ba = ax
	bb = av
	bc = ay
	bd = az
	be = au
	goto l
aG:
	if G == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
z:
	eX = m.G14
	bZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bZ {
		goto aH
	}
	eY = m.G14
	*(*int32)(unsafe.Add(a, uint32(eY))) = bZ + 1
aH:
	eZ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[9])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b0 {
		aI = bk
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b0 + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[9])))
	aI = e1
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
aJ:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	o = m.Env.PyObject_VectorcallMethod(m, e3, c+56, int32(-2147483647), bl)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	e4 = m.G14
	if o != 0 {
		goto aw
	}
	a9 = c
	ba = e4
	bb = aI
	bc = bl
	bd = 899
	be = 0
	goto l
I:
	if l2 != 1 {
		goto av
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH
	t = aH
	goto z
J:
	bj = 0
	eS = m.G1
	eT = Fn411(m, l3, l1+l2<<2, c+56, bj, c+52, l2, bh, eS+56135, bj)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if eT < bj {
		goto aG
	}
	if l2 != 0 {
		t = G
		goto z
	}
	if G != 0 {
		t = G
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 56135
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG + 106951
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aG+106331, c+32)
	a = m.M
	goto d
au:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bi
	goto J
T:
	if 1073741823 < bm {
		aO = aL
		h = aM
		ae = aN
		goto u
	}
	ce = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		aO = aL
		h = aM
		ae = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aO = aL
	h = aM
	ae = aN
	goto u
ay:
	fa = m.G14
	aK = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aK != 0 {
		goto aM
	}
	cb = fa
	cc = 0
aN:
	cd = 0
	N = cd
	O = aI
	P = 0
	Q = c
	w = o
	R = cb
	S = cd
	T = 899
	U = cc
	goto f
az:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	b9 = 0
	bm = b8
	aL = b9
	aM = o
	aN = b9
	goto T
aO:
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = fd
	aL = -1
	aM = aK
	aN = ca
	goto T
aM:
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fb)+112))
	fc = m.G14
	if ca != 0 {
		goto aO
	}
	cb = fc
	cc = aK
	goto aN
aP:
	x = j
	y = b
	z = 0
	A = c
	B = J
	C = bT
	D = i
	E = bU
	V = h
	goto o
U:
	x = n
	y = b
	z = cV
	A = c
	B = e
	C = cW
	D = i
	E = cX
	V = cY
	goto o
p:
	cU = 0
	cV = cU
	cW = cU
	cX = aQ
	cY = aR
	goto U
m:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	fl = m.G26
	if e == fl {
		goto W
	}
	fm = m.G14
	if e == fm {
		goto W
	}
	fn = m.G5
	if e != fn {
		goto aQ
	}
W:
	fo = m.G26
	cp = base.B2i32(e == fo)
aR:
	if cp == 0 {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fp = m.G27
	fq = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[27])))
	if cq != fp {
		goto aT
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br&1 == 0 {
		goto aU
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		k = W
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cr + 1
	k = W
X:
	cx = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	bt = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[28])))
	fE = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bt, fE)
	a = m.M
	if af == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		H = af
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cy + 1
	H = af
Y:
	bu = m.Env.PyObject_Size(m, H)
	a = m.M
	if bu != -1 {
		goto aW
	}
	N = n
	O = b
	P = 0
	Q = c
	w = H
	R = e
	S = i
	T = 905
	U = k
	goto f
aA:
	ck = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ck != 0 {
		j = ck
		aS = q
		goto aC
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto m
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = Fn276(m, cl, fj)
	a = m.M
	if fk != 0 {
		goto aX
	}
	aQ = 899
	aR = h
	goto p
M:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cj + 1
	bq = bp
	goto N
aB:
	if cg <= q {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h+16+q<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ci {
		bq = bo
		goto N
	}
	bp = bo
	cj = ci
	goto M
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aQ:
	co = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= co {
		cp = co
		goto aR
	}
	a9 = c
	ba = e
	bb = b
	bc = i
	bd = 903
	be = n
	goto l
Z:
	aQ = 905
	aR = k
	goto p
g:
	aA = ah
	ac = c
	bf = e
	aB = b
	aC = i
	aD = n
	goto K
h:
	if X != 0 {
		k = X
		goto X
	}
	a9 = c
	ba = e
	bb = b
	bc = i
	bd = 905
	be = n
	goto l
aY:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cs != 0 {
		goto aZ
	}
	cw = cv
a0:
	fC = m.Env.PyLong_FromLong(m, cw+3)
	a = m.M
	X = fC
	goto h
aS:
	fz = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[9])))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		ah = bs
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[9])))
	ah = fB
	goto g
aT:
	fw = m.G25
	if cq != fw {
		goto a1
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(hb, float64(3)))
	a = m.M
	X = fx
	goto h
aU:
	cs = br & 2
	ct = int32(uint32(br) >> 3)
	if ct == 1 {
		goto aY
	}
	if ct != 2 {
		goto a2
	}
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eL = g7<<30 | g8
	if cs != 0 {
		goto a3
	}
	eM = eL
a4:
	fr = m.Env.PyLong_FromLongLong(m, eM+3)
	a = m.M
	X = fr
	goto h
a2:
	fs = m.G27
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, W, b)
	a = m.M
	X = fv
	goto h
a3:
	eM = 0 - eL
	goto a4
a1:
	fy = m.Env.PyNumber_Add(m, W, b)
	a = m.M
	X = fy
	goto h
aZ:
	cw = 0 - cv
	goto a0
aV:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto a5
	}
	fF = m.G20
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cz, fG)
	a = m.M
	if fH == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cA = Fn278(m, bt)
	a = m.M
	if cA == 0 {
		goto Z
	}
	H = cA
	goto Y
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	bv = 905
	Y = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if Y == 0 {
		aQ = bv
		aR = k
		goto p
	}
	cD = 0
	cE = Fn469(m, k, Y)
	a = m.M
	if cE < cD {
		cV = cD
		cW = Y
		cX = bv
		cY = k
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if cE == 0 {
		goto a6
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if cH <= 1073741823 {
		goto a7
	}
	l = k
A:
	cL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fJ = m.G27
	fK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[29])))
	if cL != fJ {
		goto a8
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bx&1 == 0 {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cM {
		ag = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM + 1
	ag = Z
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		ah = ag
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		ah = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ah = ag
	goto g
ad:
	if 1073741823 < bw {
		l = aP
		goto A
	}
	cK = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		l = aP
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = aP
	goto A
a6:
	cJ = m.Env.PyLong_FromSsize_t(m, bu)
	a = m.M
	if cJ == 0 {
		aQ = bv
		aR = k
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = fI
	aP = cJ
	goto ad
a7:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	bw = cI
	aP = k
	goto ad
i:
	if aa != 0 {
		ag = aa
		goto ac
	}
	cR = 0
	N = n
	O = b
	P = cR
	Q = c
	w = l
	R = e
	S = i
	T = 905
	U = cR
	goto f
ba:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cN != 0 {
		goto bb
	}
	cQ = cP
bc:
	fT = m.Env.PyLong_FromLong(m, cQ+1)
	a = m.M
	aa = fT
	goto i
a8:
	fQ = m.G25
	if cL != fQ {
		goto bd
	}
	hc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fR = m.Env.PyFloat_FromDouble(m, base.F64_add(hc, float64(1)))
	a = m.M
	aa = fR
	goto i
a9:
	cN = bx & 2
	cO = int32(uint32(bx) >> 3)
	if cO == 1 {
		goto ba
	}
	if cO != 2 {
		goto be
	}
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eN = g9<<30 | ha
	if cN != 0 {
		goto bf
	}
	eO = eN
bg:
	fL = m.Env.PyLong_FromLongLong(m, eO+1)
	a = m.M
	aa = fL
	goto i
be:
	fM = m.G27
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+48))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, Z, l)
	a = m.M
	aa = fP
	goto i
bf:
	eO = 0 - eN
	goto bg
bd:
	fS = m.Env.PyNumber_Add(m, Z, l)
	a = m.M
	aa = fS
	goto i
bb:
	cQ = 0 - cP
	goto bc
B:
	goto aP
bh:
	if i == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dP {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dP + 1
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		g = bB
		goto bj
	}
	dQ = bB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	g = dQ
bj:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = m.G25
	if ao != gl {
		goto bk
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = m.G25
	if dR != gm {
		goto bl
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	he = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(hd, he) != 0 {
		goto b
	}
	f = g
a:
	if 1073741823 < f {
		bR = d
		goto D
	}
	ek = f + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	bS = ek
	v = d
bm:
	if 1073741823 < bS {
		goto ae
	}
	em = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	en = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < en {
		goto af
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eo
	if eo != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
af:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
	if at == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ep {
		e = J
		b = v
		i = d
		q = aS
		n = j
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	if eq != 0 {
		e = J
		b = v
		i = d
		q = aS
		n = j
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = J
	b = v
	i = d
	q = aS
	n = j
	goto v
F:
	x = j
	y = b
	z = 0
	A = c
	B = by
	C = bz
	D = i
	E = bA
	V = h
	goto o
ag:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	by = dL
	bz = 0
	bA = dM
	goto F
aF:
	f8 = m.G5
	f9 = Fn299(m, p, f8, c+56)
	a = m.M
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(dj)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ab != 0 {
		goto bn
	}
	N = j
	O = b
	P = dj
	Q = c
	w = p
	R = e
	S = i
	T = 900
	U = h
	goto f
x:
	dd = 900
	de = m.G1
	Fn277(m, de+35725, dd, de+2009)
	a = m.M
	df = 0
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		by = e
		bz = df
		bA = dd
		goto F
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	di = 900
	if dh == 0 {
		dK = ak
		dL = e
		dM = di
		goto ag
	}
	by = e
	bz = df
	bA = di
	goto F
O:
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	c5 = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if c5 != 0 {
		I = c5
		goto aD
	}
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		ak = c6
		goto x
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	ak = c8
	goto x
bn:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto ah
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	J = Fn494(m, e, ab, 1)
	a = m.M
	if J == 0 {
		x = j
		y = b
		z = 0
		A = c
		B = e
		C = ab
		D = i
		E = 900
		V = h
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto ai
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	dq = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	if dr < 1 {
		goto ak
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if ga != 28 {
		goto ak
	}
	ds = m.G1
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[31]))) = dt
	K = *(*int32)(unsafe.Add(a, uint32(ds+905140+dt<<2)+3160))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(K))) = bV
	gb = m.Env.PyObject_Init(m, K, aU)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	L = K
bo:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dy + 1
bp:
	gd = m.G2
	al = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	gf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	gg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	gh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	gi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[26])))
	am = Fn467(m, ge, gd+32, gf, L, gg, gh, gi)
	a = m.M
	if am == 0 {
		an = L
		goto G
	}
	dz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dz {
		goto al
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dA
	if dA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dB
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = am
	d = Fn261(m, gk, c+60, -2147483647, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto am
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if d != 0 {
		goto bh
	}
	bT = 0
	bU = 901
	goto B
G:
	dE = 901
	dF = m.G1
	Fn277(m, dF+35725, dE, dF+2009)
	a = m.M
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		bT = dG
		bU = dE
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	dJ = 901
	if dI != 0 {
		bT = dG
		bU = dJ
		goto B
	}
	dK = an
	dL = J
	dM = dJ
	goto ag
ak:
	gc = *(*int32)(unsafe.Add(a, uint32(aU)+152))
	du = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, aU, 0)
	a = m.M
	if du != 0 {
		L = du
		goto bo
	}
	dv = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < dw {
		an = dv
		goto G
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw + 1
	an = dx
	goto G
D:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = g5
	v = bR
	goto bm
b:
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < el {
		bR = b
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = el + 1
	bR = b
	goto D
j:
	if as != 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	f = g4
	goto a
an:
	as = base.B2i32(0 < ej)
	goto j
H:
	if ar == 0 {
		f = g
		goto a
	}
	if ap&2 != 0 {
		goto bq
	}
	ei = ar
br:
	ej = ei
	goto an
q:
	N = j
	O = b
	P = d
	Q = c
	w = b
	R = J
	S = d
	T = 902
	U = h
	goto f
bs:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = g2 - g3
	goto H
c:
	if u < 0 {
		goto q
	}
	as = u
	goto j
e:
	s = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if s == 0 {
		goto q
	}
	gX = m.G26
	if s == gX {
		goto ao
	}
	gY = m.G14
	if s == gY {
		goto ao
	}
	gZ = m.G5
	if s != gZ {
		goto bt
	}
ao:
	g0 = m.G26
	a8 = base.B2i32(s == g0)
bu:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		u = a8
		goto c
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		u = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	u = a8
	goto c
bk:
	gq = m.G27
	if ao != gq {
		goto bv
	}
	if b == d {
		f = g
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gr = m.G27
	if dS != gr {
		goto bw
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != bC {
		goto bx
	}
	aq = int32(uint32(ap) >> 3)
by:
	if aq == 0 {
		f = g
		goto a
	}
	if aq == 1 {
		goto bs
	}
	dY = aq << 2
	dZ = 8
	bE = aq
	bF = b + dY + dZ
	bG = d + dY + dZ
bz:
	gs = *(*int32)(unsafe.Add(a, uint32(bF)))
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = gs - gt
	if uint32(bE) < 2 {
		ar = bH
		goto H
	}
	d0 = -4
	if bH == 0 {
		bE = bE + -1
		bF = bF + d0
		bG = bG + d0
		goto bz
	}
	ar = bH
	goto H
bl:
	gn = m.G27
	if dR != gn {
		goto e
	}
	gp = Fn474(m, b, d)
	a = m.M
	u = gp
	goto c
bv:
	gB = m.G33
	if ao != gB {
		goto bA
	}
	if b == d {
		f = g
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gD = m.G33
	if gC != gD {
		goto e
	}
	d4 = m.Env.PyUnicode_Compare(m, b, d)
	a = m.M
	if d4 != -1 {
		goto bB
	}
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto q
	}
bB:
	as = base.B2i32(0 < d4)
	goto j
bw:
	gu = m.G25
	if dS != gu {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bI) {
		goto bC
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_lt(ad, base.F64_convert_i32_s(gv*(1-bI&3))) != 0 {
		goto b
	}
	f = g
	goto a
bx:
	dT = 3
	bD = ap & dT
	dU = bC & dT
	if !(uint32(bD) <= uint32(dU)) {
		as = 0
		goto j
	}
	if !(uint32(dU) <= uint32(bD)) {
		as = 1
		goto j
	}
	dV = 3
	dW = int32(uint32(ap) >> (uint(dV) % 32))
	dX = (dW - int32(uint32(bC)>>(uint(dV)%32))) * (1 - bD)
	if dX != 0 {
		ej = dX
		goto an
	}
	aq = dW
	goto by
bC:
	if uint64(base.I64_reinterpret_f64(ad)<<1) < 18437736874454810624 {
		goto bD
	}
	if base.F64_lt(ad, float64(0)) != 0 {
		goto b
	}
	f = g
	goto a
bD:
	d1 = bI & 3
	if base.F64_ge(ad, float64(0)) == 0 {
		goto bE
	}
	if 1 < uint32(d1) {
		f = g
		goto a
	}
	if base.F64_lt(ad, float64(1.073741824e+09)) != 0 {
		goto b
	}
bF:
	r = m.Env.PyObject_RichCompare(m, b, d, int32(4))
	a = m.M
	if r == 0 {
		goto q
	}
	gw = m.G26
	if r == gw {
		goto ap
	}
	gx = m.G14
	if r == gx {
		goto ap
	}
	gy = m.G5
	if r != gy {
		goto bG
	}
ap:
	gz = m.G26
	aV = base.B2i32(r == gz)
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d2 {
		u = aV
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d3
	if d3 != 0 {
		u = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = aV
	goto c
bE:
	if d1 == 0 {
		goto b
	}
	if base.F64_gt(ad, float64(-1.073741824e+09)) != 0 {
		f = g
		goto a
	}
	goto bF
bG:
	gA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aV = gA
	goto bH
bA:
	gF = m.G42
	if ao != gF {
		goto bI
	}
	if b == d {
		f = g
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G42
	if d5 != gG {
		goto bJ
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW < bJ {
		goto bK
	}
	aX = bJ
bL:
	if aX != 0 {
		goto bM
	}
	if aW != 0 {
		goto b
	}
	f = g
	goto a
bI:
	gO = m.G38
	if ao != gO {
		goto e
	}
	if b == d {
		f = g
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G38
	if ea != gP {
		goto bN
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 < bN {
		goto bO
	}
	a3 = bN
bP:
	if a3 != 0 {
		goto bQ
	}
	if a2 != 0 {
		goto b
	}
	f = g
	goto a
bJ:
	gK = m.G38
	if d5 != gK {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ < bL {
		goto bR
	}
	a0 = bL
bS:
	if a0 != 0 {
		goto bT
	}
	if aZ != 0 {
		goto b
	}
	f = g
	goto a
bM:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bK = gH - gI
	if aX < 2 {
		aY = bK
		goto aq
	}
	if bK != 0 {
		aY = bK
		goto aq
	}
	d6 = 16
	gJ = m.Env.Memcmp(m, b+d6, d+d6, aX)
	a = m.M
	aY = gJ
aq:
	if aY != 0 {
		goto bU
	}
	d7 = aW - bJ
bV:
	if 0 < d7 {
		goto b
	}
	f = g
	goto a
bK:
	aX = aW
	goto bL
bU:
	d7 = aY
	goto bV
bT:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	bM = gL - gM
	if a0 < 2 {
		a1 = bM
		goto ar
	}
	if bM != 0 {
		a1 = bM
		goto ar
	}
	gN = m.Env.Memcmp(m, b+16, d8, a0)
	a = m.M
	a1 = gN
ar:
	if a1 != 0 {
		goto bW
	}
	d9 = aZ - bL
bX:
	if 0 < d9 {
		goto b
	}
	f = g
	goto a
bR:
	a0 = aZ
	goto bS
bW:
	d9 = a1
	goto bX
bN:
	gT = m.G42
	if ea != gT {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 < bP {
		goto bY
	}
	a6 = bP
bZ:
	if a6 != 0 {
		goto b0
	}
	if a5 != 0 {
		goto b
	}
	f = g
	goto a
bQ:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	bO = gQ - gR
	if a3 < 2 {
		a4 = bO
		goto as
	}
	if bO != 0 {
		a4 = bO
		goto as
	}
	gS = m.Env.Memcmp(m, eb, ec, a3)
	a = m.M
	a4 = gS
as:
	if a4 != 0 {
		goto b1
	}
	ed = a2 - bN
b2:
	if 0 < ed {
		goto b
	}
	f = g
	goto a
bO:
	a3 = a2
	goto bP
b1:
	ed = a4
	goto b2
b0:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bQ = gU - gV
	if a6 < 2 {
		a7 = bQ
		goto at
	}
	if bQ != 0 {
		a7 = bQ
		goto at
	}
	gW = m.Env.Memcmp(m, ee, d+16, a6)
	a = m.M
	a7 = gW
at:
	if a7 != 0 {
		goto b3
	}
	ef = a5 - bP
b4:
	if ef <= 0 {
		f = g
		goto a
	}
	goto b
bY:
	a6 = a5
	goto bZ
b3:
	ef = a7
	goto b4
bt:
	g1 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	a8 = g1
	goto bu
bq:
	ei = 0 - ar
	goto br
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
	ep = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	f6 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 75393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 29040
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aw+106331, b)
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
	Fn1332(m, em+75366, 358, em+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 75393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 29040
	f3 = m.G16
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aK+106331, b+32)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[37])))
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
	Fn1332(m, dZ+75366, e, dZ+2799)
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
	ew = Fn1408(m, l3, bj, b+64, aZ, b+96, l2, av, ev+75393, aZ)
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
	er = Fn1408(m, l3, bj, b+64, aU, b+96, l2, av, eq+75393, aU)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[38])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[39])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[40])))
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
	Fn1332(m, bD+75366, 359, bD+2799)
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
	dB = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[41])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[39])))
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[43])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39])))
	be = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[45])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	a8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[42])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[43])))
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
	E = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[46])))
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
	F = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[47])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[48])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c6 {
		G = bh
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c6 + 1
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[48])))
	G = fC
bF:
	fD = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[49])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[41])))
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
	db = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[49])))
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
	I = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[50])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[51])))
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
	hr = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 91862
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 29040
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aQ+106331, b+64)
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
	Fn2591(m, fy+91840, 433, fy+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx + 91862
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx + 29040
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bx+106331, b+96)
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
	cM = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[54])))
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
	Fn2591(m, fb+91840, aj, fb+2886)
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
	fI = Fn2694(m, l3, cC, b+128, bI, b+144, l2, aP, fH+91862, bI)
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
	fD = Fn2694(m, l3, cC, b+128, bE, b+144, l2, aP, fC+91862, bE)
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
	ek = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[55])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[56])))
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
	e0 = 29040
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ + e0
	hl = m.G34
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, eZ+55460, b+48)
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
	X = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[57])))
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[58])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[59])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[60])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		ao = bQ
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[60])))
	ao = f3
a5:
	f4 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[55])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[59])))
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
	V = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[61])))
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
	gp = m.Env.PyErr_Format(m, gn, gl+106415, b+16)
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
	dC = 29040
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dB + dC
	gq = m.G34
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, dB+55460, b+32)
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
	dC = 106951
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
	em = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[54])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[62])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[63])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = eN + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = he
		hf = m.G16
		hg = *(*int32)(unsafe.Add(a, uint32(hf)))
		hh = m.Env.PyErr_Format(m, hg, eN+28805, b)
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
	e0 = 106951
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
func Fn8122(m *base.Module, l0 int32) int32 {
	a := m.M
	var cm, e, cn, aG, co, cp, cq, aH, aI, K, L, aJ, aK, aL, aM, aN int32
	var aO, aa, cr, cs, ct, cu, ab, aP, ac, aQ, cv, aR, ad, cw, ae, cx int32
	var aS, af, aT, aU, ag, aV, aW, ah, N, ai, aj, aX, cy, aY, aZ, O int32
	var cz, P, cA, a0, g, h, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ak int32
	var dg, dh, di, dj, al, dk, dl, a1, dm, dn, a2, do, dp, p, a3, dq int32
	var a4, z, dr, ds, dt, a5, a6, a7, a8, a9, du, ba, dv, q, bb, dw int32
	var bc, A, dx, dy, dz, bd, be, bf, bg, bh, dA, dB, r, bi, dC, bj int32
	var B, dD, dE, dF, bk, bl, bm, bn, C, bo, bp, dG, dH, dI, bq, br int32
	var s, am, an, k, t, l, bs, bt, Q, bu, bv, bw, c, b, dJ, dK int32
	var dL, dM, dN, F, G, dO, R, bx, dP, S, ao, H, ap, aq, ar, dQ int32
	var dR, dS, dT, dU, by, bz, as, bA, dV, T, bB, j, at, u, bC, i int32
	var bD, bE, au, bF, bG, bH, bI, bJ, bK, dW, dX, bL, bM, bN, D, d int32
	var E, U, bO, bP, bQ, bR, bS, bT, dY, v, V, bU, bV, dZ, n, bW int32
	var d0, W, av, I, aw, ax, ay, d1, bX, bY, J, az, d2, aA, bZ, b0 int32
	var b1, w, d3, d4, b2, aB, aC, d5, o, X, aD, Y, b3, b4, aE, x int32
	var b5, b6, b7, b8, b9, d6, d7, ca, d8, cb, cc, f, d9, ea, cd, y int32
	var eb, ce, cf, cg, ch, ci, ec, Z, ed, cj, ck, ee, ef, cl, aF int32
	var eg, eh, ei, ej, ek int64
	_, _, _ = cv, dX, eb
	cm = m.G0
	e = cm - 240
	m.G0 = e
	cn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[64])))
	if aG == 0 {
		goto D
	}
	if aG != l0 {
		goto E
	}
	aF = 0
o:
	m.G0 = e + 240
	return aF
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
F:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[64]))) = l0
	K = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[65]))) = K
	L = 0
	if K == L {
		s = L
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
G:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66]))) = aL
	if aL == 0 {
		s = L
		goto e
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[67]))) = aN
	if aN == 0 {
		s = L
		goto e
	}
	aO = 0
	aa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[64])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[66])))
	ct = m.Env.PyObject_SetAttrString(m, cr, aa+88099, cs)
	a = m.M
	if ct < aO {
		s = aO
		goto e
	}
	cu = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ab&-65536 == 51314688 {
		goto H
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(e+aP))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ab)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 17935
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac + 57703
	aQ = e + 32
	cv = m.Env.PyOS_snprintf(m, aQ, int32(200), ac+79118, e)
	a = m.M
	aR = 1
	ad = 0
	cw = m.Env.PyErr_WarnEx(m, ad, aQ, aR)
	a = m.M
	if cw < ad {
		c = ad
		b = aR
		goto a
	}
H:
	ae = 0
	cx = m.G1
	aS = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[68]))) = aS
	if aS == ae {
		s = ae
		goto e
	}
	af = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+106951, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[69]))) = aU
	if aU == af {
		s = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+106951, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[70]))) = aW
	if aW == ag {
		c = ag
		b = 1
		goto a
	}
	ah = 0
	N = ah
	ai = ah
	aj = ah
I:
	aX = m.G1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aX+449488+N))))
	aY = cy & 31
	aZ = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aX+449552+ai, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	if O == aZ {
		P = O
		goto p
	}
	if uint32(aj) < 2 {
		P = O
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = cz
p:
	if P == 0 {
		goto J
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA+977060+N+24))) = P
	a0 = aj + 1
	if a0 != 13 {
		N = N + 4
		ai = ai + aY
		aj = a0
		goto I
	}
	g = 0
	h = 1
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[71])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = g
		b = h
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[72])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = g
		b = h
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[73])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = g
		b = h
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[74])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = g
		b = h
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[75])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = g
		b = h
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[76])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = g
		b = h
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[77])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = g
		b = h
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[78])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = g
		b = h
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = h
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[80])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = h
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = h
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[82])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = h
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[83])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = h
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[84])))
	if df == 0 {
		goto K
	}
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	dh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[78])))
	di = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[76])))
	dj = m.Env.PyObject_SetAttr(m, dg, dh, di)
	a = m.M
	if dj < 0 {
		goto f
	}
K:
	al = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if al == 0 {
		goto f
	}
	dk = m.G1
	dl = m.Env.PyDict_GetItemString(m, al, dk+17935)
	a = m.M
	if dl != 0 {
		goto L
	}
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[64])))
	dn = m.Env.PyDict_SetItemString(m, al, a1+17935, dm)
	a = m.M
	if dn < 0 {
		goto f
	}
L:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[83])))
	p = Fn8123(m, dp, e+32)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = 1
	dq = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[73])))
	z = Fn8124(m, p, a4)
	a = m.M
	if z == 0 {
		am = a3
		an = p
		goto i
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[65])))
	dt = m.Env.PyDict_SetItem(m, ds, a4, z)
	a = m.M
	if dt < 0 {
		k = a3
		t = p
		l = z
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	a9 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = du
	ba = 1
	dv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[83])))
	q = Fn8123(m, dv, e+32)
	a = m.M
	if q != 0 {
		goto M
	}
	c = ba
	b = 2
a:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[64])))
	if dK == 0 {
		goto N
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[65])))
	if c^1|base.B2i32(dM == 0) != 0 {
		goto c
	}
	dN = m.G1
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[85])))
	if G == 0 {
		goto h
	}
	dO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[86])))
	if R < 1 {
		goto s
	}
	bx = R + -1
	dP = *(*int32)(unsafe.Add(a, uint32(G+bx<<3)+4))
	if dP < b {
		goto h
	}
	if R == 1 {
		goto s
	}
	S = 0
	ao = bx
O:
	H = int32(uint32(ao-S)>>1) + S
	ap = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+4))
	if b < ap {
		aq = S
		ar = H
		goto P
	}
	if b <= ap {
		as = H
		goto Q
	}
	aq = H + 1
	ar = ao
P:
	if aq < ar {
		S = aq
		ao = ar
		goto O
	}
	by = H
	bz = ap
R:
	as = by + base.B2i32(bz < b)
Q:
	if R <= as {
		goto h
	}
	bA = G + as<<3
	dV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dV != b {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		f = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
	f = T
b:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[65])))
	cd = 0
	y = m.Env.PyFrame_New(m, F, f, ea, cd)
	a = m.M
	if y == cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = b
	eb = m.Env.PyTraceBack_Here(m, y)
	a = m.M
S:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if y == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto c
	}
	ci = y
T:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c:
	ec = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[64])))
	if Z == 0 {
		goto d
	}
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[64]))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
d:
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[64])))
	if ef != 0 {
		goto U
	}
	cl = -1
V:
	aF = cl
	goto o
E:
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+100663)
	a = m.M
	aF = -1
	goto o
f:
	bw = 1
	c = bw
	b = bw
	goto a
g:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	Q = 1
	if l == 0 {
		c = Q
		b = k
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		c = Q
		b = k
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		c = Q
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = Q
	b = k
	goto a
i:
	k = am
	t = an
	l = 0
	goto g
e:
	c = s
	b = 1
	goto a
J:
	s = 0
	goto e
M:
	bb = 2
	dw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[74])))
	A = Fn8124(m, q, bc)
	a = m.M
	if A == 0 {
		am = bb
		an = q
		goto i
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[65])))
	dz = m.Env.PyDict_SetItem(m, dy, bc, A)
	a = m.M
	if dz < 0 {
		k = bb
		t = q
		l = A
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bh = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[83])))
	r = Fn8123(m, dB, e+32)
	a = m.M
	if r == 0 {
		c = ba
		b = 3
		goto a
	}
	bi = 3
	dC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[75])))
	B = Fn8124(m, r, bj)
	a = m.M
	if B == 0 {
		am = bi
		an = r
		goto i
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[65])))
	dF = m.Env.PyDict_SetItem(m, dE, bj, B)
	a = m.M
	if dF < 0 {
		k = bi
		t = r
		l = B
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto f
	}
	bo = 0
	bp = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[65])))
	dH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[80])))
	dI = m.Env.PyDict_SetItem(m, dG, dH, C)
	a = m.M
	if !(bo <= dI) {
		k = 1
		t = C
		l = bo
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(F)+88))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = at
	if j == at {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bC + 1
X:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
z:
	bE = m.G1
	au = m.Env.PyCode_NewEmpty(m, bE+1249, bE+17930, b)
	a = m.M
	if au != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK == 0 {
		ci = i
		goto T
	}
	goto c
s:
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = 0
	bz = dU
	goto R
N:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto d
	}
	dR = m.G1
	dS = m.G3
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+17930)
	a = m.M
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = j
	if U == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	if E == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	dY = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[85])))
	if v != 0 {
		goto Z
	}
	V = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if V == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85]))) = V
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[86]))) = 274877906945
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
	f = d
	goto b
W:
	bL = 0
	bM = m.G1
	bN = m.Env.PyCode_NewEmpty(m, bM+1249, bM+17930, b)
	a = m.M
	if bN == bL {
		goto c
	}
	D = bL
	d = bN
	E = at
	goto j
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dW == i {
		D = i
		d = au
		E = u
		goto j
	}
	dX = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	D = i
	d = au
	E = u
	goto j
Z:
	dZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[86])))
	if n < 1 {
		goto C
	}
	bW = n + -1
	d0 = *(*int32)(unsafe.Add(a, uint32(v+bW<<3)+4))
	if d0 < b {
		w = n
		goto n
	}
	if n == 1 {
		goto C
	}
	W = 0
	av = bW
aa:
	I = int32(uint32(av-W)>>1) + W
	aw = *(*int32)(unsafe.Add(a, uint32(v+I<<3)+4))
	if b < aw {
		ax = W
		ay = I
		goto ab
	}
	if b <= aw {
		J = I
		goto ac
	}
	ax = I + 1
	ay = av
ab:
	if ax < ay {
		W = ax
		av = ay
		goto aa
	}
	bX = I
	bY = aw
ad:
	J = bX + base.B2i32(bY < b)
ac:
	if n <= J {
		w = J
		goto n
	}
	az = v + J<<3
	d2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if d2 != b {
		w = J
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		f = d
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	f = d
	goto b
n:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[87])))
	if n != d4 {
		o = n
		X = v
		goto af
	}
	b2 = n + 64
	aB = m.Env.PyMem_Realloc(m, v, b2<<3)
	a = m.M
	if aB == 0 {
		f = d
		goto b
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[87]))) = b2
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[85]))) = aB
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[86])))
	o = d5
	X = aB
af:
	if o <= w {
		ca = o
		goto ag
	}
	aD = (o - w) & 3
	if aD == 0 {
		aE = o
		goto ah
	}
	Y = o<<3 + X + -8
	b3 = aD
ai:
	eg = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = eg
	b4 = b3 + -1
	if b4 != 0 {
		Y = Y + -8
		b3 = b4
		goto ai
	}
	aE = o - aD
ah:
	if 4294967292 < uint32(w-o) {
		goto aj
	}
	x = aE<<3 + X + -32
	b5 = aE
ak:
	b6 = x + 24
	eh = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(x+32))) = eh
	b7 = x + 16
	ei = *(*int64)(unsafe.Add(a, uint32(b7)))
	b8 = x + 8
	ej = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = ej
	*(*int64)(unsafe.Add(a, uint32(b6))) = ei
	ek = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = ek
	b9 = b5 + -4
	if w < b9 {
		x = x + -32
		b5 = b9
		goto ak
	}
aj:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[86])))
	ca = d7
ag:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[86]))) = ca + 1
	cb = X + w<<3
	*(*int32)(unsafe.Add(a, uint32(cb))) = d
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	f = d
	goto b
C:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = 0
	bY = d1
	goto ad
U:
	cl = 0
	goto V
}
func Fn8690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hc = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 25469
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 29040
	fe = m.G16
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, aW+106331, b+48)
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
	Fn8569(m, e1+25459, 102, e1+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn + 25469
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn + 29040
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bn+106331, b+80)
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
	cw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[90])))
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
	K = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[91])))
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
	Fn8569(m, eC+25459, u, eC+1614)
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
	fi = Fn8670(m, l3, cm, b+128, b+112, l2, aV, fh+25469)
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
	fd = Fn8670(m, l3, cm, b+128, b+112, l2, aV, fc+25469)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[90])))
	es = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < es {
		et = b8
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = es + 1
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[90])))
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
	cz = Fn8677(m, fs)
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
	fG = Fn8672(m, k)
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
	i = Fn8691(m, C, D)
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
	e = Fn8692(m, i, g)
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
	fU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[92])))
	bG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[93])))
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
	h = Fn8555(m, Z, c5, c6)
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
	c0 = Fn8565(m, bG)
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
	gZ = Fn8568(m)
	a = m.M
	if gZ != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ej
	em = m.G1
	if E != 0 {
		goto bq
	}
	en = 29040
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = em + en
	g0 = m.G34
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, em+55460, b+32)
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
	f7 = m.Env.PyErr_Format(m, f6, f4+106415, b)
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
	dk = 29040
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj + dk
	f8 = m.G34
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, dj+55460, b+16)
	a = m.M
	b2 = di
	b3 = bK
	goto G
bx:
	dk = 106951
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
	gd = Fn8563(m, gc, 2)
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
	P = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[91])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[94])))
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
	R = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[91])))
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
	gA = Fn8677(m, gz)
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
	gy = Fn8693(m, n, l)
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
	en = 106951
	goto br
}
func Fn10182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bz, eA, aV, aW, bA, aX, bB, aY, eB, eC, bC, eD, bD, eE int32
	var bE, aZ, eF, av, eG, eH, eI, aw, bF, bG, ax, bH, a0, a1, bI, eJ int32
	var bJ, eK, bK, i, c, L, bL, eL, eM, N, eN, bM, bN, bO, eO, eP int32
	var eQ, ay, bP, bQ, bR, eR, bS, eS, bT, eT, eU, x, bU, eV, eW, O int32
	var a2, bV, bW, bX, bY, bZ, b0, X, eX, eY, b1, b2, eZ, e0, b3, e1 int32
	var b4, e2, b5, e3, b6, e4, e5, P, b7, e, s, e6, a3, y, e7, b8 int32
	var a4, b9, a5, ca, e8, a6, l, n, d, Q, cb, cc, e9, fa, f, cd int32
	var ce, cf, cg, ch, ci, cj, fb, fc, fd, ck, a7, fe, ff, o, cl, cm int32
	var cn, az, co, fg, fh, cp, cq, a8, z, cr, fi, cs, fj, ct, fk, fl int32
	var cu, cv, cw, fm, fn, R, cx, aA, cy, cz, cA, cB, cC, cD, cE, a9 int32
	var fo, fp, p, cF, cG, cH, aB, cI, fq, fr, cJ, cK, cL, ba, cM, cN int32
	var bb, cO, cP, cQ, fs, cR, ft, fu, cS, t, u, aC, cT, cU, A, B int32
	var Y, aD, cV, cW, v, bc, cX, S, cY, T, cZ, q, g, c0, fv, bd int32
	var fw, Z, c1, c2, fx, fy, fz, c3, h, fA, fB, fC, fD, c4, fE, c5 int32
	var be, c6, bf, bg, c7, c8, bh, c9, fF, aa, da, bi, bj, db, fG, dc int32
	var bk, U, fH, fI, fJ, aE, bl, dd, bm, de, fK, df, bn, dg, fL, dh int32
	var ab, bo, fM, aF, di, dj, fN, fO, aG, dk, dl, dm, dn, do, dp, aH int32
	var dq, V, dr, ds, fP, bp, fQ, ac, dt, du, fR, fS, fT, dv, j, fU int32
	var fV, ad, fW, fX, ae, af, dw, dx, bq, br, dy, dz, w, aI, C, aJ int32
	var dA, ag, dB, dC, dD, dE, dF, dG, ah, dH, dI, dJ, k, ai, aK, dK int32
	var dL, dM, r, dN, fY, dO, dP, dQ, bs, dR, aj, dS, bt, dT, ak, al int32
	var dU, dV, dW, dX, aL, dY, dZ, d0, d1, d2, d3, W, aM, aN, fZ, f0 int32
	var aO, d4, d5, d6, d7, d8, d9, bu, D, ea, aP, eb, ec, ed, ee, ef int32
	var eg, am, an, ao, ap, aq, ar, as, at, aQ, eh, ei, bv, bw, bx, ej int32
	var aR, ek, el, aS, em, en, eo, by, E, F, G, H, ep, eq, I, J int32
	var K, er, es, et, eu, aT, ev, ew, aU, ex, ey, au int32
	var f1 int64
	_, _, _, _, _ = eI, eN, eQ, fO, f0
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bz = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	f1 = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	if l3 == 0 {
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 77815
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	bM = N + 7696
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 1 {
		goto aE
	}
	bN = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	if l2 < 1 {
		goto aG
	}
	bO = N + 29040
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, N+106331, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	bR = m.G1
	Fn10013(m, bR+77790, 626, bR+1036)
	a = m.M
	au = 0
j:
	m.G0 = b + 112
	return au
k:
	if J == 0 {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < er {
		goto q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = es
	if es != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if K == 0 {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto r
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto s
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		au = I
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ex {
		au = I
		goto j
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey
	if ey != 0 {
		au = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	au = I
	goto j
c:
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		I = E
		J = F
		K = G
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		I = E
		J = F
		K = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = E
	J = F
	K = G
	goto k
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	eo = m.G1
	Fn10013(m, eo+77790, ej, eo+1036)
	a = m.M
	by = 0
	if bx == by {
		I = by
		J = bv
		K = bw
		goto k
	}
	E = by
	F = bv
	G = bw
	H = bx
	goto c
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	bv = aq
	bw = ar
	bx = as
	ej = at
	goto Y
Z:
	b1 = m.G5
	if i == b1 {
		P = b1
		goto e
	}
	b2 = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[97])))
	b3 = Fn10145(m, i, e0)
	a = m.M
	if b2 <= b3 {
		goto aI
	}
	aq = b2
	ar = i
	as = 0
	at = 628
	goto d
aJ:
	eR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[98])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bT == 0 {
		goto aK
	}
	eT = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	x = eT
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x != 0 {
		goto aM
	}
	bU = 0
	bv = bU
	bw = i
	bx = bU
	ej = 627
	goto Y
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bL + 1
aN:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[99])))
	if eM != 0 {
		goto aJ
	}
	goto Z
V:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aa
	case 1:
		goto aO
	default:
		goto aB
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto i
W:
	aY = 0
	eB = m.G1
	eC = Fn10114(m, l3, l1+l2<<2, b+64, aY, b+80, l2, aV, eB+77815, aY)
	a = m.M
	if eC < aY {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		aZ = bC
		goto aP
	}
	eD = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bD {
		goto aQ
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bD + 1
aQ:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	aZ = bE
aP:
	if l2 != 0 {
		i = aZ
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eF != 0 {
		i = aZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 77815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 106951
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, av+106331, b+32)
	a = m.M
	goto o
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bB + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	goto W
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto X
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if a0 != 0 {
		i = a0
		goto l
	}
	eJ = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bJ {
		goto aU
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = bJ + 1
aU:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	i = bK
	goto l
aO:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	a0 = ax
	goto aa
aC:
	bM = N + 8377
	goto aD
aE:
	bN = 1
	goto aF
aG:
	bO = N + 106951
	goto aH
aK:
	eU = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	x = eU
	goto aL
aM:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[100])))
	O = Fn9994(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	a2 = 627
	bV = 0
	if O == 0 {
		aq = bV
		ar = i
		as = 0
		at = a2
		goto d
	}
	bW = Fn10150(m, x, O)
	a = m.M
	if !(0 <= bW) {
		aq = bV
		ar = i
		as = 0
		at = a2
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto ab
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto ac
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bW != 0 {
		goto Z
	}
	X = 0
	eX = m.G12
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	Fn10050(m, eY, X, X, X)
	a = m.M
	aq = X
	ar = i
	as = X
	at = a2
	goto d
e:
	b7 = 0
	e = m.Env.PyList_New(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if e != 0 {
		goto aW
	}
	am = P
	an = b7
	ao = 0
	ap = 630
m:
	aq = an
	ar = am
	as = ao
	at = ap
	goto d
aI:
	if b3 == 0 {
		P = i
		goto e
	}
	e1 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < b4 {
		goto aX
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = b4 + 1
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	e3 = m.G5
	if 1073741823 < b5 {
		P = e3
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	e4 = m.G5
	if b6 != 0 {
		P = e4
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e5 = m.G5
	P = e5
	goto e
aW:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	a3 = e6
aY:
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	if y == 0 {
		goto aZ
	}
	e7 = m.G5
	if y != e7 {
		goto a0
	}
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if b8 != 0 {
		a3 = b8
		goto aY
	}
	a4 = 0
	a6 = a4
	l = a4
	n = a4
a1:
	d = P
	Q = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
a3:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != 0 {
		goto a4
	}
	A = d
	B = Q
	Y = 632
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	v = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto a5
	}
	cX = 0
	q = cX
	g = cX
y:
	c0 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[102])))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[103])))
	fw = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bd, fw)
	a = m.M
	if Z == 0 {
		goto a6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c1 {
		h = Z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1 + 1
	h = Z
ae:
	if g == h {
		aF = 1
		goto z
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto A
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fC&64 == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if -1 < c4 {
		goto af
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if fE&64 == 0 {
		goto af
	}
	c5 = 1
	if g == h {
		aa = c5
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if be == 0 {
		goto a7
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= c6 {
		goto a8
	}
	da = 0
a9:
	aF = da
z:
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if v == 0 {
		goto ah
	}
	fN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if fN == q {
		goto ah
	}
	fO = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = v
	if aG == 0 {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto B
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto C
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	if aF == aH {
		D = Y
		goto E
	}
	dq = m.G1
	Fn10013(m, dq+77790, Y, dq+1036)
	a = m.M
	Fn10115(m, s, b+100, b+108, b+104)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dr + 1
ba:
	ds = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[102])))
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[103])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bp, fQ)
	a = m.M
	if ac == 0 {
		goto bb
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		j = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt + 1
	j = ac
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[104])))
	ad = m.Env.PyBytes_Join(m, fV, e)
	a = m.M
	if ad == 0 {
		k = j
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fX = m.G32
	if fW == fX {
		goto bc
	}
	w = 0
	aI = b + 68
	C = j
	aJ = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dA = 0
	ag = Fn9997(m, C, aI, aJ, dA)
	a = m.M
	if w == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	ah = 0
	if ag == ah {
		k = ah
		goto b
	}
	dH = 0
	Fn10050(m, ag, dH, dH, V)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		k = ah
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		k = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = ah
b:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	if k == aK {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if r == dN {
		goto bd
	}
	fY = m.G5
	if r != fY {
		goto be
	}
bd:
	dO = 0
	if r == dO {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dT = 0
	ak = dT
	al = dT
	dU = dO
bf:
	Fn10115(m, ai, b+96, b+92, b+88)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dV {
		goto al
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dW
	if dW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dU
	if aL == 0 {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dY {
		goto J
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dZ
	if dZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	if al == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto am
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if fZ == W {
		goto am
	}
	f0 = m.Env.PyException_SetTraceback(m, aN, W)
	a = m.M
am:
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = aN
	if aO == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		goto M
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5
	if d5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if aM == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if W == 0 {
		goto O
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	D = 644
E:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = a6
	if aP == 0 {
		goto P
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto P
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec
	if ec != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	if l == 0 {
		goto Q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if n == 0 {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	am = A
	an = B
	ao = e
	ap = D
	goto m
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b9 + 1
bg:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ca {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca + 1
bh:
	e8 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	a6 = y
	l = a5
	n = e8
	goto a1
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto R
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
R:
	A = t
	B = f
	Y = u
	goto w
bi:
	t = bb
	u = 641
	goto a
a4:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
bj:
	if Q == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto an
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fb = m.G5
	if f == fb {
		goto n
	}
	fc = m.G5
	if d != fc {
		goto bk
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = fd
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if 1073741823 < a9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, fp, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if p != 0 {
		goto bn
	}
	A = d
	B = f
	Y = 638
	goto w
n:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[104])))
	R = m.Env.PyBytes_Join(m, fn, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	if R != 0 {
		goto bo
	}
	t = d
	u = 642
	goto a
bk:
	ck = Fn10183(m, d, f)
	a = m.M
	if !(0 <= ck) {
		t = d
		u = 633
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck == 0 {
		a9 = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if 1073741823 < a7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if o == 0 {
		A = d
		B = f
		Y = 634
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn <= az {
		goto aq
	}
	if az <= cn>>1 {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = co + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az + 1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+az<<2))) = o
br:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	z = Fn10177(m, f, d, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	cr = 635
	if z == a8 {
		t = d
		u = cr
		goto a
	}
	fi = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[106])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if ct == 0 {
		goto bs
	}
	fk = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, z)
	a = m.M
	cu = fk
bt:
	if cu < 0 {
		t = d
		u = cr
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto n
aq:
	fh = m.Env.PyList_Append(m, e, o)
	a = m.M
	if fh != -1 {
		goto br
	}
	t = d
	u = 634
	goto a
bs:
	fl = m.Env.PyObject_SetAttr(m, c, cs, z)
	a = m.M
	cu = fl
	goto bt
bo:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a6
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	if aA == cy {
		goto T
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(cD <= 1073741823) {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = R
	F = f
	G = d
	H = e
	goto c
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cH <= aB {
		goto as
	}
	if aB <= cH>>1 {
		goto as
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cI + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fq+aB<<2))) = p
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto at
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cK
	if cK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cL = m.G5
	if d == cL {
		bb = cL
		goto au
	}
	ba = Fn10177(m, d, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	if ba != 0 {
		goto bw
	}
	t = d
	u = 640
	goto a
as:
	fr = m.Env.PyList_Append(m, e, p)
	a = m.M
	if fr != -1 {
		goto bv
	}
	t = d
	u = 638
	goto a
au:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[97])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[106])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if cR == 0 {
		goto bx
	}
	ft = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, cP)
	a = m.M
	cS = ft
by:
	if 0 <= cS {
		d = bb
		Q = f
		goto a2
	}
	goto bi
bw:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto av
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bb = ba
	goto au
bx:
	fu = m.Env.PyObject_SetAttr(m, c, cQ, cP)
	a = m.M
	cS = fu
	goto by
a5:
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cY + 1
bz:
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T == 0 {
		q = 0
		g = S
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		q = T
		g = S
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ + 1
	q = T
	g = S
	goto y
a6:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aw
	}
	fx = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, c2, fy)
	a = m.M
	if fz != 0 {
		goto bA
	}
	D = 643
	goto E
aw:
	c3 = Fn10016(m, bd)
	a = m.M
	if c3 != 0 {
		h = c3
		goto ae
	}
	D = 643
	goto E
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
A:
	fM = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aF = fM
	goto z
af:
	if c4&67108864 == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bi {
		goto bB
	}
	bo = 0
ax:
	aF = bo
	goto z
f:
	da = aa
	goto a9
a7:
	bh = g
bC:
	if bh == 0 {
		goto bD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if c9 != h {
		bh = c9
		goto bC
	}
	aa = c5
	goto f
a8:
	bf = be + 16
	bg = c6 + -1
bE:
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c8 = base.B2i32(c7 == h)
	if c7 == h {
		aa = c8
		goto f
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bE
	}
	aa = c8
	goto f
bD:
	fF = m.G23
	aa = base.B2i32(h == fF)
	goto f
bB:
	bj = h + 16
	db = bi
bF:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if g == fG {
		goto bG
	}
	dc = db + -1
	if dc != 0 {
		bj = bj + 4
		db = dc
		goto bF
	}
	bk = 0
bH:
	U = *(*int32)(unsafe.Add(a, uint32(h+16+bk<<2)))
	fH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto g
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if fJ&64 == 0 {
		goto g
	}
	aE = 1
	if g == U {
		ab = aE
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bl == 0 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dd < 1 {
		goto g
	}
	bm = bl + 16
	de = dd
bJ:
	fK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fK == U {
		ab = aE
		goto h
	}
	df = de + -1
	if df == 0 {
		goto g
	}
	bm = bm + 4
	de = df
	goto bJ
bG:
	bo = 1
	goto ax
h:
	bo = ab
	goto ax
bK:
	ab = 0
	goto h
g:
	dh = bk + 1
	if dh != bi {
		bk = dh
		goto bH
	}
	goto bK
bI:
	bn = g
bL:
	if bn == 0 {
		goto bM
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dg != U {
		bn = dg
		goto bL
	}
	ab = aE
	goto h
bM:
	fL = m.G23
	if U == fL {
		ab = aE
		goto h
	}
	goto g
bb:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ay
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, du, fS)
	a = m.M
	if fT != 0 {
		goto bN
	}
	k = 0
	goto b
ay:
	dv = Fn10016(m, bp)
	a = m.M
	if dv != 0 {
		j = dv
		goto ai
	}
	k = 0
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bc:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dw + 1
bO:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx + 1
bP:
	bq = 2
	br = b + 64
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		w = af
		aI = br
		C = ae
		aJ = bq
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		w = af
		aI = br
		C = ae
		aJ = bq
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = af
	aI = br
	C = ae
	aJ = bq
	goto F
be:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dR + 1
bQ:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aj != 0 {
		goto bR
	}
	bt = 0
az:
	ak = bs
	al = bt
	dU = r
	goto bf
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		bt = aj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dS + 1
	bt = aj
	goto az
}
func Fn10188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eT, b, bJ, eU, aA, bK, a1, bL, a2, bM, a3, eV, eW, a4, bN, a5 int32
	var bO, aB, eX, eY, eZ, a6, e0, e1, bP, a7, a8, bQ, e2, bR, bS, a9 int32
	var J, K, e3, e4, e5, e6, bT, ba, d, aC, e7, e8, e9, bU, fa, bV int32
	var fb, fc, F, aD, bb, fd, fe, L, bW, bX, bY, bZ, b0, b1, aE, ff int32
	var fg, fh, bc, b2, fi, fj, bd, be, U, V, W, z, fk, bf, G, fl int32
	var b3, bg, b4, bh, b5, fm, bi, w, x, bj, f, e, h, p, N, b6 int32
	var b7, fn, fo, c, b8, b9, ca, cb, fp, cc, cd, ce, cf, O, cg, ch int32
	var ci, cj, fq, fr, v, ck, cl, cm, cn, A, fs, co, ft, cp, fu, fv int32
	var cq, cr, cs, bk, ct, cu, cv, cw, aF, cx, cy, cz, cA, cB, cC, cD int32
	var fw, fx, cE, cF, cG, cH, fy, X, bl, cI, cJ, P, fz, bm, cK, cL int32
	var H, cM, cN, cO, fA, fB, i, cP, cQ, cR, cS, cT, fC, fD, fE, cU int32
	var cV, cW, cX, fF, Y, bn, cY, cZ, Q, fG, aG, c0, c1, bo, c2, c3 int32
	var bp, c4, c5, c6, c7, c8, fH, c9, fI, fJ, da, db, aH, dc, dd, de int32
	var df, dg, dh, di, bq, dj, dk, dl, aI, aJ, aK, aL, dm, dn, do, dp int32
	var dq, dr, j, k, g, l, r, n, B, br, ds, R, dt, S, du, o int32
	var y, dv, fK, bs, fL, Z, dw, dx, fM, fN, fO, dy, q, fP, fQ, fR int32
	var fS, dz, fT, dA, bt, dB, bu, bv, dC, dD, bw, dE, fU, aa, dF, bx int32
	var by, dG, fV, dH, bz, T, fW, fX, fY, aM, bA, dI, bB, dJ, fZ, dK int32
	var bC, dL, f0, dM, ab, bD, f1, aN, dN, dO, f2, f3, aO, dP, dQ, dR int32
	var dS, dT, dU, ac, aP, f4, bE, f5, ad, dV, dW, f6, f7, f8, dX, u int32
	var dY, bF, f9, C, dZ, ae, ga, af, d0, d1, gb, ag, d2, d3, d4, gc int32
	var ah, d5, d6, gd, ge, ai, aj, d7, d8, bG, bH, d9, ea, D, aQ, I int32
	var aR, eb, ak, ec, ed, ee, ef, eg, eh, al, bI, ei, ej, gf, gg, gh int32
	var gi, gj, s, t, ek, aS, el, em, en, eo, ep, eq, am, an, E, ao int32
	var ap, aq, ar, aT, er, es, aU, et, eu, aV, ev, ew, ex, ey, ez, as int32
	var at, au, av, aw, ax, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aW int32
	var eK, eL, aX, eM, eN, ay, aY, gk, gl, gm, aZ, eO, eP, a0, eQ, eR int32
	var eS, az int32
	var gn int64
	_, _, _, _ = eZ, f3, gj, gm
	eT = m.G0
	b = eT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eU
	gn = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gn
	if l3 == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto g
	}
	if aA == 0 {
		goto S
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto T
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 77733
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 29040
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aB+106331, b+16)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	eS = m.G1
	Fn10013(m, eS+77708, 646, eS+1036)
	a = m.M
	az = 0
i:
	m.G0 = b + 112
	return az
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ == 0 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eO {
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP
	if eP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 77733
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 29040
	gk = m.G16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aY+106331, b+48)
	a = m.M
	goto g
aD:
	ay = J + 2
	goto c
aE:
	ay = J + 3
	goto c
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[99])))
	if e8 == aC {
		goto U
	}
	e9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[98])))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bV == 0 {
		goto aF
	}
	fb = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	F = fb
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aD = 647
	bb = 0
	if F == bb {
		U = bb
		V = aD
		goto k
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[100])))
	L = Fn9994(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if L == 0 {
		U = bb
		V = aD
		goto k
	}
	bW = 0
	bX = Fn10150(m, F, L)
	a = m.M
	if bX < bW {
		U = bW
		V = aD
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto W
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bX != 0 {
		goto U
	}
	aE = 0
	ff = m.G12
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Fn10050(m, fg, aE, aE, aE)
	a = m.M
	U = aE
	V = aD
k:
	W = 0
	am = W
	an = W
	E = W
	ao = U
	ap = W
	aq = V
	ar = W
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ex {
		goto s
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	if ey != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ez = m.G1
	Fn10013(m, ez+77708, aq, ez+1036)
	a = m.M
	as = am
	at = an
	au = 0
	av = ao
	aw = ap
	ax = ar
aH:
	if av == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	if at == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	if eD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eE {
		goto v
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eF
	if eF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ax == 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	if aw == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aW == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		az = au
		goto i
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		az = au
		goto i
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		az = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	az = au
	goto i
X:
	bP = (2 - l2) & 3
	if bP == 0 {
		a9 = l2
		goto aI
	}
	a7 = l2
	a8 = b + 88 + l2<<2
	bQ = bP
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e2 == 0 {
		ay = a7
		goto c
	}
	bR = a7 + 1
	bS = bQ + -1
	if bS != 0 {
		a7 = bR
		a8 = a8 + 4
		bQ = bS
		goto aJ
	}
	a9 = bR
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	J = a9
	K = b + 88 + a9<<2
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e3 == 0 {
		ay = J
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if e4 != 0 {
		goto aL
	}
	ay = J + 1
	goto c
aA:
	a6 = 0
	e0 = m.G1
	e1 = Fn10114(m, l3, bK, b+72, a6, b+88, l2, aA, e0+77733, a6)
	a = m.M
	if e1 < a6 {
		goto g
	}
	goto X
S:
	if l2 != 2 {
		goto aC
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	goto j
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = 0
	eV = m.G1
	eW = Fn10114(m, l3, bK, b+72, a3, b+88, l2, aA, eV+77733, a3)
	a = m.M
	if eW < a3 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto X
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	goto T
aL:
	e5 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if e5 == 0 {
		goto aD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if e6 == 0 {
		goto aE
	}
	bT = J + 4
	if bT != 2 {
		J = bT
		K = K + 16
		goto aK
	}
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bf = fk
aR:
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	if G == 0 {
		goto aS
	}
	fl = m.G5
	if G != fl {
		goto aT
	}
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b3 != 0 {
		bf = b3
		goto aR
	}
	bg = 0
	bi = bg
	w = bg
	x = bg
aU:
	bj = 0
	f = be
	e = bd
	h = bj
	p = bj
	N = bj
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
aW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, fo, b+72, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if c != 0 {
		goto aX
	}
	j = N
	k = f
	g = e
	l = h
	r = 652
	n = p
a:
	B = *(*int32)(unsafe.Add(a, uint32(z)+88))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	if B != 0 {
		goto aY
	}
	ds = 0
	o = ds
	y = ds
z:
	dv = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[102])))
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[103])))
	fL = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fK, bs, fL)
	a = m.M
	if Z == 0 {
		goto aZ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dw {
		q = Z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw + 1
	q = Z
Z:
	if o == q {
		aN = 1
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto B
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fR&64 == 0 {
		goto B
	}
	fS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fS)+84))
	if -1 < dz {
		goto aa
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if fT&64 == 0 {
		goto aa
	}
	dA = 1
	if o == q {
		aa = dA
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bt == 0 {
		goto a0
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if 1 <= dB {
		goto a1
	}
	dF = 0
a2:
	aN = dF
A:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto ab
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if B == 0 {
		goto ac
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if f2 == y {
		goto ac
	}
	f3 = m.Env.PyException_SetTraceback(m, B, y)
	a = m.M
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = B
	if aO == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	if o == 0 {
		goto D
	}
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto D
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if y == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if aN == ac {
		s = ac
		t = r
		goto b
	}
	aP = m.G1
	Fn10013(m, aP+77708, r, aP+1036)
	a = m.M
	Fn10115(m, z, b+100, b+108, b+104)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[102])))
	bE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bE, f5)
	a = m.M
	if ad == 0 {
		goto a3
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		u = ad
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV + 1
	u = ad
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if bF == 0 {
		goto ae
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if f9 == 0 {
		goto ae
	}
	C = 668
	dZ = 0
	ae = m.Env.PyLong_FromSsize_t(m, dZ)
	a = m.M
	if ae == dZ {
		s = u
		t = C
		goto b
	}
	ga = m.G5
	af = m.Env.PySlice_New(m, ae, g, ga)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto af
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	if af == 0 {
		s = u
		t = C
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ag = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, ba, af)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d2 {
		goto ag
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d3
	if d3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if ag == 0 {
		s = u
		t = C
		goto b
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	gc = m.G42
	ah = Fn9997(m, gc, b+76, -2147483647, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto ah
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	if ah == 0 {
		s = u
		t = C
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ge = m.G32
	if gd == ge {
		goto a4
	}
	D = 0
	aQ = b + 76
	I = u
	aR = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	eb = 0
	ak = Fn9997(m, I, aQ, aR, eb)
	a = m.M
	if D == eb {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ee = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ee {
		goto ai
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aj
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	al = 0
	if ak == al {
		s = al
		t = C
		goto b
	}
	bI = 0
	Fn10050(m, ak, bI, bI, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ei {
		s = al
		t = C
		goto b
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ej
	if ej != 0 {
		s = al
		t = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	s = al
	t = C
b:
	ek = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bi
	if aS == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if w == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if x == 0 {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	am = j
	an = k
	E = s
	ao = g
	ap = l
	aq = t
	ar = n
	goto l
U:
	fh = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[97])))
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b2 {
		bd = bc
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b2 + 1
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[97])))
	bd = fj
a5:
	be = m.Env.PyMemoryView_FromObject(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if be != 0 {
		goto aQ
	}
	U = bd
	V = 649
	goto k
aF:
	fc = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	F = fc
	goto aG
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
a7:
	fm = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	bi = G
	w = bh
	x = fm
	goto aU
ak:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	j = c
	k = f
	g = e
	l = dp
	r = dq
	n = dr
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dm {
		j = c
		k = f
		g = e
		l = aJ
		r = aK
		n = aL
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn
	if dn != 0 {
		j = c
		k = f
		g = e
		l = aJ
		r = aK
		n = aL
		goto a
	}
	do = aI
	dp = aJ
	dq = aK
	dr = aL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	aI = bq
	aJ = dj
	aK = dk
	aL = dl
	goto al
an:
	bq = dh
	dj = h
	dk = di
	dl = p
	goto am
ao:
	j = c
	k = bo
	g = df
	l = H
	r = dg
	n = i
	goto a
a8:
	db = 659
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		j = c
		k = f
		g = e
		l = h
		r = db
		n = v
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dc {
		j = c
		k = f
		g = e
		l = h
		r = db
		n = v
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dd
	de = 659
	if dd != 0 {
		j = c
		k = f
		g = e
		l = h
		r = de
		n = v
		goto a
	}
	do = aH
	dp = h
	dq = de
	dr = v
	goto ak
a9:
	df = bp
	dg = 665
	goto ao
aX:
	if N == 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	fp = m.G5
	if c != fp {
		goto ba
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
bb:
	cu = e
	cv = p
bc:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bi
	if aF == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto K
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy
	if cy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	as = c
	at = f
	au = cu
	av = e
	aw = h
	ax = cv
	goto aH
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
be:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+87)))
	if fx&1 == 0 {
		goto bf
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = int32(uint32(cE) >> 3)
	switch cF {
	case 0:
		bm = cF
		goto N
	case 1:
		goto bg
	default:
	}
	fy = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	P = fy
m:
	if P != -1 {
		bm = P
		goto N
	}
bh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		bm = -1
		goto N
	}
	dh = c
	di = 661
	goto an
ba:
	ce = 656
	cf = m.Env.PyObject_Size(m, f)
	a = m.M
	if cf == -1 {
		j = c
		k = f
		g = e
		l = h
		r = ce
		n = p
		goto a
	}
	O = m.Env.PyLong_FromSsize_t(m, cf)
	a = m.M
	if O == 0 {
		j = c
		k = f
		g = e
		l = h
		r = ce
		n = p
		goto a
	}
	cg = Fn10152(m, O, c)
	a = m.M
	if !(0 <= cg) {
		dh = O
		di = 656
		goto an
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto ap
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if cg == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	v = m.Env.PyObject_VectorcallMethod(m, fr, b+72, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aq
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if v == 0 {
		j = c
		k = f
		g = e
		l = h
		r = 657
		n = p
		goto a
	}
	if p == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	A = Fn10177(m, c, v, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A == 0 {
		j = c
		k = f
		g = e
		l = h
		r = 658
		n = v
		goto a
	}
	fs = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[106])))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ft)+76))
	if cp == 0 {
		goto bj
	}
	fu = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, d, co, A)
	a = m.M
	cq = fu
bk:
	if 0 <= cq {
		goto bl
	}
	aI = A
	aJ = h
	aK = 658
	aL = v
	goto al
bj:
	fv = m.Env.PyObject_SetAttr(m, d, co, A)
	a = m.M
	cq = fv
	goto bk
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ar
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	ct = Fn10189(m, e, v, bk)
	a = m.M
	if ct == bk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cu = ct
	cv = v
	goto bc
N:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto as
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	H = m.Env.PySequence_GetSlice(m, f, int32(0), bm)
	a = m.M
	if H != 0 {
		goto bm
	}
	j = c
	k = f
	g = e
	l = h
	r = 661
	n = p
	goto a
bf:
	X = m.Env.PyNumber_Index(m, c)
	a = m.M
	if X == 0 {
		goto bh
	}
	bl = Fn10176(m, X)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		P = bl
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		P = bl
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	P = bl
	goto m
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cE&2 != 0 {
		goto bn
	}
	cH = cG
bo:
	P = cH
	goto m
bn:
	cH = 0 - cG
	goto bo
bm:
	if h == 0 {
		goto P
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto P
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	i = m.Env.PyObject_VectorcallMethod(m, fB, b+72, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto at
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if i == 0 {
		j = c
		k = f
		g = e
		l = H
		r = 662
		n = p
		goto a
	}
	if p == 0 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cT + 1
bq:
	fC = m.G5
	if i != fC {
		goto br
	}
	aG = 0
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	bo = m.Env.PySequence_GetSlice(m, f, aG, int32(2147483647))
	a = m.M
	if bo != 0 {
		goto bs
	}
	j = c
	k = f
	g = e
	l = H
	r = 663
	n = i
	goto a
br:
	fD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if fE&1 == 0 {
		goto bt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cV = int32(uint32(cU) >> 3)
	switch cV {
	case 0:
		aG = cV
		goto R
	case 1:
		goto bu
	default:
	}
	fF = m.Env.PyLong_AsSsize_t(m, i)
	a = m.M
	Q = fF
n:
	if Q != -1 {
		aG = Q
		goto R
	}
bv:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto bw
	}
	bq = i
	dj = H
	dk = 663
	dl = i
	goto am
bt:
	Y = m.Env.PyNumber_Index(m, i)
	a = m.M
	if Y == 0 {
		goto bv
	}
	bn = Fn10176(m, Y)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		Q = bn
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		Q = bn
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = bn
	goto n
bu:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cU&2 != 0 {
		goto bx
	}
	cX = cW
by:
	Q = cX
	goto n
bx:
	cX = 0 - cW
	goto by
bw:
	aG = -1
	goto R
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto av
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	bp = Fn10189(m, e, i, 1)
	a = m.M
	if bp == 0 {
		df = e
		dg = 664
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aw
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[97])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[106])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if c9 == 0 {
		goto bz
	}
	fI = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, c7)
	a = m.M
	da = fI
bA:
	if 0 <= da {
		f = bo
		e = bp
		h = H
		p = i
		N = c
		goto aV
	}
	goto a9
bz:
	fJ = m.Env.PyObject_SetAttr(m, d, c8, c7)
	a = m.M
	da = fJ
	goto bA
aY:
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dt + 1
bB:
	S = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		o = R
		y = 0
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		o = R
		y = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = du + 1
	o = R
	y = S
	goto z
ax:
	s = 0
	t = 667
	goto b
aZ:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bC
	}
	fM = m.G20
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, dx, fN)
	a = m.M
	if fO == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dy = Fn10016(m, bs)
	a = m.M
	if dy == 0 {
		goto ax
	}
	q = dy
	goto Z
B:
	f1 = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aN = f1
	goto A
aa:
	if dz&67108864 == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bx {
		goto bD
	}
	bD = 0
ay:
	aN = bD
	goto A
d:
	dF = aa
	goto a2
a0:
	bw = o
bE:
	if bw == 0 {
		goto bF
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dE != q {
		bw = dE
		goto bE
	}
	aa = dA
	goto d
a1:
	bu = bt + 16
	bv = dB + -1
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(bu)))
	dD = base.B2i32(dC == q)
	if dC == q {
		aa = dD
		goto d
	}
	if bv != 0 {
		bu = bu + 4
		bv = bv + -1
		goto bG
	}
	aa = dD
	goto d
bF:
	fU = m.G23
	aa = base.B2i32(q == fU)
	goto d
bD:
	by = q + 16
	dG = bx
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(by)))
	if o == fV {
		goto bI
	}
	dH = dG + -1
	if dH != 0 {
		by = by + 4
		dG = dH
		goto bH
	}
	bz = 0
bJ:
	T = *(*int32)(unsafe.Add(a, uint32(q+16+bz<<2)))
	fW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if -1 < fX {
		goto e
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if fY&64 == 0 {
		goto e
	}
	aM = 1
	if o == T {
		ab = aM
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bA == 0 {
		goto bK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dI < 1 {
		goto e
	}
	bB = bA + 16
	dJ = dI
bL:
	fZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if fZ == T {
		ab = aM
		goto f
	}
	dK = dJ + -1
	if dK == 0 {
		goto e
	}
	bB = bB + 4
	dJ = dK
	goto bL
bI:
	bD = 1
	goto ay
f:
	bD = ab
	goto ay
bM:
	ab = 0
	goto f
e:
	dM = bz + 1
	if dM != bx {
		bz = dM
		goto bJ
	}
	goto bM
bK:
	bC = o
bN:
	if bC == 0 {
		goto bO
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dL != T {
		bC = dL
		goto bN
	}
	ab = aM
	goto f
bO:
	f0 = m.G23
	if T == f0 {
		ab = aM
		goto f
	}
	goto e
az:
	s = 0
	t = 668
	goto b
a3:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bP
	}
	f6 = m.G20
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, dW, f7)
	a = m.M
	if f8 == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dX = Fn10016(m, bE)
	a = m.M
	if dX == 0 {
		goto az
	}
	u = dX
	goto ad
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	gg = m.G1
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+71358, b)
	a = m.M
	s = u
	t = 668
	goto b
a4:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d7 + 1
bQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d8 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d8 + 1
bR:
	bG = 2
	bH = b + 72
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		D = aj
		aQ = bH
		I = ai
		aR = bG
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		D = aj
		aQ = bH
		I = ai
		aR = bG
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	D = aj
	aQ = bH
	I = ai
	aR = bG
	goto F
}
func Fn10220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gq = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29040
	et = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = y + 7696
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
	ew = m.Env.PyErr_Format(m, ev, y+106331, b)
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
	Fn10013(m, d9+85072, 917, d9+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 29040
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, ap+106331, b+80)
	a = m.M
	goto g
e:
	ex = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[115])))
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
	Fn10013(m, dF+85072, d, dF+1036)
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
	ec = Fn10114(m, l3, l1+l2<<2, b+112, aE, b+144, l2, ax, eb+86808, aE)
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
	V = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[114])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[114])))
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
	bB = y + 8377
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
	bH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[116])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[117])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[118])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[119])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[120])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[102])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[121])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[122])))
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
	b1 = Fn10016(m, aM)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[123])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[124])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[125])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[126])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[127])))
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
	co = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[128])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[129])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[130])))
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
	gi = Fn10017(m)
	a = m.M
	if gi != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	dr = m.G1
	if l != 0 {
		goto bE
	}
	ds = 29040
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr + ds
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, dr+55460, b+64)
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
	fN = m.Env.PyErr_Format(m, fM, fK+106415, b+32)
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
	cD = 29040
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC + cD
	fO = m.G34
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cC+55460, b+48)
	a = m.M
	i = cB
	j = e
	goto b
bK:
	cD = 106951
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
	fT = Fn10112(m, fS, 2)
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
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[131])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[130])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[132])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[133])))
	n = Fn9994(m, f9)
	a = m.M
	if n == 0 {
		d = 939
		goto a
	}
	ga = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[134])))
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
	df = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[135])))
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
	ds = 106951
	goto bF
}
func Fn10221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eD
	gK = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 53310
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29040
	eQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	by = O + 7696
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
	eT = m.Env.PyErr_Format(m, eS, O+106331, b)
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
	Fn10013(m, ez+53283, 941, ez+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 53310
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 29040
	gH = m.G16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aE+106331, b+80)
	a = m.M
	goto m
c:
	eU = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[118])))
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
	Fn10013(m, ef+53283, d, ef+1036)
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
	eF = Fn10114(m, l3, l1+l2<<2, b+112, aP, b+144, l2, aK, eE+53310, aP)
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
	by = O + 8377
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e4
	bH = 964
	e5 = m.G6
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	Q = Fn9997(m, e6, b+116, -2147483647, an)
	a = m.M
	if Q == an {
		d = bH
		e = an
		goto a
	}
	ao = 0
	Fn10050(m, Q, ao, ao, ao)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[129])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[124])))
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
	gD = Fn10017(m)
	a = m.M
	if gD != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if y != 0 {
		goto aW
	}
	d2 = 29040
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	gE = m.G34
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, d1+55460, b+64)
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
	ff = m.Env.PyErr_Format(m, fe, fc+106415, b+32)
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
	bZ = 29040
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY + bZ
	fg = m.G34
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, bY+55460, b+48)
	a = m.M
	u = f
	v = bX
	w = aY
	goto b
a3:
	bZ = 106951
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
	fl = Fn10112(m, fk, 2)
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
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[125])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[141])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[126])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[126])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[126])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[139])))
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
	as = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[142])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[143])))
	if cQ < 1 {
		goto Z
	}
	fO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if fO != 16 {
		goto Z
	}
	cR = m.G1
	cS = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[143]))) = cS
	V = *(*int32)(unsafe.Add(a, uint32(cR+1009940+cS<<2)+2780))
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
	fS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	fT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	fU = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	fV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147])))
	fW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[148])))
	t = Fn10223(m, fS, fR+5683, fT, A, fU, fV, fW)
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
	m.Env.PyErr_SetString(m, f1, fZ+57901)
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
	df = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[124])))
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
	f3 = Fn10035(m, t, f2, b+112)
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
	Fn10013(m, c2+35624, at, c2+1036)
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
	gc = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[150])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[152])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[153])))
	gi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gj = m.G33
	if gi == gj {
		s = au
		goto af
	}
	dw = Fn10116(m, au, gh)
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
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[125])))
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
	gq = Fn10224(m, B)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[154])))
	x = Fn10116(m, gq, gr)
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
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[155])))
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
	C = Fn10117(m, b+112, 3, gu+gv+1, dE<<(uint(dF)%32)>>(uint(dG)%32)+int32(uint32(dE)>>(uint(dH)%32))&dI|(dD<<(uint(dF)%32)>>(uint(dG)%32)+int32(uint32(dD)>>(uint(dH)%32))&dI))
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
	dN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[126])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[156])))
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
	d2 = 106951
	goto aX
}
func Fn11644(m *base.Module, l0 int32) int32 {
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
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[157]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[158]))) = aB
	aS = 0
	if aB != 0 {
		goto T
	}
	f = aS
	g = 1
a:
	hj = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[157])))
	if eb == 0 {
		goto U
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[158])))
	if f^1|base.B2i32(hl == 0) != 0 {
		aR = eb
		goto V
	}
	bk = m.G1
	Fn11660(m, bk+7176, g, bk+934)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[157])))
	if ec == 0 {
		goto e
	}
	aR = ec
V:
	hm = m.G1
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[157]))) = 0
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
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[157])))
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
	m.Env.PyErr_SetString(m, ek, ei+99756)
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
	br = m.Env.PyImport_AddModuleRef(m, bq+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[159]))) = br
	if br == 0 {
		f = aS
		g = 1
		goto a
	}
	bs = m.G1
	bt = m.Env.PyImport_AddModuleRef(m, bs+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[160]))) = bt
	if bt == 0 {
		f = aS
		g = 1
		goto a
	}
	bu = 0
	aT = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[157])))
	em = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[159])))
	en = m.Env.PyObject_SetAttrString(m, el, aT+88099, em)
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
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aV + 7181
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aV + 57703
	bw = h + 48
	ep = m.Env.PyOS_snprintf(m, bw, int32(200), aV+79118, h+bv)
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
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[161]))) = bz
	if bz == 0 {
		f = by
		g = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, bB+106951, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162]))) = bC
	if bC == 0 {
		f = bA
		g = 1
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, bE+106951, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[163]))) = bF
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
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+640640+aY))))
	R = bH
	aC = et | 65280
	I = aY + 1
ab:
	if aC&1 == 0 {
		goto ac
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+640640+I))))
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
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+640400+aG))))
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
	bK = ew + 640640 + I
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
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+640640+I+2))))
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
	m.Env.PyErr_SetString(m, hi, hg+77622)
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
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[164]))) = bS
	if bS == 0 {
		goto f
	}
	eE = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, z+15, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[165]))) = bT
	if bT == 0 {
		goto f
	}
	eF = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, z+36, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[166]))) = bU
	if bU == 0 {
		goto f
	}
	eG = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, z+55, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[167]))) = bV
	if bV == 0 {
		goto f
	}
	eH = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, z+74, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[168]))) = bW
	if bW == 0 {
		goto f
	}
	eI = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, z+97, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[169]))) = bX
	if bX == 0 {
		goto f
	}
	eJ = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, z+110, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[170]))) = bY
	if bY == 0 {
		goto f
	}
	eK = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, z+125, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[171]))) = bZ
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL+1023908+a6)))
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
	*(*int32)(unsafe.Add(a, uint32(eC+1023908+aG+128))) = aI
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
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[172]))) = b4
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
	b7 = Fn11645(m, 0, b6+892048, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[173]))) = b7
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
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[173])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[174])))
	if eV == 0 {
		goto ar
	}
	a8 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[157])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[175])))
	eY = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[176])))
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
	e1 = m.Env.PyDict_GetItemString(m, a9, e0+7181)
	a = m.M
	if e1 != 0 {
		goto as
	}
	cb = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[157])))
	e3 = m.Env.PyDict_SetItemString(m, a9, cb+7181, e2)
	a = m.M
	if e3 < 0 {
		goto d
	}
as:
	e4 = Fn11646(m)
	a = m.M
	if e4 < 0 {
		goto d
	}
	e5 = Fn11647(m)
	a = m.M
	if e5 < 0 {
		goto d
	}
	e6 = Fn11648(m)
	a = m.M
	if e6 < 0 {
		goto d
	}
	e7 = Fn11649(m)
	a = m.M
	if e7 < 0 {
		goto d
	}
	S = 0
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[177])))
	T = Fn11650(m, e9, S, S, S, S)
	a = m.M
	if T == S {
		goto d
	}
	cc = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[158])))
	fb = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[177])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[158])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = fd
	bb = 1
	fe = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	ff = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
	J = Fn11650(m, fe, h+48, bb, ff, bb)
	a = m.M
	if J == 0 {
		f = bb
		g = 3
		goto a
	}
	cf = 3
	fg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[178])))
	U = Fn11651(m, J, cg)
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
	c = Fn11652(m, i)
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
	d = Fn11653(m, c)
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
	cu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[181])))
	fl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[182])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[183])))
	b = Fn11654(m, d, c, cu, cu, fl, fm)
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
	fo = m.Env.PyDict_SetItemString(m, b, fn+88431, i)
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
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[182])))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[158])))
	fs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[185])))
	A = Fn11655(m, aa+891888, fp, fq, fr, fs)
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
	cA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[186])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[187])))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[182])))
	fB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[158])))
	fC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[188])))
	B = Fn11655(m, ab+891904, fz, fA, fB, fC)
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
	cG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[189])))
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
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[190])))
	fK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[182])))
	fL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[158])))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	C = Fn11655(m, ac+891920, fJ, fK, fL, fM)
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
	cM = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[192])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[193])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[182])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[158])))
	fW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[194])))
	D = Fn11655(m, ad+891936, fT, fU, fV, fW)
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
	cS = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[195])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[196])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[182])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[158])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[197])))
	E = Fn11655(m, ae+891952, f3, f4, f5, f6)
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
	cY = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[198])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[199])))
	ge = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[182])))
	gf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[158])))
	gg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[200])))
	x = Fn11655(m, af+891968, gd, ge, gf, gg)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[201])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[202])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[182])))
	gr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	gs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[203])))
	F = Fn11655(m, ag+891984, gp, gq, gr, gs)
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
	da = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[204])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[178])))
	V = Fn11656(m, gA)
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
	gB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[205])))
	gC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[182])))
	gD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[158])))
	gE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[206])))
	K = Fn11655(m, ah+892000, gB, gC, gD, gE)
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
	L = Fn11657(m, V, h+52, -2147483647)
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
	dj = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[207])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[208])))
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[182])))
	gO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	gP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[209])))
	G = Fn11655(m, ai+892016, gM, gN, gO, gP)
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
	dp = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[210])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[211])))
	gX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[182])))
	gY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[158])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[212])))
	y = Fn11655(m, aj+892032, gW, gX, gY, gZ)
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
	bf = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[213])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[214])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[181])))
	H = Fn11658(m, d, g8, c, b)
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
	Fn11659(m, e, H)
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
	ha = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[158])))
	hb = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[181])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[158])))
	he = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[215])))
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
	m.Env.PyErr_SetString(m, hq, ho+7176)
	a = m.M
	goto e
W:
	ef = 0
	goto X
}
